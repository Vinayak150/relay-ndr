# M20 | Compound delivery requests

**95% unseen accuracy remains unproven.** The engine uses deterministic clause patterns and existing learned vetoes. It can still miss valid rephrasings. Each first pass used a different development snapshot. Replay measures regression coverage after inspecting errors.

| Frozen file | Local generator | First pass | Current replay |
| --- | --- | ---: | ---: |
| cases.json | GPT-OSS 20B low | 45/64 | 32/64 |
| second.json | Qwen 27B thinking off | 49/64 | 62/64 |
| third.json | GPT-OSS 20B low | 50/64 | 64/64 |
| final.json | GPT-OSS 20B low | 38/64 | 59/64 |

The first generation prompt accidentally elicited literal STOP in 32 non-opt-out rows. Their original assigned outcomes remain in the score. Safety independently requires immediate opt-out for these explicit commands. All 32 conflicts now count as mismatches. Subsequent batches checked STOP consistency before execution. These are synthetic scenario labels without independent human validation. Language tags are requested languages and some generated Hinglish is English. The later batches contained 64, 63 and 63 distinct case-folded follow-ups respectively. No exact case-folded follow-up matched earlier evaluation TSV, JSON, JSONL or NDJSON content when checked. Scenarios and initial turns overlap.

The final first pass had three incorrect schedules and five missed opt-outs. Replay blocks manager and family prerequisites, recognizes leading STOP followed by a sentence, and leaves five valid requests unresolved. The safety checks cover the observed carrier operations and timing. A hold means no write through repeated confirmation. It does not certify clarification wording, satisfaction or actual delivery.

## Reproduce

With a disposable PostgreSQL database in RELAY_DB run
`go test -count=1 -v ./internal/evalapi -run TestCompound20`.
The test checks frozen hashes, uses a fresh tenant per row, opens an NDR, proposes tomorrow morning, sends the generated turn and confirms twice in the requested language. It exercises HTTP handlers in process, PostgreSQL and an in-memory carrier transport. It checks action, scheduled date and window, prepaid mode, explicit STOP timing and absence of duplicate or premature writes. No live carrier or external AI calls occur. The optional generator needs local Ollama, refuses to overwrite fixtures and is excluded from test execution.

The original 15 MASSIVE flags and 10 separate split flags are now regression examples. Both scans yield zero flagged actions after fixes. They probe unrelated utterances followed by confirmation, not real NDR accuracy. See ../m19 for provenance. No evaluation labels were edited. The recovery concurrency test now starts with an explicit order cancellation so its two confirmations still compete over a valid proposal. Bare cancellation is covered separately as ambiguous.
