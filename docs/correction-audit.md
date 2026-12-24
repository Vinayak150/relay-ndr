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
