# Data Leakage Checklist

For each sensitive field found in step 1, check every exit below.

## API and page output
- Handlers returning a whole ORM model or `SELECT *` instead of an explicit field list. Look for password hashes, tokens, internal notes, and other users' contact details.
- Nested relations: `order.user`, `comment.author`, and similar often bring the full user record.
- List, search, export, and autocomplete endpoints. They are usually looser than the detail endpoint.
- GraphQL: sensitive fields without field-level checks, unlimited depth, introspection in production.
- SSR props, Inertia/RSC payloads, and hydration data. The user can read all of it, even if the UI does not show it.
- Data hidden only by the frontend.

## Differences that reveal data
- Login, registration, or password reset responses that show whether an account exists.
- Sequential IDs on public resources that let anyone enumerate records.

## Logs, errors, and monitoring
- Logging full requests, headers, bodies, or user objects.
- Stack traces, SQL, or file paths returned to the client. Debug mode enabled in production.
- Error trackers and analytics (Sentry, session replay, pixels) receiving personal data or tokens.

## Client side
- Private keys behind `NEXT_PUBLIC_*`, `VITE_*`, `REACT_APP_*`, `NUXT_PUBLIC_*`, or hardcoded in mobile apps.
- Public source maps in production builds.
- Tokens or personal data in `localStorage`, URLs, or query strings.
- Cached user data that survives logout.

## Files and storage
- Public buckets, or uploads served from a guessable URL without an ownership check.
- Signed URLs with very long expiry.
- Database dumps, backups, exports, or `.git` inside a web-served directory.
- Real user data in seeds, fixtures, or test snapshots.

## Caches
- Authenticated responses cached by a CDN or shared cache (`Cache-Control: public`, or missing `private`/`no-store`).
- Cache keys that omit the user or tenant.

## Third parties
- Webhooks, emails, spreadsheets, and partner APIs receiving more fields than they need.
- Personal data or secrets sent to an LLM provider in prompts, or an LLM tool that can read data the current user may not.

## Storage and lifetime
- Passwords not hashed with Argon2id, bcrypt, or scrypt.
- Reset, invite, and API tokens stored in plain text or without expiry.
- Deleted accounts whose data stays reachable.

## When a secret has leaked
Deleting the line is not enough, because the value stays in git history, clones, and build logs. Recommend this order:
1. Revoke or rotate the secret at the provider.
2. Check the provider's access logs for misuse.
3. Move the new value to an environment variable or secret manager.
4. Clean git history if it matters. This rewrites shared history, so the user must decide.
