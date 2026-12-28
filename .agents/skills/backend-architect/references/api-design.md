# API Design

## Choosing a style

- **REST:** default for public and resource-shaped APIs.
- **GraphQL:** many clients with different data shapes. Costs: N+1 handling, query limits, harder caching.
- **gRPC:** internal service-to-service calls, strong contracts, streaming.

## REST essentials

- Nouns for resources, HTTP methods for actions. A state change that is not CRUD may be a sub-resource: `POST /orders/{id}/cancellation`.
- Status codes: 400 malformed, 401 not authenticated, 403 not allowed, 404 absent or hidden, 409 conflict, 422 semantically invalid, 429 rate limited with `Retry-After`.
- One error shape everywhere. RFC 9457 `application/problem+json` is a sound default; add a stable machine-readable `code`.
- Money as integer minor units or decimal strings, with currency. Times as RFC 3339 in UTC.

## Pagination

Cursor (keyset) pagination for large or changing data: `WHERE (created_at, id) < ($1, $2) ORDER BY created_at DESC, id DESC LIMIT n`. The unique tie-breaker is required. Offset is fine for small admin tables. Cap the page size.

## Idempotency keys

1. Client sends `Idempotency-Key` with each logical operation.
2. Insert the key, scoped to the caller, with a request hash under a unique constraint, in the same transaction as the effect.
3. Same key and same hash returns the stored response. Same key and different hash is an error. A concurrent duplicate gets 409 or waits.
4. Expire keys after the longest realistic retry window.

## Versioning

Adding optional fields is compatible; removing, renaming, tightening validation, or changing meaning is not. Clients should ignore unknown fields. Version only for breaking changes, and publish a sunset date.

## Webhooks

- Receiving: verify the signature on the raw body, check the timestamp, store by event ID, return 2xx quickly, process asynchronously. Expect duplicates and wrong order, and refetch state when order matters.
- Sending: sign, retry with backoff, provide event IDs and a replay option. User-supplied URLs are an SSRF risk; block private address ranges after DNS resolution.

## GraphQL

Batch with a per-request DataLoader. Limit depth and complexity. Authorize in the domain layer, not only at the root resolver. Consider persisted queries for first-party clients.
