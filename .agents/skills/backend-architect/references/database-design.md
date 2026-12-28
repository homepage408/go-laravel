# Database Design (PostgreSQL first)

## Schema

- Normalize first. Denormalize for a measured read problem, and name the mechanism that keeps copies in sync.
- Put invariants in the database: `NOT NULL`, `CHECK`, foreign keys, unique and partial unique indexes such as `UNIQUE (user_id) WHERE status = 'active'`.
- `timestamptz` for time, `numeric` or integer minor units for money. JSONB for truly variable attributes, not to avoid modeling.
- Bigint identity or time-ordered UUIDv7 for keys. Random UUIDv4 hurts insert locality on large tables.
- PostgreSQL does not index foreign key columns automatically.

## Indexes

- Column order: equality columns first, then the range or sort column.
- Partial indexes for a small hot subset; covering indexes (`INCLUDE`) to allow index-only scans.
- Each index slows writes and takes space. Remove unused ones after checking `pg_stat_user_indexes`, replicas included.
- Wrapping a column in a function defeats a normal index; use an expression index.

## Diagnosing a slow query

1. Find it in `pg_stat_statements` by total time, not only by mean.
2. Run `EXPLAIN (ANALYZE, BUFFERS)` with realistic data. `ANALYZE` executes the statement, so wrap writes in a rolled-back transaction.
3. Compare estimated and actual rows. A large gap means stale statistics or correlated columns.
4. Look for many rows removed by filter, sorts spilling to disk, and nested loops with high loop counts.
5. Change one thing and measure again.

## Transactions and locks

- PostgreSQL defaults to Read Committed: two statements may see different data. MySQL InnoDB defaults to Repeatable Read with gap locks.
- Lost update: use an atomic `UPDATE … WHERE`, `FOR UPDATE`, or a version column.
- Invariants spanning rows: Serializable with retry on SQLSTATE `40001`, or lock a parent row.
- Lock in a consistent order to avoid deadlocks, and be ready to retry `40P01`.
- Job table: `FOR UPDATE SKIP LOCKED`.
- Long transactions block vacuum. Set `idle_in_transaction_session_timeout`.

## Connections

Total connections = instances × pool size, and must stay below the server limit with headroom. Smaller pools often perform better. Use PgBouncer for many instances or serverless; transaction mode breaks session features such as `LISTEN` and session advisory locks.

## Safe migrations

- Expand → deploy code that writes both → backfill in batches → switch reads → contract in a later release.
- `CREATE INDEX CONCURRENTLY`, outside a transaction. A failure leaves an invalid index to drop.
- Add foreign keys and checks as `NOT VALID`, then `VALIDATE CONSTRAINT`.
- Set a short `lock_timeout`: a blocked `ALTER TABLE` queues all later queries behind it.
