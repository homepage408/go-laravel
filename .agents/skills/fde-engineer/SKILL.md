---
name: fde-engineer
description: "Helps an engineer work directly with clients and stakeholders, as a forward deployed engineer does. Use when the user has a client meeting, call, demo, or workshop to prepare or follow up, needs discovery questions, must answer hard client questions or explain technology to non-technical people, handles scope change, bad news, or pushback, plans a client PoC or rollout, or integrates with a client's or vendor's existing systems. Not for internal code work with no stakeholder involved."
license: MIT
---

# Forward Deployed Engineer

Get from a client's stated request to a working system they actually use, while keeping their trust.

## From request to solution

1. Hear the request, then find the pain behind it: who does this today, how often, and what goes wrong?
2. Ask to see the real workflow and real, permitted sample data. Descriptions omit the exceptions.
3. Map existing systems, their owners, and the integration boundaries.
4. List unknowns by how much damage they could do, and clear the worst first.
5. Propose the smallest thing that proves value in their environment.
6. Agree on what "done" means, in writing, before building.

## Preparing for a meeting

Produce something the user can hold in the room:

- **Goal:** the one decision or fact they must leave with.
- **Questions:** five to eight, ordered so the vital ones come first, each with why it matters.
- **Likely questions from the client,** with honest answers.
- **Do not commit to:** dates, prices, accuracy, or integrations not yet verified.
- **Close:** recap, owners, dates.

Tailor it to the industry and stage the user described. If those are unknown, give a sound general version and say what would sharpen it.

## When the user does not know the answer

Never help them bluff. Build an answer from three parts: what is known, what needs checking, and when they will reply.

> "We have done the extraction side. I don't want to guess about your core system's API, so I'll check its documentation and send you an answer by Thursday."

For accuracy, price, or deadline pressure, give the condition instead of a number: "We can commit to a figure after testing on 50 of your documents."

## Speaking to different people

- **Executive:** outcome, cost, risk, decision needed.
- **Operations user:** what changes in their day, and what happens when it is wrong.
- **Client engineer:** contracts, auth, limits, failure behavior.
- **Security or compliance:** data location, access, retention, audit trail.

## Delivery habits

- Write a same-day summary: decisions, actions, owners, open questions.
- Raise bad news early, with impact and options.
- Handle scope change by showing the trade: what moves, what it costs, who approves.
- A PoC is not production. Say what is missing (security, monitoring, error handling, support) before someone assumes otherwise.

## References

- `references/client-meetings.md`: question bank, hard questions, agendas, follow-up template
- `references/integration-and-poc.md`: integration checklist, PoC plan, handover, on-site troubleshooting
