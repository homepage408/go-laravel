# Go

## Structure

- `cmd/<app>/main.go` wires dependencies; application code goes in `internal/`, grouped by domain rather than by `controllers/models/utils`.
- Accept interfaces, return structs. Define an interface where it is consumed, and only once there is a second implementation or a test need.
- Constructor injection is enough for most services. Reach for a DI tool only when wiring itself becomes a burden.

## Errors

- Wrap with context: `fmt.Errorf("load order %s: %w", id, err)`. Check with `errors.Is` and `errors.As`.
- Handle or return, not both. Logging at every layer yields duplicate noise.
- A nil pointer of a concrete type stored in an `error` is not nil. Return a literal `nil`.

## Context and concurrency

- `ctx` is the first parameter, is passed to every I/O call, and is not stored in structs.
- Every goroutine needs an owner, a way to stop, and somewhere to send its error. `errgroup` with `SetLimit` covers most fan-out.
- Work that must outlive the request needs `context.WithoutCancel` plus its own timeout, or better, a persistent job.
- The sender closes a channel. Unbuffered sends with no receiver leak goroutines.
- Protect shared maps. Run `go test -race` in CI.
- Loop variables are per iteration only when `go.mod` declares Go 1.22 or later.

## HTTP

- Set `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, and `IdleTimeout` on servers. The zero values mean no limit.
- `http.DefaultClient` has no timeout. Create a client, reuse it, and close response bodies.
- Bound request size with `http.MaxBytesReader`.
- Shut down with `signal.NotifyContext` and `server.Shutdown`, allowing time for in-flight work.

## Database

- Configure `SetMaxOpenConns`, `SetMaxIdleConns`, and `SetConnMaxLifetime`. Unlimited open connections is the default.
- `defer tx.Rollback()` immediately after begin; it is harmless after commit.
- Always close `rows` and check `rows.Err()`.
- `sqlc` or `pgx` suit SQL-first teams; keep an ORM if the project has one.

## Testing and performance

- Table-driven tests with `t.Run`; real database through containers for repository tests.
- Profile with `pprof` and benchmark before optimizing. Common wins are preallocated slices, fewer allocations in hot loops, and less JSON reflection.
- `golangci-lint` and `govulncheck` in CI.
