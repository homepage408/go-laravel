# Observability and Operations

## Signals

- **Metrics** show that something is wrong. Rate, errors, and duration for services; utilization, saturation, and errors for resources.
- **Traces** show where. Propagate W3C `traceparent` across HTTP and queues. OpenTelemetry keeps instrumentation vendor-neutral.
- **Logs** show why. Structured JSON with timestamp, level, service, version, trace ID, and event name.

Never use user IDs or raw URLs as metric labels; each distinct value creates a new time series. Use route templates. Report percentiles, not averages, and do not average percentiles across hosts.

Smallest useful setup for a small app: uptime check, error tracker, host or platform metrics, centralized logs, and four or five alerts.

## SLOs and alerts

- Choose one or two indicators users feel: successful requests, latency of the key flow.
- Page only for something urgent, user-visible, and actionable. Everything else becomes a ticket or dashboard.
- Alert on error-budget burn rate rather than momentary spikes.
- Each alert links to a runbook. Remove alerts nobody acts on.
- Always alert on: certificate expiry, disk filling, failed backups, growing queue age, and silent scheduled jobs (heartbeat).

## Backups

- Follow 3-2-1: three copies, two media or systems, one elsewhere, ideally immutable and in a separate account.
- Replication is not backup; it copies the mistake too.
- Use point-in-time recovery for important databases.
- Restore regularly to a clean environment, and record how long it took. That is the real RTO.

## Incidents

1. Acknowledge; name one person to coordinate.
2. Assess the impact on users.
3. Mitigate first: roll back, disable a flag, scale, or fail over.
4. Communicate at a set interval, even when nothing has changed.
5. Confirm recovery with the user-facing metric.
6. Review without blame: timeline, contributing causes, what slowed detection, and a few owned actions with dates.

## Linux first look

`uptime` and `top` for load, `free -h` for memory, `df -h` and `df -i` for space and inodes, `ss -tlnp` for listeners, `journalctl -u <service> --since "30 min ago"` for logs, `dmesg -T` for OOM kills.

## Cost

Tag by service and environment, set budget alerts, and look first at idle resources, oversized databases, log volume, egress and NAT traffic, and forgotten non-production environments.
