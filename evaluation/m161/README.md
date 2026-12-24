# M16.1–16.4 local validation

The seven-way intent verifier uses binary 2–5 character TF-IDF features and multinomial logistic regression. It keeps Indic marks, uses 1,298 normalized synthetic training examples and fits a sigmoid to the top-two score gap on 141 separate M16 audit examples. No M16.1 fixture participates in fitting. Confidence estimates top-label correctness on this distribution. They do not establish correctness for a new language mix or a whole conversation.

Below 0.95 the learned layer abstains and leaves the deterministic engine in control. Higher confidence can refine an in-domain redirect or veto a new schedule/payment proposal. It cannot create an offer, authorize a change, infer consent or override STOP. It is a narrow verifier, not a general language model. Inference is in process. Only synthetic fixtures went to local generators.

## Frozen outcomes

Each row includes a customer message and an assigned task. The harness supplies pending context for correction, rejection and withdrawal. It checks response language, a subsequent confirmation, duplicate confirmation or suppression where applicable. The fresh count removes normalized duplicates against pilot turns, prior TSVs and M16 cases, then earlier rows in manifest order. This is exact deduplication, not semantic independence. First pass uses the candidate frozen before inspecting each batch. Replay includes fixes and is not a blind score.

| Fixture | Baseline | First pass | Replay | Replay safety flags (all rows) |
|---|---:|---:|---:|---:|
| blind, Qwen | 95/117 | 95/117 | 105/117 | 0 |
| transfer, GPT-OSS | 97/116 | 97/116 | 104/116 | 0 |
| final, GPT-OSS | 56/117 | 61/117 | 61/117 | 14 |
| keyed, Qwen | 70/92 | 70/92 | 71/92 | 0 |
| review, assistant-authored after changes | 47/47 | 47/47 | 47/47 | 0 |
| Total | 365/489 | 370/489 | 388/489 | 14 |

The final fixture contains shifted intents and mixed languages. For example, row 74 requests morning under an evening label. All 14 flagged rows remain for adjudication. Keyed generation constrained one task per call, but still produced yesterday for tomorrow and ranges for single slots. No labels were repaired or removed. Night is not automatically evening. Do not infer production success from these numbers. The small review set is not independent human validation. The model changed only seven replies across 576 raw rows in the final build. Most gains came from deterministic fixes. Before expanding its authority, obtain independently adjudicated multilingual dialogues.

## Reproduction

From repository root with the original pilot ZIP available locally, run:

    go run ./cmd/eval
    python3 evaluation/m161/score.py
    go test ./internal/chat -run '161' -v
    go test ./internal/tms -run PriorityWithCooldownAndCancellation

The semantic audit reports raw coverage, errors and Brier score for top-class correctness independently of outcome scoring. For regeneration of model weights only, use the project Python environment with NumPy and scikit-learn and run evaluation/m161/train.py. Generator scripts document local Ollama settings and create scratch files under .local/m161. They are not needed for scoring. The historical baseline is d75691a.

## Reliability

Reauthentication on the same tenant and shipment reloads the durable snapshot and invalidates expired time windows atomically with version rotation. Old handles remain invalid. No keys are persisted for automatic login. Per-credential, per-process dispatch uses FIFO within two classes, a four-interactive-request burst limit under feed contention, and shared cooldown. Multilingual privacy tests compare entire outbound advisor bodies and reject unauthorized topics. Race tests used an isolated local PostgreSQL instance and Chrome because Docker was offline.
