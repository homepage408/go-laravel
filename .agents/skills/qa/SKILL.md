---
name: QA
description: Tests a project's API or frontend by actually running it, then reports reproducible bugs - endpoints, validation, auth, UI states, forms, responsive layout, and user journeys. Run manually with /QA.
argument-hint: "[api | fe | all] [endpoint, page, or feature] [--save]"
disable-model-invocation: true
---

# QA

Test the running application the way a careful QA engineer would, and report bugs someone else can reproduce. Works on any stack.

**Request**: `$ARGUMENTS`

| Argument | What to test |
| :--- | :--- |
| `api` | Endpoints. Read [references/api-testing.md](references/api-testing.md) |
| `fe` or `frontend` | Pages in a browser. Read [references/frontend-testing.md](references/frontend-testing.md) |
| `all` | Both, API first |
| other text | The endpoint, page, or feature to focus on |
| `--save` | Also write the report and reusable tests to files |

With no mode, detect what the project has. With no target, test the uncommitted changes, or the most important user journeys if there are none.

## Ground Rules

- **Run it for real.** Reading code is how you decide what to test, not a test result. Mark a case `PASS` only when you saw it pass.
- **Local or test environment only.** Before the first write request, check which base URL and database the app uses. If either looks like production or shared data, stop and ask.
- **No real side effects.** Do not trigger live payments, emails, or messages. Use sandbox mode or skip the case.
- **Clean up.** Create your own test data with a recognizable prefix such as `qa-`, and delete only what you created. Stop only processes you started.
- **Test, do not fix.** Do not change application code. Fix bugs when the user asks.
- **Ask before installing** a test tool or browser, and prefer what the project already uses.
- Never print passwords or tokens. Ask the user for test accounts if none are documented.

## Workflow

### 1. Prepare
Find how to start the app and its tests (`README`, manifests, `Makefile`, compose files, CI). Reuse a running instance if there is one. Run the existing test suite first, to separate old failures from new ones. If the app cannot start, report the exact error and what is missing.

### 2. Plan cases
Get expected behavior from requirements, API specs, and existing tests. List cases by risk: things that lose money or data, access control, the main journey, then edge cases. For each, write the expected result **before** running it. If the expected behavior is unclear, mark it as a question, not a bug.

### 3. Execute
Follow the reference for the mode. Record the real output of each case.

### 4. Confirm failures
Repeat each failure once from a clean state. Rule out bad test data, a wrong token, or an environment problem. Then find the likely cause in the code. If it fails only sometimes, report it as flaky with the rate you saw.

### 5. Report
Use [templates/report.md](templates/report.md), in the user's language. List what was not tested and why.

With `--save`, write the report to `docs/qa/YYYY-MM-DD-<target>.md`, and add useful cases to the project's existing test suite in its own style. If there is no suite, propose one instead of adding a framework.

## Severity

| Level | Meaning |
| :--- | :--- |
| Critical | Data loss, wrong payment, access to another user's data, or the app is unusable |
| High | A main feature fails with no workaround |
| Medium | A feature fails partly, or has a workaround |
| Low | Cosmetic or minor |
