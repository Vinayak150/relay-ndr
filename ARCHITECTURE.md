# Relay architecture

```mermaid
flowchart TD
  Chat[Customer and evaluator] --> Session[Versioned conversation]
  Feed[Poll and webhook wake-up] --> Session
  Session --> Policy[Policy and confirmation]
  Policy -->|Questions only| Advisor[Optional local advisor]
  Policy --> Transaction[(PostgreSQL)]
  Desk[Authenticated operator] --> Transaction
  Transaction --> Worker[Lease and recover]
  Worker --> TMS[Competition sandbox]
  TMS --> Evidence[State and timeline checks]
  Evidence --> Transaction
  Transaction --> Desk
```

## Correctness boundary

A case is keyed by tenant and NDR, with an AWB check. Each answer consumes an observed version. A transaction advances the snapshot, stores the event ID and enqueues an approved operation. A unique constraint prevents multiple open changes on one shipment. STOP uses a separate lane. A stale yes cannot be applied to a revised proposal. The text-only evaluator cannot identify every delayed transport replay.

An operation UUID is its stable idempotency key. A lease bounds concurrent execution. The worker checks evidence before retrying, stops after a bounded attempt budget and sends conflicts to review. Accepted operations can receive read-only late checks. A held operation cannot be resent. An HTTP request past the final ownership check can still complete.

The official sandbox exposes current state and event descriptions. The reader checks the matching shipment and relevant event following the most recent delivery failure. It checks requested fields and restricts payment URLs to the observed carrier endpoint. Simulated keyed receipts are supported for fault tests. A verified action does not establish successful delivery.

## Data and lifetimes

Sessions, turns and dialogue persist case state and message history. Handoffs record ownership. Operations, events and checks capture dispatch attempts and observations. Notices persist one reminder and escalation. Voice reservations prevent automatic redial. Economics stores final cost and delivery observations per case.

Operator access is one configured bearer identity per process. Customer text is omitted from history by default. With RELAY_HISTORY_KEY it is encrypted and available to the current owner for up to 24 hours. This read window does not delete data. Addresses required for shipment actions remain in snapshots and operation payloads. Use synthetic data and restrict database access. Tenant fingerprints scope stored cases. Bearer keys for temporary evaluators are held in memory.

## Operating assumptions

The configured tenant shares one rate gate between polling, worker and foreground calls. A continuous worker runs when polling is enabled. Dynamic tenants expire on idle. Run one replica. The local chat simulates outreach. Timings of 20 minutes to one reminder and 60 more minutes to handoff are configurable in code pending pilot agreement. The external TMS remains authoritative. Missing webhook signals are handled by five-minute polling. A sleeping free service cannot meet continuous timing guarantees.
