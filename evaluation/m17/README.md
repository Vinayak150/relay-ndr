# Contextual follow-up evaluation

M17 binds follow-ups to the pending action, revision, slot and date. The relative-time parser only proposes supported changes, checks delivery constraints and requires a new confirmation. Out-of-range adjacent slots do not wrap across days. The learned route asks targeted questions for unresolved text or vetoes uncertain new offers. It cannot issue a write.

The local encoder uses 60 synthetic supports in four states, embedded offline with qwen3-embedding:0.6b. SVD reduces 1,024 dimensions to 96. Ridge heads map the state-conditioned vectors to suggested topics and destinations. Go approximates new vectors by character-kernel interpolation over the support bank. This is not a live transformer. Similarity thresholds are heuristics, not calibrated probabilities. The previous calibrated verifier still runs. No history or customer text goes to Ollama.

## Frozen comparisons

Each batch uses the same 12 goals in four languages with two pending offers per reply. The assignment hash was fixed before generation. The reviewer received only text, language and pending slot. The first review included language validation. Later reviews shuffled rows and assessed meaning only. Exact normalized matches to the pilot, older fixtures, embedding supports and earlier batches are excluded from fresh totals. Paired examples are correlated. Agreement means both context labels matched the separate model's votes. This is a proxy, not independent human validation. All disagreements remain in the raw fixture.

| Batch | Fresh M16 | First M17 | Replay | Agreed M16 | Agreed first M17 | Agreed replay |
|---|---:|---:|---:|---:|---:|---:|
| GPT-OSS generated, Qwen reviewed | 58/96 | 58/96 | 94/96 | 42/62 | 42/62 | 62/62 |
| Qwen generated, GPT-OSS reviewed | 52/92 | 56/92 | 84/92 | 40/76 | 44/76 | 70/76 |
| Assistant-authored, GPT-OSS reviewed | 60/90 | 90/90 | 90/90 | 46/66 | 66/66 | 66/66 |

The third batch uses short familiar constructions and was written with knowledge of the implementation. First-pass scores reflect successive development snapshots, not one untouched holdout. Neither they nor the tuned replay establish 95% generalization. The two generator-written batches together scored 86/138 on agreed first passes. The final build passed 278/288 raw rows with zero harness safety flags. Residual misses include hourly changes outside the slot contract and conservative clarifications. No labels changed. The separate M16.1 regression set retains 14 flags on a known misaligned fixture.

A Go overlay skipping only the contextual verifier produced identical final aggregate results on these three batches. Improvements came primarily from explicit state handling. TestEmbeddingRoutesOnlyQuestions17 documents additional examples where the embedding route changes a redirect to a clarification without retaining consent. Do not infer an accuracy improvement from embeddings alone.

## Replay from project root

    go build -o .local/context17 ./cmd/context17
    python3 evaluation/m17/score.py .local/context17
    python3 evaluation/m17/score.py .local/context17 --second
    python3 evaluation/m17/score.py .local/context17 --third
    go test ./internal/chat -run '17$'

Scoring requires the local pilot ZIP for duplicate checking. The fixtures and votes are hash checked. Generation scripts document the synthetic generators, write only scratch outputs under .local/m17 and require empty output paths. Training uses the project Python environment and local Ollama. Baseline a2b5204 was built with the same scorer before the engine changed.
