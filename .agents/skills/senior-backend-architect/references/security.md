# Backend Security Standards

Use this guide when implementing or reviewing authentication, authorization, multi-tenancy, input validation, secrets, crypto, outbound requests, concurrency, error handling, or logging.

This file is intentionally **self-contained** so that `senior-backend-architect` can be copied and used independently in any project without external file dependencies.

## 1. AuthN / AuthZ, IDOR Prevention & Tenant Isolation

- **Enforce on the backend**: Never trust client-supplied user IDs, roles, prices, permissions, or tenant IDs without server-side verification against the authenticated session/token.
- **Deny by default**: Require authentication and explicit authorization on every route, resolver, or RPC unless explicitly designated public.
- **Check permissions per operation**: Verify both coarse-grained capability (role/scope) and fine-grained resource access on every read, write, list, export, and action endpoint.
- **Prevent IDOR / BOLA**: Never fetch or mutate a resource solely by client-supplied `id`. Always scope queries and mutations by the authenticated actor's `user_id`, `tenant_id`, or `organization_id` (e.g., `WHERE id = $1 AND tenant_id = $2`).
- **Enforce scoping at the data-access boundary**: Do not rely on transport middleware alone or post-query filtering in memory when queries can enforce tenant boundaries directly (or use database-level row scoping where established).
- **Consistent failure semantics**: Avoid leaking existence of unauthorized cross-tenant resources when policy requires opaque `404` vs `403`; follow the project's established security convention consistently.
- **Nested & indirect references**: Validate ownership of all referenced foreign keys (e.g., attaching an existing `file_id`, `address_id`, or `payment_method_id` must verify it belongs to the same actor/tenant).

## 2. Object & Field-Level Authorization (Mass Assignment Prevention)

- **Allowlist DTOs / schemas**: Explicitly define writable fields per endpoint and role. Never bind raw request payloads directly to ORM/database models.
- **Protect privileged fields**: Prevent clients from setting internal or privileged attributes (e.g., `role`, `isAdmin`, `tenantId`, `status`, `balance`, `verifiedAt`, `ownerId`) unless explicitly authorized by server-side workflow.
- **Field-level response filtering**: Avoid returning over-fetched or sensitive internal fields (password hashes, tokens, internal notes, other users' emails) in API responses. Use explicit response DTOs/serializers.

## 3. Injection & SSRF Prevention

- **SQL injection**: Use parameterized queries, prepared statements, or safe ORM query builders. Never concatenate user input into SQL—including `ORDER BY` columns or sort directions (use an explicit allowlist).
- **Command injection**: Avoid shell execution with user input. If process execution is unavoidable, pass arguments as an array (no shell interpolation) and strictly validate allowed values.
- **Path traversal**: Never join raw user input directly into filesystem paths. Canonicalize/resolve paths, strip or reject `..`, and verify the resolved path remains strictly inside the intended base directory.
- **SSRF prevention**: When fetching user-supplied URLs:
  - Allowlist permitted schemes (`https:`, `http:`) and, where possible, allowlist permitted hosts/domains.
  - Resolve DNS and block loopback (`127.0.0.0/8`, `::1`), private networks (`10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `fc00::/7`), link-local, and cloud metadata IPs (`169.254.169.254`, `fd00:ec2::254`).
  - Disable or re-validate HTTP redirects so an allowed host cannot redirect to a blocked internal IP.
- **Strict entry validation**: Validate types, lengths, formats, numeric bounds, and allowed enum values at entry boundaries. Reject unknown fields when feasible.

## 4. Secrets, Auth Mechanisms & Crypto Hygiene

- **No secrets in code, logs, or errors**: Load secrets from environment variables or a secret manager. Never hardcode API keys, signing keys, database passwords, or private certs in source code or tests. Fail fast at startup if required security configuration is missing or weak in non-development environments.
- **Passwords**: Hash with a modern memory-hard/adaptive algorithm (`Argon2id`, `bcrypt`, or `scrypt`) with per-password salt. Never store or log plaintext passwords.
- **Timing-safe comparison**: Compare webhook signatures, HMACs, API keys, and reset tokens using constant-time comparison (e.g., `crypto.timingSafeEqual`, `hmac.compare_digest`).
- **JWT / Bearer tokens**:
  - Verify signature with an explicitly allowed algorithm list (reject `alg: none` and key-confusion).
  - Validate `exp`, `nbf`, `iss`, and `aud`.
  - Keep access tokens short-lived; rotate refresh tokens on use and support server-side revocation on logout, password change, or compromise.
- **Cookie sessions**:
  - Set `HttpOnly`, `Secure` (in HTTPS environments), and appropriate `SameSite` (`Lax` or `Strict`).
  - Regenerate session IDs on authentication/privilege change to prevent session fixation.
  - Enforce CSRF protection for state-changing requests when using cookie-based auth.
- **OAuth / OIDC**:
  - Validate `state` (CSRF protection) and use `PKCE` where applicable.
  - Validate `redirect_uri` against an exact allowlist.
  - Verify ID token signatures/claims or fetch verified identity from the provider's userinfo endpoint.

## 5. Abuse Protection & Concurrency

- **Rate limiting**: Enforce rate limits and abuse controls on sensitive endpoints (login, password reset, OTP/MFA verification, token exchange, public search/signup, expensive exports).
- **Idempotency keys**: Support and persist idempotency keys on state-changing critical operations (payments, transfers, order creation, webhook handling) to safely handle retries and duplicate requests.
- **Race condition protection**: Protect concurrent balance/inventory/quota/state updates using database transactions, atomic conditional updates (e.g., `UPDATE ... WHERE balance >= $1`), optimistic locking/versioning, or row-level locks (`SELECT ... FOR UPDATE`).

## 6. Safe Error Handling & Structured Logging

- **Generic client errors**: Return safe, generic error messages to clients. Never expose stack traces, SQL queries, file paths, internal hostnames, or raw vendor errors in external API responses.
- **Structured logging without PII/secrets**: Use structured logs with correlation/request IDs. Redact or omit passwords, auth headers, session cookies, JWTs, refresh tokens, API keys, webhook secrets, full payment card numbers, and sensitive PII.
- **Security audit logs**: Record security-sensitive events (auth failures, role changes, API key creation, permission denials, account recovery) with actor ID, target resource, timestamp, and correlation ID.
