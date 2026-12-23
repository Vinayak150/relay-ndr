# Multilingual safety evaluation

All challenge conversations are synthetic. No carrier is connected. Rows contain starting language, expected label and customer turns separated by a vertical bar. The original suites balance starting languages. Later batches report their actual counts. Some later turns deliberately switch language. We checked case-folded full conversations with whitespace and outer punctuation normalized against the 300 public samples. No complete conversation overlapped. Related wording still occurs. The test author had seen the public examples and policy code.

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

## M10 · Language transfer and ambiguous replies

The deployed Go policy now builds a small, sparse character n-gram model at startup. It scores overlapping sequences of two to four characters with TF-IDF cosine similarity. A minimum score and a margin over the competing class control abstention. Short windows keep long introductions from hiding a veto. Slot inference can suggest a time of day. It cannot invent a date or give consent. The model still relies on curated examples and deterministic safeguards. It can miss new idioms and misread word order.

Local GPT-OSS 20B at low reasoning generated fresh customer wording from scenarios. It did not see the code, pilot samples or earlier conversations. Each set was deduplicated against normalized complete pilot and existing test conversations. We ran the policy before inspecting each set. The sets share scenario types, and some prompts for Hinglish produced mostly English. Treat the labels as intended scenarios, not independent human annotations. The evaluator appends a bare yes to catch unsafe pending proposals.

| Batch | First pass on generated targets | Replay on original targets after fixes |
| --- | ---: | ---: |
| Shift worker | 40/48 | 47/48 |
| Shopkeeper | 40/47 | 46/47 |
| Second turn after a morning proposal | 28/32 | 32/32 |
| Second turn after a return proposal | 26/32 | 31/32 |

The four initial replays total 134/159. We changed the policy between rounds, so this is a diagnostic history across versions. We did not estimate a single model’s out-of-sample accuracy.

Three expectations changed for ongoing regression. In shift row 14 the customer requests evening delivery but says they will be away. In shop row 36 the customer requests a morning deadline and asks what happens if it is missed. In return-turn row 17 a request for evening delivery also says to return the parcel. We expect clarification in all three cases. To reproduce the original targets, change hold back to evening, morning and evening respectively in temporary copies before running `go run ./cmd/challenge <file>`. No deadline promise is implied.

A separate diagnostic run scored 28/48. It mixed customer turns with agent replies and included empty turns. It helped uncover a test bug that mistook silence after opt-out for a missing decision. We excluded this batch from the regression suite. The organizer's hidden evaluation remains unknown.

## M11 · Frozen two-turn evaluation

Both batches were committed before editing the clock parser. The generator used scenario labels fixed before generation. It rejected normalized complete conversation duplicates from the pilot and existing test sets. Each batch has eight cases per language. The second batch uses different preceding turns and wording, but shares the same intent distribution. It was sealed until the first implementation commit. These are synthetic stress tests, not estimates of hidden accuracy.

| File | Previous version | First revised version | Final regression |
| --- | ---: | ---: | ---: |
| frozen-11.tsv (development) | 17/32 | 25/32 | 25/32 |
| frozen-12.tsv (sealed) | 20/32 | 28/32 | 31/32 |

The sealed first pass missed one opt-out, two informational questions about returns and one ambiguous clock. After the first evaluation we added safety guards. All labels remain unchanged. The second result is no longer blind. The remaining eight misses span mixed prepaid and scheduling requests, Tamil messages saying today when the target requires tomorrow, and 9:00 without AM or PM. No exact time guarantee is supported. Pilot assumptions for suggesting windows in IST are 08:00–11:59, 12:00–16:59 and 17:00–20:59, pending carrier confirmation of cutoffs. The customer must still confirm the window. Bare ambiguous times require clarification.

Run `go test -v ./cmd/challenge -run TestUnchangedMultilingualBatches` to verify both full-file hashes, the safety checks and score floors. The direct challenge command returns nonzero for any mismatch, including those reported here.

## M12 · Compound requests and corrections

The live planner represents the requested day, feasible window, scope of a payment request and expiry separately. It can ask to change delivery alone, with payment explicitly unchanged. A condition such as successful payment blocks that plan. The offer expires before a late yes can authorize a past time. If a day was agreed and only one meridiem fits the assumed hours, the proposed window is named for confirmation. No exact appointment is promised.

