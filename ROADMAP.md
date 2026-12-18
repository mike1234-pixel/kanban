# Roadmap

Work through these in order. Don't add several at once.

| # | Step | Description | Status |
| --- | --- | --- | --- |
| 0a | **Go** | the Go syntax the whole roadmap uses: `LEARNING_GO.md`, quiz in `QUIZ_GO.md` | ✅ ✅ |
| 0b | **SQL** | the SQL and Postgres the whole roadmap uses: `LEARNING_SQL.md`, quiz in `QUIZ_SQL.md` | ✅ |
| 1 | **CRUD** | create, read, update and delete boards, columns and cards; routes with path patterns (`GET /boards/{id}`); one handler and one store method per operation | ✅ ✅ |
| 2 | **HTTP fundamentals** | status codes, JSON encode/decode, validation, path/query params, consistent errors, Content-Type, request lifecycle, `context.Context` | ✅ ✅ |
| 3 | **Authentication / authorization** | users, password hashing (bcrypt or Argon2id), sessions + cookies (sessions before JWTs), auth middleware, ownership checks (403 vs 404), database constraints | ✅ |
| 4 | **Transactions** | a dedicated MoveCard operation that updates the card's column and writes a movement-history row in one transaction (`BeginTx` / `Commit` / `Rollback`) | ✅ ✅ |
| 5 | **Concurrency** | race conditions (two users moving the same card), `SELECT ... FOR UPDATE`, isolation levels, optimistic vs pessimistic concurrency, goroutines, mutexes, channels | ✅ ✅ |
| 6 | **Database tooling** | what `database/sql` boilerplate costs, then the alternatives: sqlx (maps SQL results into structs), sqlc (generates Go code from SQL), ORMs (generate SQL from Go code). Convert one store file to sqlc and compare. Plus **migrations**: numbered SQL files (e.g. with goose or golang-migrate) that build every database the same way, replacing the hand-run SQL in `README.md` and preventing schema drift. Plus **indexes and query cost**: Big O (a full table scan is O(n), an index lookup is O(log n)), why Postgres indexes are B-trees, reading `EXPLAIN ANALYZE`, and adding the missing `cards.column_id` index in a migration. | ✅ ✅ |
| 7 | **Collaboration** | workspaces (teams) own boards; users join them through `workspace_members` with a role (`owner`, `editor`, `viewer`). Every user gets a personal workspace. Role-based access control: non-members get `404`, a viewer who tries to edit gets `403`. Invite and remove members. Move `boards.owner_id` to `boards.workspace_id` with a data migration. Two different people can now move the same card, so step 5's race becomes real. | ✅ |
| 8 | **WebSockets** | real-time board updates, hub/broadcast pattern, connection lifecycle, heartbeats, disconnect cleanup, backpressure |  |
| 9 | **Background workers** | the queue data structure (first in, first out), then an in-process job queue (`chan Job` + worker goroutines) for audit events and notifications. Plus a brief overview of **message queues** (awareness only, nothing built): Kafka, RabbitMQ and AWS SQS, what each is for, and when a team needs one instead of an in-process queue |  |
| 10 | **Caching / Redis** | cache-aside (read Redis first; on a miss, read Postgres and store the result with an expiry time); clearing a cached value when the data changes; what's worth caching and what isn't; Redis as shared state when several API servers run at once |  |
| 11 | **Observability** | structured logging with `log/slog`, request IDs, latency and query timing, error tracking, metrics |  |
| 12 | **Testing** | unit tests vs integration tests; fakes vs a real Postgres; table-driven tests; `httptest`; the race detector; coverage; testing WebSockets and background workers |  |
| 13 | **Docker + deployment** | build the API into a Docker image and deploy it to a managed host (e.g. Fly.io or Render) with managed Postgres; environment variables and secrets (no `DB_PASSWORD` in git); a domain and HTTPS (fixes the `Secure` cookie on Safari); running migrations on deploy; reading the server's logs. Plus a **cloud and infrastructure overview** (awareness, not expertise; nothing built): IaaS vs PaaS vs serverless; Kubernetes (what pods, deployments and services are, and when a team needs it); Terraform and infrastructure as code; VPCs and networking basics; IAM (who can access what); CI/CD pipelines. |  |
| 14 | **Production architecture** | system design for scaling: load balancers, running several API servers (horizontal scaling, and why sessions in Postgres make that easy), database read replicas, and rate limiting. Also service-to-service communication with gRPC (HTTP/2, Protocol Buffers, `.proto` contracts) vs REST. Exercise: move the notification worker (step 9) into its own service and call it over gRPC. |  |

