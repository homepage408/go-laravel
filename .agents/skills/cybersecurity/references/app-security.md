# Access Control and Injection Checklist

## Access control (check first, the most common cause of mass leaks)
- Each endpoint requires authentication unless it is deliberately public. Check how middleware is attached: new routes should be protected by default.
- Each read, write, delete, list, and export filters by the session's user or tenant. `findById(req.params.id)` with no owner check is an IDOR.
- IDs supplied in the body (`file_id`, `address_id`) are checked for ownership too.
- Roles, tenant, price, and status come from the server, never from the request.
- Admin and internal endpoints check the role on the server, not only in the menu.
- WebSocket channels, background jobs, and server actions have the same checks as HTTP routes.
- Database services reached directly from the client (Supabase, Firebase) have row-level rules enabled for every table or collection.

## Mass assignment
- Request bodies are not passed straight into `create`/`update`. Writable fields are allowlisted, excluding `role`, `is_admin`, `tenant_id`, `balance`, and `verified_at`.

## Injection
| Sink | Safe form |
| :--- | :--- |
| SQL / NoSQL | Bound parameters; allowlisted sort columns; reject operator objects such as `{"$ne": null}` |
| Shell | Argument array without a shell; allowlisted values |
| File path | Resolve, then confirm it is still inside the base directory |
| Outbound URL (SSRF) | Allowlisted hosts; block private and metadata IPs; re-check redirects |
| HTML | Framework escaping; an allowlist sanitizer for rich text |
| Redirect | Same-origin relative path only |
| Templates, deserialization | No user-controlled templates; no `pickle`, `unserialize`, or unsafe YAML on untrusted input |

## Sessions and tokens
- Cookies use `HttpOnly`, `Secure`, `SameSite`. Cookie-authenticated writes have CSRF protection.
- JWT: fixed algorithm, signature verified (not only decoded), `exp` checked, no weak or default signing key.
- Logout and password change invalidate existing sessions.
- OAuth validates `state` and uses an exact `redirect_uri`.

## Abuse
- Rate limits on login, OTP, password reset, and expensive endpoints. OTPs expire and have an attempt limit.
- Webhooks verify the signature over the raw body, and reject replays. Signatures and tokens are compared in constant time.
- Balance, stock, and coupon updates are atomic.
- Logins, role changes, and denied access are logged, without secrets.
- Uploads check type by content, limit size, and use generated file names.