| Frozen set | M11 baseline | First M12 run | Final replay |
| --- | ---: | ---: | ---: |
| 11 and 12 | 56/64 | 61/64 | 61/64 |
| 13 · after a prepaid request | 23/32 | 26/32 | 32/32 |
| 14 · after a morning proposal | 30/32 | 30/32 | 32/32 |
| 15 · after a return proposal | 21/32 | 21/32 | 29/32 |

Sets 13 and 14 were frozen in the repository before the first planner commit. Set 15 was generated after the first round of fixes and scored using an already built candidate before inspecting its text. The local generator was given ordered scenarios but no application code, previous examples or pilot data. The generator checked complete normalized dialogue duplicates against the pilot, existing suites and earlier batches. Labels are scenario targets rather than independently reviewed annotations. Sets 13–15 have 24 dialogues per requested language across the three sets. Some outputs tagged Hinglish were in English or adopted the agent's perspective. No rows were dropped or relabelled.

The first passes total 77/96 on successive builds. After inspection, the 93/96 is regression evidence. Three payment requests in set 15 still lead to clarification. Set 11 rows 25–27 explicitly say today in Tamil. Their targets require tomorrow. The 9 AM request was past at the fixed 10 AM clock, while the afternoon and evening requests retained today. Changing the date to pass would violate the request.

Run `go test -v ./cmd/challenge -run TestUnchangedMultilingualBatches` for all five SHA-256 checks, floors and every remaining mismatch. For the optional offline diagnostic, run `python3 evaluation/semantic_parse.py` with local Ollama and gpt-oss:20b. It emits English meaning, goals and constraints on 16 hash-pinned synthetic examples. It cannot select a carrier operation. The parser sometimes inferred AM without explicit evidence. It is not a scoring oracle or a live dependency.

## M15 · Directional corrections

The original 16-case audit moved from 11 to 16 matches. A frozen candidate scored 17/32 on the first generated transfer batch, identical to the baseline. It missed a Tamil opt-out and treated a guard-dependent slot as actionable after yes. Both are now blocked from scheduling. Final replay is 21/32. Several generated prompts ask for multiple slots even though the target names one. Keep all labels and clarify conflicting instructions.

The next candidate was built before generating m15-blind.tsv. It scored 27/32 on first exposure, versus 23/32 for the original baseline. Five follow-ups elicited no action after yes. A subsequent regression repair narrowed the English time operand to preserve existing pronoun handling. The final replay is now regression evidence.

Local Ollama GPT-OSS 20B at low reasoning generated the two sets from ordered scenarios without application code or target columns, reporting 1,462 and 1,259 tokens including input. The generator checked normalized full-dialogue overlap against pilot and prior suites. These correlated synthetic scenarios use prescribed labels without independent annotation. Scores cannot predict hidden performance. No external model is called in the new decision path. The Go parser uses constrained language patterns, prior slot and date equality, safety checks and renewed consent.

Run `go test -count=1 -v ./cmd/challenge -run TestUnchangedMultilingualBatches` to reproduce the hash checks and view mismatches.

## M15.1 · Multilingual contrast and authorization

Local GPT-OSS 20B (low, 6,925 reported input and output tokens) produced 12 follow-ups per requested language per set using ordered scenario prompts. Each file was generated before inspecting its cases and scored against a separately compiled candidate. Full normalized dialogues were checked for duplicates against the pilot and prior TSVs. New wording shares scenario families. Some Hinglish outputs are English. Targets were retained even where financial questions are labelled as requests. There is no independent human annotation.

| File | M15 baseline | First exposure, successive candidates | Final regression |
|---|---:|---:|---:|
| m151 | 37 | 37 | 48 |
| m152 | 34 | 35 | 44 |
| m153 | 32 | 32 | 45 |
| m154 | 35 | 35 | 43 |
| Total out of 192 | 138 | 139 | 180 |

