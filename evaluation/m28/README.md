# M28 correction audit

Local evaluation only. The 95% target remains unmet.

Both files contain synthetic replies generated locally by gpt-oss:20b with low reasoning. We assigned outcomes to scenarios before generation, then froze the JSON before viewing replies. Both sets share the generator and several scenario families. There was no independent human review. No labels were changed or rows removed. The second batch has 47 normalized unique texts in 48 rows (one English reply repeated under Hinglish). Neither batch had a normalized text match against the earlier checked fixtures.

| Batch | M27 | First M28 exposure | After inspecting errors |
| --- | ---: | ---: | ---: |
| corrections | 29/48 | 29/48 | 45/48 |
| transfer28 | 22/48 | 24/48 | 27/48 |

The parser changed between batches. Do not pool their scores. The final replay gets 21/24 and 11/32 requested changes right respectively. All hold and STOP controls pass on replay. Remaining failures are holds, including one ambiguous Tamil relative date. The second first pass had one wrong date, two writes despite refund conditions and one missed Hindi opt-out. Keep both files for regression only.

The implementation separates the role of a span from its value, inspired by [selective state updates](https://aclanthology.org/2020.acl-main.53/). It uses deterministic grammar, enumerates boundaries and checks the proposed change against the active offer. It requires a separate confirmation. It still struggles with indirect requests and unfamiliar wording.

With RELAY_DB set to a disposable PostgreSQL instance, run:

    go test -race -count=1 -v -run 'Test(Corrections|Transfer)28' ./internal/evalapi

The harness uses simulated transport, disables the local advisor and follows up with confirmations. It checks immediate opt-out, premature actions, wrong outcomes and repeated writes. Hashes and minimum replay totals are pinned. Passing these checks does not certify deployment.

Older challenge checks still flag M21 rows 48 and 50 and M26 row 23. Reserved unrelated-input checks still flag 10/1968 without context and 18/1968 with a pending offer. Review these before rollout. The 300 pilot and 672 earlier checks are familiar regressions.
