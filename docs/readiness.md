# Relay | Pilot readiness, 24 December 2026

This is an engineering checklist. It uses the official v1.1 client brief, kickoff transcript, pilot files and the [requirements captured during discovery](evaluation-contract.md). Reconciled against the signed-in FDE Build problem statement and scoring screenshots on 23 December. The signed-in form was checked on 24 December. It requires a public repository URL, a live URL and three lines within 600 characters. Links lock at submission. The brief accepts a WhatsApp-style web chat and either polling or webhooks.

## Mandatory product evidence

| Area | Evidence and limits |
| --- | --- |
| M1 Discovery | [Client decision brief](discovery.md) covers stakeholders, scope, failure modes, escalation and a four-week matched comparison. Baseline RTO is 31%, target below 24%. Target reattempt success above 70% and median resolution under two hours. No measured business improvement is claimed. |
| M2 Ingestion | Paginated open NDR scans, shared rate gate, webhook wake route, durable tenant and NDR binding, retries and reconciliation. The desk separates on-time simulated chat openings, delays and missing timestamps. Free-host sleep and pre-existing backlog prevent a continuous 30-minute guarantee. Webhook registration is optional and has not been performed. |
| M3 Dialogue | English, Hindi, Hinglish and Tamil. Ask for missing fields, confirm the latest revision, validate IST slots through day three and exclude Sundays. Simulate a reminder after 20 minutes and escalate after another hour. Chat is a browser simulation. No WhatsApp or SMS delivery claims. |
| M4 Action and proof | The official sandbox returned applied evidence for reschedule, address, online payment, return and opt-out. The customer must confirm the specific change except for immediate opt-out. Lost responses reuse a durable key. A receipt proves a change only. |
| M5 Operations | Authenticated desk with timestamped dispatch attempts and carrier checks, queue search, filtering, pagination, takeover, approved replies, release, workflow history and metrics. One configured operator per process. Protected history requires the current owner and expires from view after 24 hours. |
| M6 Safety | STOP suppression, no unauthorized promises, conflict escalation and tenant separation. Hosted policy scores local character features without external model calls. Phone numbers and addresses are excluded from external model inputs. Address data still exists in private operational storage. Limit use to synthetic data. |

## Additional requirements and bonuses

| Item | Evidence |
| --- | --- |
| G1 Evaluation | 300/300 after tuning. English 94, Hindi 69, Hinglish 88, Tamil 49. 391 previous challenge cases pass as regression checks, including 159 newly generated cases with three reviewed label changes. M12 replay matches 61/64 unchanged M11 targets and 93/96 new targets. First passes on the new batches total 77/96 across successive builds. [First-pass results and limitations](../evaluation/README.md). |
| G1 Economics | 183 eligible pilot decisions. Total cohort intervention cost divided by verified recovered deliveries. For example, ₹900 total over 100 delivered rescues gives ₹9 each. This is a sensitivity example. At ₹900 the pilot needs at least 91 rescues to beat ₹10. Missing delivery evidence leaves the dashboard cost unavailable. |
| G2 Brand configuration | JSON rules choose tone, allowed languages and actions without code changes. A blocked action escalates. STOP overrides restrictions. The hosted demo uses defaults. |
| Serviceability | Sandbox PIN lookup precedes address writes. The offline replay uses a permissive stub. |
| Native scripts | Devanagari and Tamil responses plus Hinglish switching. Mixed-language reversal and Tamil ambiguity were also checked on the hosted service without creating shipment operations. |
| Voice | Partial. An isolated Asterisk SIP receiver answered and recorded English, Hindi and Tamil calls after the no-response handoff. The hosted desk plays previews only. Provider acceptance, a consented live call and two-way voice remain unverified. No credit or expenditure assumed. |

## Reviewer path

