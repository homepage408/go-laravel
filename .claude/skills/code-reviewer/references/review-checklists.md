# Review Checklists

Use the sections matching the change. These are prompts for investigation, not findings in themselves.

## Any change

- Does it do what the description says, and anything it does not say?
- Boundary values, empty input, duplicates, time zones, partial failure
- Are errors swallowed, or logged and then ignored?
- Is old behavior relied on elsewhere? Search for callers.
- Would the tests fail if the logic were broken?
- Secrets, debug code, or personal data in logs
- New dependency: needed, maintained, licence acceptable, known vulnerabilities?

## Backend and API

- Object-level authorization on every read and write, including nested IDs
- Injection through SQL, shell, templates, file paths, or outbound URLs
- Caller-controlled fields bound directly to a model
- Timeouts, bounded retries, idempotency of retried operations
- Breaking changes to response shape, status codes, or validation
- Unbounded lists, uploads, or concurrency

## Database

- Check-then-act without a lock or constraint
- Multi-step writes outside a transaction; network calls inside one
- Queries in loops; filters without a supporting index
- Migration locking, backfill size, compatibility with running code, rollback

## Concurrency

- Shared mutable state, unsynchronized maps, lock ordering
- Leaked goroutines, tasks, or connections on error paths
- Work continuing after cancellation; unawaited promises

## Frontend

- Unsafe HTML, `javascript:` URLs, tokens in web storage, private data in client props
- Server Actions and Route Handlers without auth or validation
- Stale responses, double submission, missing error or empty states
- Effect dependencies, unstable keys, client boundary placed too high
- Keyboard access, labels, focus handling

## AI features

- Untrusted text able to trigger privileged tools
- Model output used in SQL, HTML, shell, or calculations without validation
- Retrieval ignoring user permissions
- No limits on steps, tokens, or spend; truncation and refusal unhandled
- Prompt or model change without evaluation results

## Infrastructure

- Public exposure, wildcard permissions, plaintext secrets
- Stateful resources replaced or destroyed
- Missing health checks, limits, or rollback
- Unpinned images or CI actions; untrusted input in workflow scripts
