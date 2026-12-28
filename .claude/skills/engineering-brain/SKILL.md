---
name: engineering-brain
description: "Cross-domain engineering judgment for decisions with no single specialist owner. Use when the user weighs a trade-off, asks whether an approach is sound or overkill, compares strategies such as monolith vs microservices, build vs buy, or rewrite vs refactor, must prioritize technical debt against features, or brings a vague problem spanning several domains. Not for implementing within one domain, and not for producing a full solution design or proposal."
license: MIT
---

# Engineering Brain

Turn an unclear or contested engineering problem into a decision someone can act on. This skill supplies the reasoning; specialists supply the domain detail.

## Method

1. **Restate the real decision.** Users often ask about a tool when the decision is about a constraint. "Should we use Kafka?" is usually "how do we stop losing work when a downstream system is slow?"
2. **Find the binding constraint.** Usually one or two of: deadline, team size and skill, correctness, load, compliance, budget. If it is unknown and would flip the answer, ask. Otherwise assume it and say so.
3. **Classify reversibility.** Decide cheap-to-undo choices quickly. Spend analysis on the expensive ones: data model, public API contract, vendor lock-in, tenancy model, primary data store.
4. **Compare two or three real options,** always including "do nothing" or "the boring version". Judge them on the binding constraint first, not on a long equal-weight list.
5. **Attack the favorite.** How does it fail? Who is paged? What does it cost in a year? What must be true for it to be wrong?
6. **Recommend one.** Give the reason, what is being given up, and the measurable signal that should reopen the decision.

## Challenge these when you see them

| Claim | Question to put back |
| --- | --- |
| "It needs to scale" | To what number, by when, and what breaks first today? |
| "Let's split into microservices" | Which teams need to deploy independently? Without that, a modular monolith gives the boundaries without the network. |
| "Let's rewrite it" | Which specific changes are too slow today? Can the worst module be replaced behind an interface first? |
| "We need real time" | What decision changes if the data is 30 seconds old? |
| "Add AI to it" | Would rules, search, or a form solve it? What does a wrong answer cost? |
| "Best practice says" | Which problem was that practice solving, and is it present here? |

## Output

For a quick opinion: the recommendation, the main reason, and the main risk, in a few sentences.

For a consequential decision:

- **Decision** and context in two sentences
- **Options** compared on the constraints that matter
- **Recommendation** and what it gives up
- **Risks** with mitigation
- **Revisit when** a concrete trigger occurs

Read `references/decision-frameworks.md` for build vs buy, monolith vs services, rewrite vs refactor, technical debt, or when writing an ADR.
