# Learning Go

Quick reference for the Go syntax used in this project. Examples come from the codebase. Backend concepts live in `LEARNING.md`.

## Contents

- [Basics](#basics)
  - [Packages and imports](#packages-and-imports)
  - [`//go:embed`](#goembed)
  - [Tools in `go.mod`](#tools-in-gomod)
  - [`go vet`](#go-vet)
  - [Exported vs unexported](#exported-vs-unexported)
  - [Variables: `:=` vs `var`](#variables--vs-var)
  - [Zero values](#zero-values)
  - [Constants](#constants)
  - [Multiple return values](#multiple-return-values)
  - [`if` with a short statement](#if-with-a-short-statement)
  - [`for`](#for)
  - [`switch`](#switch)
  - [Type conversion](#type-conversion)
- [Types](#types)
  - [Structs](#structs)
  - [Struct tags](#struct-tags)
  - [Anonymous structs](#anonymous-structs)
  - [Embedding](#embedding)
  - [Replacing an embedded method](#replacing-an-embedded-method)
  - [Pointers](#pointers)
  - [Arrays](#arrays)
  - [Slices](#slices)
  - [Maps](#maps)
  - [Sets: `map[K]struct{}`](#sets-mapkstruct)
  - [Slices as a queue](#slices-as-a-queue)
  - [Choosing a data structure](#choosing-a-data-structure)
  - [`any`](#any)
  - [Type assertions](#type-assertions)
  - [Generics](#generics)
- [Functions and methods](#functions-and-methods)
  - [Parameters that share a type](#parameters-that-share-a-type)
  - [Methods and receivers](#methods-and-receivers)
  - [Functions as values](#functions-as-values)
  - [`defer`](#defer)
- [Interfaces](#interfaces)
  - [Small interfaces: `*sql.DB` or `*sql.Tx`](#small-interfaces-sqldb-or-sqltx)
- [Errors](#errors)
  - [Errors are values](#errors-are-values)
  - [Sentinel errors](#sentinel-errors)
  - [Wrapping](#wrapping)
  - [`errors.As`](#errorsas)
  - [`panic` and `recover`](#panic-and-recover)
- [Testing](#testing)
  - [Table-driven tests](#table-driven-tests)
  - [`httptest.NewServer`](#httptestnewserver)
- [Concurrency](#concurrency)
  - [`go func() { … }()`](#go-func---)
  - [`sync.WaitGroup`](#syncwaitgroup)
  - [`sync.Mutex`](#syncmutex)
  - [`select`](#select)
  - [Timers and durations](#timers-and-durations)
  - [Cancelling with `context`](#cancelling-with-context)
  - [Graceful shutdown](#graceful-shutdown)
- [Packages for steps 8–14](#packages-for-steps-814)
  - [`json.Marshal` and `json.Unmarshal`](#jsonmarshal-and-jsonunmarshal)
  - [WebSockets: `coder/websocket`](#websockets-coderwebsocket)
  - [`log/slog`](#logslog)
  - [Redis: `go-redis`](#redis-go-redis)
  - [Metrics: Prometheus client](#metrics-prometheus-client)
  - [Rate limiting: `x/time/rate`](#rate-limiting-xtimerate)
  - [gRPC](#grpc)
- [Building and deploying](#building-and-deploying)
  - [`go build`](#go-build)

## Basics

### Packages and imports

Every file starts with `package <name>`. A folder is one package; `main` is the program's entry point.

```go
import (
	"net/http"                    // standard library
	"kanban/internal/models"      // this project
	"github.com/lib/pq"           // third party (listed in go.mod)
)
```

- Use an import as `http.StatusOK`: the package name, a dot, then the name.
- `_ "github.com/lib/pq"` imports a package only for its side effects (e.g. registering a driver).
- `internal/` packages can only be imported from inside this project.

### `//go:embed`

A comment that tells the compiler to build files into the program, so they travel with it.

```go
//go:embed migrations/*.sql
var migrations embed.FS
```

- The comment goes straight above the variable, with no space after `//`.
- `embed.FS` is a read-only folder of files inside the binary. goose reads the migrations from it (`goose.SetBaseFS(migrations)`).
- Without it, the API would need the `migrations/` folder next to it at run time, e.g. on a server or in a Docker image (step 13).

### Tools in `go.mod`

A `tool` line pins a command-line program to this project, like a `devDependency` in `package.json`.

```sh
go get -tool github.com/sqlc-dev/sqlc/cmd/sqlc@latest   # adds: tool github.com/sqlc-dev/sqlc/cmd/sqlc
go tool sqlc generate                                    # runs that exact version
```

- Everyone gets the same version, with no global install.
- It's only for development: the API binary doesn't include it.

### `go vet`

Checks Go code for likely bugs that still compile. The hook in `.claude/hooks/go-vet.sh` runs it after every Go edit.

```sh
go vet ./...
# internal/models/vetcheck.go:5:31: fmt.Printf format %d has arg "not a number" of wrong type string
```

- The compiler accepts `fmt.Printf("%d", "not a number")`; `go vet` reports it.
- It also catches things like a copied `sync.Mutex`.

### Exported vs unexported

A capital first letter means visible outside the package; lowercase means private to it.

```go
type User struct { Name string }   // exported: other packages (and encoding/json) can see it
const codeUserNotFound = "..."     // unexported: only package handlers can use it
```

### Variables: `:=` vs `var`

```go
id := r.PathValue("id")     // declare and assign; type is inferred. Inside functions only.
var user models.User        // declare with the zero value, assign later
```

- `:=` needs at least one new variable on the left.
- `var` is used when you want the zero value first, e.g. before decoding into it.

### Zero values

Every variable always has a value. If you don't give it one, Go uses the type's zero value:

| Type | Zero value |
| --- | --- |
| `int` | `0` |
| `string` | `""` |
| `bool` | `false` |
| pointer, slice, map, interface, error | `nil` |
| struct | every field set to its own zero value |

### Constants

```go
const (
	codeInvalidJSON      = "INVALID_JSON"
	codeValidationFailed = "VALIDATION_FAILED"
)
```

- Fixed at compile time; can't be changed. A `const ( ... )` block groups related ones.

### Multiple return values

Functions can return several values. The last is usually an `error`.

```go
createdAt, err := h.Store.SaveUser(r.Context(), user)
```

- `_` discards a value you don't need: `_, err = io.ReadFull(...)`.

### `if` with a short statement

```go
if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
	// err only exists inside this if
}
```

- Run something, then test it, in one line. Keeps `err` scoped to the `if`.

### `for`

Go's only loop keyword.

```go
for rows.Next() { ... }           // like "while"
for i := 0; i < 3; i++ { ... }    // classic counter
for i, card := range cards { ... } // each index and element
for i := range 10 { ... }          // i = 0, 1, … 9
```

### `switch`

Runs the **first** matching `case`, then stops. Go never falls through to the next case, so there's no `break`.

```go
switch role {
case "owner":
	// ...
case "editor", "viewer": // either value
	// ...
default: // nothing matched
	// ...
}
```

With **no value** after `switch`, each `case` is a true/false test, like `if … else if`. Handlers will use this to turn store errors into status codes:

```go
switch {
case errors.Is(err, store.ErrNotFound):
	writeError(w, http.StatusNotFound, codeBoardNotFound, "Board not found")
case errors.Is(err, store.ErrForbidden):
	writeError(w, http.StatusForbidden, codeForbidden, "You can't do that in this workspace")
case err != nil:
	writeInternalError(w, r, err)
}
```

- In TypeScript, once a case matches, the code keeps running into the next cases until it reaches a `break`. That's called **fall-through**. Go has no fall-through: only the matching case runs, so there's no `break` to write.

### Type conversion

`T(value)` converts between types: `[]byte(payload.Password)`, `string(hash)`.

## Types

### Structs

A named group of fields: Go's main way to model data.

```go
user := models.User{ID: id, Name: "Ada"}   // struct literal; missing fields get zero values
user.Email = "ada@example.com"             // field access with a dot
```

### Struct tags

Text after a field that other packages read, e.g. `encoding/json` and the validator.

```go
Email        string `json:"email" validate:"required,email"`  // JSON key "email", plus rules
PasswordHash string `json:"-"`                                // never in JSON
```

### Anonymous structs

A struct type with no name, used once:

```go
var payload struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}
```

- Handy for request bodies that don't match a model exactly.

### Embedding

Writing a type with no field name pulls in its fields (and methods).

```go
var payload struct {
	models.User               // payload.Name, payload.Email… all work
	Password string
}
```

- **Two ways to reach an embedded field:**
  - `payload.Name`: the short form. Go finds `Name` inside the embedded `User`. This is the usual way, and the point of embedding.
  - `payload.User.Name`: the full form. The embedded field has no name you wrote, so Go names it after its type (`User`).
- Use the full form when both structs have a field with the same name: the short form then means the outer struct's field.
- Embedding is not inheritance: `payload` *contains* a `User` (`payload.User`); it isn't one.

### Replacing an embedded method

A struct can embed a type and write its own version of one of that type's methods. Calls to that method use the new version; every other method still goes to the embedded value. Used in step 11, to record each response's status code.

```go
type statusRecorder struct {
	http.ResponseWriter       // embedded: Header and Write still work
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code                      // remember the code
	r.ResponseWriter.WriteHeader(code)   // then call the original
}
```

- Logging middleware passes a `*statusRecorder` to the handler instead of the real `w`. Afterwards it reads `rec.status` to log it.
- `statusRecorder` still satisfies `http.ResponseWriter`, because the embedded value provides the other methods.

### Pointers

A pointer is a variable that holds **where** another value is stored (its address), not the value itself.

Three pieces of syntax:

| You write | Meaning |
| --- | --- |
| `&x` | the address of `x` |
| `*int` | a type: "pointer to an int" |
| `*p` | the value at the address in `p` |

```go
x := 5
p := &x      // p holds x's address. p's type is *int
*p           // 5: the value at that address
*p = 10      // change the value at that address
x            // 10: x changed, because p points to x
```

**Why use one:** a function gets a copy of what you pass it. Pass a pointer and it can change your original.

```go
func double(n int)      { n = n * 2 }     // changes its own copy only
func doublePtr(n *int)  { *n = *n * 2 }   // changes the original

x := 5
double(x)      // x is still 5
doublePtr(&x)  // x is now 10
```

A pointer that points to nothing is `nil`. Reading `*p` when `p` is `nil` panics.

In this codebase:

```go
json.NewDecoder(r.Body).Decode(&user)   // pass a pointer so Decode can fill user in
Position *int `json:"position"`          // nil = missing; 0 = really zero
return &PostgresStore{db: db}, nil       // return a pointer to a new struct
```

### Arrays

A fixed-length list. The length is part of the type: `[3]int` and `[4]int` are different types.

```go
var scores [3]int        // [0 0 0]: zero values, not nil
scores[0] = 10           // [10 0 0]
copy := scores           // copies all 3 values
copy[0] = 99             // scores is still [10 0 0]
```

Assigning an array, or passing it to a function, copies every element. Arrays can't grow, so Go code rarely uses them directly; slices are built on top of them.

### Slices

A growable list: `[]T`. A slice doesn't hold the elements itself. It points to an underlying array and records two numbers: its **length** (elements in use) and its **capacity** (room in the array before it must grow).

```go
cards := []models.Card{}       // empty, encodes as []
var cards []models.Card        // nil, encodes as null
cards = append(cards, c)       // append returns the new slice; always reassign
len(cards)                     // length
```

```go
s := make([]int, 0, 10)   // length 0, capacity 10: room for 10 before growing
s = append(s, 1, 2, 3)    // [1 2 3], len 3, cap 10
```

When `append` runs out of capacity, it copies everything into a new, bigger array. That's why its result must be assigned back.

**Slicing** takes part of a slice with `s[from:to]`. `from` is included and `to` isn't:

```go
s := []int{10, 20, 30, 40}
mid := s[1:3]   // [20 30]
mid[0] = 99     // s is now [10 99 30 40]
```

`mid` doesn't copy anything. It points into the same array as `s`, so changing `mid[0]` changes `s[1]`. Use `copy` or `slices.Clone` when you need an independent copy.

`for i, v := range s` loops over a slice in order.

### Maps

Key → value lookup: `map[K]V`.

```go
ages := make(map[string]int)   // keys are strings, values are ints; make creates an empty, usable map

ages["ada"] = 36               // store 36 under the key "ada"
ages["bo"] = 29                // store 29 under the key "bo"

ages["ada"]                    // 36
age, ok := ages["cy"]          // 0, false: ok is false if the key is missing
delete(ages, "bo")             // remove a key; nothing happens if it isn't there
len(ages)                      // 1: the number of keys
```

- Writing to a `nil` map panics, so create it with `make` or a literal (`map[string]int{}`).
- `for key, value := range m` loops over a map, but **in a random order** that changes from run to run. If the order matters, collect the keys into a slice and sort it.
- Like a slice, a map refers to its data: assigning it or passing it to a function shares the same map, not a copy.

### Sets: `map[K]struct{}`

A **set** is a list of unique things, where all you ask is "is this in it?". In TypeScript you'd use `Set`:

```ts
const clients = new Set<string>()
clients.add("ada")
clients.has("ada")   // true
```

Go has no `Set`, so you use a map and only care about its **keys**. The easiest version to read uses `bool` values:

```go
clients := make(map[string]bool)  // an empty map: string keys, bool values

clients["ada"] = true             // add ada
delete(clients, "ada")            // remove ada
```

The keys are the set. The `true` is only there because a map must have a value for every key.

The usual Go version swaps `true` for an **empty value**, because the value is never used:

```go
clients := make(map[string]struct{})

clients["ada"] = struct{}{}       // add ada
```

`struct{}{}` is two parts:

- `struct{}` is the **type**: a struct with no fields. It uses no memory.
- The last `{}` **creates one**, just as `Card{}` creates a `Card`.

To check whether something is in the set:

```go
_, ok := clients["ada"]           // ok is true if "ada" is a key
```

A map lookup gives back two things: the value and whether the key was found. `_` ignores the value, since it's empty.

To go through everything in the set:

```go
for name := range clients {       // name is each key
	// ...
}
```

Used in step 8: the hub's set of connected clients. There the keys are `*Client` (a pointer to a connected browser) instead of strings: `map[*Client]struct{}`. The rest is the same.

### Slices as a queue

A **queue** is first in, first out: items leave in the order they arrived. It's for work that should be done in order, oldest first. A slice can be one. Used in step 9.

For example, Ada and then Bo sign up, and each needs a welcome email:

```go
queue := []string{}
queue = append(queue, "email ada")   // add at the back
queue = append(queue, "email bo")    // queue is now ["email ada", "email bo"]

next := queue[0]                     // "email ada"
queue = queue[1:]                    // queue is now ["email bo"]

send(next)                           // send Ada's email
```

- `queue[0]` **reads** the first job, but leaves it in the queue.
- `queue = queue[1:]` **removes** it, so it isn't sent twice.
- Run those last three lines again and `next` is `"email bo"`.
- In TypeScript, `queue.shift()` does both steps at once.
- Check `len(queue) > 0` first: `queue[0]` on an empty slice panics.
- A slice isn't safe for several goroutines at once. Step 9 uses a buffered channel instead, which is a queue that is safe for goroutines.

### Choosing a data structure

| Use | When | Example in this project |
| --- | --- | --- |
| Struct | A fixed set of named fields, possibly of different types | `models.User` |
| Slice | An ordered list that can grow | `[]models.Card` in a column |
| Map | Looking values up by a key | `colMap`: column ID → position in the slice |
| Array | A fixed number of items, known when writing the code | Rare; mostly inside slices |

Assigning a struct or an array copies its values. Assigning a slice or a map copies only the reference, so both variables see the same data.

### `any`

`any` means a value of any type (short for `interface{}`): `func writeJSON(w http.ResponseWriter, status int, v any)`.

### Type assertions

A type assertion asks: "is the value inside this `any` really a `string` (or some other type)? If so, give it to me as one."

**Why you need it:** once a value is stored as `any`, Go no longer knows its type, so you can't use it as that type:

```go
var v any = "hello"

v + " world"          // doesn't compile: Go doesn't know v is a string
```

**The assertion checks the type and gives the value back with its type:**

```go
s, ok := v.(string)   // s = "hello", ok = true: it was a string
n, ok := v.(int)      // n = 0,       ok = false: it wasn't an int, so n gets int's zero value

s + " world"          // works: s is a string
```

If the check fails, you get the type's zero value and `ok = false`.

In this codebase: `ctx.Value(userKey)` returns `any`, so `userFromContext` uses `ctx.Value(userKey).(models.User)` to get the user back out.

- Always use the `, ok` form. Without it (`ctx.Value(userKey).(models.User)` alone), a wrong type panics.
- Same comma-ok shape as a map lookup: `v, ok := m[key]`.

### Generics

A function that works with several types, where `T` stands for whichever type you pass in. It's the same idea as `<T>` in TypeScript.

```go
func First[T any](items []T) T { return items[0] }

First([]string{"a", "b"})   // "a"
First([]int{1, 2})          // 1
```

## Functions and methods

### Parameters that share a type

Neighbouring parameters with the same type can share one type name:

```go
func CreateSession(ctx context.Context, tokenHash, userID string, expiresAt time.Time) error
//                                      └── both strings ──┘
```

- `tokenHash, userID string` means the same as `tokenHash string, userID string`.
- Also works in `var` declarations and struct fields: `var storedHash, storedUserID string`.

### Methods and receivers

A method is a function attached to a type. The receiver goes before the name.

```go
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) { ... }
```

The receiver is passed in like any other argument, so a struct is **copied** unless you use a pointer (`*`):

```go
type Counter struct{ n int }

func (c Counter) AddToCopy() { c.n++ }   // value receiver
func (c *Counter) Add()      { c.n++ }   // pointer receiver

c := Counter{}   // c.n is 0

c.AddToCopy()    // c.n is still 0: only the copy changed
c.Add()          // c.n is 1: the original changed
```

- **Pointer receiver** (`*Counter`): the method works on the original. Needed if the method changes a field.
- **Value receiver** (`Counter`): the method gets a copy. Fine for small types that aren't changed.
- A pointer is the usual default for structs, even when nothing changes. `UserHandler`'s methods only read `h.Store` and `h.Validate`; the pointer just avoids copying the struct on each call.

### Functions as values

Functions can be passed around and stored like any other value.

```go
mux.HandleFunc("POST /users", userHandler.CreateUser)   // pass a method without calling it (no ())
saveUser: func(models.User) error { return store.ErrEmailTaken }   // anonymous function in a test fake
```

- A **closure** is an anonymous function that uses variables from around it, e.g. setting `called = true` in a test.

### `defer`

Runs a call when the surrounding function returns, however it returns.

```go
defer rows.Close()   // the rows are always closed, even after an early return
```

- Put it right after acquiring the resource, so cleanup can't be forgotten.

## Interfaces

A set of method signatures. Any type with those methods satisfies the interface automatically; there's no `implements` keyword.

```go
type Store interface {
	SaveUser(ctx context.Context, user models.User) (time.Time, error)
	// ...
}
```

- `*PostgresStore` and the test's `testStore` both satisfy `Store`, so handlers work with either.
- Embedding an interface in a struct (`testStore` embeds `store.Store`) satisfies it with no methods written; calling one you didn't write panics.
- 🧩 **Pattern: repository.** `Store` puts all data access behind one interface. Handlers ask for "a card" without knowing it comes from Postgres.
- 🧩 **Pattern: dependency injection.** Handlers are given their store (`CardHandler{Store: dbStore}`) instead of creating it, so a test can give them a fake. The fake is called a **test double**.

### Small interfaces: `*sql.DB` or `*sql.Tx`

A function can ask for **only the methods it needs**, as a small interface. Then any type that has them fits.

```go
type querier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func requireBoardRole(ctx context.Context, q querier, boardID, userID, minRole string) error
```

- `*sql.DB` and `*sql.Tx` both have `QueryRowContext`, so **both satisfy `querier`**.
- `requireBoardRole(ctx, s.db, …)` runs on its own (`UpdateBoard`). `requireBoardRole(ctx, tx, …)` runs inside `MoveCard`'s transaction, after its `FOR UPDATE`.
- The code is in `store/roles.go`, with `requireWorkspaceRole` beside it.
- It's like a TypeScript parameter typed `{ queryRow(sql: string): Row }`: anything with that shape is accepted.
- `args ...any` means "any number of extra arguments" (**variadic**). It's how `$1`, `$2`… values are passed.
- Go convention: keep interfaces small, and define them where they're used.

## Errors

### Errors are values

Functions return an `error`; `nil` means success. Check it straight away:

```go
if err != nil {
	return nil, err
}
```

- No exceptions: errors go up the call chain by being returned.
- **Error vs exception:** an exception (TypeScript's `throw`) jumps out of the function by itself, up to whichever `try/catch` is waiting. A Go error is just a return value: nothing jumps, and each caller has to check it and pass it on.

  ```ts
  const user = getUser(id)           // TypeScript: if this throws, the next line never runs
  ```

  ```go
  user, err := getUser(id)           // Go: the error comes back like any other value
  if err != nil {
  	return err                     // you pass it up yourself
  }
  ```

### Sentinel errors

A named error value that callers can check for. 🧩 **Pattern: sentinel error.**

```go
var ErrEmailTaken = errors.New("email already in use")
if errors.Is(err, store.ErrEmailTaken) { ... }
```

### Wrapping

`fmt.Errorf` with `%w` adds context but keeps the original error inside:

```go
return nil, fmt.Errorf("failed to ping postgres: %w", err)
```

- `errors.Is` sees through wrapping to a specific error **value**.
- `errors.As` gets the real error struct out of an `error`, so you can read its fields (next entry).

### `errors.As`

`errors.As` checks whether an `error` holds a specific type and, if so, puts it in your variable, so you can read its fields.

**Why it's needed:** `error` is an interface with one method, `Error()`, so the message is all you can get from `err`. When an email is already taken, `err` holds a `*pq.Error`, a struct with more in it, such as `Code: "23505"`. But `err.Code` doesn't compile, because `Code` isn't part of the `error` interface.

```go
var pqErr *pq.Error              // the right type, but empty (nil)

if errors.As(err, &pqErr) {      // does err hold a *pq.Error? If so, fill pqErr
	fmt.Println(pqErr.Code)      // "23505"
}
```

Both variables now hold the same error, but you can do more with `pqErr`:

| Variable | Its type | What you can use |
| --- | --- | --- |
| `err` | `error` | `.Error()` only |
| `pqErr` | `*pq.Error` | `.Code`, `.Message` and the other fields |

- It returns `false` if `err` holds a different error, such as a lost connection. `pqErr` stays `nil`, so only use it inside the `if`.
- `&pqErr` is a pointer, because `errors.As` has to change your variable.
- To show an error to a person, printing `err` is enough. Use `errors.As` when the code needs a field to make a decision: `isUniqueViolation` in `store/postgres.go` checks the code, so a taken email gets a `409` instead of a `500`.
- In TypeScript: `if (err instanceof PostgresError) { err.code }`. Go never changes a variable's type, so it needs the second variable.

### `panic` and `recover`

A `panic` stops the program, unless a deferred function calls `recover()`. Panics are for bugs, such as using a `nil` pointer; expected failures return an `error`.

```go
defer func() {
	if r := recover(); r != nil {
		slog.Error("panic", "reason", r)   // log it instead of crashing
	}
}()
```

- `net/http` already recovers a panic in a handler, so one bad request doesn't stop the API. A panic in a goroutine **you** start still stops the whole program.

## Testing

```go
func TestCreateUser(t *testing.T) {
	t.Run("rejects an invalid email", func(t *testing.T) { ... })
}
```

- Tests live in `_test.go` files; test functions start with `Test` and take `*testing.T`.
- `t.Run` makes a named subtest.
- `t.Fatalf` fails and stops the test; `t.Errorf` fails and keeps going.
- `httptest.NewRequest` and `httptest.NewRecorder` call a handler without a real server.
- Run with `go test ./...` (`./...` means this folder and every folder below it).
- In a helper, `t.Helper()` makes a failure point at the test's line, not the helper's.
- `t.Cleanup(func() { … })` runs when the test ends: the test version of `defer`.
- `t.Skip("reason")` skips a test, e.g. the store tests when there's no database.
- `go test -race ./...` adds the race detector: it fails the test if goroutines touch the same memory without protection.

### Table-driven tests

One test runs the same check over a list of cases. Each case is a struct in a slice. Used in step 12.

```go
tests := []struct {
	name string
	role string
	want int
}{
	{"viewer can't edit", "viewer", 403},
	{"editor can edit", "editor", 200},
}

for _, tc := range tests {
	t.Run(tc.name, func(t *testing.T) {
		// make a request as tc.role, check the status is tc.want
	})
}
```

- Adding a case is one line, not a new test.
- `t.Run(tc.name, …)` reports each case by name, e.g. `TestUpdateBoard/viewer_can't_edit`.

### `httptest.NewServer`

Starts a real HTTP server on a free port for one test. Used in step 8.

```go
srv := httptest.NewServer(handler)
defer srv.Close()
// connect to srv.URL, e.g. "http://127.0.0.1:54321"
```

- `httptest.NewRecorder` only records one response. A WebSocket needs a connection that stays open, so its tests need a real server.

## Concurrency

Used in the concurrency tests (`store/cards_test.go`, `handlers/concurrency_test.go`). Concepts are in `LEARNING.md`, step 5.

### `go func() { … }()`

Starts an anonymous function in a new goroutine. The `()` at the end calls it.

For example, send 10 requests at once and keep each one's status code:

```go
codes := make([]int, 10)          // 10 empty slots, one per request
var wg sync.WaitGroup

for i := range 10 {               // i is 0, then 1, ... up to 9
	wg.Add(1)
	go func() {
		defer wg.Done()
		response := sendRequest()
		codes[i] = response.Code  // put this request's status code in slot i
	}()
}

wg.Wait()                         // wait for all 10 to finish
```

- **The loop itself runs in order**: 0, 1, 2 and so on. Each round only **starts** a goroutine, then moves on without waiting for it.
- **The goroutines run at the same time**, and can finish in any order.
- **This is faster**, because no request waits for the one before it. If each takes 1 second, all 10 take about 1 second, not 10.
- In TypeScript: start 10 promises in a loop without `await`, then `await Promise.all(promises)`. `wg.Wait()` does the job of `Promise.all`.
- The function is a closure, so it can use variables from around it (`i`, `codes`). Each loop round gets its own `i` (since Go 1.22), so goroutine 3 keeps `i = 3` after the loop has moved on.
- Each goroutine writes to its own slot, so they don't overwrite each other.
- The real test, `TestUpdateCardConcurrent`, sends each code to a channel instead: `codes <- response.Code`.

### `sync.WaitGroup`

Makes your code **wait until all its goroutines have finished**. Without it, Go carries on without waiting.

It works by counting:

- `wg.Add(1)`: one more goroutine to wait for.
- `wg.Done()`: one has finished.
- `wg.Wait()`: stop here until they've all finished.

```go
var wg sync.WaitGroup   // create the WaitGroup

wg.Add(1)               // "wait for 1 goroutine"

go func() {             // start that goroutine
	defer wg.Done()     // when this function ends, say "I've finished"
	saveCard()          // the work
}()

wg.Wait()               // stop here until it has finished
```

- **The goroutine** is the `go func() { … }()` part. This example starts one, so `Wait` waits for one.
- **Why pass 1 to `Add`?** The `WaitGroup` can't see your goroutines, so you tell it how many to wait for. For 3 goroutines, write `wg.Add(3)` once, or `wg.Add(1)` before each one.
- **`defer`** runs `wg.Done()` when the function ends, so it's written first but runs last, after `saveCard()`.
- Call `Add` before `go`, not inside the goroutine. Otherwise `Wait` might run before the goroutine is counted, and not wait for it.
- **Its zero value is ready to use.** The zero value is the default Go gives a variable when you don't set one. For a `WaitGroup`, that's a count of 0, so after `var wg sync.WaitGroup` you can call `wg.Add(1)` straight away, with no setup.
- In TypeScript, `await Promise.all(...)` does the same job.

### `sync.Mutex`

Lets one goroutine at a time run the code between `Lock` and `Unlock`.

```go
type memCardStore struct {
	mu    sync.Mutex
	cards map[string]models.Card
}

func (s *memCardStore) UpdateCard(…) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// read, check and write s.cards
}
```

- Put the mutex next to the data it guards, in the same struct.
- `defer Unlock()` straight after `Lock()`, so every return unlocks.
- **Its zero value is unlocked and ready to use**: after `var mu sync.Mutex`, you can call `mu.Lock()` straight away, with no setup.
- **Use a pointer receiver** (`s *memCardStore`), so every goroutine uses the same lock. Without the `*`, each call gets a copy of the struct:
  - `mu` is **copied**, so each call has its own lock.
  - `cards` is a map, so it's **shared**: every copy points to the same cards.
  - The result is separate locks guarding the same cards. Each goroutine locks its own, neither waits, and both can change the same card at once.

### `select`

Like a `switch`, but for channels: it waits on several channels at once and runs the case that is ready first. Used in steps 8 and 9.

- `switch` compares a **value** and runs the case that matches.
- `select` **waits** until one of its channels is ready, and runs that case.
- A **channel** is how goroutines pass values to each other: `ch <- v` sends a value, `<-ch` receives one.

In step 8, each connected browser has a goroutine that waits for whichever of these happens first:

```go
select {
case msg := <-c.send:   // there's a message for this browser, e.g. "card moved"
	// send it to the browser
case <-ticker.C:        // a timer went off, e.g. every 30 seconds
	// send a ping, to check the browser is still there
case <-ctx.Done():      // the connection is closing
	return
}
```

- `c.send`, `ticker.C` and `ctx.Done()` are all channels. Something arrives on each one when its event happens.
- `msg := <-c.send` keeps the value it receives. The other two cases only need to know that something happened.
- **Why not just `msg := <-c.send`?** That waits for a message and nothing else, so it would miss the timer and the closing connection.
- It handles **one** event and then finishes, so it usually sits inside a `for` loop.
- In TypeScript, the closest thing is `Promise.race([...])`.
- With a `default` case, it doesn't wait. Step 8 uses this so one slow client can't hold up the others:

  ```go
  select {
  case c.send <- msg:   // the client's buffer has room
  default:              // it's full: disconnect this client
  }
  ```

### Timers and durations

The `time` package. Used in step 8 (heartbeats), 10 (cache expiry) and 11 (request timing).

**A duration** is a length of time:

```go
5 * time.Minute
```

**A ticker** sends a value to a channel at a regular interval, so you can do something every 30 seconds, for example.

It's a struct from the `time` package, with the channel in a field called `C` (short for "channel"):

```go
type Ticker struct {
	C <-chan Time   // a value arrives here at each tick
}
```

Using it to send a ping every 30 seconds:

```go
ticker := time.NewTicker(30 * time.Second)   // create a ticker that ticks every 30 seconds
defer ticker.Stop()                          // turn it off when this function ends

for {                                        // repeat for ever
	<-ticker.C                               // stop here until the next tick arrives
	sendPing()                               // then send a ping, and go round again
}
```

`<-ticker.C` is two parts:

- `ticker.C` **reads the field** `C`, just like `card.Title`. It gives you the channel.
- `<-` **waits to receive a value** from that channel. It only works on a channel, so `<-ticker` wouldn't compile: `ticker` is a struct.

Also:

- The value that arrives is the current time. It's ignored here, because all that matters is that 30 seconds have passed.
- `30 * time.Second` is the **gap between ticks**, not how long the loop runs for.
- **This loop never ends**, so `ticker.Stop()` never runs. Real code needs a way out. Step 8 uses a `select` with `ctx.Done()`:

  ```go
  for {
  	select {
  	case <-ticker.C:     // every 30 seconds
  		sendPing()
  	case <-ctx.Done():   // the browser has disconnected
  		return           // ends the loop and the function, so ticker.Stop() runs
  	}
  }
  ```

  It pings every 30 seconds **until the browser disconnects**.
- In TypeScript: `setInterval(sendPing, 30_000)`, and `ticker.Stop()` is `clearInterval`.

**Measuring how long something took:**

```go
start := time.Now()
// ... handle the request ...
time.Since(start)   // e.g. 12.4ms
```

### Cancelling with `context`

A context can be cancelled, by hand or after a time limit. Everything using it then stops. Used in steps 8, 9 and 14.

```go
ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
defer cancel()
// calls given ctx stop after 2 seconds

ctx, cancel := context.WithCancel(context.Background())
cancel()                  // stop everything using ctx now

<-ctx.Done()              // receives once ctx is cancelled or times out
```

- Always `defer cancel()`, even when the timeout will end it.
- `ctx.Err()` says why it ended: `context.Canceled` or `context.DeadlineExceeded`.

### Graceful shutdown

On stop, finish the requests and jobs already running, then exit. Used in step 9 (don't lose queued jobs) and step 13 (a deploy stops the old server with the signal `SIGTERM`).

```go
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()

srv := &http.Server{Addr: ":8080", Handler: mux}
go srv.ListenAndServe()

<-ctx.Done()   // waits for Ctrl+C or SIGTERM

shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
srv.Shutdown(shutdownCtx)   // refuse new requests, wait for current ones (up to 10s)
```

- `signal.NotifyContext` gives a context that is cancelled when the program gets one of those signals.
- After `Shutdown`, step 9 closes the jobs channel and waits for the workers with a `WaitGroup`.

## Packages for steps 8–14

The packages later steps use, and the few calls each needs.

### `json.Marshal` and `json.Unmarshal`

Turn a value into JSON bytes, and back. Used in step 8 (messages sent to many clients) and step 10 (values stored in Redis).

```go
data, err := json.Marshal(card)    // struct → []byte

var c models.Card
err = json.Unmarshal(data, &c)     // []byte → struct (pass a pointer)
```

- `json.NewEncoder(w).Encode` writes straight to a response. `Marshal` gives you the bytes to keep or send several times.

### WebSockets: `coder/websocket`

The standard library has no WebSocket server, so step 8 uses `github.com/coder/websocket`.

```go
conn, err := websocket.Accept(w, r, nil)   // turn the HTTP request into a WebSocket
defer conn.CloseNow()

_, data, err := conn.Read(ctx)                   // wait for a message from the browser
err = conn.Write(ctx, websocket.MessageText, data) // send one
err = conn.Ping(ctx)                             // heartbeat: errors if the browser is gone
conn.Close(websocket.StatusNormalClosure, "")    // close cleanly
```

- Every call takes a `ctx`, so a timeout or cancel stops it.
- `Read` and `Write` return an error once the connection is gone. That's the signal to remove the client from the hub.

### `log/slog`

Structured logging: each log line is a message plus key–value pairs. Used in step 11.

```go
logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

logger.Info("request", "method", "GET", "path", "/boards", "status", 200, "ms", 12)
// {"time":"…","level":"INFO","msg":"request","method":"GET","path":"/boards","status":200,"ms":12}

reqLogger := logger.With("request_id", id)   // adds request_id to every line it logs
```

- Levels: `Debug`, `Info`, `Warn`, `Error`.
- JSON lines can be searched by field, e.g. every line with `status` 500.

### Redis: `go-redis`

Step 10 uses `github.com/redis/go-redis/v9`.

```go
rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

err := rdb.Set(ctx, "board:b1", data, 5*time.Minute).Err()   // store, expire after 5 min
val, err := rdb.Get(ctx, "board:b1").Result()                 // read
if errors.Is(err, redis.Nil) {
	// not in the cache: read from Postgres
}
rdb.Del(ctx, "board:b1")                                      // remove
```

- `redis.Nil` is a sentinel error meaning "no such key". It's a cache miss, not a failure.

### Metrics: Prometheus client

Step 11 uses `github.com/prometheus/client_golang`. A metric is a number the server keeps and shows at `GET /metrics`.

```go
var requests = prometheus.NewCounterVec(
	prometheus.CounterOpts{Name: "http_requests_total"},
	[]string{"path", "status"},
)

prometheus.MustRegister(requests)
requests.WithLabelValues("/boards", "200").Inc()   // add 1
mux.Handle("GET /metrics", promhttp.Handler())
```

- **Counter:** only goes up (requests served). **Histogram:** records values like request durations, so you can see how many were slow.

### Rate limiting: `x/time/rate`

Step 14 uses `golang.org/x/time/rate` to limit how often each client can call the API.

```go
lim := rate.NewLimiter(5, 10)   // 5 requests a second, up to 10 at once

if !lim.Allow() {
	// too many: respond 429 Too Many Requests
}
```

- One limiter per client, kept in a map guarded by a `sync.Mutex`.

### gRPC

Step 14 calls a separate service over gRPC. You describe the service in a `.proto` file, and a tool generates the Go code.

```proto
service Notifier {
  rpc Send(SendRequest) returns (SendReply);
}
message SendRequest {
  string user_id = 1;   // 1 is the field's number on the wire, not its value
  string text = 2;
}
message SendReply {}
```

```go
// server: implement the generated interface
type server struct{ pb.UnimplementedNotifierServer }

func (s *server) Send(ctx context.Context, req *pb.SendRequest) (*pb.SendReply, error) {
	// send the notification for req.UserId
	return &pb.SendReply{}, nil
}

// client: call it like a normal Go function
client := pb.NewNotifierClient(conn)
_, err := client.Send(ctx, &pb.SendRequest{UserId: "u1", Text: "Ada moved a card"})
```

- `pb` is the generated package. Its types and methods come from the `.proto` file.
- Embedding `UnimplementedNotifierServer` makes `server` satisfy the interface even before every method is written.

## Building and deploying

### `go build`

Compiles the program into one file. Used in step 13.

```sh
go build -o kanban .                            # makes ./kanban
CGO_ENABLED=0 GOOS=linux go build -o kanban .   # a Linux build, from a Mac
```

- The file contains everything, including the embedded migrations. The server doesn't need Go installed.
- `GOOS=linux` builds for another operating system. `CGO_ENABLED=0` builds without C code, so it runs in a very small Docker image.
- Settings come from environment variables: `os.Getenv("PORT")` returns `""` when it isn't set, as `main.go` already does for `DB_USER`.
