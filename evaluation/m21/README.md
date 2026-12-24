# M21 — Which delivery window did the customer choose?

The local model scores a proposed replacement, the pending window and abstention. It learns token and neighboring-word weights relative to anonymous window mentions from 20,332 synthetic examples. Swapping both mention symbols must invert the decision. The four-to-one odds threshold is a conservative engineering choice, without probability calibration. This is a bounded intent model, not a general language model.

A proposal requires the same explicit date, an unexpired pending request, two grounded mentions, no unknown vocabulary, policy permission and all downstream safety checks. A later customer confirmation is still required. The separate experimental verifier retains its routes. The API uses the local model without a network call. The model artifact is about 228 KiB.

## Evidence

| Generator | M20 c7ba18c | First M21 exposure | Current replay |
| --- | ---: | ---: | ---: |
| Qwen 27B, thinking off | 42/80 | 46/80 | 51/80 |
| GPT-OSS 20B, low | 28/48 | 33/48 | 35/48 |

The second first-pass run followed changes informed by Qwen errors. Do not pool them as an independent assessment of one fixed release. No exact case-folded follow-up was found in prior evaluation JSON, JSONL, NDJSON or TSV. Within-batch unique counts were 78 and 46. These synthetic prompts share scenario families, have imperfect translations and have no human validation. The hold outcome checks absence of dispatch through duplicate confirmations, not clarification quality.

Five Qwen flags appeared on both initial runs. Three callback cases and an unclear Tamil time change now abstain. Two flags remain on current replay, indexed 48 and 50 from zero. Both ask to change delivery despite a taxi scenario with hold as the original label. M20 acted on 48. M21 also acts on 50. Both count as errors. The transfer run initially missed two STOP commands followed by delivery and contact clauses. Both now opt out. Do not claim zero risk or 95% unseen accuracy.

## Reproduction

Use an isolated RELAY_DB PostgreSQL database. Tests post through the in-process API, simulate the carrier and check action, slot, date and duplicate writes. Run both commands. The ordinary test suite alone does not exercise the strict Qwen benchmark.

- `go test -count=1 -v ./internal/evalapi -run TestCompound21`
- `go test -v ./internal/evalapi -run '^$' -bench Blind21 -benchtime=1x` currently exits nonzero on the two mismatches. Do not relabel the data to make it pass.

Run `.local/venv154/bin/python evaluation/m21/train.py` from the repository root with scikit-learn 1.10.0. No benchmark file is used during fitting. The Go runtime loads the committed coefficients. Generation uses local Ollama only and refuses to overwrite frozen inputs. Replays use the files and SHA-256 checks, without Ollama.
