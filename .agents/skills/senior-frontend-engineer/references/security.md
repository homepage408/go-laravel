# Frontend Security Standards

Use this guide when implementing or reviewing authentication, sessions, token storage, user-generated content, URLs/redirects, file uploads/downloads, authorization UI, or environment configuration.

## 1. Security Boundary Principle

**The frontend is NOT a trusted security boundary.**

- Anything shipped to or executed in the browser (HTML, JS bundles, CSS, network requests, local storage, hidden fields, disabled buttons, route guards) can be inspected, modified, or bypassed by an attacker.
- All authentication checks, role/permission enforcement, resource ownership (IDOR prevention), pricing/business rules, and input validation **must be enforced by the backend**.
- **Reporting backend vulnerabilities**: If frontend inspection reveals missing backend authorization, exposed sensitive fields in API responses, insecure cookies, or unvalidated server inputs, **document the finding and recommend the exact backend correction**. Never pretend a UI-only guard resolves a backend security issue.

## 2. Authentication & Session Management

Understand the security trade-offs of each token/session mechanism—**never blindly apply one strategy across every application**:

| Mechanism | Strengths | Risks & Requirements |
| :--- | :--- | :--- |
| **`HttpOnly`, `Secure` Cookie Session** | Inaccessible to JavaScript (strong protection against XSS token exfiltration); works seamlessly with SSR and monoliths. | Requires CSRF protection (`SameSite=Lax`/`Strict` + CSRF token for unsafe methods) and proper CORS `credentials` config if cross-origin. |
| **In-Memory Access Token (+ `HttpOnly` Refresh Cookie)** | Access token is not persisted across browser storage; short-lived access token limits exposure. | Lost on full page reload unless silently refreshed via an `HttpOnly` refresh cookie; refresh endpoint still needs CSRF/origin protection. |
| **`sessionStorage`** | Scoped to a single tab/session and cleared when tab closes. | **Vulnerable to XSS** (readable by any script on the origin). Avoid for high-privilege long-lived credentials unless risk-accepted and mitigated. |
| **`localStorage`** | Persists across tabs and restarts. | **Highest XSS exposure**—any XSS payload can read and exfiltrate tokens permanently. Avoid storing sensitive tokens or PII in `localStorage` when `HttpOnly` cookies are viable. |

### Session Hygiene
- Handle token/session expiration and renewal predictably (prevent concurrent refresh storms with a single in-flight refresh promise; redirect cleanly on unrecoverable `401`).
- On **logout**: call the backend invalidation endpoint, clear client-side memory/caches/query stores so stale user data is never visible on shared devices, and reset auth state across tabs if needed.
- Never store passwords, recovery codes, payment card data, or sensitive PII in browser storage (`localStorage`, `sessionStorage`, non-HttpOnly cookies, or URLs).

## 3. Authorization & Data Exposure in the UI

- **Authentication != Authorization**: Being logged in does not mean a user is permitted to view a route or perform an action.
- Treat role/permission checks in the UI (hiding buttons, conditional menu items, client-side route guards) strictly as **UX enhancements**—never as security enforcement.
- **Avoid over-fetching and leaking data**: Ensure SSR props, Inertia payloads, GraphQL queries, and REST views do not render or serialize sensitive fields (internal notes, admin flags, other users' emails/tokens) to unauthorized users.

## 4. Web Security Controls

- **Cross-Site Scripting (XSS)**:
  - Rely on framework auto-escaping by default.
  - Avoid raw HTML injection (`dangerouslySetInnerHTML`, `v-html`, `{!! !!}`, `innerHTML`) unless strictly necessary; if unavoidable, sanitize with a well-maintained allowlist sanitizer (e.g., DOMPurify) **and** enforce a strict Content Security Policy.
  - Validate URL protocols before binding to `href` or `src`—block `javascript:`, `vbscript:`, and unsafe `data:` URLs (allow only `http:`, `https:`, `mailto:`, `tel:`, or safe relative paths).
- **Cross-Site Request Forgery (CSRF)**:
  - Ensure state-changing requests (`POST`, `PUT`, `PATCH`, `DELETE`) use CSRF tokens or verified origin/custom-header protections when cookie-based auth is active.
- **Content Security Policy (CSP) & Clickjacking**:
  - Avoid patterns that force `unsafe-inline` or `unsafe-eval` scripts; coordinate CSP headers (`script-src`, `object-src 'none'`, `frame-ancestors`) and anti-clickjacking headers (`X-Frame-Options` / CSP `frame-ancestors`) with the backend/edge config.
- **Open Redirect Prevention**:
  - Validate post-login `next`/`redirect`/`returnTo` query parameters against an allowlist of relative same-origin paths (must start with `/` and not `//`, `\/`, or external schemes).
- **URL & Query Parameter Validation**:
  - Never pass secrets, tokens, or sensitive PII in query strings (they leak via browser history, server logs, and `Referer` headers). Validate and sanitize query params used to drive UI state or API calls.
- **Safe File Uploads & Downloads**:
  - Client-side file type/size checks improve UX only; backend must validate MIME/magic bytes, size, and storage isolation.
  - Render/download untrusted user-uploaded files safely (avoid serving arbitrary HTML/SVG inline on the main app origin; use `Content-Disposition: attachment` or sandboxed domains).
- **Dependency & Supply-Chain Security**:
  - Minimize third-party dependencies, inspect lockfile diffs, avoid unmaintained packages, and run the project's vulnerability audit (`npm audit`, `pnpm audit`, etc.) when adding or updating packages.

## 5. Secrets & Environment Variables

- **Never place private secrets in frontend code** (private API keys, database credentials, signing secrets, internal service tokens, webhook secrets).
- Understand framework build-time exposure: prefixes like `NEXT_PUBLIC_*`, `VITE_*`, `REACT_APP_*`, `NUXT_PUBLIC_*`, or anything bundled into client JS becomes **publicly readable by any user**. Only public identifiers (e.g., public publishable keys, public base URLs) belong in client-exposed env vars.
- In fullstack/hybrid frameworks (Next.js Server Components/Actions, Remix loaders, Laravel Blade), ensure server-only secrets are never imported into client modules or passed into client component props.
