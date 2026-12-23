# Local operator desk

Run `./scripts/desk-demo` in Relay. Open http://127.0.0.1:8092 and enter the temporary demo token from the same terminal. Select an Auto case, claim it, refresh and choose an approved message. Refresh to inspect the timeline. Release and refresh again. The five synthetic cases include a suppressed contact, a held write and simulated proof of a change. No customer or carrier is connected. Stop with Ctrl+C.

## Local integration

The non-demo command is `./scripts/local go run ./cmd/desk`. It binds one operator and one tenant per process. Supply TMS_API_KEY for tenant selection, RELAY_OPERATOR for an opaque operator alias and RELAY_DESK_TOKEN for a distinct random bearer credential of at least 32 characters. Use private environment configuration. Never commit or log secrets. Restart to rotate. The database CLI remains a trusted local administrator tool.

By default the timeline records workflow summaries and approved operator replies. To read recent customer wording as the current case owner, supply the same separate RELAY_HISTORY_KEY to the conversation service and desk. It must encode 32 random bytes as standard base64. AES-GCM binds each encrypted customer turn to its tenant, case, version and role. The owner read window ends after 24 hours. This is not deletion. Database retention and existing address fields still need production controls. Assistant timeline items represent workflow decisions rather than exact delivered messages.

An active customer handle may POST JSON {"after":0} to /api/eval/conversations/{id}/sync and retain the returned version as its next cursor. Only the latest still-current human response is returned. Corrections, release or STOP supersede unread replies. Sync after release resumes eligible sessions without reviving prior proposals. Never infer that a reply was read. Closed cases stay closed. Expired handles and real channels require separate integration.

The queue polls every four seconds. Operator actions require a matching displayed version. A stale screen must refresh. A receipt verifies a carrier change, never delivery. The desk is a local prototype with an in-memory bearer credential, no external identity provider, and no SMS, WhatsApp or voice provider. Do not expose it publicly.

## Verification

Run `./scripts/monitor verify`. To include browser tests set RELAY_TEST_CHROME to the absolute path of the Chrome executable. Tests use an isolated profile, a loopback server and synthetic PostgreSQL records.