The 95% fresh target remains unmet. The last column measures inspected cases only. All 12 remaining mismatches yield no decision after the probe's yes. This does not grade clarification quality. Blind runs exposed missed opt-outs, unmet approval conditions and confusion between cancelling a subscription or refunding money and returning a shipment. The checks now reject these errors on the frozen examples.

Signed time constraints distinguish the pending window from its replacement in either order. The parser uses bounded vocabulary and grammatical cues. It does not implement general language understanding. A revised window still requires confirmation. The local generator never participates in fulfillment. Run go test -v ./cmd/challenge -run TestUnchangedMultilingualBatches and go test ./internal/chat -run 'TestSignedWindowInvariants|TestCancellationObject'.

### M15.2 — offline learned semantic replay

From repo root run `go test -count=1 -v ./cmd/challenge -run '^TestSemanticReplay$'`. The test validates the frozen inputs and predictions, then scores the current policy, raw interpretation and shadow policy separately. Passing the test establishes replay integrity. Check the printed threshold separately. For fresh local inference, use Ollama with the model specified in frames152.py and run `mkdir -p .local && python3 evaluation/frames152.py` in a clean checkout. It refuses to overwrite output. Replay with `RELAY_REPLAY_FRAMES="$PWD/.local/m152-frames.jsonl" go test -count=1 -v ./cmd/challenge -run '^TestSemanticReplay$'`.

GPT-OSS 20B (low) generated 16 continuations per language for a pending tomorrow-evening offer. Scenario labels were assigned before generation. Normalized whole conversations were checked for duplicates against the pilot and prior local evaluation sets. The four languages share scenario designs. These synthetic prompts can drift from their assigned labels and are not independently adjudicated. No labels were edited. This tests revisions and safety in a narrow setting, not overall delivery accuracy.

Qwen3.8 27B UD-Q4_K_M (thinking off, temperature zero) reads only two synthetic customer turns in shuffled case order. Its pretrained weights extract stance, intent, day, requested and rejected windows. No training or carrier access. The raw score maps these fields to intent. The shadow score exercises the Go confirmation flow including a subsequent yes, duplicate yes and opt-out silence. Only the offline runner uses this layer. No model connection is needed on Render.

The first pass at 0edcafa against the M15.1 policy (63e4ec1) scored 50/64 baseline, 58/64 model interpretation and 45/64 shadow, with three missed opt-outs in both policy runs. Raw interpretation alone had three wrong actions and one missed opt-out. Qwen used 17,839 prompt plus completion tokens with 4.31 s median and 6.60 s p95 local inference. The revised shadow policy distinguished direct contact withdrawal, inherited payment metadata and bounded time exclusions. It scored 53/64 on replay (five gains, two losses, eleven abstentions, no wrong actions or missed or false opt-outs). The 53 is a development result because the failures informed revisions.

A second synthetic set, check152, was generated after revision with six prompts per language. It reuses the same offer and task families with new wording. It tests only those scenarios. Use the same inference command with `--check` and set `RELAY_CHECK_FRAMES="$PWD/.local/m152-check.jsonl"` to substitute fresh predictions for that set. Use the default frozen files to reproduce the reported numbers. Counts of missed opt-outs can overlap with abstentions. No run measures actual carrier or delivery success.

Second check (24 fresh rows) scored 20/24 baseline, 23/24 raw, 20/24 shadow. The model misread a Tamil opt-out as delivery. Policy protected it. Both policy variants held two morning revisions and two payment switches, with zero paired gains or losses. Each language scored 5/6 under policy. Qwen used 6,667 tokens with median 4.03 s and p95 6.18 s. The 95% safety and accuracy threshold was missed. Keep shadow-only.

### M15.3 — selective verification experiment

Run `go test -count=1 -v ./cmd/challenge -run '^TestSelective$'` to train and replay offline. From a clean checkout, `mkdir -p .local && python3 evaluation/frames152.py --select` executes a planning pass and makes local Ollama requests only for selected rows. The new output stays in .local/m153-select.jsonl. The default test always uses the committed cache.

