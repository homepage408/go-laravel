# Distributed Systems

Use these patterns when work genuinely crosses a process boundary. In one database, a transaction is simpler and stronger.

## Delivery

Assume at-least-once delivery, so consumers must be idempotent. "Exactly once" in a broker covers the broker's own scope, not your email or HTTP call.

- **Consumer:** in one transaction, insert the message ID under a unique constraint and apply the effect. Acknowledge after commit.
- **Outbox:** write the event in the same transaction as the state change. A relay publishes it and may publish twice.
- **Poison messages:** cap attempts, then dead-letter with an alert and a replay procedure.

## Choosing a broker

- **Database job table:** moderate volume, transactional enqueue, no new infrastructure. A good first step.
- **RabbitMQ:** task queues, routing, per-message acknowledgment. Use quorum queues for durability, and set prefetch.
- **Kafka:** high-volume streams, replay, several independent consumers. Order holds only within a partition, so the key choice matters. Consumers in a group beyond the partition count sit idle.
- **Redis Streams:** light streaming where Redis's durability settings are acceptable.

## Cross-service consistency

- **Saga:** local transactions with compensations. Orchestrate when there are more than about three steps, so the state is visible. Compensation is a business action (refund), not an undo.
- Record state explicitly (`pending`, `confirmed`, `failed`) and run reconciliation. Something will get stuck.

## Failure handling

- Timeout on every call, shorter than the caller's own timeout.
- Retry at one layer. Three layers of three attempts make 27 calls.
- A timeout means unknown, not failed. Query status or retry with the same idempotency key.
- Circuit breakers and bulkheads stop one slow dependency from exhausting everything. Shed load early with 429 or 503.

## Caching

- Cache-aside with a TTL is the default. Decide what staleness is acceptable before adding it.
- On write, commit and then delete the key. A race remains possible; the TTL bounds it.
- Prevent stampedes with jittered TTLs and single-flight.
- Include tenant and permission scope in keys.
- The system should survive a cold or absent cache, or treat Redis as a critical dependency.

## Distributed locks

A lock with a TTL can expire while its holder still works. For correctness, use a fencing token checked by the resource, or a database constraint. For efficiency only, a Redis lock is adequate.
