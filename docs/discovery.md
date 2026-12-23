# Dellivery pilot | Decision brief for Ritu and the NDR desk

A failed COD delivery enters a spreadsheet. The 40-person desk reaches roughly 35% of customers, sometimes after a return is already in motion. Each return costs a brand ₹150–200. The courier needs a reliable instruction before the next run. Customers need a quick way to correct a problem in their own language.

## First week
Start a chat within 30 minutes of each eligible failed attempt. Record the delay from the TMS attempt time, including any ingestion delay. Show late arrivals explicitly. Start with the missing fact indicated by the courier. Confirm the proposed change with the customer. Record the TMS outcome and route uncertainty to the desk. One reminder, then hand off. STOP suppresses outreach immediately.

Prioritise unreachability and address errors (1,219 of 2,000 supplied events). The pilot covers COD rescheduling, address correction with landmark and serviceability checks, prepaid switching through TMS and confirmed returns. Give staff control of conversations. Exclude refunds, price changes, payment collection and courier routing. Do not infer fault from a disputed courier remark.

## Four-week decision
Compare matched pilot and control cohorts by brand and attempt number. Confirm the denominator of the reported 31% RTO baseline with Ritu. Propose returned shipments / eligible shipments in a matured cohort, target below 24%. Track successful next deliveries / completed reattempts, target above 70%. Track median time from failed attempt to confirmed resolution, target below two hours. Report unresolved counts and ages alongside it. Separate messages sent, customers who replied, accepted recovery actions and subsequently delivered parcels. Until delivery evidence exists, label cost per accepted recovery as a proxy. Include model, messaging, voice and operator costs. Investigate cost above ₹10 per rescue.

## Risks and decisions
Karan reports dropped webhooks, lost responses and 30 requests per minute per key. Poll for gaps. Reuse one durable key per confirmed action. Treat timeouts as unknown. Escalate unresolved writes before conflicting instructions. Keep addresses and phones out of external AI and logs. Confirm reminder timing, permissible voice outreach and final delivery evidence with operations before rollout. No real customer calls in development.
