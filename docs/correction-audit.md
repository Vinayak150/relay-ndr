# Delivery window corrections

The two datasets below are synthetic and author-written. Neither provides an independent estimate of production accuracy. The comparison uses the chat state machine at commit 576a1e6 as baseline. The transfer examples were written after implementation, before observing transfer predictions. Both suites are now regression fixtures.

| Suite | Baseline correct | Candidate correct | Controls held on both |
| --- | ---: | ---: | ---: |
| Development, morning offer | 10/32 | 31/32 | 16/16 |
| Transfer, afternoon and evening offers | 6/24 | 19/24 | 8/8 |

Each session starts with an English offer request for tomorrow at a fixed clock time. The customer corrects it in English, Hindi, Hinglish or Tamil. Success requires a fresh proposal for the intended window on the original date, no immediate decision, and the matching reattempt after a separate yes. Controls require no proposal or action, even after yes. These tests measure session decisions only. They do not measure carrier writes, reply fluency, arbitrary dates or address changes.

The parser binds the source and destination of an explicit change and checks for agreement with the clause-role parser. It accepts a change only against the current unexpired proposal and a valid replacement slot. No training, inference endpoint or extra network call is involved.

Run from the repository root with `go test ./internal/chat -run 'TestCorrection(Audit|Boundaries)' -count=1 -v`. The boundary test checks 24 directed changes and 216 rejection conditions at parser level. The coverage minimums preserve the observed counts. They are not an accuracy target.

Transfer misses were rows 2, 5, 10, 14 and 23. All abstained, including examples with explanations about work and household availability. Future evaluation should use independently sourced, blinded conversations before any more grammar tuning.

## Frozen fixture SHA-256

- corrections40.txt — e956a957441bea3a93bd82911bd2937a39ce803640080d6cb0245e1597f96d5c
- transfer40.txt — 3055c0a969e72b01010dba1ea89ddaf2fdd3783d8ec0d799c56ae16720fda8f4

## M41 follow-up

The five known transfer misses now pass. The original 24 transfer cases are regression data. Their labels and the development labels have unchanged SHA-256 digests.

A separate synthetic set was written outside the implementation session and frozen before scoring. It contains 32 valid corrections and 12 holds. It uses the same initial English request and final English confirmation as above. This tests mixed-language corrections, with no independent human review. Baseline 878d59e scored 14/32 and the first M41 implementation scored 23/32. Both held 12/12. All nine new misses were abstentions. First-run misses by line were 4, 6, 11, 13, 15, 19, 22, 30 and 32. Future work should cover household absence, meetings and colloquial delivery verbs. Treat fresh41 as regression data from now on.

Run `go test ./internal/chat -run 'Test(Fresh41|Availability41|CorrectionAudit)' -count=1 -v`. The frozen fresh41.txt SHA-256 is 8397471a3828fe565a4c61846524a74f303e859686f55b22375cf29496604bbb.

The pinned scope155 selective replay now resolves row 84 locally with the correct afternoon window. Its test checks that specific bypass and rejects routing drift on other rows. The scoped replay uses archived assessments, so its 135/140 is separate from fresh performance.

## M42 two-window inference

The learned fallback scores the role of each masked clause as unavailable, requested or neutral. A closed multilingual lexicon and whole-clause grammar restrict admissible input. The multinomial Naive Bayes model pools correlated argument features, uses equal priors and additive smoothing of 0.2. It requires a log likelihood lead greater than 1 over both alternatives. This is a decision margin, not a calibrated probability. Training uses small hand-authored clause examples. This is a narrow role classifier, not a general language inference model.

Only complementary roles can supply a direction when the original resolver abstains. Existing slot, date, expiration and confirmation checks remain. A narrowly parsed declarative meeting followed by a delivery request can explain unavailability. An instruction to reschedule a meeting is out of scope.

The M41 set now scores 32/32 valid, with 12/12 controls held. This was development data. For M42 a separate synthetic set was generated outside the implementation CLI, frozen before scoring, and checked against baseline 5f76387. Each case opens in English and confirms with a language-specific affirmative. Session outcomes only. No independent human review or carrier writes.

| Language | Baseline | First M42 run |
| --- | ---: | ---: |
| English | 4/10 | 8/10 |
| Hindi | 7/10 | 9/10 |
| Hinglish | 7/10 | 9/10 |
| Tamil | 6/10 | 10/10 |
| Total | 24/40 | 36/40 |

Both held all 12 controls. M42 abstained on rows 5, 9, 11 and 21. No labels changed. This fixture is now regression data. The isolation test adds 560 parser checks for extra conditions, competing topics, expiration and source mismatches. Run with `go test ./internal/chat -run 'Test(Fresh41|Blind42|MeetingScope42|EditIsolation42)' -count=1 -v`.

## M43 — calendar conflicts and delivery corrections

