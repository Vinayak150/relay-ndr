# Relay release checks · 25 December 2026

Start with the [reviewer desk](https://relay-ndr.onrender.com/review). Expand the 90-second guide and select a case. The demo runs in the tab. Use [customer chat](https://relay-ndr.onrender.com/chat) with a fresh official sandbox shipment and its matching tenant key for a real sandbox write. A cold start can delay the first page. Reconnecting requests fresh state without resending a customer instruction.

## What changed

A date in a weather question can look like a reschedule. The new check uses annotated weather and road-condition arguments from the [M27 training split](../evaluation/m27/README.md), excludes date tokens and delivery training words, and checks whether a new date can inherit an earlier window. It can veto a proposed action. It cannot authorize one. English and romanized Hindi are the source languages for this addition. Short answers, unfamiliar spelling and mixed tasks remain difficult. Rebuild the vocabulary with python evaluation/m29/support.py using the M27 training prerequisites.

## Results and limitations

| Local check | Result |
| --- | --- |
| Official 300, fixed clock and simulated PIN | 300/300 |
| M19 regressions | 672/672 |
| Unrelated English and Hinglish queries, 1,968 per context | 10 to 0 flags standalone and 18 to 0 with a pending offer |
| M28 corrections and transfer | 45/48 and 27/48, unchanged |
| M21 transfer and strict challenge | 47/48 and 67/80 |
| M26 challenge | 24/48 |
| Voice | Isolated Asterisk receiver verified 9.89 s English, 11.34 s Hindi and 10.95 s Tamil |

These sets informed development. No independent 95% claim. The separate strict challenge still flags two requests explicitly asking to move the delivery to afternoon where the expected label was hold. One older synthetic Hindi request was labelled STOP despite no explicit opt-out. All original labels and failures remain. Obtain independent adjudication before any real rollout. A local SIP test and hosted audio playback do not establish public phone delivery.

## Reproduce

Use a disposable database as described in the README. Run go test -race -count=1 ./... and go vet ./... with RELAY_DB configured. The stricter diagnostic runs separately with go test -run '^$' -bench Blind21 -benchtime=1x ./internal/evalapi. For the browser checks, run each of scripts/check-entry.py, scripts/check-review.py, scripts/check-tour.py and scripts/check-desk-sync.py with Python Playwright, Chrome and the server base URL. Use the synthetic demo and an isolated test tenant only.

## Explaining a wrong reschedule

First stop further automated contact for the case. Check the last confirmed revision, the dispatch key and the carrier timeline. If the carrier applied a different slot, have an operator confirm the intended window and arrange a correction. If the receipt is missing, reconcile the original attempt before considering a retry. Record the cause and replay it as a regression. In week one, review incorrect actions and opt-outs daily by language, compare reattempt success and RTO against a matched cohort, and report unresolved cases separately. A receipt alone does not prove delivery.
