# Verify a recovery in 90 seconds

Open the [reviewer desk](https://relay-ndr.onrender.com/review). The five cases are synthetic, stay in the tab and never call the carrier. On a phone, return to the queue to switch cases.

1. **Check the uncertain booking.** Open [SEA-2187](https://relay-ndr.onrender.com/review#SEA-2187). The courier might have accepted the first request. Filter the timeline to carrier events. A missing response is insufficient evidence for a second booking.
2. **Take over a chat.** Open [SKY-1042](https://relay-ndr.onrender.com/review#SKY-1042). Choose **Claim case** and **Request details**. Review the Hinglish message. Cancel to leave the thread unchanged, or choose **Send in demo** and then **Release case**. The customer wants evening instead of morning. Check the operator event before handing back.
3. **Check contact controls.** The Hindi STOP case blocks further contact. In the no-response case, inspect the single reminder and preview the voice notification. Previews never dial a number.
4. **Check the business result.** Expand Outcomes. In the separate cost scenario, ₹900 divided by 100 delivered rescues gives ₹9. Change the denominator to zero. Relay withholds the rate because it cannot divide by zero. An accepted reattempt alone does not establish a rescue.

## Verify the actual integration

Use the [live chat](https://relay-ndr.onrender.com/chat) with an open synthetic AWB and its matching [sandbox](https://d2fx6o52qv8n2b.cloudfront.net/) key. Keep keys out of URLs and screenshots. Use a fresh shipment per row. The [HTTP contract](evaluation-contract.md) uses the same handler as chat.

| Customer sequence | Independent check in the sandbox |
| --- | --- |
| Choose a permitted non-Sunday morning, correct it to evening on the same day and confirm the displayed date and time twice | Exactly one evening reattempt. No booking before confirmation. |
| Give an address with a landmark and a PIN valid for the shipment city | Check the summary, then confirm. Expect one address event. An invalid PIN must prompt correction. |
| Ask to switch COD to prepaid, then confirm | Expect a carrier-issued link. Payment remains pending. |
| Request a return explicitly, then confirm | Expect a return event. It counts as resolution and cannot count as rescue. |
| Ask for a time, then send STOP, then yes | Check the opt-out event. No booking or further replies. |
| Ask to wait for a callback before confirming a slot | A bare yes must not consume the earlier slot. |

## Evidence and limits

On 24 December the hosted integration processed six synthetic conversations across four languages. Five accepted actions matched carrier evidence and the hold created no write. Duplicate confirmations added no event. On a separate shipment the scheduled poll populated the private queue before chat opened. The operator claimed it, rejected a stale release, replied once and released it without a shipment mutation. External evaluator tenants cannot inspect that private queue.

The [discovery note](discovery.md) defines success. [Architecture](../ARCHITECTURE.md) explains recovery after a lost response. [AI usage](ai-usage.md) separates learned suggestions from authorization. [Readiness](readiness.md) records operational constraints and partial voice evidence.
