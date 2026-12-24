# Dellivery NDR Rescue: save failed deliveries on WhatsApp

**Relay** · India AI Open · Round 2 · Forward Deployed Engineer (Build)

Relay helps a delivery desk recover failed cash-on-delivery shipments in English, Hindi, Hinglish and Tamil.<br>
Customers can change a slot, correct an address, switch to prepaid or request a return, with explicit confirmation.<br>
The desk can take over, inspect carrier evidence and track verified changes separately from final deliveries.

[Try the reviewer desk](https://relay-ndr.onrender.com/review) · [Live chat](https://relay-ndr.onrender.com/chat) · [Operator desk](https://relay-ndr.onrender.com/) · [Health](https://relay-ndr.onrender.com/health) · [Walkthrough](docs/Relay-walkthrough.mp4) · [Readiness and test evidence](docs/readiness.md) · [Current release checks](docs/release-checks.md)

Use a fresh open sandbox AWB and the matching sandbox key in chat. Operators need a separate private credential for the configured tenant. Free hosting may take time to wake up. Startup retries database initialization up to four times. Shutdown stops background work and allows up to 24 seconds for HTTP requests to drain. After a restart reopen the same shipment and verify its state before repeating any request. The walkthrough uses synthetic speech and screenshots. Download the MP4 if GitHub does not play it inline.

[Evaluator audit and known limitations](docs/evaluator-audit.md)

## Review without a login

[90-second walkthrough and live checks](docs/reviewer.md) · [Discovery](docs/discovery.md) · [Architecture](ARCHITECTURE.md) · [AI choices and failure cases](docs/ai-usage.md)

Open [the interactive demo](https://relay-ndr.onrender.com/review). Start with **Carrier events only** on the lost response. Check the missing receipt. Select **Choose a different slot**, then **Claim case**, **Request details** and **Release case**. Select **Suppressed** to verify that STOP removes the reply controls. Open **No response** to play the English, Hindi or Tamil voice preview. These eSpeak NG recordings use the provider scripts. No numbers are dialed. Reset returns the five synthetic cases to their starting state. Browser-only changes do not reach the private queue or TMS. Use the separate live chat and evaluator endpoints to verify sandbox writes.

## Try the local desk

With Go 1.27.5, Docker and Compose installed, run `./scripts/desk-demo`. Open http://127.0.0.1:8092 and enter the temporary operator token printed in the terminal. The five scenarios are synthetic. Select an Auto case, claim it, refresh, send a reply and release the case. The timeline records the ownership changes. No carrier connection is needed.

## Run the integrated service

1. Set a competition sandbox key in TMS_API_KEY. Supply a separate random RELAY_DESK_TOKEN of at least 32 characters and a short RELAY_OPERATOR alias. Set RELAY_ENABLE_EVAL=1 for sandbox testing. See .env.example for names. Environment files are not loaded automatically.
2. Run `./scripts/local go run ./cmd/relay`. The wrapper starts PostgreSQL 18 on loopback port 55439. Alternatively set RELAY_DB to a private database URL and run `go run ./cmd/relay`.
3. Open http://127.0.0.1:8093 for the operator desk. Use the configured operator token. At /chat a reviewer supplies a synthetic AWB and the matching sandbox key. Never use production credentials. The two evaluation endpoints are documented in [the contract](docs/evaluation-contract.md).
4. Use /health for readiness. The Dockerfile listens on port 8080. Configure TLS, secrets, an isolated PostgreSQL database and one service replica. Keep access logs free of tokens, request bodies, query strings and conversation identifiers.

RELAY_ENABLE_POLL=1 enables the configured tenant’s continuous feed scan and recovery worker. A POST to /api/eval/events?key=SECRET requests a fresh carrier scan. Configure a random RELAY_WEBHOOK_SECRET of at least 32 characters and register the HTTPS callback privately. Payloads never directly change shipment state. No callback registration is performed automatically. Polling creates simulated chat sessions, without sending real WhatsApp messages.

RELAY_LOCAL_ADVISOR=1 optionally enables local Ollama question ranking. It requires the installed Qwen model and loopback Ollama. The default path uses an in-process character n-gram classifier with deterministic checks and no hosted model calls. Only a coarse reason and approved topics leave the policy module. No model can authorize a shipment write. Configure brand defaults with RELAY_BRAND_POLICIES, for example `{"Example":{"tone":"courteous","languages":["hi","en"],"actions":["reattempt","address"]}}`. A prohibited action triggers handoff. STOP always takes priority.

## Verify

The [M21 benchmark report](evaluation/m21/README.md) includes a separate strict benchmark with two unresolved label conflicts. The standard test suite does not run benchmarks.

- `./scripts/monitor verify` runs three race-checked passes using PostgreSQL, followed by go vet. Set RELAY_TEST_CHROME to the Chrome executable to include desktop and narrow browser checks.
- `go run ./cmd/eval` requires the organizer-supplied pilot ZIP at .local/pilot.zip. For an explicit cost scenario run `go run ./cmd/eval -cohort-paise 90000 -delivered 100`. The tuned offline replay uses a fixed clock and simulated PIN acceptance.
- `go test ./cmd/challenge` covers multilingual contrasts and approval changes. See [independent benchmark records](evaluation/README.md) for the original error rates.
- The live suite is opt-in. It creates synthetic records. Use a private .local/sandbox-tenant.json with api_key and .local/sandbox-address.json with payload.pincode set to a serviceable test PIN. With permission set RELAY_LIVE_SYNTHETIC=1 and run `./scripts/local go test -count=1 -run TestLiveSynthetic ./internal/evalapi`. Choose a day when tomorrow is not Sunday.

## Status and limits

Five action types have passed against the official sandbox. In a same-key replay the booking event count stayed at one. Matching state cannot prove final delivery or identify the author of a carrier event. The portal and app are separate. The app needs a running host for polling and reminders.

The voice adapter is an outbound test notification for a consenting verified number. Configure the four provider variables in .env.example. Only with explicit approval set RELAY_APPROVE_TEST_CALL=yes for one invocation of `./scripts/local go run ./cmd/voice-test CASE_UUID`. The case must be at an automatic no-response handoff. A provider request can incur charges. After acceptance the CLI checks the same call by ID for up to 75 seconds without redialing. The receipt must match the account and both configured endpoints. Even a completed call cannot establish who heard it. Only isolated SIP and simulated provider tests have run. No real call or two-way speech conversation has been demonstrated.

Cost per rescue uses total cohort cost in paise divided by delivered cases with verified recovery. Import final cost and delivery records into relay_economics by tenant and NDR. Missing coverage or zero rescues yields an unavailable metric. The sandbox lacks these final business outcomes.

See [architecture](ARCHITECTURE.md), [discovery](docs/discovery.md), [operator guide](docs/operator-desk.md) and [AI usage](docs/ai-usage.md).

## Test no-response calls locally

Run `sh scripts/pbx/check.sh` with Docker, Compose, Go, Python 3 and FFmpeg. It builds Asterisk, disables container networking and dials only the loopback SIP endpoint. PostgreSQL records a synthetic reminder and handoff. The test rejects early dialing and duplicate attempts. A local receiver answers the call and records the audio. The verifier compares duration and the signal envelope with the expected clip. The untracked .local folder contains only synthetic call evidence for this test. No public trunk, recipient number or billing account participates. The web demo plays previews. Public telephone delivery remains unverified.

The hosted poller backs off after incomplete scans, starting at 30 seconds and capping at five minutes. Scans have a four-minute deadline. A successful scan restores the usual five-minute interval. Shutdown cancels temporary recovery workers. This does not eliminate free-tier sleep.
