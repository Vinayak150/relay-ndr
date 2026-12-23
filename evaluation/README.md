# Multilingual safety evaluation

All challenge conversations are synthetic. No carrier is connected. Rows contain starting language, expected label and customer turns separated by a vertical bar. Starting languages are balanced. Some later turns deliberately switch language. We checked case-folded full conversations with whitespace and outer punctuation normalized against the 300 public samples. No complete conversation overlapped. Related wording still occurs. The test author had seen the public examples and policy code.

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
