# Frontend Technical Debt, Risks, and Backend Dependencies

> **Usage**: Copy this template to `docs/project-context/frontend/technical-debt.md` in the **target project repository** to track verified frontend risks, accessibility/performance gaps, and required backend security or contract fixes.

- **Last Verified Against Commit / Date**: `<commit-sha or YYYY-MM-DD>`

## Active Risks & Debt Register

| ID | Category | Severity | Location | Description & Impact | Recommended Mitigation | Status |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| `FE-TD-01` | `<Security / Backend-Gap / Accessibility / Performance / Architecture / Tests>` | `<Critical / High / Medium / Low>` | `<file:symbol>` | `<concrete issue & user/security impact>` | `<incremental fix or backend coordination>` | `<Open / Planned / Mitigated>` |

## Categories to Watch During Discovery

- **Security & Trust Boundaries**: Tokens in `localStorage`, unsafe HTML injection (`dangerouslySetInnerHTML`/`v-html`), unvalidated redirects, public env var leaks, or missing backend authorization observed from the UI.
- **Accessibility & UX**: Non-semantic clickables (`div`/`span`), missing form labels, focus traps broken, missing `prefers-reduced-motion`, missing loading/empty/error states.
- **Performance & Reliability**: Heavy unsplit client bundles, layout shift (CLS), request waterfalls, stale cache after mutations, silent error swallowing.
- **Architecture & Tests**: Duplicated API calls in components, unverified contract assumptions, critical journeys lacking tests.

## Intentionally Deferred Items

- `<Item>`: `<why deferred and when it must be revisited>`