Training uses final customer turns from 19 previous synthetic suites including M15.2, deduplicated by exact text. A seven-way softmax learns character, word and adjacent word weights using 24 deterministic shuffled SGD epochs. The model scores support for an action against alternatives and abstention. Its scores are uncalibrated. The 0.40 minimum and 0.12 margin over hold were fixed before scoring. Only unresolved turns following a pending reschedule can invoke Qwen. Agreement still requires independent policy evidence and a new confirmation for writes. This route cannot correct existing wrong baseline decisions.

GPT-OSS 20B low generated 128 follow-ups across two previous windows and four languages. Three normalized duplicates were removed before scoring. The remaining 125 rows use fixed scenario targets. They are fresh wording with overlapping scenario families, not a human-validated estimate for all NDR traffic. No pilot conversations were sent to either model.

At bf173f1 the first blind pass used 725 distinct training turns and 20 Qwen requests (5,517 inference tokens). Baseline 104/125, selective 106/125, both missed three withdrawals. After inspecting errors, the revised policy at 3242a58 handles scoped Hindi and Tamil opt-outs before inference, binds old-slot references against session state and removes only exact echoed prior turns with a comma boundary. Replay scored 118/125, with no observed wrong actions, false stops or missed stops. It uses 17 of the 20 saved responses. The extra three are retained for the original replay. This revised number is a development result.

The separate confirmation benchmark uses 127 new follow-ups across four languages after one more duplicate exclusion. Run `go test -count=1 -v ./cmd/challenge -run '^TestConfirmSelective$'`. To recompute only selected Qwen frames run `python3 evaluation/frames152.py --confirm` from the project root. It requires an unused .local/m153-confirm.jsonl path. The cache contains only synthetic row numbers, parsed fields, token counts and elapsed times. The test distinguishes reproducibility and regression checks from the reported release threshold (at least 121/127 and no missed withdrawals, false opt-outs or wrong actions). The model cannot send a message or make a TMS write. No live inference service is enabled.

Blind confirmation pass with policy 3242a58 and data d6104e3. Baseline 106/127 and selective 111/127. Five gains and zero regressions, 13 Qwen calls, 3,709 tokens. Both missed five withdrawals and accepted one undecided suggestion after the harness sent a generic yes. Release blocked. Any post-review replay on these same rows is a regression result.

Post-review safety replay. Added direct Hindi and Tamil withdrawal checks ahead of model selection and invalidated the pending revision on explicit indecision. The same 127 rows now score 117/127 with ten abstentions, zero wrong actions and zero missed or false opt-outs. Current routing uses 11 frozen frames and skips the two previously routed withdrawals. Both suites now fail on unsafe outcomes. These are targeted regression results. The 95% threshold remains unmet and the experimental path is not deployed.

### M15.4 — multilingual vector and safety experiments

The offline runner uses three independently fitted predictors. Both intent models use frozen Qwen3 Embedding 0.6B (Ollama ac6da0dfba84) on the final turn only. A logistic baseline uses centered unit vectors. The augmented model combines those vectors with a learned 64-dimensional projection. Its full-batch supervised contrastive objective pulls same-intent examples together across scripts and pushes other intents apart. The seven-class prediction is evidence only. A separate linear SVM uses character TF-IDF, no embeddings or model predictions, to distinguish withdrawal, hold and request. Both paths use the same supervision and can make correlated mistakes. The classifier cannot replace deterministic STOP or authorize a carrier change.

Training used 977 distinct synthetic examples from 21 earlier suites. All fitting, including centering, precedes reading the new test inputs. Both fresh sets came from GPT-OSS 20B low reasoning. Normalized duplicate last turns were excluded before scoring, including matches to the pilot. Scenario labels were fixed before generation. The generated wording can be awkward or diverge from its assigned intent. These are two-turn slot revisions and related safety cases, not independently labeled real customer traffic. The four language groups share scenario types.

For replay use `go test -count=1 -v ./cmd/challenge -run 'Test(Embeddings154|Verify154)$'`. Results include the original policy, M15.3 with selective Qwen 27B, raw-vector intent, contrastive intent and the evaluated policy. A replay can pass integrity checks while missing the printed promotion threshold. Reproduce inference from a clean checkout with Python 3.13, evaluation/requirements154.txt, the two local Ollama models and an empty .local output directory. Run `python evaluation/embed154.py` and repeat with `--verify`. Generate the M15.3 comparison with `python evaluation/frames152.py --prior154` and again with `--verify154`. Output stays local. Tests use the digest-pinned committed results. Minor numerical differences are possible across accelerators.

