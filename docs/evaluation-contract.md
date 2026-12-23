# FDE Build | Locked public contract

Enable both hooks by deployment flag. Same business path as chat.
- POST /api/eval/conversations takes {"awb":"…","tms_api_key":"…"} and returns {"conversation_id":"…","messages":[{"text":"…"}]}.
- POST /api/eval/conversations/{id}/messages takes {"text":"…"} and returns {"messages":[{"text":"…"}]} after processing including write-back. No success on unknown outcome.
- TMS https://d2fx6o52qv8n2b.cloudfront.net. Bearer authentication. Paginate /v1/ndr to null next_page. Filter by awb. Isolate keys. Never log keys or accept a user-provided origin. 30 requests/min/key including retries. GET /v1/shipments/{awb} for evidence. Check /v1/pincodes/{pincode} before an address write.
- English, Hindi, Hinglish and Tamil. Confirm date and slot (IST today through +3 inclusive, no Sundays), corrected address, prepaid or return. TMS issues payment links. Preserve valid fields during corrections. No promises. Abuse closes without a shipment change. Explicit STOP blocks all future outreach, invokes opt-out and permits only the single acknowledgement described by pilot labels.
- M1 discovery. M2 pagination, backoff, idempotency. M3 conversation. M4 writes and timeline. M5 filtered live queue, takeover and metrics. M6 privacy and safety. G1 all 300 conversations and ₹ per rescue. G2 brand tone/actions/languages. Bonus voice, serviceability, native scripts.
- Final evidence needs a working live URL through Jan 31, public fresh repo, three-line summary, README, architecture, AI usage, walkthrough. Publication requires separate approval.
