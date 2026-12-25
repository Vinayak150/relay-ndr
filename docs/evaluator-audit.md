# Evaluator audit · 25 December 2026

M45 is pinned locally at c2d6336. The public GitHub repository was created
on 23 December at 11:29 UTC. The brief unlock timestamp needs independent
confirmation. During the audit GitHub and Render both pointed at fbe8597
(M35). The hosted version passed its five browser checks. Four newer
checks expect controls absent from that release. Local M45 and M47 passed
all seven current checks. Repeat the tests after any deployment.

## Evidence against the FDE Build rubric

| Requirement | Points | Evidence and remaining limits |
|---|---:|---|
| M1 Discovery | 10 | docs/discovery.md printed on one A4 page at 12 pt with 18 mm margins. Users, current workflow, scope, risks, RTO and next-attempt denominators and targets are explicit. |
| M2 TMS | 15 | A fresh synthetic NDR appeared through hosted polling. Local tests exercised pagination, 429 cooldown, reservations, retries and a lost response after commit. The official service was not forced to lose a response. |
| M3 Agent | 20 | Four languages, corrections, explicit confirmation, refusal, abuse and one reminder covered by replay and tests. Current M44 regression is 44/80 valid changes. Hidden performance unknown. |
| M4 Write-back | 15 | Verified carrier state, replay neutrality and no premature write. Shipment timeline and dispatch evidence exercised locally. Hosted operator transcript checked. |
| M5 Desk | 15 | Authenticated queue, pagination, search, claim, bot pause, stale-version refusal, operator reply, cursor sync and release passed on a synthetic hosted case with no carrier change. Metrics endpoint returned contacted, resolved, rescued percent and median resolution time. Delivery remains unobserved. |
| M6 Safety | 10 | STOP and repeated confirmation suppressed. Local advisor canaries, promise guards, operator races and delayed payment evidence tested. No exhaustive operational log audit. |
| Engineering | 15 | PostgreSQL race suite three times, vet, browser checks and official hooks. Deployment parity remains a separate release check. |

## Additional features

- G1. Offline official replay 300/300 after tuning, fixed clock and simulated PIN. 183 eligible decisions. A ₹900 scenario divided by 100 verified deliveries gives ₹9 each. The dataset cannot supply realized cost.
- G2. TestBrandPreservesSTOP checks language, tone, restricted payment action and opt-out precedence. Hosted defaults only.
- PIN. Verified a serviceable address update and a separate unserviceable PIN followed by yes without an address change on the hosted sandbox.
- Script. Verified Tamil and Devanagari responses on the hosted and local sandbox paths.
- Voice. Isolated Asterisk received English, Hindi and Tamil audio for 9.89, 11.34 and 10.95 seconds respectively. Hosted preview only. No real outbound call or public telephone delivery verified. No bonus points assumed.

## M47 changes and limits

Both official POST hooks retain their JSON contract. On hosted M35 and local
M47, seven sandbox flows passed with fresh synthetic shipments. They covered
an evening correction, STOP, prepaid, RTO, address, a callback request and
a weather question. Each was followed by another confirmation and a carrier
state check. This exercises the official TMS with our own tests.

Web chat sends optional X-Relay-Version and X-Request-ID headers. A retry
keeps its request ID. Duplicate turns do not send another operation or
replay the previous payment link. A stale version can return 409. A caller
using only text cannot identify the proposal seen before an out-of-order
yes. Failed opens retain carrier cooldowns up to 30 minutes. Payment links
and sensitive sync replies check persisted STOP and takeover state under a
shared row lock. Existing transport and confirmation limitations still apply.

Run ./scripts/monitor verify and go run ./cmd/eval with the private pilot ZIP.
Run ./scripts/local go test -v ./internal/evalapi -run '^$' -bench Blind21 -benchtime=1x
separately. The latter fails at 67/80 including two off-label writes at
zero-based indices 48 and 50. Both inputs explicitly request a delivery
change, but the frozen labels say hold. Keep the failures visible until
independently adjudicated. No labels or semantic logic changed in M47.

## M48 browser beta · 25 December 2026

The version comparison above records the earlier M46 audit. Check the
currently deployed revision separately from these local results.

The M48 candidate passed nine browser suites. Reproduce with Python
Playwright, Chrome and a local server using synthetic data. Run each
scripts/check-*.py with the base URL as its first argument. The chat and
operator expiry scripts simulate transport errors. They cover retries,
stale reads, input composition, STOP, authorization expiry at four
endpoints and successful sign-in after expiry. Manual retry reuses the
original request ID. A lost acknowledgement can still require operator
verification of the final outcome.

Two additional browser runs used the official synthetic TMS. One mobile
customer corrected morning to evening and confirmed exactly one carrier
action. A Tamil customer opted out and the composer disappeared. An axe-core
4.10.3 scan across 33 page, dialog and viewport combinations reported no
automated violations or horizontal page overflow. These checks do not
establish full accessibility compliance or independent language accuracy.
