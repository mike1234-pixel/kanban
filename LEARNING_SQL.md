# Learning SQL

Quick reference for the SQL and Postgres used in this project. Examples come from the codebase and its migrations (`backend/internal/store/migrations/`). Backend concepts live in `LEARNING.md`; Go syntax in `LEARNING_GO.md`.

## Contents

- [Tables](#tables)
  - [`CREATE TABLE`](#create-table)
  - [`ALTER TABLE`](#alter-table)
  - [Column types](#column-types)
  - [`JSONB`](#jsonb)
  - [Constraints](#constraints)
  - [Normalisation](#normalisation)
  - [Quoting names](#quoting-names)
- [Queries](#queries)
  - [`SELECT`](#select)
  - [`INSERT`, `UPDATE`, `DELETE`](#insert-update-delete)
  - [Placeholders: `$1`, `$2`](#placeholders-1-2)
  - [`JOIN`](#join)
  - [Writes that check another table](#writes-that-check-another-table)
  - [`WITH` (CTEs)](#with-ctes)
  - [`count(*)`](#count)
  - [`NULL` and `IS NULL`](#null-and-is-null)
  - [`LIMIT` and `OFFSET`](#limit-and-offset)
  - [`GROUP BY`, `HAVING` and totals](#group-by-having-and-totals)
  - [Subqueries](#subqueries)
  - [Upsert: `ON CONFLICT`](#upsert-on-conflict)
  - [`DISTINCT`, `LIKE` and `COALESCE`](#distinct-like-and-coalesce)
- [Performance](#performance)
  - [Indexes](#indexes)
  - [`EXPLAIN`](#explain)
- [Go's `database/sql`](#gos-databasesql)
- [Transactions and locking](#transactions-and-locking)
  - [`BEGIN`, `COMMIT`, `ROLLBACK`](#begin-commit-rollback)
  - [`SELECT … FOR UPDATE`](#select--for-update)
  - [`version = version + 1`](#version--version--1)
  - [`gen_random_uuid()`](#gen_random_uuid)
- [Access](#access)
  - [Roles and `GRANT`](#roles-and-grant)

## Tables

### `CREATE TABLE`

Defines a table: its columns, their types and their constraints.

```sql
CREATE TABLE users (
  id UUID PRIMARY KEY,
  email VARCHAR(254) NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

- If a table with that name already exists:

  | Statement | Result |
  | --- | --- |
  | `CREATE TABLE users …` | Fails: `ERROR: relation "users" already exists` |
  | `CREATE TABLE IF NOT EXISTS users …` | Does nothing, no error |

  If it doesn't exist, both create it. A name can never be used by two tables.
- The API uses `IF NOT EXISTS` for `card_movements` on startup; without it, the second `go run .` would fail.
- `ALTER TABLE users ADD COLUMN …` changes an existing table.
- `IF NOT EXISTS` never changes a table that's already there. Adding a rule to the `CREATE TABLE` only affects new databases; an existing one needs `ALTER TABLE`, e.g. `ALTER TABLE card_movements ADD FOREIGN KEY (card_id) REFERENCES cards(id) ON DELETE CASCADE`. Adding a constraint fails if existing rows already break it.

### `ALTER TABLE`

Changes a table that already exists. Migrations use it, because `CREATE TABLE` only builds new tables.

| Statement | Does | Used in |
| --- | --- | --- |
| `ALTER TABLE boards ADD COLUMN workspace_id UUID REFERENCES workspaces(id)` | Adds a column. Existing rows get `NULL` in it. | `00003` (expand) |
| `ALTER TABLE boards ALTER COLUMN workspace_id SET NOT NULL` | Adds a rule to a column | contract |
| `ALTER TABLE boards DROP COLUMN owner_id` | Removes a column and its data | contract |

- `SET NOT NULL` **fails if any row is still `NULL`**, so it only works after the backfill.
- Adding a `NOT NULL` column with no `DEFAULT` fails on a table that has rows: they'd have no value. That's why `workspace_id` starts nullable.
- `DROP COLUMN` also drops the column's indexes and constraints (`boards_owner_id_idx`, its foreign key).

### Column types

| Type | Holds | Used for |
| --- | --- | --- |
| `UUID` | A 128-bit unique ID | Every `id` |
| `VARCHAR(n)` | Text up to `n` characters | `title`, `email` |
| `TEXT` | Text of any length | `description`, `password_hash` |
| `INTEGER` | Whole numbers | `position`, `"order"` |
| `TIMESTAMPTZ` | A moment in time, with time zone | `created_at`, `expires_at` |

### `JSONB`

A column type that stores JSON. Used in step 9, for audit events: each kind of event has different details.

```sql
CREATE TABLE audit_events (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  action TEXT NOT NULL,
  data JSONB NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO audit_events (action, data)
VALUES ('card.moved', '{"card_id": "c1", "to_column": "Done"}');

SELECT data->>'to_column' FROM audit_events;   -- 'Done'
```

- `->>` reads one field as text.
- In Go, pass the bytes from `json.Marshal` as the parameter.
- Use it for details you store and show. Fields you filter or join on often should be normal columns.

### Constraints

Rules the database enforces on every write, whatever the Go code does.

| Constraint | Means | Violation |
| --- | --- | --- |
| `PRIMARY KEY` | Unique and not null; the row's identity. Comes with an index. | `23505` |
| `NOT NULL` | Must have a value | `23502` |
| `UNIQUE` | No two rows share the value | `23505` |
| `REFERENCES t(col)` | Foreign key: must match a row in `t` | `23503` |
| `CHECK (position >= 0)` | Must make the expression true | `23514` |
| `DEFAULT NOW()` | Value used when the insert doesn't give one | (not a rule) |

- `CHECK` is a rule you write yourself; Postgres refuses any row that breaks it. `CHECK (position >= 0)` means a column's position can't be negative: inserting `2` works, inserting `-1` fails.
- `ON DELETE CASCADE` on a foreign key: deleting the parent row also deletes the rows that reference it (board → columns → cards; user → sessions).
- **Error codes starting with `23` are all constraint violations.** Worth knowing by heart: `23505` (unique), the most common. Look the rest up in the Postgres docs ("Appendix A: PostgreSQL Error Codes").
- In Go, never write a code bare: give it a named constant, e.g. `uniqueViolation = "23505"` in `store/postgres.go`.

### Normalisation

Splitting data into tables so each fact is stored **once**. A card stores `column_id`, not the column's title, so renaming a column changes one row instead of every card in it.

### Quoting names

`"order"` has double quotes because `ORDER` is an SQL keyword (`ORDER BY`). Quotes let a keyword be used as a column name. Avoid it in new tables: pick a name like `position`.

## Queries

### `SELECT`

```sql
SELECT id, title, created_at FROM boards ORDER BY created_at DESC
```

- `WHERE` filters rows: `WHERE board_id = $1`.
- `ORDER BY … ASC | DESC` sorts. Without it, the row order isn't guaranteed.
- `AND` / `OR` combine conditions: `WHERE token_hash = $1 AND expires_at > NOW()`.
- `NOW()` is the current time, according to the database.

### `INSERT`, `UPDATE`, `DELETE`

```sql
INSERT INTO boards (id, title) VALUES ($1, $2) RETURNING created_at
UPDATE users SET name = $1, email = $2 WHERE id = $3
DELETE FROM users WHERE id = $1
```

- `RETURNING` sends back columns from the written row, e.g. values the database filled in, like `created_at`.
- An `UPDATE` or `DELETE` **without `WHERE`** changes every row in the table.

### Placeholders: `$1`, `$2`

Values are sent separately from the SQL text, never pasted into it:

```go
s.db.QueryRowContext(ctx, `SELECT … FROM users WHERE email = $1`, email)
```

- This prevents **SQL injection**: if `email` were pasted in, an input like `' OR '1'='1` would become part of the query. As a placeholder value, it's only ever data.
- Postgres numbers them `$1, $2…`; some other databases use `?`.

### `JOIN`

`JOIN` builds one result from two tables. For each row of the first table, Postgres finds the rows of the second table that satisfy the `ON` condition, and outputs one row containing the columns of both.

**Example.** Two tables:

```
sessions                     users
token_hash | user_id         id | name
-----------+--------         ---+-----
a3e6…      | 1               1  | Ada
9f2c…      | 2               2  | Bo
77b1…      | 1
```

The query:

```sql
SELECT s.token_hash, u.name
FROM sessions s
JOIN users u ON u.id = s.user_id
```

What Postgres does:

1. `FROM sessions s`: take each row of `sessions`.
2. `JOIN users u ON u.id = s.user_id`: for that row, find the `users` row whose `id` equals the session's `user_id`.
3. Output one row with the selected columns from both.

Result:

```
token_hash | name
-----------+-----
a3e6…      | Ada     ← session a3e6… has user_id 1 → users row 1
9f2c…      | Bo      ← session 9f2c… has user_id 2 → users row 2
77b1…      | Ada     ← session 77b1… has user_id 1 → users row 1
```

Adding `WHERE s.token_hash = $1` keeps only the row for one token. That is `GetSessionUser`: one query returns the user for a session. Without `JOIN` it would take two queries: read `user_id` from `sessions`, then read that user from `users`.

- `s` and `u` are **aliases** for the table names. `s.user_id` means `sessions.user_id`. They are needed when both tables have a column with the same name (`created_at`).
- A row with no match is left out of the result. This is called an inner join, and it's what `JOIN` means on its own.
- An **outer join** keeps rows with no match, and fills the missing columns with `NULL`. `LEFT JOIN` is the common one: it keeps every row of the **first** table. Example: `FROM columns col LEFT JOIN cards ca ON ca.column_id = col.id` still lists a column with no cards, with `NULL` for the card's title. A plain `JOIN` would leave that column out. Not used in this project yet.
- The `ON` condition is usually the foreign key: `sessions.user_id REFERENCES users(id)`.

### Writes that check another table

These let one statement both check ownership and write, so there's no separate "check, then write" step.

**`INSERT … SELECT … WHERE EXISTS`** inserts a row only if a condition holds:

```sql
INSERT INTO columns (id, board_id, title, position)
SELECT $1, $2, $3, $4
WHERE EXISTS (SELECT 1 FROM boards WHERE id = $2 AND owner_id = $5)
```

The `SELECT` produces one row (the values) if the `EXISTS` is true, and no rows otherwise. No rows means nothing is inserted, and `RowsAffected()` is 0.

**`EXISTS (subquery)`** is true if the subquery returns at least one row. `SELECT 1` is a convention: the value doesn't matter, only whether a row exists. `SELECT EXISTS (…)` returns that true/false as a value you can `Scan` into a Go `bool`.

**`UPDATE … FROM`** and **`DELETE … USING`** join another table into the write:

```sql
UPDATE columns c SET title = $1
FROM boards b
WHERE c.id = $2 AND b.id = c.board_id AND b.owner_id = $3

DELETE FROM columns c
USING boards b
WHERE c.id = $1 AND b.id = c.board_id AND b.owner_id = $2
```

Only rows that match the join and the `WHERE` are updated or deleted.

### `WITH` (CTEs)

**`WITH`** names a query's result so the next part of the statement can use it like a table. Each named part is a **CTE** (common table expression).

From the backfill (`00004`):

```sql
WITH pairs AS (
  SELECT id AS user_id, name, gen_random_uuid() AS workspace_id
  FROM users
),
new_workspaces AS (
  INSERT INTO workspaces (id, name)
  SELECT workspace_id, name || '''s workspace' FROM pairs
)
INSERT INTO workspace_members (workspace_id, user_id, role)
SELECT workspace_id, user_id, 'owner' FROM pairs;
```

| user_id | name | workspace_id |
| --- | --- | --- |
| ada | Ada | w1 |
| bo | Bo | w2 |

- `pairs` is worked out **once**, so both `INSERT`s read the same `workspace_id` for each user (Ada → w1 in both tables).
- A CTE can also be a write (`new_workspaces` here). The whole `WITH` is **one statement**: it all succeeds or nothing is written.
- `||` joins strings, and `''` is a quote inside a string: `'Ada' || '''s workspace'` → `Ada's workspace`.

### `count(*)`

An **aggregate**: it turns many rows into one value.

```sql
SELECT count(*) FROM boards WHERE workspace_id IS NULL   -- 0 after the backfill
```

| | After `00003` | After `00004` |
| --- | --- | --- |
| `count(*)` | 4 | 4 |
| `count(workspace_id)` | 0 | 4 |

- `count(*)` counts rows. `count(column)` counts only the rows where that column isn't `NULL`.
- The last-owner rule asks "how many owners does w1 have?", but it can't use `count(*)` with `FOR UPDATE` (see [`SELECT … FOR UPDATE`](#select--for-update)).

### `NULL` and `IS NULL`

`NULL` means "no value". Used in step 9: a notification's `read_at` is `NULL` until it's read.

```sql
SELECT id FROM notifications WHERE user_id = $1 AND read_at IS NULL;   -- unread
UPDATE notifications SET read_at = NOW() WHERE id = $1;                -- mark read
```

- `read_at = NULL` never matches anything. Always write `IS NULL` or `IS NOT NULL`.
- In Go, scan a nullable column into a type that can hold "no value", e.g. `sql.NullTime`.

### `LIMIT` and `OFFSET`

Return one page of rows. Used in step 9, for `GET /notifications?page=3`.

```sql
SELECT id, text, created_at FROM notifications
WHERE user_id = $1
ORDER BY created_at DESC
LIMIT 20 OFFSET 40;   -- page 3: skip 40 rows, return the next 20
```

- `OFFSET` = `(page - 1) * 20`.
- Always use it with `ORDER BY`, or the pages can overlap.
- Postgres still reads the skipped rows, so very deep pages get slower.

### `GROUP BY`, `HAVING` and totals

`GROUP BY` puts rows into groups and returns **one row per group**. `count`, `sum`, `avg`, `min` and `max` then work out a value for each group.

```sql
SELECT column_id, count(*) AS cards
FROM cards
GROUP BY column_id        -- one row per column
HAVING count(*) > 5;      -- only columns with more than 5 cards
```

- `WHERE` filters rows **before** grouping; `HAVING` filters groups **after**.

### Subqueries

A query inside another query. The inner one gives the outer one a list or a value to use.

```sql
SELECT title FROM cards
WHERE column_id IN (SELECT id FROM columns WHERE title = 'Done');
```

### Upsert: `ON CONFLICT`

Inserts a row, or updates it if it already exists, in one statement. Here, adding a member who is already in the workspace changes their role instead of failing:

```sql
INSERT INTO workspace_members (workspace_id, user_id, role)
VALUES ($1, $2, 'editor')
ON CONFLICT (workspace_id, user_id) DO UPDATE SET role = EXCLUDED.role;
```

- `EXCLUDED` is the row you tried to insert.

### `DISTINCT`, `LIKE` and `COALESCE`

- **`DISTINCT`** removes duplicate rows: `SELECT DISTINCT title FROM columns`.
- **`LIKE`** matches part of a text, where `%` means "anything": `WHERE title LIKE '%bug%'`. `ILIKE` ignores capitals.
- **`COALESCE`** returns the first value that isn't `NULL`: `COALESCE(description, 'No description')`.

## Performance

### Indexes

An index is a separate, sorted structure that Postgres keeps alongside a table. It stores the values of one column (or several), each with the location of its row. Because it's sorted, Postgres can find a value in a few steps instead of checking every row.

**Without an index**, `WHERE column_id = $1` makes Postgres read every row of `cards` and test each one:

```
row 1: column_id = b1ee…?  yes → keep
row 2: column_id = b1ee…?  no
row 3: column_id = b1ee…?  no
… and so on, for every row in the table
```

**With an index on `id`**, `WHERE id = $1` looks the value up in the sorted index, gets the row's location, and reads only that row.

- With 3 rows the difference is nothing. With 1,000,000 rows, a full read checks 1,000,000 rows; an index lookup checks about 20 entries.
- `PRIMARY KEY` and `UNIQUE` create an index automatically: `cards_pkey`, `users_email_key`.
- **A foreign key does not.** `cards.column_id` has no index, so `WHERE column_id = $1` reads every row. You add one with `CREATE INDEX cards_column_id_idx ON cards (column_id);`.
- Add indexes for columns you often filter, join or sort on.
- Cost: every `INSERT`, `UPDATE` and `DELETE` must also update each index on the table, and indexes take disk space. So don't index every column.

### `EXPLAIN`

`EXPLAIN` before a query shows the plan Postgres would use to run it, without running it. Real output from this project's database:

```sql
EXPLAIN SELECT * FROM cards WHERE id = 'c2ee…';
```

```
Index Scan using cards_pkey on cards  (cost=0.14..8.16 rows=1 width=878)
  Index Cond: (id = 'c2ee…'::uuid)
```

`id` has an index (`cards_pkey`), so Postgres uses it. `Index Cond` is the condition the index answers.

```sql
EXPLAIN SELECT * FROM cards WHERE column_id = 'b1ee…';
```

```
Seq Scan on cards  (cost=0.00..11.12 rows=1 width=878)
  Filter: (column_id = 'b1ee…'::uuid)
```

`column_id` has no index, so Postgres reads every row (`Seq Scan`, a sequential scan) and tests each one (`Filter`).

How to read a plan:

| Part | Meaning |
| --- | --- |
| `Index Scan using <index>` | Finds rows through that index |
| `Seq Scan` | Reads every row of the table |
| `Index Cond` | Condition answered by the index |
| `Filter` | Condition checked row by row |
| `cost=0.14..8.16` | Postgres's estimate of the work (startup..total), in its own units. Compare plans with it; it isn't milliseconds. |
| `rows=1` | Estimated number of rows returned |

- `EXPLAIN ANALYZE` actually runs the query and adds real times. Careful: on a `DELETE` or `UPDATE` it really changes the data.
- On a tiny table, Postgres may choose a `Seq Scan` even when an index exists, because reading a few rows directly is cheaper. Plans only become meaningful with realistic amounts of data.

## Go's `database/sql`

| Method | Use for | Returns |
| --- | --- | --- |
| `QueryRowContext` | Exactly one row expected | A row to `Scan`; `sql.ErrNoRows` if none |
| `QueryContext` | Many rows | `rows`: loop with `rows.Next()`, then check `rows.Err()`, and `defer rows.Close()` |
| `ExecContext` | Writes with no rows back | A result: `RowsAffected()` |

- `Scan(&a, &b)` copies the columns, in order, into Go variables. It needs pointers to fill them in.
- `BeginTx` returns a `*sql.Tx` with the same three methods. Inside a transaction, use them on `tx`, never `s.db`.

## Transactions and locking

Concepts are in `LEARNING.md` (steps 4 and 5); this is the SQL.

### `BEGIN`, `COMMIT`, `ROLLBACK`

```sql
BEGIN;
UPDATE cards SET column_id = 'doing' WHERE id = 'c1';
INSERT INTO card_movements (card_id, from_column_id, to_column_id) VALUES ('c1', 'todo', 'doing');
COMMIT;   -- or ROLLBACK; to undo both
```

- Go sends these for you: `BeginTx` sends `BEGIN`, `tx.Commit()` sends `COMMIT`, `tx.Rollback()` sends `ROLLBACK`.
- Without `BEGIN`, each statement is its own transaction and commits straight away.
- In psql, an error inside a transaction aborts it: every later statement fails until you `ROLLBACK`.

### `SELECT … FOR UPDATE`

Reads rows and locks them until the transaction ends. Another transaction that tries to lock the same rows waits.

```sql
SELECT column_id FROM cards WHERE id = $1 FOR UPDATE
```

- Only the selected rows are locked, not the table.
- **Keep it to one table, with no joins or `EXISTS`.** After waiting, Postgres re-reads only the locked row, so other tables in the query can be out of date (#8). Check anything else in a second query.
- **It can lock several rows.** The last-owner rule (step 7) locks every owner of a workspace:

  ```sql
  SELECT user_id FROM workspace_members
  WHERE workspace_id = $1 AND role = 'owner'
  FOR UPDATE
  ```

  Ada and Bo (both owners) demote each other at once. Ada's transaction locks both rows, sees 2 owners, demotes Bo and commits. Bo's was waiting; it re-reads, finds only Ada's row still `owner`, sees 1, and gets `409`.
- **No aggregates.** `count(*)` returns a number, not rows, so there's nothing to lock and Postgres refuses `SELECT count(*) … FOR UPDATE`. Select the rows, then count them in Go with `len`.

### `version = version + 1`

```sql
UPDATE cards SET title = $1, version = version + 1
WHERE id = $2 AND version = $3
```

- The right-hand `version` is the row's current value, so this adds 1 to it.
- `WHERE version = $3` only matches if nobody changed the row since it was read (optimistic concurrency, step 5). No match means `RowsAffected()` is 0.

### `gen_random_uuid()`

A built-in Postgres function (version 13+) that returns a new random UUID. The test helpers use it with `RETURNING id` to create rows: `INSERT INTO boards (id, …) VALUES (gen_random_uuid(), …) RETURNING id`.

## Access

### Roles and `GRANT`

A **role** is a database user. A new role can do nothing until it is given rights with `GRANT`. Used in the AI tooling side quest (a read-only user for the MCP server) and step 13 (the deployed API's user).

```sql
CREATE ROLE mcp_reader LOGIN PASSWORD '…';
GRANT CONNECT ON DATABASE kanban TO mcp_reader;
GRANT USAGE ON SCHEMA public TO mcp_reader;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO mcp_reader;   -- read only
```

- `mcp_reader` can run `SELECT`; an `INSERT`, `UPDATE`, `DELETE` or `DROP TABLE` fails with `permission denied`.
- The deployed API gets a role that can read and write rows, but can't create users or change other databases.
- `REVOKE` takes a right away.