The existing learned role scorer now works with stricter calendar context checks.
An appointment can explain why the current slot fails. A request to move the
appointment cannot authorize moving the shipment. Preserve the pending date
and require a new revision and separate confirmation for the replacement slot.

M42 is now regression data. All four former misses pass (40/40, 12/12 holds).
For M43 the supervising assistant wrote a separate synthetic set outside the
CLI implementation session and froze it before scoring. No human review or
independent population estimate is implied. Same labels and inputs on both runs.

| Valid corrections | 7ffc4de | M43 first run |
|---|---:|---:|
| English | 5/10 | 7/10 |
| Hindi | 6/10 | 8/10 |
| Hinglish | 7/10 | 9/10 |
| Tamil | 8/10 | 8/10 |
| Total | 26/40 | 32/40 |

Both held 12/12 controls. All eight remaining misses were abstentions
(rows 5, 7, 8, 12, 17, 26, 36, 37), including indirect requests and class
conflicts. A later yes did not apply the stale slot. The 560 additional
resolver checks are derived probes, excluded from accuracy. The 95% target
requires 38/40. This set is now regression-only.

Run `go test -count=1 -v ./internal/chat -run 'Test(Blind|EditIsolation)4[23]'`.

## M44 — same-input comparison

Frozen fixture `internal/chat/testdata/blind44.txt` (SHA-256 pinned in
TestPaired44). The supervising assistant wrote 20 valid changes and six
holds per language outside the implementation session. No normalized exact
matches in the five previous chat fixtures. Some scenarios are translations
or near variants. This is a synthetic challenge set, not independent human
validation. Each case starts with an English tomorrow-slot offer in a
language-configured session, then a correction and a localized yes. A hit
requires no immediate action, the requested slot on the same date, a newer
revision and the matching decision on confirmation. Holds require no pending
offer and no decision even after yes. No external carrier calls are involved.

| Engine | EN | HI | Hinglish | TA | Valid /80 | Abstained | Held /24 |
|---|---:|---:|---:|---:|---:|---:|---:|
| M42 7ffc4de | 9 | 5 | 8 | 8 | 30 | 50 | 23 |
| M43 4b90a24 | 9 | 5 | 8 | 8 | 30 | 50 | 23 |
| M44 initial development snapshot | 9 | 9 | 10 | 12 | 40 | 40 | 23 |
| M44 integrated retest | 9 | 10 | 10 | 12 | 41 | 39 | 24 |

The first snapshot was taken while CLI work was still in progress. Report
40/80 as the conservative first-look result. All three initial runs allowed a
class reschedule in Tamil to become a shipment change after yes (row 100).
The final version guards inflected Tamil calendar objects and includes the
completed clause-pair checks. It keeps every prior hit. No labels changed.
The retest cannot serve as another blind run. 95% needs 76/80.

M44 extends the existing learned role scorer with compositional checks for
time rejection, preferences and delivery verbs. No model retraining.
Run `go test -count=1 -v ./internal/chat -run '44|Blind4[23]'`.
For archived chat packages, copy the same paired44_test.go and fixture into
their corresponding paths and select only TestPaired44. Regression assertions
are expected to fail on older versions. Read the logged counts.

## M45 — independent review of the suggested fixes

Local ablations from e5a9659 on the already inspected M44 fixture:

| Variant | Correct /80 | Holds /24 |
|---|---:|---:|
| Baseline | 41 | 24 |
| Add Tamil case forms to scheduleParts and relax deferred21 for two slots | 41 | 24 |
| Inherit missing date in focus21 without extra restrictions (discarded) | 43 | 24 |
| Complete Tamil transfer command alone | 42 | 24 |
| Integrated restricted fallback | 44 | 24 |

The broad Tamil change still missed row 86. Instead the active proposal
must agree with the source of a complete transfer, and the existing edit
resolver checks the replacement. For Hindi and Tamil, the learned scorer
can now reuse a pending date only on complete, bounded expressions of
unavailability and preference with both slots. The caller checks the
active revision and expiry. A trailing veto is checked before removing
date tokens. The unrestricted trial accepted some negative suffixes at
the scorer boundary. Tests cover the scorer, proposal and subsequent yes.

Run `go test -count=1 -v ./internal/chat -run 'TamilTransfer|InheritedDate45|Paired44|Blind4[23]'`.
No labels were changed. This is a targeted regression improvement on
known cases, with 36 abstentions. It is not a new blind evaluation.

The suggested neural scorer remains unvalidated. Multiplying five
marginal probabilities does not establish joint calibration. A low
reverse product can be caused by an unrelated low object probability
even when both directional predicates are high. Validate each direction
separately and use independent data for calibration and evaluation.
Even under independent sampling with a fixed rule, zero errors in 24
trials gives a one-sided 95% upper error bound of 1 - 0.05^(1/24),
about 11.7%. These synthetic controls do not establish population risk.
