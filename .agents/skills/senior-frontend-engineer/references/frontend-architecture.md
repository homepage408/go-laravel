# Frontend Architecture, Code Quality, and Performance

Use this guide when structuring frontend modules, managing state/forms/routing, evaluating performance, or adapting to monolith, hybrid, or separate SPA architectures.

## 1. Universal Architecture & Code Quality Principles

Choose the simplest architecture that matches the project's actual complexity. Follow existing repository conventions unless there is a verified, measurable reason to improve them.

### Component Taxonomy
Distinguish three clear layers—do not mix business coupling into generic primitives:
1. **Reusable UI Components**: Pure, domain-agnostic primitives (buttons, inputs, dialogs, tables, alerts). Accept generic props/slots; contain zero API calls or domain rules.
2. **Domain-Specific Components**: Components tied to product concepts (e.g., `InvoiceStatusBadge`, `OrderSummaryCard`, `PatientVitalsForm`). Compose UI primitives and encode domain formatting/presentation.
3. **Application-Level / Page Components**: Route views, layouts, and containers that coordinate data fetching, permissions, navigation, and page state.

### Key Architectural Concerns
- **Separation of concerns**: Keep data fetching, serialization, and complex state transitions decoupled from pure presentation markup where the stack supports it.
- **State management**: Keep state as local as possible. Lift state or use URL search params (for filters/pagination/tabs) before reaching for global client stores. Reserve global state for genuinely cross-cutting client state (e.g., active workspace UI, toast queue, unsaved multi-step draft).
- **Form handling & validation**: Use the project's established form/schema pattern; validate on the client for fast UX while always surfacing server-returned field and form errors cleanly.
- **Routing & navigation**: Preserve deep-linking, browser back/forward behavior, and unsaved-changes awareness when relevant.
- **Error boundaries & exception handling**: Isolate failures so one broken widget does not crash the entire shell; provide actionable recovery (retry, back, contact support) without exposing raw stack traces.
- **Type safety**: Leverage TypeScript, JSDoc, or server-generated types where supported so UI and API contracts stay synchronized.
- **Dependency discipline**: Audit before installing—prefer native browser APIs, existing dependencies, or small focused code over heavy third-party packages.

### Anti-Patterns to Avoid
- Overengineering and speculative abstractions ("future-proofing" unused extension points).
- Prematurely creating overly generic "god components" with dozens of boolean/variant flags.
- Duplicated business logic or formatting rules across views (extract shared pure helpers when real duplication emerges).
- Excessively large, monolithic components mixing fetching, transformation, side effects, and 300+ lines of markup.
- Unnecessary global state mirroring server data already managed by SSR props or query caches.
- Unrequested rewrites of working legacy modules.

## 2. Performance (Real User Focus)

Optimize for **real user experience** (Core Web Vitals: LCP, INP, CLS), not synthetic micro-optimizations.

- **Rendering & Hydration**: Minimize unnecessary client-side JavaScript. Keep static/non-interactive markup server-rendered when the stack supports it; avoid hydration mismatches and heavy client-only wrappers around static content.
- **Bundle Size & Code Splitting**: Lazy-load heavy routes, charts, rich-text editors, or modals that are not needed on initial load. Watch out for barrel-file imports or icon/utility libraries that defeat tree-shaking.
- **Images & Media**: Always set explicit `width`/`height` or `aspect-ratio` to prevent CLS; use responsive sizes, modern formats, eager loading for the LCP hero image, and `loading="lazy"` for below-the-fold media.
- **Fonts**: Subset fonts, use `font-display: swap` (or stack-native preload), and limit font weights/families to avoid layout shift and network bloat.
- **Re-renders & Main-Thread Work**: Avoid expensive computations in render paths, unstable callbacks/objects passed to large lists, or unvirtualized rendering of thousands of DOM rows. Measure before adding memoization everywhere.
- **Network Optimization**: Deduplicate redundant requests, avoid request waterfalls (fetch in parallel or on the server when appropriate), and use stale-while-revalidate/cache policies aligned with data freshness requirements.

---

## 3. Architecture-Specific Guidance (Separate from Universal Rules)

Apply only the section matching the target repository's verified architecture:

### A. Fullstack Monolith (Server-Rendered / Progressive Enhancement)
*Examples: Laravel Blade/Livewire, Rails ERB/Hotwire (Turbo/Stimulus), Django/Jinja + HTMX.*
- Treat server routes, controllers, and templates/partials as the primary UI delivery mechanism.
- Keep interactivity progressive: use native HTML forms, redirects, and lightweight framework primitives (Livewire, Turbo Frames/Streams, Stimulus, Alpine, HTMX) before introducing a separate JS bundler or SPA root.
- Pass only the view data needed by the template; never serialize entire database models containing sensitive columns into inline `<script>` or component props.

### B. Hybrid Fullstack Frameworks
*Examples: Next.js (App Router / Pages), Inertia.js (Laravel/Rails), Remix, SvelteKit, Nuxt.*
- Respect the server/client boundary explicitly (e.g., Server Components vs. `"use client"`, Inertia shared/page props, loader/action separation).
- Fetch initial data on the server to prevent client loading waterfalls and minimize shipped JS, while keeping client boundaries tight around interactive leaves.
- Remember that props serialized from server to client components/Inertia pages are **publicly inspectable in HTML/JSON payloads**.

### C. Separate Frontend SPA + External Backend API
*Examples: React/Vite, Vue, Angular, or Next.js static/client consuming Go, FastAPI, Laravel, or GraphQL APIs.*
- Maintain a clear boundary between transport/API clients, domain adapters/types, and UI components.
- Handle token/session lifecycle, base URL config, CORS expectations, and route protection cleanly while remembering that all authorization still lives on the backend.
- Pay extra attention to initial bundle size, client-side caching/invalidation, and preventing request waterfalls across nested routes.
