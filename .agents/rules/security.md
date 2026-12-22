# Security Rules (Always Follow)

These rules apply in every session without needing to load any skill. They are mandatory for all backend, frontend, fullstack, and infrastructure changes.

## 1. Zero Hardcoded Secrets

- Never hardcode API keys, tokens, passwords, signing keys, webhook secrets, database credentials, or private certificates in source code, config files, or tests.
- Load secrets from environment variables or a secret manager.
- Never place private secrets in frontend-exposed environment variables (`NEXT_PUBLIC_*`, `VITE_*`, `REACT_APP_*`, `NUXT_PUBLIC_*`). Anything bundled into client code is public.
- Never log or return secrets, auth headers, cookies, tokens, or sensitive PII in logs or error responses.

## 2. Validate Input at Trust Boundaries

- Validate all external input (request body, query params, headers, cookies, path params, webhooks, third-party API responses, uploaded files) at the server/trust boundary using strict schema validation (types, formats, bounds, enums, and field allowlists).
- Reject unknown fields or explicitly allowlist writable fields to prevent mass assignment.
- Use parameterized queries/prepared statements or safe ORM bindings. Never concatenate raw user input into SQL, shell commands, or file paths.

## 3. Never Disable Security Controls

- Do not set permissive wildcard CORS (`Access-Control-Allow-Origin: *`) on authenticated or credentialed endpoints.
- Do not disable TLS/SSL verification, CSRF protection, authentication middleware, or framework auto-escaping to work around errors.
- Do not use `dangerouslySetInnerHTML`, `innerHTML`, `v-html`, `{!! !!}`, `eval()`, or dynamic `Function()` with untrusted input unless strictly required and properly sanitized (e.g., DOMPurify with an allowlist).
- Validate URL schemes before rendering links or redirects—block `javascript:`, `vbscript:`, and unsafe `data:` URIs.

## 4. Frontend Validation Is Not a Security Control

- The browser is an untrusted environment. Hiding UI elements, disabling buttons, client-side route guards, and frontend form validation are UX enhancements only.
- All authentication, authorization, role/permission checks, resource ownership (IDOR prevention), pricing, and business rules **must** be enforced on the backend.

## Deep Security Review

After auth, payment, or other high-risk changes, suggest that the user runs `/cybersecurity diff` if that skill is installed. Only the user can start it.
