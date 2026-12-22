# Frontend Testing

## Choose the tool
1. The project's own E2E setup (Playwright, Cypress, Dusk, and so on).
2. Browser tools already available in the session.
3. Playwright, after asking the user to approve the install.

If no browser is available, run the component tests, type check, and build. Say plainly that the UI was not visually tested.

## How to test
- Find elements by role, label, or visible text, as a user would. Use a test ID when those are ambiguous.
- Wait for a condition, such as a visible element or a finished response. Do not use fixed sleeps.
- Take a screenshot at each important state, and **look at it**. A passing assertion does not prove the page looks right.
- Collect console errors, uncaught exceptions, and failed network requests during the whole session.

## Cases per page
| Area | Check |
| :--- | :--- |
| Journey | Complete the main task from start to finish, then reload to prove the result was saved |
| States | Loading, empty, error, success. Force the error state by intercepting the request |
| Forms | Empty submit, invalid values, message beside the right field, input kept after an error, double click on submit |
| Server errors | `401`, `403`, `404`, `422`, `500`, timeout, and offline each show a useful message |
| Navigation | Back button, refresh, opening a deep link, unknown URL |
| Auth | Protected page when logged out, expired session, data gone after logout and Back |
| Roles | Restricted actions hidden, **and** refused by the server when called directly |
| Content | Very long text, no image, zero items, many items, special characters |
| Responsive | 375, 768, and 1440 px wide: no horizontal scroll, overlap, or clipped controls |
| Keyboard | Tab order, visible focus, Enter and Escape, focus trapped in a dialog and returned on close |
| Accessibility | Labels, headings, alt text, contrast. Run axe if the project has it |
| Theme and language | Dark mode and each locale, if supported |

Test in Chromium by default. Add WebKit and Firefox for critical journeys if they are installed.

When the page is wrong, compare the network response with what is displayed. This tells you whether to report an API bug or a frontend bug.
