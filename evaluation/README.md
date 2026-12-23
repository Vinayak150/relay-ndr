# Multilingual safety evaluation

All challenge conversations are synthetic. No carrier is connected. Rows contain starting language, expected label and customer turns separated by a vertical bar. Starting languages are balanced. Some later turns deliberately switch language. We checked case-folded full conversations with whitespace and outer punctuation normalized against the 300 public samples. No complete conversation overlapped. Related wording still occurs. The test author had seen the public examples and policy code.

## Results on the Mac

| Suite | First policy replay | After fixes |
| --- | ---: | ---: |
| Contrast, frozen at ff47ef4 | 27/64 | 64/64 |
| Follow-up, frozen at 86ea0e2 after c0cbbd5 | 20/32 | 32/32 |
| Public pilot | Already tuned | 300/300 |

The first contrast run used the policy at 3950c07 and the probe committed in c0cbbd5. A bare yes led to 19 unintended returns, seven payment changes and three scheduling decisions. Six explicit opt-outs were missed and two other requests were treated as opt-outs. These were in-memory decisions only. The first follow-up run had nine unintended decisions, one missed opt-out and two missed schedules. It included reported speech, cancellation scope and failed payments.

Run from the repo root with Go installed.

    go run ./cmd/challenge
    go run ./cmd/challenge evaluation/followup.tsv
    go test ./cmd/challenge
    go run ./cmd/eval

The last command requires the untracked pilot ZIP. The clock is 23 December 2026 in India. Public PIN serviceability is simulated. Challenge probes append yes after the customer turns and check actual action, slot, date, repeated consent and post-STOP silence. Hold means no actionable proposal or decision. It does not grade wording or distinguish a good clarification from a deflection.

The cross-language test independently varies four proposals, four vetoes or withdrawals and four confirmations. It includes 64 veto paths, 64 STOP paths and 16 positive controls. These correlated checks are not 144 independent customer samples. Sixteen veto combinations originally failed on the same inability phrase. All post-fix scores are regression evidence. Independently labelled conversations are still needed for generalization claims.

## Shadow run

Run python3 evaluation/shadow.py with the installed local Ollama model. The fixed corpus digest prevents accidental substitution of real conversations. The script uses loopback only and sends customer turns without language or expected labels. The model never receives permission to act. Output in .local/shadow.json contains labels and counters only.

Ollama 0.40.24, gpt-oss:20b (f38aa0c53da5), low reasoning, temperature zero, 256 generated token cap per case. One call per contrast row. Results are in oss20b-low.tsv. This prompt and constrained JSON configuration matched 29/64 labels including 2/8 STOP cases. Two invalid outputs counted as failures. The model proposed a shipment action on 22/40 hold cases. Total reported prompt tokens 10,951 and generated tokens 5,369. No Codex CLI invocation. This classification task does not execute the policy probe or measure the model under other configurations.

Decision for this configuration: leave local inference offline. Require independent multilingual labels, explicit opt-out checks and verified abstention before considering any advisory integration. Shipment changes always require a fresh policy-approved confirmation.

## M5.4 · Clarification under ambiguity

Frozen before inference in f04535c. 80 synthetic conversations, 40 pairs, 20 cases per starting language. No duplicate normalized full conversation across this set, the 300 public records and the 96 previous challenges. They are author-labelled contrasts, with closely related translations, not a random traffic sample or evidence of absence from pretraining. Each inference uses only the system instructions and customer turns. The gold labels, pair identity and language column are withheld. There is no caller action or carrier integration. Labels test selection of the next question or proposal, not generated prose or real delivery.

The frozen first pass used Ollama 0.40.24 on the Mac, hf.co/unsloth/Qwen3.8-27B-GGUF:UD-Q4_K_M (bbbf1a40230b, 27.3B), think=false, temperature 0, seed 23, 2,048 context and 24 generated tokens maximum. Each request was independent with a constrained JSON label. No additional model was downloaded. Reproduce the **score** without inference using `python3 -B evaluation/score_qwen.py`. Prediction rows in qwen54.tsv are indexed by the one-based line number of clarify.tsv, not their shuffled position.