## Side quests

**Multi-agent AI workflows** (one week, not a backend step): agents and subagents, orchestrator–worker, splitting work into independent tasks, isolation with git worktrees, verification (build, reviewer agent, me), and when not to use several agents. Practised on **frontend UI/UX only**, using existing endpoints, so the backend roadmap stays untouched. Exercise: a planner splits 2–3 non-overlapping tasks (e.g. accessibility, search, dark mode), builders work in parallel worktrees, a reviewer checks each branch, and I merge what I like. ✅

**AI tooling** (about a week, after step 7, not a backend step): **context and context engineering** (the context window, what fills it, compaction, why subagents start empty and why briefs and CLAUDE.md matter), **tool use** (how a model asks the harness to run a tool and gets the result back), the **harness** (what Claude Code controls around the model: tools, permissions, hooks, context), **skills** (packaged instructions loaded when a task matches), **MCP** (the standard way to plug tools and data into an agent), **prompt injection and agent security** (instructions hidden in text an agent reads; least-privilege access, secrets, permission prompts), **models, cost and effort** (bigger vs smaller models, tokens as cost, how much reasoning to spend), **loop engineering** (designing an agent's loop: checks, stop conditions, `/loop`), and **evals** in brief (fixed test cases to tell whether a prompt or skill change helped). Exercises on this project: a hook that runs `go vet` after Go edits, a project skill (e.g. "add a quiz entry"), and a read-only Postgres MCP server for the kanban database. ✅

**Hands-on: write an endpoint** (a few days, after AI tooling, not a backend step): I write the Go myself, to get a feel for the language, and Claude reviews it and points out problems without fixing them. Exercise: `GET /cards/{id}/movements`, a card's move history from `card_movements`, following the existing patterns: model → `Store` method → store query (`requireCardRole`, viewer) → handler → route → fake store and test. Read-only, using only Go and SQL already revised. ✅

**AI concepts** (2–3 days, after step 10, not a backend step): theory only, in four groups. **Giving a model your data**: embeddings (text turned into numbers, so similar meanings can be found) and RAG (finding relevant data and adding it to the prompt). **How models think**: system one models (answer straight away), reasoning models (work through the problem first) and test-time compute (spending more computing on an answer). **Cost and speed**, in brief: prompt caching (builds on step 10) and distillation (training a small model from a bigger one's answers). **Building with AI**, in brief: guardrails (builds on prompt injection), spec-driven development and multimodal models (images and audio as well as text). Optional exercise: search cards by meaning, so "login broken" finds "Fix auth bug", using embeddings stored in Postgres (`pgvector`) and a free model running on my Mac (no API cost). About 4 small diffs: migration, creating embeddings, search endpoint, and a search box in the frontend (I don't review the frontend diff).

## Schedule

Goal: finish by the end of April 2027, about two weeks per step. Step sizes vary, so dates will shift; April is buffer.

| Dates                | Step                                             |
| -------------------- | ------------------------------------------------ |
| 21 Sep – 26 Oct 2026 | 1–3 ✅                                           |
| 27 Oct – 1 Nov       | Revision: step 3, SQL, Go weak spots ✅          |
| 2 – 15 Nov           | 4. Transactions ✅                               |
| 16 – 29 Nov          | 5. Concurrency ✅                                |
| 30 Nov – 13 Dec      | 6. Database tooling + migrations ✅              |
| 7 – 13 Dec           | Side quest: multi-agent AI workflows ✅          |
| 14 Dec – 3 Jan 2027  | 7. Collaboration (3 weeks, includes holidays) ✅ |
| Early Jan (1 week)   | Side quest: AI tooling ✅                        |
| Early Jan (few days) | Side quest: hands-on endpoint                    |
| 4 – 17 Jan           | 8. WebSockets                                    |
| 18 – 31 Jan          | 9. Background workers                            |
| 1 – 14 Feb           | 10. Caching / Redis                              |
| Mid Feb (2–3 days)   | Side quest: AI concepts                          |
| 15 – 28 Feb          | 11. Observability                                |
| 1 – 14 Mar           | 12. Testing                                      |
| 15 – 28 Mar          | 13. Docker + deployment                          |
| 29 Mar – 11 Apr      | 14. Production architecture                      |
| 12 – 30 Apr          | Buffer and full revision                         |
