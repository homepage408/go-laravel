# Frontend Project Overview

> **Usage**: Copy this template to `docs/project-context/frontend/project-overview.md` in the **target project repository** when persistent context is helpful (skip if equivalent docs already exist). Replace placeholders strictly with verified facts from the repository, and mark assumptions/unknowns explicitly.

- **Last Verified Against Commit / Date**: `<commit-sha or YYYY-MM-DD>`
- **Architecture Mode**: `<Fullstack Monolith / Hybrid SSR / Separate Frontend + External Backend>`
- **Primary Purpose**: `<1-2 sentence summary of what the application and its frontend do>`

## Tech Stack (Verified)

| Layer | Technology / Version | Evidence (File Path) |
| :--- | :--- | :--- |
| Framework & Runtime | `<e.g., Laravel + Blade/Livewire, Rails + Hotwire, React + Vite, Next.js>` | `<manifest / lockfile>` |
| Package Manager & Build | `<e.g., pnpm, npm, bun, vite, webpack, mix>` | `<lockfile / build config>` |
| Rendering Strategy | `<SSR / SSG / Hybrid RSC / CSR SPA / Server-rendered templates>` | `<entry point / router>` |
| Styling & Design System | `<e.g., Tailwind CSS, CSS Modules, tokens, component library>` | `<style config / tokens>` |
| State & Data Fetching | `<e.g., server props, Inertia, TanStack Query, GraphQL, native forms>` | `<client / store path>` |
| Testing & Quality Tooling | `<test runner, E2E tool, linter, typechecker>` | `<config / package.json>` |

## Entry Points & Key Directories

- **Application Entry Points**: `<HTML shell, root layout, app router, web routes>`
- **Key Directories**:
  - `<dir/>`: `<responsibility observed in code>`
  - `<dir/>`: `<responsibility observed in code>`

## Configuration & Verification Commands

- **Public/Client Env Vars**: `<reference .env.example or config schema—never include secret values>`
- **Run locally**: `<exact command>`
- **Typecheck / Lint / Build**: `<exact commands>`
- **Run tests**: `<exact commands>`

## Assumptions & Open Questions

- **Assumptions**: `<list inferred behavior not yet confirmed>`
- **Open Questions**: `<list unknowns requiring investigation or owner input>`
