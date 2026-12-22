# Testing, UI Verification, and Handover

Use this guide to select risk-appropriate tests, execute verification honestly, inspect the resulting UI when appropriate, and deliver an accurate final handover.

## 1. Risk-Based Testing Strategy

Use the target project's existing testing tools, fixtures, and conventions—do not introduce a new testing framework unless none exists and the task justifies it.

| Test Type | What to Verify |
| :--- | :--- |
| **Unit tests** | Pure formatting/parsing helpers, validation schemas, state reducers/machines, permission predicates, URL/redirect sanitizers. |
| **Component tests** | Rendered output across states (`loading`, `empty`, `error`, `success`), user interactions, form validation feedback, accessible roles/labels, conditional permission UI. |
| **Integration tests** | Multi-component flows, API client/interceptor behavior (including `401`/refresh/error normalization), routing/query-param synchronization, server-rendered template/controller responses. |
| **End-to-End (E2E) tests** | Critical user journeys (sign-in/logout, core CRUD/checkout flows, role-gated navigation), real browser rendering, and actual backend contract compatibility. |
| **Accessibility tests** | Keyboard-only navigation, focus trap/restoration in dialogs, semantic landmarks/labels, automated checks (e.g., axe/Playwright accessibility assertions) alongside manual keyboard checks. |
| **Security-sensitive flow tests** | Auth expiration/logout cache clearing, open-redirect rejection, XSS escaping of untrusted input, UI behavior when backend returns `401`/`403`. |
| **Visual regression tests** | Snapshot/screenshot diffs only when already used in the project or when high-risk layout/design-system primitives change. |

## 2. Mandatory Verification Coverage

Before declaring work complete, verify the relevant items for the change:
- **States**: Loading, empty, error, and success states behave cleanly without layout breakage.
- **Forms & Interactions**: Client + server validation errors, disabled/submitting states (preventing double-submit), and successful completion.
- **Auth & AuthZ UI**: Unauthenticated redirects, session expiry handling, and role/permission-based UI rendering (plus verification that backend rejects unauthorized actions).
- **Responsive Layouts**: Desktop, tablet, and mobile viewports handle dynamic/long content without overflow or clipped controls.
- **Static Quality Gates**: Run the repository's typecheck, linter, formatter check, and production build when available.
- **UI & Backend Contract Inspection**: When modifying visual UI or API integrations, inspect the rendered UI (via dev server, browser tooling, or E2E screenshots/DOM checks) when feasible and verify against the real backend contract or verified schema.

## 3. Truthful Verification & Reporting Rules

- **Never claim a feature works without running relevant verification.**
- Run checks **after** your final edit.
- Report the **exact commands executed**, their **scope** (full suite vs. filtered file/test), and **observed outcomes** (pass/fail/skip counts).
- Explicitly state anything that could **not** be verified (e.g., no live backend running, no headless browser available in the environment, untested mobile device) and why.

## 4. Documentation Update & Handover Format

### When to Update Project Docs
- Update `docs/plan-fe/YYYY-MM-DD-<task-slug>.md` (if created) to check off completed items and note deviations.
- Update `docs/project-context/frontend/` or existing project docs when conventions, design tokens, API contracts, auth decisions, or known limitations changed—skip for trivial bugfixes.

### Handover Summary Structure
1. **Summary of Changes**: Concise bullets of what was implemented, fixed, or analyzed and why.
2. **Files & Components Affected**: Exact file paths (distinguishing created vs. modified).
3. **Verification Performed & Outcome**: Exact commands/checks run, UI inspection performed, and any unverified areas.
4. **Known Limitations, Risks & Backend Dependencies**: Remaining edge cases, accessibility/browser caveats, or backend changes/security fixes that must be coordinated.
5. **Next Steps** (if any): Required env vars, backend endpoints to deploy, or manual follow-up checks.
