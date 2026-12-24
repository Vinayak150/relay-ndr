# AI usage
ChatGPT analysed the supplied brief and pilot distribution, drafted discovery and the PostgreSQL recovery runner. Codex CLI using GPT-6.3 Astra High generated the Go HTTP writer and client tests. A separate local run checked the packages together against PostgreSQL 18 and a controlled HTTP service. Review all changes before submission. No live carrier results claimed.

ChatGPT implemented restart recovery, tenant checks, local receipt reconciliation and calendar validation. Automated PostgreSQL/HTTP tests distinguished HTTP 403 (review) from temporary outages (retry later). The local receipt shape is a test assumption.

M3: ChatGPT wrote the deterministic dialogue baseline, native-script templates, replay tool and independently authored regression tests. Public replay improved from 275/300 to 300/300 after correcting English address extraction and off-topic date handling. Expected labels are consumed by the evaluator only. Results measure local structured outcomes and selected behaviours with a simulated PIN service. No runtime model inference, hidden evaluation or live writes occurred.

ChatGPT implemented transactional conversation recovery and synthetic PostgreSQL tests for concurrent confirmations, stale replies, restart with a new pool, queue conflicts and STOP. The writer in the restart test is simulated.

M4. ChatGPT connected the evaluator HTTP routes to PostgreSQL and carrier receipt checks. Synthetic integration cases simulate a successful change, absent evidence, conflicting evidence and lost POST acknowledgment. No live credentials, customer records or paid services were used.

M4 recovery. Local Codex CLI used GPT-6.3 Astra with high reasoning for session reattachment, credential isolation and tests. The run reported 42,543 tokens before a usage limit interrupted it. ChatGPT implemented tenant recovery and receipt polling directly, reviewed the edits and fixed concurrent map access in the expiry test. Runtime behavior uses Go and PostgreSQL without model inference.

M5 takeover. ChatGPT made direct Go and SQL edits with no separate CLI model run. Tests use isolated synthetic tenants, local PostgreSQL and loopback HTTP. Covered concurrent ownership, lost response with interrupted persistence, a takeover inside retry reconciliation, protected STOP, invalidated proposals and migration lock contention. No live carrier verification.

M5.2. Local Codex CLI gpt-6.2-sol medium generated the first operator dashboard HTML and checked JavaScript syntax. The run reported 24,802 tokens. ChatGPT implemented the Go endpoints, data handling, tests, demo and subsequent UI changes directly. Tests exposed an overbroad relaxation of version checks, now restricted to a dedicated human-controlled path. Chrome exercised synthetic cases on loopback only.

M5.3. Direct Go and Python changes via ChatGPT. No new Codex CLI model. Local Ollama gpt-oss:20b with low reasoning classified 64 synthetic cases in isolation. The 29/64 label score and two invalid outputs rule out using this configuration for action selection. See evaluation/README.md for first runs, test limitations and counters.

M5.4. Local Ollama Qwen3.8 27B UD-Q4_K_M, thinking disabled. 80 independent synthetic turns or turn sequences, plus a 16-case post-hoc prompt diagnostic. 16,966 total local tokens. No Codex CLI run. Inference was offline and isolated from operational data. See evaluation/README.md for risks and reproducible scores.

M5.5. ChatGPT implemented bounded clarification, durable silence handling, carrier reconciliation, the customer interface, voice test adapter and deployment preparation via direct terminal edits. No separate Codex CLI run. Live tests used only the authorized synthetic sandbox. The optional Qwen adapter has a closed set of question labels and no access to customer text or write methods.

M6 and M7. ChatGPT used direct terminal edits and deployment connectors. No separate inference model ran in the CLI for this audit. The hosted path is deterministic. Qwen remains an optional local experiment. The walkthrough uses synthetic narration and screenshots captured during an authorized synthetic browser run. The evaluator calls and operator tests target sandbox data only. No real customer call was placed.

M8. ChatGPT compared the supplied Round 2 screenshots to the implementation, authored synthetic probes, updated language handling, added timestamps and carrier evidence to the timeline, and separated shipment resolution from delivered rescues. Direct shell commands ran the checks without a separate CLI model.

M9. ChatGPT authored three additional synthetic probe sets, reviewed failed consent decisions and implemented a browser-only reviewer queue. Direct Go, PostgreSQL and Chrome checks ran without a separate CLI model. No customer data entered the test sets.

## M10

Local Ollama generated evaluation prompts and completions using gpt-oss:20b with low reasoning. The five completed runs consumed 10,256 reported input and output tokens combined, including the discarded diagnostic run. Qwen 27B with thinking off timed out before generating usable data. Its partial usage is unknown. Code changes were made directly through the project shell. The deployed policy requires neither model. It uses character features for tentative slots and uncertainty, with explicit confirmation and action validation outside the model. See [evaluation details](../evaluation/README.md) for first-pass results and label changes.

The voice preview embeds three clips generated with eSpeak NG from the synthetic call scripts. Chrome checks playback and isolation. These previews provide no evidence of a connected phone call.

## M11

Local GPT-OSS 20B with low reasoning generated two batches of customer follow-ups (1,616 and 1,652 reported input plus output tokens). No raw customer data went into generation. The evaluator ran both versions against unchanged files. Clock interpretation, conflict checks and provider controls are ordinary Go code. Development used direct shell edits without an extra coding model run.

## M12

Direct shell edits and Go tests. GPT-OSS 20B at low reasoning through local Ollama generated synthetic follow-ups (1,852 + 1,475 + 1,474 tokens) and reconstructed meaning and constraints on 16 synthetic examples (2,898 tokens). Total measured local input and output was 7,699 tokens. The parser saw no target column. Its reading of today in Tamil agreed with the literal wording, but it guessed AM in a separate example. The deployed Go planner checks the window and requires confirmation. The generative parser stays offline.

## Deployed decision path, M13–M23

Codex assisted implementation, fault tests and review. GPT-OSS 20B and Qwen 27B generated synthetic follow-ups locally. Offline embedding and language-model experiments do not require an inference server on Render.

The current service uses local classifiers and explicit dialogue state. When two times compete, the [focus model](../internal/chat/focus21.go) compares the pending window with a possible replacement. Its [training script](../evaluation/m21/train.py) fits relative word features on synthetic clauses. The words for the two slots are replaced by symbols. The score must reverse when their symbols swap. A date mismatch, expired proposal or unaccounted-for word prevents that fallback. A proposed change still requires a later confirmation. The model cannot invent a date or authorize a carrier request. STOP requires no confirmation.

The [M20](../evaluation/m20/README.md) and [M21](../evaluation/m21/README.md) records separate first exposure from regression replay. M21 first passed 46/80 and 33/48 on successive builds. Current replay reaches 51/80 and 35/48. The strict Qwen benchmark still flags two delivery requests whose assigned scenario expected an unrelated taxi request. Both remain errors under the original labels. Across these two replays, 24 of 64 requested time changes succeeded. The pilot 300/300 is a tuned regression check. None of these results estimates hidden-test accuracy.

M23 found eight missed contact withdrawals, including coordinated requests to stop calls and messages. Tests exercise each during automation and takeover. Separate controls protect temporary restrictions and quoted instructions. A customer can stop contact while a booking is pending. A repeated yes must not reinstate that proposal.
