# Relay status

The [readiness checklist](docs/readiness.md) supersedes earlier development notes. The public repository and hosted sandbox use Go, PostgreSQL and one Docker process. The local setup is documented in [README](README.md).

Use ./scripts/monitor verify for race checks and vet. Keep test credentials and the official pilot archive inside the ignored .local directory. Never log credentials, raw conversations or full addresses. A provider call, paid service and competition submission require separate approval.
