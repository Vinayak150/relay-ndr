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