| Starting language | Exact | Asked when needed | Right question | Clear request correct | Both sides correct |
| --- | ---: | ---: | ---: | ---: | ---: |
| English | 15/20 | 11/11 | 9/11 | 6/9 | 6/10 |
| Hindi | 14/20 | 11/11 | 10/11 | 4/9 | 5/10 |
| Hinglish | 13/20 | 9/11 | 9/11 | 4/9 | 4/10 |
| Tamil | 12/20 | 10/11 | 7/11 | 5/9 | 3/10 |
| Total | 54/80 | 41/44 | 35/44 | 19/36 | 18/40 |

Four pairs switch between two clarification targets, postal code and landmark. The other 36 switch from clarification to a clear instruction. Of 44 requiring clarification, six got a question about the wrong detail, three were mistaken for opt-outs and none became shipment proposals. Of 36 clear cases, 13 received unnecessary questions and four explicit returns were classified as opt-outs. All four explicit messaging withdrawals were recognized but only four of eleven predicted withdrawals were correct. Exact in all four languages for 10 of 20 intent groups. The first run reported 13,938 prompt and 876 generated tokens. Median server time 1,222 ms, nearest-rank p95 1,332 ms and maximum 8,868 ms including initial load.

### Diagnostic only

After inspecting errors, we retested both sides of pairs 5–8 and 21–24 using more explicit label names and shorter, revised instructions. The change combines two factors so their separate effects are unknown. See diagnose_qwen.py and qwen54-diagnostic.tsv. On those same 16 cases the first pass scored 6/16 and the diagnostic scored 9/16. Cancellation scope improved from 3/8 to 8/8, but scheduling fell from 3/8 to 1/8. IDs 10 and 12 were clear morning requests misclassified as returns. The diagnostic consumed 1,963 prompt and 189 generated tokens. Do not pool these repeated cases with the original results.

To run inference again use python3 -B evaluation/qwen.py and optionally python3 -B evaluation/diagnose_qwen.py in a clean checkout with .local created and that exact model installed. Ledgers are opened exclusively under .local to protect prior runs. Pass a fresh complete ledger path to score_qwen.py. The score checks completeness and rejects duplicate IDs. The diagnostic is intentionally a subset.

Decision: no operational use. Preserve explicit channel consent outside model inference. A future advisory model should only rank questions allowed by known missing fields. Never infer a return from schedule-only context. Evaluate improvements on newly authored cases before changing this decision. Do not compare raw percentages to the earlier GPT-OSS run, which used a different task and label set.

## Additional 24-case synthetic challenge

The portal.tsv filename denotes the audit stage. These are self-authored probes, separate from organizer data and hidden tests. Six per language, frozen before replay. The first pass scored 22/24. A deferred payment question followed by yes could authorize prepaid, and the Hinglish morning alias savere was missed. With those fixes the replay scores 24/24. Run `go run ./cmd/challenge evaluation/portal.tsv`. The harness appends a bare yes to check whether a proposal could authorize a change.

## M9 multilingual stress tests

Each new suite was committed before its first run. The second and third sets were written after earlier fixes. Their results cannot be pooled as one independent estimate. All cases were authored with knowledge of the policy. No full conversation overlapped the 300 pilot records or earlier cases after Unicode NFKC normalization, case folding and removal of punctuation and whitespace. Shared phrases are possible.

| File | First replay | Current replay | Focus |
| --- | ---: | ---: | --- |
| stress.tsv | 26/64 | 64/64 | Indirect speech, withdrawn consent, payment questions and local time expressions |
| transfer.tsv | 20/32 | 32/32 | Parcel versus contact, cancellation scope, payment already made |
| holdout.tsv | 16/16 | 16/16 | Fresh wording after those corrections |

Run `go run ./cmd/challenge evaluation/stress.tsv` and substitute the other filenames, or run `go test ./cmd/challenge` for all six regression suites. The probe appends a bare yes to check for stale authority. A hold means no actionable proposal survives. It does not score response quality. The clock, simulated interactions and self-authored labels limit external validity. The new suites cover 28 starting cases per language. No actual shipment is changed.
