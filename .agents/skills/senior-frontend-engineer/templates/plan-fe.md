# Frontend Plan: `<Task Title>`

> **Usage**: Save in the **target project repository** as `docs/plan-fe/YYYY-MM-DD-<task-slug>.md` before implementing non-trivial frontend work. Omit sections marked "if applicable" when irrelevant; skip creating a plan file for small, localized edits.

- **Date**: `<YYYY-MM-DD>`
- **Status**: `<Draft / Approved / In Progress / Completed>`
- **Architecture Mode**: `<Fullstack Monolith / Hybrid SSR / Separate SPA>`
- **Related Context**: `<links to docs/project-context/frontend/ or relevant files>`

## 1. Goal & Scope

- **Objective**: `<clear statement of the user journey or UI capability to deliver>`
- **In Scope**: `<routes, pages, components, integrations, states>`
- **Out of Scope**: `<explicit non-goals to prevent scope creep>`

## 2. Discovery & Current State

- **Verified Facts**: `<framework, rendering strategy, existing UI/design system, reusable clients/components>`
- **Gaps / Broken Behavior**: `<missing UI states, broken flows, contract mismatches>`
- **Assumptions & Unknowns**: `<items needing confirmation>`

## 3. Design & UX Decisions

- **Purpose & Primary User**: `<who uses this and why>`
- **Primary User Action**: `<main action and visual hierarchy>`
- **Design System & Anti-Slop Alignment**: `<existing tokens/components reused; visual restraint decisions>`
- **UI States Covered**: `<loading / empty / error / success>`
- **Responsive, Motion & Accessibility Plan**: `<breakpoints/overflow handling, prefers-reduced-motion, keyboard/focus/ARIA needs>`

## 4. Architecture & Affected Files

| File / Component | Action (`Create` / `Modify` / `Delete`) | Layer / Purpose |
| :--- | :--- | :--- |
| `<path/to/file>` | `<Modify>` | `<UI primitive / domain component / route / API client / test>` |

## 5. Backend & API Contract Dependencies *(if applicable)*

- **Endpoints / Server Actions / Props Used**: `<verified endpoints, schemas, error formats>`
- **Required Backend Coordination**: `<any missing fields, permissions, or security fixes needed on the backend>`

## 6. Security & Privacy Considerations

- `<AuthN/session flow, permission UI vs backend enforcement, XSS/URL sanitization, CSRF, public env var safety>`

## 7. Verification Strategy

| Area | Check / Test Type | Target / Edge Cases |
| :--- | :--- | :--- |
| `<Form / interaction>` | `<Component / Integration>` | `<validation, loading/error states, double-submit>` |
| `<Auth / permissions>` | `<Integration / E2E>` | `<unauthenticated redirect, 401/403 handling>` |
| `<Accessibility & Responsive>` | `<Manual / Automated a11y / Browser>` | `<keyboard nav, focus restoration, mobile/desktop viewports>` |

## 8. Implementation Checklist

- [ ] `<Step 1: incremental unit of work>`
- [ ] `<Step 2: ...>`
- [ ] `<Step N: run typecheck/lint/tests, inspect rendered UI, and update project docs if needed>`

## 9. Risks & Open Questions

- **Risks & Mitigations**: `<contract drift, hydration/CLS risk, browser caveats>`
- **Open Questions**: `<product/API confirmations needed>`
