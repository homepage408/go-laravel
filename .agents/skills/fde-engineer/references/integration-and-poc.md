# Integration and PoC

## Integration checklist

Before estimating:

- Owner and technical contact, and their response time
- Interface: REST, SOAP, SFTP file, database view, message queue, or none
- Documentation version, and whether it matches real behavior
- Authentication, credential issuing process, IP allowlist, VPN
- Sandbox with realistic data; differences from production
- Rate limits, payload limits, maintenance windows
- Pagination, incremental sync, deletion handling
- Identifiers: what is the shared key, and is it unique in reality?
- Error format, retry safety, idempotency support
- Time zones, encoding, number formats
- Direction, frequency, and source of truth per field

Make one real authenticated call as early as possible. It exposes most surprises.

## Building it

Keep their model behind an adapter so its oddities do not spread. Save raw requests and responses, redacted, for disputes. Provide a replay path and a reconciliation report. Never write to a client's production system without written approval.

## PoC plan

| Element | Content |
| --- | --- |
| Hypothesis | "We can extract these 12 fields at ≥ 95% accuracy from your scans" |
| Data | Source, size, permission, how it is protected and deleted |
| Pass / fail | Threshold and how it is measured, agreed beforehand |
| Time box | Usually 2 to 4 weeks |
| Excluded | Production security, scale, integrations, polish |
| Decision | Who decides, on what date, and what follows each outcome |

A PoC that disproves the idea cheaply has succeeded.

## From PoC to production

Budget separately for authentication, permissions, audit, error handling, monitoring, backups, load testing, security review, data migration, training, support, and documentation. Roll out to one team or location first, with the old process available as fallback.

## Troubleshooting at a client site

1. What changed, when, and who is affected?
2. Get the exact request, response, timestamp, and correlation ID.
3. Reproduce outside the application, for example with `curl` from the same network.
4. Determine which side of the boundary fails, with evidence that both teams can read.
5. Restore service, then fix the cause, then write it up.

Frequent culprits: expired credentials or certificates, firewall or proxy rules, clock drift, sandbox and production differences, undocumented required fields.

## Handover

Architecture overview, runbook with known failures, access list, environment and deployment steps, test evidence, open issues, and support contacts. Have the client's team perform a deployment and a recovery while you watch.
