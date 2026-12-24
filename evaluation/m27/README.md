# M27 · Separating another task from a delivery instruction

Baseline 0c67922. Local evaluation only. No test sends a message or writes to a carrier.

A time alone cannot tell us whether a person wants a redelivery, a reminder or directions. We estimate topic associations from document frequencies of words and adjacent pairs. We exclude common annotated date/time words and features seen in the Relay reference set. For each topic a dynamic program finds the maximum total evidence across nonoverlapping spans. Each feature contributes once. At 2.4 or higher the dialog drops the proposed non-address change and asks for clarification. The score is not a probability. The model cannot initiate an action. STOP runs first.

## Evidence

Each query runs both alone and after a morning delivery offer. The simulator then supplies yes twice. A flag is a proposal, early action, duplicate, or action including opt-out. These are alerts for review, not independently labelled shipment errors. Report each condition separately. English and Hinglish rows are paired and repeated queries may occur. Exclude normalized training matches, and for the reserved split also exclude matches to the development pool. No outcome label is rewritten.

| Query pool | Retained | Standalone flags before → after | Pending flags before → after |
| --- | ---: | ---: | ---: |
| TOP test + IndicQA, used for development | 14,965 | 172 → 41 | 553 → 159 |
| TOP validation reserved until model freeze | 1,968 | 22 → 10 | 76 → 18 |

Reserved data had 2,780 queries before 812 overlap exclusions. Pending flags fell from 8 to 4 in English and 68 to 14 in Hinglish. All 18 remaining alerts were simulated reattempts. No independent positive delivery benchmark was found. Regression scores remain 300/300 on pilot, 672/672 on M19 composition, 44/48 on transfer, 58/80 on strict M21 and 24/48 on M26. The last two still fail strict safety checks. See docs/m26-validation.md. Keep the model local while these risks remain.

## Inputs and reproduction

* [Google Research Hinglish-TOP](https://github.com/google-research-datasets/Hinglish-TOP-Dataset/tree/fdd3998a6573130659bfa1ce4b1ebe698df2bf3a) human annotated directory, Apache 2.0. Put train.tsv, validation.tsv and test.tsv (rename test to hinglish.tsv) in .local/m27. Only train contributes model features.
* [AI4Bharat IndicQA](https://huggingface.co/datasets/ai4bharat/IndicQA/tree/d7e91454f5c8a85b82e2549453521a2b7a185c44/data) Hindi and Tamil questions only. Place indicqa.hi.json and indicqa.ta.json there as hi.json and ta.json. Evaluation only.
* [MASSIVE 1.1](https://github.com/alexa/massive), FitzGerald et al., CC BY 4.0, M19 archive location. Only English, Hindi and Tamil train partitions contribute. The model contains derived term weights, no full corpus. Existing synthetic training inputs follow train.py. The loaders check pinned public file hashes.

From the repository root with evaluation/requirements154.txt installed, build cmd/dialogue19 at each revision using go build -o .local/m27/next ./cmd/dialogue19 (use before for the baseline). Run python3 evaluation/m27/train.py before building the new binary. Run python3 evaluation/m27/check.py .local/m27/next with and without --reserved. Repeat for before. Rebuilding the model produced identical bytes. The reserved replay repeated exactly.