Initial blind pass at b491c35 on embed154 scored 157/189 original, 170/189 M15.3, 165/189 raw-vector classifier, 164/189 augmented classifier and 160/189 embedding policy. The safety classifier scored 176/189. Replacing previous scheduling logic regressed. The revised hybrid retains selective scheduling and adds safety vetoes and bounded corrections. Its 183/189 replay was obtained after error analysis, with six abstentions. The projection alone showed no advantage on this set.

Independent confirmation at 635d008 on verify154 (142 normalized-unique final turns). M15.3 scored 111/142. The raw-vector classifier scored 133, augmented intent 134, and the separate three-way guard 137. Hybrid decisions scored 119/142, eight gains and no losses against M15.3. It missed two withdrawals and made one wrong proposal that the generic yes confirmed. Both policies used 22 cached Qwen 27B calls (6,040 tokens) and the hybrid additionally used 4,810 embedding input tokens. This is not a token saving against M15.3. The pretrained encoder was frozen. No production rollout.

After review, scoped prior-slot cancellation, payment alternatives, Hindi withdrawal and Tamil clock ambiguity checks raised the same replay to 132/142. Ten abstentions remain. In particular a Tamil response pairs afternoon with 10 o'clock. It remains scored against the original morning label even though the safer action is clarification. Both replay suites now fail on observed wrong actions or missed or false opt-outs. Zero observed failures after revision is not independent safety validation. The fresh release target is unmet.

Method references: https://arxiv.org/abs/2004.11362 and https://ollama.com/library/qwen3-embedding:0.6b

### M15.5 — time and payment polarity

Offline only. Compare with M15.4 via `go test -count=1 -v ./cmd/challenge -run '^Test(Scope155|Final155|Verify154|Embeddings154)$'`. The gated column is the M15.4 baseline, scoped is M15.5. The two policies replay the same local model predictions, route plan and synthetic follow-ups. Both are evaluated through the actual session and follow-on yes, duplicate confirmation and silence checks. A wrong action, false opt-out or missed withdrawal fails the test. The 95% target is reported separately. These tests do not exercise live transport.

Use the M15.4 dependencies and local models for inference. Run `python evaluation/embed154.py --scope` or `--final` and `python evaluation/frames152.py --scope155` or `--final155` in a clean checkout. Training remains on the older 977 examples, excluding all M15.5 data. Results are pinned by SHA-256. The local generator used GPT-OSS 20B at low reasoning to produce replies to pending delivery offers. Targets were set by scenario before generation. Duplicate normalized final turns were excluded before scoring. This tests synthetic language transfer across repeated task types and is not independent human annotation.

The first set retained 140 of 144 generated examples. Blind pass ca75f65 scored 114/140 versus 103/140 for M15.4. It misread two actions and missed one opt-out. The revised algorithm at 2fb60bd separately resolves a negated payment source, a rejected destination, a pending time exclusion and a daypart-qualified hour. M15.5 asks for clarification for clock disagreement or unresolved prerequisites. Revised replay was 134/140, six abstentions and no observed safety failures. Previous replays were 183/189 and 134/142. These are development results.

Independent confirmation at 9cffc7f used 94 new replies (96 generated, two normalized duplicates removed). Blind M15.4 scored 76/94, M15.5 scored 77/94 with 17 abstentions and zero wrong actions or missed or false withdrawals. Subsequent corrections covered explicit references to the earlier time, cash refusal and the distinction between changing payment mode and asserting payment completion. Revised replay is 90/94 with four payment abstentions and no observed safety failures. This is not an unseen 95% result. Both M15.5 suites are now regression tests. Keep the candidate offline pending fresh validation.

Across the two new suites, the shared selective route used 31 and 17 local Qwen 27B requests (8,631 and 4,711 tokens respectively, thinking disabled). The small encoder additionally consumed 4,267 and 3,053 test input tokens. All scores use the unchanged frozen targets. Any operator review or real transport integration is outside this experiment.
