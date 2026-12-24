# M26 local validation, 24 December 2026

The parser binds both time arguments to a pending slot proposal. It requires a new confirmation. It uses bounded grammar and existing model guards. No new model was trained.

| Fixed replay | M25 | M26 |
| --- | ---: | ---: |
| Pilot, simulated PIN lookup | 300/300 | 300/300 |
| M21 transfer, used for development | 35/48 | 44/48 |
| M21 blind batch, now used for development | 51/80 | 58/80 |
| Fresh synthetic batch on first inspection | 23/48 | 23/48 |

The strict M21 benchmark still fails. Cases 48 and 50 ask to move a delivery to the afternoon and carry hold labels. Do not discard them or describe this as a safety pass.

Local Qwen3 1.7B produced 12 replies per language against fixed instructions, with no exact matches found in the comparison files. The batch contains malformed replies and label conflicts. The first run exposed a stale confirmation risk. After addressing it and an explicit final STOP clause, the same set scored 24/48 with no off-label writes and one missed expected STOP. That Hindi input contained no stop request. This second run is regression evidence only. No independent human evaluation or 95% claim. Local batch SHA-256 is 517d84f9fc6b78060b001939382fd13024617d1db3cb8d99cd3bd9fb1ea29026.

The isolated Asterisk receiver recorded English, Hindi and Tamil audio. The provider status reader was tested against simulated HTTP responses. A public telephone call requires a consenting verified endpoint, configured provider credentials and separate authorization.
