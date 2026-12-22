# Security Audit: <project>

**Date**: <YYYY-MM-DD> | **Scope**: <what was reviewed> | **Commit**: <short hash>

## Summary
<Two or three sentences: can data leak today, what is the worst case, what to do first.>

| Critical | High | Medium | Low |
| :---: | :---: | :---: | :---: |
| 0 | 0 | 0 | 0 |

## Fix first
1. <action> (<finding ID>)

## Findings

### SEC-01: <title> (<severity>)
- **Location**: `path/file.ext:line`
- **Data at risk**: <which data, whose>
- **How it leaks**: <steps from attacker to data>
- **Fix**: <smallest concrete change>
- **How to confirm the fix**: <test or check>

## Needs verification
- <suspicion, and what would settle it>

## Coverage
- **Checked**: <areas, commands run, and results>
- **Not checked**: <areas and why>
