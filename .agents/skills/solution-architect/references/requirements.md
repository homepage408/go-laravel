# Requirements

## Discovery

- **Outcome:** what changes if this works? Which number moves, and who owns it?
- **Users:** who uses it, how many, where, and on what device?
- **Today:** walk through the last real case. Where were the delays and exceptions?
- **Volume:** per day, at peak, and expected growth. Seasonal spikes?
- **Data:** where does it originate, who owns it, how clean and sensitive is it?
- **Systems:** which must it read or write? Is there an API, a sandbox, a named contact?
- **Constraints:** deadline and its reason, budget range, hosting policy, regulation.
- **Decision:** who approves, who can block, and what was tried before?
- **After launch:** who operates it, supports users, and pays the running cost?

## Functional requirements

Write as capability plus acceptance: "A reviewer can correct an extracted field; the original value, editor, and time are retained." Prioritize as must, should, could, and won't. The "won't" list prevents most disputes.

## Non-functional requirements

Replace adjectives with numbers and the condition under which they apply.

| Area | Ask | Example |
| --- | --- | --- |
| Performance | Which operation, which percentile, what load? | Search p95 < 800 ms at 30 rps |
| Availability | What does an hour down cost? | 99.5% monthly, business hours |
| Recovery | RPO and RTO | Lose ≤ 15 min, restored in 4 h |
| Capacity | Volume now and in 2 years | 5k to 20k documents/month |
| Security | Data classes, SSO, audit | SSO; audit log kept 5 years |
| Privacy | Residency, retention, deletion | Stored in-country; purged after 2 years |
| Accuracy (AI) | Acceptable error, by which measure? | ≤ 1% field errors in auto-approved |

Availability has a cost: 99.5% allows about 3.6 hours down per 30-day month, 99.9% about 43 minutes, 99.99% about 4.

## Traceability

Give each requirement an ID, source, and status (confirmed or assumed). Each architecture component should serve at least one. If it serves none, remove it.
