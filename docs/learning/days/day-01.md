# Day 1: Backend foundation

## What was built

- `internal/config`: reads `PORT`, `APP_ENV`, `DATABASE_URL` from env vars, checks them,
  and reports every problem at once. `APP_ENV` defaults to `prod` (fail closed).
- `internal/store/postgres.go`: opens a `pgxpool` and pings it, so the app refuses to
  start without a database.
- `internal/handler` provides Problem Details errors, request IDs, `slog` request
  logging, panic recovery, `GET /healthz`, `GET /readyz`, and a JSON 404.
- `server/main.go`: wiring only. Server timeouts and graceful shutdown on Ctrl+C or
  `SIGTERM`.
- Verify gate: `backend/.golangci.yml`, `govulncheck`, and `make check`.
- Security upkeep: `govulncheck` found 15 reachable vulnerabilities. Fixed by pinning
  `toolchain go1.26.10` in `go.mod` and upgrading `x/net`, `x/text`, and `quic-go`.

## How it works

A request flows through middleware in a fixed order:

```
RequestID -> Logger -> Recovery -> route handler (or NoRoute 404)
```

`RequestID` runs first, so the logger and recovery can both print the same ID. `Logger`
calls `c.Next()`, waits for the handler, then writes one line with the final status.
`Recovery` uses `defer` + `recover()`, so a panic becomes a 500 Problem response
instead of a crash.

`main` calls `run()`, which returns an error instead of calling `os.Exit`. That way
`defer pool.Close()` always runs. `signal.NotifyContext` gives a context that is
cancelled on Ctrl+C. `main` then calls `srv.Shutdown`, which stops new connections and
waits up to 10 seconds for running requests to finish.

## Patterns used

- **Dependency injection by constructor.** `NewRouter(logger, db)` gets what it needs as
  arguments. Tests pass a fake database. `main` passes the real pool.
- **Small interface where it is used.** `handler.Pinger` has one method. `*pgxpool.Pool`
  satisfies it without knowing it exists.
- **Fail fast, fail closed.** Bad config stops the app at startup. A missing `APP_ENV`
  means `prod`, never debug mode.

## Backend skills practiced

- Liveness and readiness are different: `/healthz` says "the process runs", `/readyz`
  says "I can serve traffic now". A database outage should fail readiness only, or the
  platform restarts a healthy process for nothing.
- RFC 9457 Problem Details: one error shape with a stable `code` for the frontend.
- Never leak internals: no panic values, SQL, or ping errors in responses. Logs drop
  the query string, and config errors never print `DATABASE_URL`.
- Mutation testing by hand: a reviewer broke the code on purpose. 4 of 6 breaks went
  unnoticed, and tests were added for each one.
- [Go packages and naming](../go/package-naming.md) explains why `gen/` and `handler/`
  are separate packages and how to call code across that boundary.
- [Reading variables in the debugger](../go/debugging.md) explains why `tests` showed
  garbage values and where to pause in a table test.

## Where to learn more

- Liveness vs readiness probes:
  https://kubernetes.io/docs/concepts/configuration/liveness-readiness-startup-probes/
- `context.WithTimeout` and why every I/O call takes a context:
  https://go.dev/blog/context

## Completed exercise: `GET /readyz`

Open `backend/internal/handler/health.go` and replace the body of `Ready`:

1. Remove the `t.Skip` line in `TestReady_DependsOnDatabase` (`handler_test.go`).
   Run `make test` and watch it fail.
2. Ping `db` with a 2-second timeout made from the request's context.
3. On success, answer 200 with `{"status":"ready"}`.
4. On failure, call `writeProblem` with 503 and `CodeUnavailable`. Do not put the ping
   error text in the response.
5. Delete the now-unused `CodeNotImplemented` constant.

Completion check: `make check` passes with the test enabled. With the app running,
`/readyz` gives 200 while PostgreSQL is reachable and 503 after PostgreSQL stops.

Hint: the test's fake database fails if the context has no deadline. That is how it
checks your timeout.

### What the readiness exercise taught

- **Startup and request time.** The router calls `Ready(db)` at startup to create a
  handler that remembers the database. Gin calls that handler with `c` for each
  request. The database is available before any request arrives.
