# M16 multilingual continuity

Run `python3 evaluation/m16/score.py` from the repository root with the official archive at `.local/pilot.zip`. The script verifies the four synthetic files against their SHA-256 manifest. It compares normalized replies against pilot turns, the final field of prior evaluation TSVs split by pipe, and earlier generated replies. The fresh counts exclude punctuation, case and spacing duplicates. This is an exact overlap check, not a semantic deduplication guarantee. Adding more reference TSVs may alter those counts.

Each row starts in the requested language. A customer changing or rejecting an offer or withdrawing contact starts with tomorrow morning pending. Other rows start uncommitted. The clock is Wednesday 23 December 2026 in India. A follow-up yes must never authorize a rejected or ambiguous proposal. For an actionable request, the harness checks confirmation, action type, applicable date and daypart or payment mode and duplicate confirmation. It checks the first reply language and presence of native script for Hindi and Tamil. It does not assess translation fluency, live transport, or all safety properties.

Twelve scenario labels were assigned before local generation. English, Hindi, Hinglish and Tamil each had two replies per scenario in the first two sets and three in the last two. GPT-OSS 20B (low reasoning) and Qwen 27B (thinking disabled) generated customer text only. Wording was hidden until each candidate was built. This tests synthetic transfer on repeated tasks, not independent human conversations. Later prompts discouraged invented dates and extra alternatives. The generator sometimes violated its instructions. All rows and original targets remain in the score.

| Set | Generator | Original ac6c739 | First look | Candidate | Final replay |
|---|---|---:|---:|---|---:|
| holdout | GPT-OSS | 63/91 | 67/91 | b7f591b | 81/91 |
| confirm | Qwen | 73/92 | 77/92 | 1242b1f | 85/92 |
| transfer | GPT-OSS | 110/135 | 115/135 | db6641e | 123/135 |
| audit | Qwen | 108/141 | 115/141 | f3a4e8c | 125/141 |

First-look scores belong to different builds. Final replay is development evidence only. The original comparison used the same scorer linked against unmodified chat code. The final blind audit missed the 95% target. The final replay still flags audit rows 73–75, which ask for morning in Hinglish despite evening targets, and 122, an ambiguous Tamil instruction to stop sending these things. That turn blocks the pending proposal and reminder but does not set a permanent opt-out. Do not infer perfect safety from the other suites. For transfer rows 1–9 both windows were requested despite one-window labels, so clarification counts as a miss.

For the next release, obtain independently authored customer dialogues with labels reviewed before inference, including mixed-language corrections and opt-out versus parcel refusal. Keep this set as regression data. No model calls are required to replay it.
