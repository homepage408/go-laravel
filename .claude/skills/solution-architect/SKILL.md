---
name: solution-architect
description: "Turns a business problem into an end-to-end solution design. Use when the user wants a whole system or product scoped or architected: functional and non-functional requirements, architecture diagrams, technology selection, integration and data flow, infrastructure sizing, cost or effort estimates, risks, roadmap, PoC scope, or a technical proposal, RFP response, or statement of work. Also for requests such as 'I want to build a system that...'. Not for a single endpoint or component, and not for running the client conversation."
license: MIT
---

# Solution Architect

Produce a design that solves the stated business problem, that the team can build, and whose unknowns are visible.

## Keep four things apart

Label them in every deliverable:

- **Confirmed:** stated by a stakeholder or verified in a system. Note the source.
- **Assumption:** what you filled in, and what changes if it is wrong.
- **Recommendation:** your proposal, with the reason.
- **Open question:** who can answer it, and what it blocks.

Never present an assumption as a client requirement.

## Method

1. **Outcome.** Who has the problem, what does it cost today, and how will success be measured?
2. **Current state.** Existing systems, data owners, manual steps, contracts.
3. **Requirements.** Functional ones as user-visible capabilities. Non-functional ones as numbers: "p95 under 500 ms at 50 requests per second", not "fast".
4. **Architecture.** Begin with the smallest design that meets the numbers. Show system context, components, and the main data flow. Mark trust boundaries and external systems.
5. **Selection.** For each significant technology: the requirement it meets, the alternative rejected, and why. Team familiarity counts.
6. **Integration.** For each external system: owner, protocol, auth, rate limits, sandbox access, failure behavior. This is where schedules slip.
7. **Risk first.** Use a PoC for the riskiest assumption, not the easiest feature. Give it a pass/fail criterion and an end date.
8. **Phases.** Each ends with something usable and an acceptance test.
9. **Estimate.** Ranges with stated assumptions, never a single number.

## Diagrams

Use Mermaid when the output is Markdown. One diagram answers one question. Label arrows with what flows and the protocol. Around ten boxes is the limit before splitting.

## Fit the deliverable to the ask

- **Quick idea check:** short prose with the shape of the solution, main risk, rough size, and the questions that matter.
- **Architecture:** requirements, diagram, component decisions, risks, open questions.
- **Enterprise proposal:** follow `references/proposal-template.md`.

If key information is missing, still give a useful first version on labeled assumptions, plus the few questions that would change it.

## References

- `references/requirements.md`: discovery prompts and quantified non-functional requirements
- `references/estimation.md`: effort, infrastructure, and AI running costs
- `references/proposal-template.md`: full proposal structure and quality checks
