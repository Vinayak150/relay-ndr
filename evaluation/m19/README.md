# M19 validation

Baseline a953daa. All comparisons use the same local dialogue19 simulator. It exercises customer turns followed by a bare yes and a duplicate yes. There is no TMS, model server or external call in this evaluation. No private text or public data archives belong in Git.

## What the results establish

* The finite-set solver keeps up to six explicit date/slot pairs. Filtering only shrinks the set. A single surviving pair requires a fresh confirmation. Zero choices or ambiguity cannot produce a write. Revision mismatch, expiry (30 minutes or an expired window), STOP and takeover invalidate options. A separate truth table tests all 64 subsets against 22 × 22 constraint pairs (30,976 checks).
* The constructed multilingual suite covers 672 two-turn scripts in English, Hindi, Tamil and Hinglish. M18 passed 120, initial M19 passed 642 and final M19 passed 672. These templates are regression tests, not independent conversations. All 30 initial misses were the same Tamil ordinal without its referent in classifier input.
* The domain verifier is a local binary logistic regression on TF-IDF character 2–4 grams. It used 33,865 unique MASSIVE training examples and 2,407 prior synthetic delivery messages. A positive margin above the fixed cutoff can block an offer, never authorize a shipment. It intentionally abstains on short inputs. A lower cutoff suppressed valid delivery requests in existing tests and was rejected.
* Public negative controls test whether unrelated prompts lead to proposals or actions. MASSIVE test (8,922) flags fell from 115 to 10. Selected ABCD test (103) fell from 1 to 0. These results informed development. The previously untouched dev splits were run after freezing the model and rules. MASSIVE dev flags fell from 95 to 15 in 5,808 retained examples (6 English, 5 Hindi, 4 Tamil). Selected ABCD dev (112) had zero flags on both builds. An alert is a potential error, not an adjudicated shipment outcome. Opt-outs are also counted as alerts. No real writes occurred.
* These sources have no Relay-specific ground truth for correct redelivery, consent, serviceability or write-back. There is no verified human-reviewed NDR accuracy estimate. Existing sample and synthetic suites used for training are regression checks only.

## Public data and attribution

MASSIVE 1.1, FitzGerald et al., Amazon, https://huggingface.co/datasets/AmazonScience/massive and https://arxiv.org/abs/2204.08582. Creative Commons Attribution 4.0, https://creativecommons.org/licenses/by/4.0/. English, Hindi and Tamil training utterances were normalized, deduplicated, converted to character features and used to derive internal/chat/domain19.json. No original annotations were edited. The external check assumes a general assistant request in isolation is insufficient delivery authorization. Dev deduplication excludes normalized matches to earlier TSV and NDJSON examples and the same locale's MASSIVE training/test splits and previously processed rows. This is not a claim of semantic novelty.

ABCD, Chen et al., ASAPP Research, MIT, https://github.com/asappresearch/abcd. Only delexicalized customer turns from shipping status, cost, missing shipment and order delivery time/date or payment method status groups are replayed. Agent turns are omitted. A yes is simulated, not a human annotation. Neither corpus is redistributed.

## Local reproduction

Save these archives in .local/m19/public/ under the indicated filenames. The runner checks both SHA-256 digests.

* massive.gz — https://amazon-massive-nlu-dataset.s3.amazonaws.com/amazon-massive-dataset-1.1.tar.gz
* abcd.gz — https://raw.githubusercontent.com/asappresearch/abcd/master/data/abcd_v1.1.json.gz

Run from the project root.

    go build -o .local/m19-eval ./cmd/dialogue19
    python3 evaluation/m19/score.py .local/m19-eval
    python3 evaluation/m19/external.py .local/m19-eval
    python3 evaluation/m19/external.py .local/m19-eval --holdout
    go test ./internal/chat -run '19$'

Training is optional. The project Python environment with numpy and scikit-learn can run evaluation/m19/train.py. The model is embedded at build time.
