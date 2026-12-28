# Backend Security

## Sessions or JWT?

For a first-party web app, a server-side session in an `HttpOnly`, `Secure`, `SameSite` cookie is simplest and revocable. JWTs suit stateless verification across services or third parties, at the cost of revocation. Prefer an established identity provider or library to custom flows.

## Access and refresh tokens

- Access token: short-lived (about 5 to 15 minutes), minimal claims, no sensitive data. A JWT is signed, not encrypted.
- Verify signature with a fixed algorithm allowlist, plus `iss`, `aud`, and `exp`. Select keys by `kid` from a trusted set.
- Refresh token: random and opaque, stored hashed, tied to a session or token family, with an absolute expiry.
- **Rotate on each use.** Reuse of a consumed token signals theft: revoke the family. Make rotation atomic (`UPDATE … WHERE used_at IS NULL`), and allow for legitimate concurrent refreshes with client-side single-flight or a brief grace window.
- Browser: keep refresh tokens in an `HttpOnly` cookie, not `localStorage`. Cookies then need CSRF protection.
- Revoke on logout, password change, and account disablement.

## OAuth and OIDC

Authorization Code with PKCE for all clients. Validate `state` and `nonce`, and match redirect URIs exactly. OAuth grants access; OIDC proves identity.

## Passwords

Argon2id, or bcrypt with a suitable cost (bcrypt considers only the first 72 bytes). Rate-limit by account and by source. Return the same response whether or not the account exists. Reset tokens are single-use, short-lived, and stored hashed.

## Authorization

- Check ownership in the query itself: `WHERE id = $1 AND tenant_id = $2`. Missing object checks (BOLA/IDOR) are the most common serious API flaw.
- Deny by default, with rules in one place. RBAC first; add attribute rules when roles multiply.
- For multi-tenancy, PostgreSQL row-level security is a good second layer. Table owners bypass it unless `FORCE` is set.
- Bind explicit input fields. Mass assignment lets callers set `role`.

## Input and output

- Parameterized queries always; allowlist dynamic column names and sort directions.
- User-controlled URLs: allowlist hosts, block private and metadata addresses, limit redirects.
- Uploads: cap size, verify type by content, generate the filename, store outside the web root, serve from a separate origin.
- CORS is not authorization. Never reflect arbitrary origins with credentials.

## Operations

Secrets from a manager with a rotation path. Redact tokens and personal data in logs. Record audit events for logins, permission changes, and sensitive reads. Scan dependencies in CI.
