# Node.js

## Runtime

- One event loop serves all requests. Synchronous crypto, large `JSON.parse`, and bad regular expressions block everyone; move heavy CPU work to worker threads or a job.
- Use an active LTS release. Check the project's `engines` field.
- An unhandled rejection terminates the process. Treat an uncaught exception as fatal: log, drain, exit, restart.

## Async correctness

- Every promise is awaited, returned, or explicitly handled. Enable `no-floating-promises`.
- `Promise.all` rejects on the first failure while the other operations keep running. Use `allSettled` when partial results matter, and limit concurrency on large lists.
- Pass `AbortSignal.timeout(ms)` to outbound `fetch`.
- `forEach` does not wait for async callbacks.

## Structure

- TypeScript in strict mode. Validate input at the edge with a schema and infer types from it.
- Keep framework objects (`req`, `res`) out of business logic.
- Follow the existing framework. NestJS fits teams wanting imposed structure; Fastify or Express fit small services.

## Database

- Prisma: one client instance per process; in development, keep it across hot reloads. Watch connection count on serverless and put a pooler in front.
- Use `select` to avoid over-fetching, and interactive transactions only for short work.
- Increment atomically (`{ increment: 1 }`) instead of read-modify-write.
- Drop to raw parameterized SQL for complex queries and locks.

## Operations

- On `SIGTERM`: stop accepting connections, finish in-flight work, close pools, exit.
- Structured logs with pino; propagate request ID through `AsyncLocalStorage`.
- Commit the lockfile and use `npm ci`. Review install scripts and new transitive dependencies.
