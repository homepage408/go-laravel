# Next.js (App Router)

**Check the major version first.** Caching defaults and conventions changed repeatedly:

- Up to 14, `fetch` was cached by default. From 15 it is not, and `params`, `searchParams`, `cookies()`, and `headers()` are asynchronous.
- In 16, `middleware` was renamed `proxy`, and caching can be made explicit with Cache Components and `"use cache"`.

Read the docs for the installed version before relying on caching behavior.

## Server and Client Components

- Components are Server Components by default: they run on the server, may read the database, and ship no JavaScript of their own.
- `"use client"` marks a boundary. Everything that file imports joins the client bundle. Client Components are still pre-rendered to HTML on the server, then hydrated.
- Put the boundary at the leaf: an interactive `AddToCartButton`, not the whole page.
- A Client Component cannot import a Server Component, but can receive one as `children`.
- Props crossing the boundary are serialized and visible to the user. Pass only needed fields, never a full database row.
- Mark server modules with `import "server-only"`.

## What happens on a request

Server Components render to a payload describing the tree → HTML is streamed, with `Suspense` boundaries filling in as they finish → the browser shows HTML → client JavaScript hydrates interactive parts. Later navigations fetch the payload, not a full page.

## Data

- Fetch in the component that needs it; start independent requests together to avoid waterfalls.
- Do not call your own Route Handler from a Server Component. Call the function directly.
- Route Handlers are for webhooks, public APIs, and non-React clients.
- Wrap slow parts in `Suspense`; use `error.tsx` and `not-found.tsx`.
- Never put per-user data in a shared cache.

## Server Actions

Each one is a public POST endpoint. In every action: authenticate → authorize the specific object → validate input with a schema → mutate → revalidate → return a typed result for expected errors. Show pending state with `useActionState` or `useFormStatus`. `redirect()` throws, so keep it outside `try/catch`.

## Authentication

Middleware or proxy checks are for redirects only. Enforce access in the data layer, next to the query. Layouts do not re-run on every navigation, so they are not a safe place for the only check.

## Hydration errors

Server and first client render differ. Usual causes: dates, locale, randomness, `window` checks during render, invalid HTML nesting, browser extensions. Render stable output first and update in an effect. Use `suppressHydrationWarning` only for a single unavoidable text node.

## Environment

`NEXT_PUBLIC_*` values are inlined at build time and public. Others stay on the server. Validate them at startup.