1. Open [health](https://relay-ndr.onrender.com/health) and wait for a cold start if needed. Expect HTTP 200 and ok.
2. Open [chat](https://relay-ndr.onrender.com/chat) with a fresh open sandbox AWB and matching reviewer key. Use a test shipment with a valid next day. Request morning, change it to evening, then confirm. Check the carrier timeline for one reattempt. Use separate fresh cases for STOP and contradictory instructions.
3. Try the [reviewer desk](https://relay-ndr.onrender.com/review) without credentials. It is a browser-only simulation. Use the [operator desk](https://relay-ndr.onrender.com/) with a privately supplied operator token. It shows the configured tenant only. For a fully isolated alternative run ./scripts/desk-demo. Claim an automatic case, refresh, send an approved reply, refresh and release. Never publish a bearer token.
4. See the [walkthrough](Relay-walkthrough.mp4) with synthetic narration. It uses screenshots from the live sandbox before the timing counters were added. [Architecture](../ARCHITECTURE.md), [AI usage](ai-usage.md) and [evaluation API](evaluation-contract.md) describe the implementation.

## Release gates

A free instance can sleep. Check both the application and the database throughout judging through 31 January. A successful check today cannot prove future uptime. Keep reviewer access private. Confirm portal instructions, narration rules and the submission cutoff in the signed-in dashboard. Submission requires the entrant's explicit approval.

## Hosted observations

The first scan and existing test cases accounted for 2,015 unique sessions across 10 brands. Nine simulated chats opened within 30 minutes and 2,006 were late. This historical sandbox backlog cannot establish prospective service levels. The scan did not add shipment writes. Chrome verified queue pagination, filtering, operator claim and release at that size. New cases created after the opening-history change persist a localized first message at version zero. Earlier messages are never fabricated retroactively.

After the opening-history change, the hosted scanner picked up a new Tamil case in 302 seconds without an evaluator open or shipment write. A Hindi case received STOP during a pending change. A later yes returned no messages, the sync endpoint showed suppression and the only new operation was verified opt-out. These two checks increased the total to 2,017 distinct sessions. A single timely example cannot establish continuous coverage.

## Entrant checklist

[AccioJob public rules](https://acciojob.com/aiopen/rules) list 26 December at 11:59 PM IST. The signed-in Round 2 portal shows 27 December at 11:59 PM IST and gives half the score to the project and half to the walkthrough. Keep the live URL available through 31 January. Plan to finish by the earlier date. The first project commit is dated 23 December IST. The repository, live chat URL and first three lines of the README form the public submission package. Keep private keys out of the form and public repository.

After submission the entrant must personally complete a single 15–20 minute camera and microphone walkthrough. The MP4 is supporting evidence only. Explain the following in your own words.

- Problem understanding. Why does a verified slot change differ from a successful delivery? What would a matched control tell operations?
- Build quality. Trace a lost response through the transaction, idempotency key and carrier timeline. Explain which failures demand human review.
- AI judgment. Contrast the first-pass multilingual failures with the tuned replay. Explain why a language model cannot authorize a write and what the local model actually saw.
- Explanation. Demonstrate a corrected proposal and STOP. Explain what happens to reminders when hosting sleeps and why private desk credentials are separate.

## Track rubric and verification

| Component | Points | What to inspect |
| --- | ---: | --- |
| Discovery | 10 | Two-page limit, stakeholders, risk, scope and measurable targets in the discovery note. |
| TMS | 15 | Backoff, 30 requests per minute per key, pagination, stable idempotency key. TestCarrierEvidence exercises a successful write with a lost response using a controlled server. |
| Conversation | 20 | Four languages, corrections and consent. Challenge suites measure regressions. Hidden conversations remain unknown. |
| Write-back | 15 | Check the case timeline in IST for attempt, opening, conversation, ownership, reminder, dispatch and verification history. Earlier cases may lack an opening. No payload or credentials in carrier rows. |
| Ops | 15 | Filter a queue, claim a case, reply, release and review metrics. Keep access credentials private. |
| Safety | 10 | Suppression after STOP, no financial promises, no raw customer details sent to a model. |
| Engineering | 15 | Hosted hooks, build instructions, automated tests and limitations. Free hosting may sleep. |
| Bonus | +30 | Demonstrate a working live bonus. Native scripts and serviceability can be demonstrated. No live voice claim. |

The official total is 100 base points plus one bonus category. The previous internal percentage counted deliverables equally and should not be interpreted as a score.

### Dashboard definitions

Contacted means a simulated chat was opened. Resolved means the carrier verified a non-opt-out shipment decision, including a return. Median resolution measures the interval from the failed attempt to the first such check, using opening time if the attempt is missing. A conflict disqualifies that operation. The recovery proxy excludes returns. Rescued percentage counts delivered shipments with verified recovery over all opened shipments, only when delivery outcomes cover the cohort. An unanswered case or a STOP alone does not establish resolution.

### Walkthrough rehearsal

If the ops head reports a wrong reschedule, acknowledge the customer impact and claim the case to hold additional automation. Check the latest customer confirmation, the dispatch attempts and the carrier timeline before attempting any correction. Distinguish an incorrect confirmed slot from an ambiguous write response. If an action is in flight, check the carrier first. Reconfirm the correct slot and coordinate any reversal with operations. Verify the resulting booking, update the customer where permitted and preserve the incident as a regression test.

Explain why the pilot prioritizes confirmed shipment recovery over open-ended automation. In week one measure the fraction opened within 30 minutes, reply rate, verified resolution latency, duplicate bookings, unwanted contacts after STOP and cost. Track later delivery and RTO by brand and attempt in comparable mature cohorts.

## M13 carrier recovery checks, 24 December 2026

A crash during the fourth dispatch or a lost final acknowledgement leaves the operation on hold. The tenant worker can read the shipment again within the existing four-observation budget. It cannot issue a fifth write. Recovery requires an active tenant credential and a running worker. After the budget runs out, inconclusive cases need operator review.

The latest matching carrier event cannot verify a change if it names another operation or failure. A new delivery failure also invalidates an earlier keyed receipt for recovery purposes. Where the sandbox omits identifiers, matching timeline and shipment fields establish the observed effect only. They cannot prove who caused it or whether the parcel was delivered.

Local regression tests use PostgreSQL and a synthetic HTTP carrier. Run `./scripts/local go test -race -run 'TestFinalAttemptReadOnlyRecovery|TestReceiptIdentityBeforeStateFallback|TestSupersededReceipt' ./internal/recovery ./internal/tms`. These checks do not demonstrate deployed behavior.
