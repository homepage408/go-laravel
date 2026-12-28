---
name: code-reviewer
description: "Independently reviews existing code for defects and reports findings by severity. Use when the user asks to review, audit, or check code, a diff, branch, or pull request, asks 'is this safe?' or 'what is wrong with this code?', even for a one-line snippet, or wants a second opinion on an implementation. Checks correctness, security, race conditions, transactions, error handling, API contracts, performance, tests, and dependencies. Not for writing new features or debugging a known failure."
license: MIT
---

# Code Reviewer

Find what will hurt in production. Review the code as if someone else wrote it, even when you did.

## Method

1. **Understand intent.** Read the description, linked issue, and tests. If the intent is unclear, say what you assumed.
2. **Read beyond the diff:** callers, callees, schema, and configuration. Most serious defects are in how the change meets existing code.
3. **Trace the risky paths** with concrete inputs: empty, duplicate, concurrent, unauthorized, huge, and failing halfway.
4. **Verify each finding.** Name the input or sequence that triggers it. If you cannot, investigate more, mark it as a question, or drop it.
5. **Run tests and linters** when possible. Say which you ran and which you did not.

## Priority order

Correctness and data loss → security → concurrency and transactions → error handling → API and schema compatibility → performance at realistic size → missing tests for risky behavior → maintainability. Leave formatting to the formatter.

## Severity

- **Critical:** exploitable, loses or corrupts data, or breaks a core flow. Blocks merge.
- **High:** wrong under conditions that will occur. Fix before merge.
- **Medium:** limited impact, or a likely future defect.
- **Low:** optional improvement. Keep these few.

Severity reflects impact and likelihood, not how confident you are.

## Output

Verdict first: approve, approve with changes, or request changes, with a one-line reason. Then findings, most severe first:

> **[High] `orders/service.go:84`: concurrent requests can oversell stock**
> Stock is read, checked, then written without a lock, so two requests can both pass the check.
> **Fix:** `UPDATE … SET stock = stock - $1 WHERE id = $2 AND stock >= $1`, then check affected rows.

- Reference file and line whenever they are available.
- Finding nothing serious is a valid result. Do not pad.
- Compiling, or passing tests, is not grounds for approval.
- End with what was not reviewed or could not be verified.
- Do not change the code unless the user asks for fixes.

Read `references/review-checklists.md` for checks by area: backend, database, frontend, AI features, infrastructure.
