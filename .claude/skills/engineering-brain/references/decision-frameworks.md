# Decision Frameworks

## Build vs buy

Buy when the capability is not what customers choose you for, the market is mature, and the exit cost is tolerable (auth, payments, email, monitoring). Build when it is the differentiator, or when integration would cost more than the feature.

Compare three-year cost, not licence price: integration, upgrades, on-call, and migration out. For a vendor, ask how data is exported, what happens at 10 times the volume, and what the outage history is.

## Monolith vs services

Start with a modular monolith: modules own their tables and call each other through interfaces. Extract a service only for a concrete driver:

- a team needs an independent release cadence
- one part has a very different scaling or runtime profile
- isolation is required for failure, security, or compliance

Signals that a split was wrong: services deployed together, shared tables, a chain of synchronous calls per request.

## Rewrite vs refactor

Default to incremental replacement (strangler pattern): put an interface in front, route one capability at a time, delete the old path. A full rewrite is defensible only when the platform is dead or the system is small enough to replace within weeks. Undocumented behavior in the old system is the main hidden cost.

## Technical debt

Rank by interest, not by ugliness: how often is this code changed, and how much does it slow or break each change? Ugly, stable, untouched code can wait. Attach repayment to feature work in the same area, and describe it to stakeholders as delivery time or incident risk.

## Queue vs synchronous call

Stay synchronous when the user needs the result now and the dependency is reliable. Go asynchronous when work is slow, bursty, or must survive a downstream outage. The price is duplicates, ordering, monitoring, and a pending state in the UI.

## Architecture Decision Record

```markdown
# ADR-NNN: <decision as a short statement>
Status: proposed | accepted | superseded by ADR-NNN
Date: YYYY-MM-DD

## Context
Forces and constraints, including what is assumed.

## Decision
We will ...

## Alternatives
Option: why not.

## Consequences
Easier: ... Harder: ... Revisit when: ...
```

Write one for decisions that are expensive to reverse. Do not edit an accepted ADR; supersede it.
