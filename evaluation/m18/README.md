# M18 multilingual follow-up audit

Baseline bbd107d. The same cmd/context17 binary source evaluated each candidate with a deterministic opening, customer reply, confirmation and duplicate/suppression checks. The opening is reused. Novelty means a normalized new follow-up, not independence of all turns or scenarios. The scorer checks decision, language, date, window, revision and safety outcomes, not carrier delivery.

## Data and independence

Qwen 27B generated two messages per language per goal in the first batch. GPT-OSS 20B reviewed shuffled text and prior slot without expected labels. The second batch reversed roles with one reply per language per goal. Both used local Ollama, with Qwen thinking off and GPT-OSS low. Assignment labels were hashed before generation. Votes and generated cases are frozen separately. No disagreement was relabelled. Fresh counts exclude normalized duplicates from the pilot, previous evaluation corpora, new contrastive supports and earlier rows. Agreement is a separate slice of the fresh rows. Reviewers judged intent, not language. They can share mistakes. Neither set is human-validated.

| Set | Fresh baseline | Fresh blind | Fresh replay | Agreed baseline | Agreed blind | Agreed replay |
|---|---:|---:|---:|---:|---:|---:|
| Initial | 74/117 | 84/117 | 107/117 | 53/92 | 63/92 | 86/92 |
| Transfer | 46/64 | 46/64 | 50/64 | 46/62 | 46/62 | 50/62 |

The transfer candidate incorporated fixes from the initial batch. First passes are successive snapshots. Replay incorporates feedback and must not be presented as blind. All 192 rows are retained. The first passes flagged four missed opt-outs and nine incorrect time outcomes. Replay had zero flags under this scorer. A clarification is still a miss when an action was expected. Some transfer prompts refer to today despite a label for tomorrow, or ask for tomorrow when it is already pending. Explicitly reconfirming a changed date or window is safer than copying stale details. The historical M16.1 final fixture still has 14 flags.

## Architecture and comparison

The small in-process classifier uses binary character TF-IDF, a 24-unit tanh hidden layer, quantized input weights, and a temperature-scaled output. Training used 1,577 normalized synthetic examples, including positive and conditional variants, plus a disjoint 139-example older calibration set. Temperature 1.274 reduced calibration negative log likelihood from 0.522 to 0.498. These are fit metrics. No M18 case text was used to train it. The model predicts from the follow-up alone. The policy uses the pending proposal and revision to gate the model. It can ask a targeted question or withhold a proposal. It cannot write, approve, or supersede STOP. The fallback cannot reopen a vetoed revision.

Disabling only predict18 via a local Go overlay while retaining the deterministic rules reduced first-batch blind agreement hits from 63 to 53, and final replay from 86 to 76. Transfer hits were unchanged. Evidence for benefits outside the first batch remains limited.

## Reproduce locally

    go build -o .local/m18-eval ./cmd/context17
    python3 evaluation/m18/score.py .local/m18-eval
    python3 evaluation/m18/score.py .local/m18-eval --transfer
    go test ./internal/chat -run '18$'
    go run ./cmd/eval

The pilot ZIP stays local. The scripts generate.py and transfer.py document generation in fresh scratch directories. train.py requires NumPy, SciPy and scikit-learn. It rebuilds only the compact model and synthetic support list. The scorer requires no model service.
