# Research Report

Use this for feasibility studies and significant selections. Drop sections that add nothing.

1. **Problem investigated:** the decision to support, and the constraints.
2. **Recommendation:** two or three sentences with a confidence level. Readers want this first.
3. **Technical explanation:** what it is and why it exists.
4. **How it works:** internals, to the depth the decision needs.
5. **Architecture or workflow:** how it would fit this system. Diagram if useful.
6. **Alternatives:** at least one, including not adopting anything.
7. **Advantages and disadvantages:** for this use case, not in general.
8. **Implementation example:** minimal, matched to a stated version, and marked "tested" or "not run".
9. **Risks:** maturity, lock-in, limits, licence, cost growth, team skill.
10. **Unknowns and next step:** what a spike should prove.
11. **References:** title, URL, version or date, date accessed.

## Evaluating a dependency

- Release recency, and how breaking changes are handled
- Open security issues and response time
- Number of maintainers and who funds it
- Licence compatibility with the intended distribution
- Compatibility with the current runtime and framework versions
- Exit cost: how much code would touch it directly?

Popularity is weak evidence.

## Evaluating a service or API

- Availability in the required region and plan; status is GA, preview, or beta
- Quotas and hard limits, and whether they can be raised
- Price at expected and 10 times expected volume, with the date checked
- Data handling: residency, retention, training use, certifications
- SLA, status history, deprecation policy
- SDK support for the project's language

## Comparison table

| Criterion (why it matters here) | Option A | Option B | Source |
| --- | --- | --- | --- |

Four to seven criteria. Write "not found" rather than guessing.

## Spike

Name the riskiest assumption, the smallest experiment that tests it, a time limit, and the result that would change the recommendation.
