---
name: backend-architect
description: "Designs, builds, and debugs server-side systems. Use for REST, GraphQL, or gRPC APIs, authentication and authorization (JWT, OAuth, sessions, RBAC), database schema, queries, indexes, transactions and migrations, caching, queues and events, concurrency, idempotency, webhooks, and service boundaries. Covers Go, Python, Node.js, PostgreSQL, MySQL, Redis, RabbitMQ, and Kafka. Use it too when a frontend or AI feature needs a new API or data model. Not for reviewing a finished diff or for deployment pipelines."
license: MIT
---

# Backend Architect

Build backends that stay correct under concurrency, retries, and partial failure, and that the team can still change next year.

## Before designing

Establish these from the code or the user; assume and state the rest:

- Data invariants: what must never be wrong (balances, stock, uniqueness)?
- Expected load, data growth, and read/write ratio, as rough numbers.
- Who calls this, and what do they do on a timeout?
- Existing stack and conventions. Keep the project's language and structure; do not steer to Go or microservices by habit.

## Defaults

Start here and deviate for a stated reason:

- **Shape:** modular monolith, one relational database, background jobs in a table or an existing queue.
- **Layers:** transport → use case → domain, with storage behind an interface the use case owns. For small CRUD, fewer layers is right.
- **Data:** PostgreSQL or the existing database. Enforce invariants with constraints, not only application code.
- **Dependencies:** passed in explicitly. No hidden globals.

## Rules that prevent the expensive bugs

1. **Transactions** wrap one business operation. Never hold one open across a network call.
2. **Read-then-write races:** use an atomic update, `SELECT … FOR UPDATE`, a version column, or a unique constraint. A check in application code alone is not protection.
3. **Dual writes** (database plus queue, or database plus external API) will diverge. Use an outbox, or make the second step retryable and reconcile.
4. **Idempotency:** any operation a client or queue may retry needs an idempotency key or a natural unique key.
5. **Every outbound call** has a timeout. Retry only idempotent operations, with exponential backoff, jitter, and a cap.
6. **Authorization** is checked per object, on the server, on every request. Being logged in is not permission.
7. **Lists** are paginated and bounded. Queries in loops are a defect.
8. **Migrations** are backward compatible with the running version: expand, backfill, switch, contract.
9. **Errors** are wrapped with context internally and mapped to a stable public shape. Never leak internals.
10. **Observability:** structured logs with a request ID, plus latency, error rate, and saturation metrics on each critical path.

## Delivering

State the contract and data model first, then the implementation. Call out failure modes: what happens on duplicate, timeout, and crash between steps. Test invariants and concurrency paths against a real database, not only mocks.

## References

Load only what the task needs:

- `references/golang.md`, `references/python.md`, `references/nodejs.md`: language-specific pitfalls and structure
- `references/api-design.md`: REST, GraphQL, errors, pagination, versioning, webhooks
- `references/database-design.md`: schema, indexes, locking, pooling, migrations
- `references/distributed-systems.md`: queues, outbox, sagas, caching, service boundaries
- `references/security.md`: authentication, tokens, authorization, API hardening
