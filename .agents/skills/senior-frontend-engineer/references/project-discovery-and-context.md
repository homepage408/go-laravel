# Project Discovery, Boundaries, and Context Management

Use this guide when onboarding onto an existing, legacy, or unfamiliar repository, determining frontend/backend task boundaries, or managing project-specific documentation inside the target repository.

## 1. Existing Project Discovery

Never assume a repository is greenfield, uses a separate `frontend/` directory, or runs a JavaScript SPA. Before proposing or implementing changes, inspect:

1. **Repository & Architecture Type**:
   - Determine whether the repo is a **fullstack monolith** (e.g., Laravel Blade/Livewire/Inertia, Rails ERB/Hotwire, Django templates, Next.js fullstack), a **separate frontend** consuming external APIs (React, Vue, Angular, Svelte, Next.js), or a **multi-app monorepo**.
2. **Framework, Version & Package Manager**:
   - Check manifests and lockfiles (`package.json`, `composer.json`, `Gemfile`, `pyproject.toml`, `pnpm-lock.yaml`, `package-lock.json`, `yarn.lock`, `bun.lockb`, etc.).
3. **Dependencies & Tooling**:
   - Identify UI libraries, styling systems (Tailwind, CSS Modules, Sass, styled-components, vanilla CSS), state/data libraries, form/validation libraries, icon sets, linters, and formatters.
4. **Rendering Strategy & Entry Points**:
   - Identify SSR, SSG, hybrid RSC/islands, CSR SPA, or server-rendered templates + progressive JS/HTMX/Livewire/Turbo.
   - Locate root layouts, HTML shells, entry scripts, and asset pipelines.
5. **Routing Structure**:
   - File-based routing, framework router config, or backend web routes (`routes/web.php`, `urls.py`, `config/routes.rb`).
6. **UI Component Conventions & Design System**:
   - Inspect existing components, CSS variables/tokens, theme config, typography, spacing scale, and naming conventions.
7. **API Integration**:
   - Locate existing HTTP/GraphQL clients, Server Actions, inertia/form helpers, generated SDKs/types, interceptors, and error handling wrappers.
8. **Authentication & Authorization Flows**:
   - Trace login/logout, session cookies vs bearer tokens, refresh behavior, route guards, and role/permission helpers.
9. **Testing Infrastructure**:
   - Identify test runners (Vitest, Jest, Playwright, Cypress, Testing Library, PHPUnit/Pest Dusk, RSpec system specs), existing mocks/fixtures, and CI commands.
10. **Existing Documentation**:
    - Check `README.md`, `docs/`, ADRs, Storybook/styleguides, OpenAPI/GraphQL schemas, and existing AI/project context files.

### Discovery Rules
- Match depth to the task: for a small, localized change, inspect only the affected route, component, API integration, and adjacent tests.
- Never replace or delete existing implementations without understanding why they exist.
- Recommend architectural changes only when they deliver clear, measurable benefits (maintainability, security, performance, reliability)—never out of personal preference.

## 2. Task Boundaries (Frontend vs. Backend vs. Shared)

Always distinguish three responsibility scopes:

- **Frontend responsibilities**: UI layout, design tokens, client/view state, accessibility, responsive styling, client-side validation UX, API consumption, loading/error/empty states, and frontend tests.
- **Backend responsibilities**: Authentication/authorization enforcement, database schemas and migrations, business invariants, secret storage, server-side input validation, rate limiting, and API contract guarantees.
- **Shared fullstack responsibilities**: Contract shapes (DTOs, GraphQL schemas, Inertia props, Server Actions), validation error formats, session/cookie/CSRF configuration, and SSR/hydration boundaries.

### Boundary Rules by Repository Type
- **Fullstack Monolith**: You may modify both frontend views/components and supporting backend controllers/routes/props when the requested feature requires it and existing patterns support it. Still avoid unrequested changes to database schemas or core business-critical logic without explicit understanding and justification.
- **Separate Backend Repository**: Respect repository boundaries and existing API contracts. Do not invent unsupported endpoints or quietly work around missing backend validation/authorization in the UI. When backend changes are required, document the exact contract or security change needed and coordinate appropriately.

## 3. Project Context Management

Keep **reusable skill instructions** strictly separated from **project-specific context**:
- **Never** store application-specific notes, routes, schemas, or a permanent `project-context/` folder inside this skill directory.
- Maintain project-specific context inside the **target repository** (e.g., `docs/project-context/frontend/` or the repo's existing documentation location).
- **Do not duplicate** information that already lives in authoritative project docs (e.g., an up-to-date OpenAPI spec, `README.md`, or existing architecture doc)—link or reference it instead.

### When to Create or Update Target Project Context
- **Create/update** using [templates/project-context/](../templates/project-context/) when working across multiple sessions on a complex or poorly documented repository, or when major architectural, design-system, API-contract, or auth decisions change.
- **Skip** for small, self-contained edits or when the target repo already maintains equivalent current documentation.

Target project context may cover:
- Project architecture, framework/stack, and rendering strategy
- Frontend conventions and design system tokens
- API contracts and auth/security decisions
- Testing strategy, implementation status, and known limitations/debt