- **Pass the timeout to the operation.** `context.WithTimeout` creates a new context
  with a deadline. Passing `c` to `Ping` after discarding that new context caused
  the fake database to report `ping called without a deadline`. Passing `ctx` to
  `Ping` carries the deadline. `defer cancel()` releases the timer when the handler
  returns.
- **An error response includes a status and a body format.** The first failure
  branch sent `503` with plain JSON. The test expected `application/problem+json`
  and the stable `unavailable` code. `writeProblem` supplies both, so clients can
  handle this error the same way as other LedgerFlow API errors.

## Recall questions

1. Why does `/healthz` stay 200 when the database is down?
2. Why does `main` call `run()` instead of doing the work itself?
3. Why does `RequestID` ignore an `X-Request-ID` header sent by the client?

## Reading a vulnerability scan

Tests check the behavior we expect from LedgerFlow. `govulncheck` separately checks
known vulnerabilities in the Go standard library and modules. Its example traces
show paths through called functions. A trace can start in our code without showing
that a request met every condition that triggers the bug.

For a standard-library fix, update the Go toolchain. For a module fix, update that
module in `go.mod`. A single advisory can cover both, as happened with Go's HTTP/2
trailer handling in Go 1.26 and `golang.org/x/net`.
[Go vulnerability report](https://pkg.go.dev/vuln/GO-2026-7052)

On 2026-12-22, `make check` passed with Go 1.26.12 and `x/net` v0.64.0.
`govulncheck` reported `No vulnerabilities found.`

## Smoke test with PostgreSQL (2026-12-22)

Docker Compose gives the project a repeatable PostgreSQL setup. LedgerFlow connects
over TCP using the host and port in `DATABASE_URL`. The host identifies the machine
and the port identifies the listening service on that machine. The API listens on
its own port for HTTP requests.

1. **Give the app a real database.** `mktemp -d` creates a separate data directory
   for the test. `initdb` prepares the PostgreSQL files, `pg_ctl start` launches
   PostgreSQL on `127.0.0.1:55432`, and `createdb` asks it to create `ledgerflow`.
2. **Start the app while the database is available.** `make dev` starts LedgerFlow.
   `DATABASE_URL` points it at the test database, and `PORT` tells it where to listen
   for HTTP. LedgerFlow pings PostgreSQL before starting its HTTP server.
3. **Change only the database's availability.** `curl -i` shows the HTTP status,
   headers, and body. Take a `/readyz` reading, use `pg_ctl stop` to stop the test
   database, then call both endpoints again. Keeping LedgerFlow running isolates
   the effect of losing the database after startup.

Verified with a temporary local PostgreSQL 17 instance on port 55432 because Docker
Desktop could not launch. LedgerFlow listened on port 41881.

- PostgreSQL running: `/readyz` returned `200` with `{"status":"ready"}`.
- PostgreSQL stopped: `/readyz` returned `503` with code `unavailable`.
- PostgreSQL stopped: `/healthz` still returned `200`.

The final check repeated these responses on a fresh test instance. Migration
`0001_init` applied, rolled back, and applied again successfully before the smoke
test.

## Verify gate (2026-10-22)

```
make check
  golangci-lint fmt --diff + run      0 issues
  go vet, go build                     ok
  go test -race ./...                  config ok, handler ok
  govulncheck ./...                    Your code is affected by 0 vulnerabilities.
Smoke test (PORT=4123, real Postgres)
  GET /healthz       200 {"status":"ok"}, X-Request-Id set
  GET /readyz        501 application/problem+json (stub, until the exercise)
  GET /nope          404 application/problem+json, code not_found
  SIGINT             "shutting down" -> "server stopped cleanly"
  bad env            exit 1, lists all 3 problems
  DB unreachable     exit 1, "ping database: ...", password not in the error
Exercise test check
  Ready without timeout -> FAIL (status = 503, want 200)
  Ready with timeout    -> ok
```

## Also learned

- Fixed `ST1000` with `gen/doc.go`: [Go linting and doc comments](go/linting-and-doc-comments.md).
- Curiosity side note on the JS/TS equivalent: [ESLint basics](tooling/eslint-basics.md).
