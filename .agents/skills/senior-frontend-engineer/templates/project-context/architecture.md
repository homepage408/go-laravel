# Frontend Architecture & Conventions

> **Usage**: Copy this template to `docs/project-context/frontend/architecture.md` in the **target project repository** when persistent architectural context helps ongoing frontend work. Base all statements on verified code; if docs contradict code, code is authoritative.

- **Last Verified Against Commit / Date**: `<commit-sha or YYYY-MM-DD>`
- **Architecture Pattern**: `<Fullstack Monolith / Hybrid SSR / Separate SPA>`

## Routing & Rendering Flow

1. **Entry & Shell**: `<root layout, HTML document, global providers/scripts>` (`<file path>`)
2. **Routing & Navigation**: `<file-based routes, router config, server web routes>` (`<file path>`)
3. **Data Flow**: `<SSR loaders/props, Server Actions, REST/GraphQL client, form submissions>` (`<file path>`)
4. **Error & Loading Boundaries**: `<error boundaries, fallback views, toast/error normalization>` (`<file path>`)

## UI & Design System Conventions

- **Design Tokens & Theme**: `<colors, spacing, typography, CSS variables location>`
- **Component Organization**: `<UI primitives vs domain components vs page/route components>`
- **Forms & Validation**: `<schema/form library, server validation error mapping>`
- **Motion & Accessibility Baseline**: `<reduced-motion handling, focus/dialog primitives>`

## API Contracts & Backend Boundaries

- **API / Contract Source of Truth**: `<OpenAPI spec, GraphQL schema, backend routes, generated types>`
- **Client / Transport Layer**: `<shared fetch/axios/Apollo/Inertia/Livewire setup>`
- **Task Boundary Notes**: `<what lives in this repo vs external backend repo>`

## Authentication & Security Decisions

- **Session / Token Mechanism**: `<HttpOnly cookie, in-memory + refresh, etc.>`
- **CSRF / CSP / Redirect Rules**: `<how CSRF tokens, CSP, and returnTo redirects are handled>`
- **Authorization UI Pattern**: `<permission helpers; reminder of backend enforcement>`

## Key Implementation Decisions & Trade-Offs

- `<Decision>`: `<rationale and trade-offs observed>`
