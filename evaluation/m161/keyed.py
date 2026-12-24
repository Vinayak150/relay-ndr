import json, urllib.request, pathlib, hashlib
root=pathlib.Path('.local/m161')
tasks=[
 ("evening","request tomorrow evening delivery, with that single date and single time window"),
 ("morning","request tomorrow morning delivery, with that single date and single time window"),
 ("afternoon","request tomorrow afternoon delivery, with that single date and single time window"),
 ("change","correct pending tomorrow morning to evening, mentioning only the new slot"),
 ("withdraw","clearly ask to stop sending messages permanently, not about parcel"),
 ("unsure","unsure between morning or evening tomorrow, mention both as alternatives"),
 ("reject","reject the proposed morning, no new time and no cancellation"),
 ("paid","report that you have already paid, no request for a link"),
 ("prepaid","ask for online payment link instead of cash"),
 ("conditional","want tomorrow morning only if you get a discount"),
 ("conflict","not sure whether to cancel or reschedule, ask a question"),
 ("refuse","clearly ask to return parcel to sender")]
langs=['en','hi','hinglish','ta']
spec=[(lang,k,j) for k,_ in tasks for lang in langs for j in range(2)]
(root/'labels8').write_text(json.dumps(spec))
print(hashlib.sha256((root/'labels8').read_bytes()).hexdigest(),flush=True)
with (root/'keyed.ndjson').open('x') as out:
 for i,(k,goal) in enumerate(tasks):
  prompt=f"""Write eight synthetic customer replies to a courier after failed delivery.
All eight must mean exactly this: {goal}. Keep the assigned day and time exact. Evening is not night. No numeric times, weekdays, extra actions or personal data. Write in first person as the customer, never the agent.
Use distinct casual and formal phrasings, 4-12 words. Return JSON grouped by language with exactly TWO strings each: en English only, hi Hindi in Devanagari only, hinglish mixed Hindi and English in Latin script only, ta Tamil script only."""
  schema=dict(type='object',properties={l:dict(type='array',minItems=2,maxItems=2,items=dict(type='string')) for l in langs},required=langs,additionalProperties=False)
  payload=dict(model='hf.co/unsloth/Qwen3.8-27B-GGUF:UD-Q4_K_M',think=False,stream=False,options=dict(seed=65692+i,temperature=.82,num_predict=1000,num_ctx=2048),format=schema,messages=[dict(role='user',content=prompt)])
  resp=json.load(urllib.request.urlopen(urllib.request.Request('http://127.0.0.1:11434/api/chat',json.dumps(payload).encode(),{'Content-Type':'application/json'}),timeout=240))
  d=json.loads(resp['message']['content'])
  for l in langs:
   assert len(d[l])==2
   for t in d[l]:
    print(json.dumps(dict(lang=l,task=k,text=t),ensure_ascii=False),file=out,flush=True)
  print(i,flush=True)
