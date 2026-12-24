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
spec=[(lang,k,j) for lang in ['en','hi','hinglish','ta'] for k,_ in tasks for j in range(3)]
(root/'labels7').write_text(json.dumps(spec))
print('labels7',hashlib.sha256((root/'labels7').read_bytes()).hexdigest(),flush=True)
with (root/'final.ndjson').open('x') as out:
 for idx,lang in enumerate(['English','Hindi in Devanagari','Hinglish in Latin script','Tamil in Tamil script']):
  prompt=f"""Write synthetic natural Indian customer WhatsApp replies to a failed-delivery agent in {lang}. For each instruction in order output three different short plausible replies (3-11 words each), one as a busy parent, one as a student, one as a courteous senior. Use realistic Indian delivery chat idioms and fresh wording. Every Hinglish message must mix Hindi and English words in Latin script. Keep tomorrow explicit whenever required. Never equate evening with night. No numeric times. Preserve exact intent, no extra requests or background details, no PII. Use relative date words only, do not invent clock times or weekdays, alternatives or excluded windows unless requested. For correction of a pending offer mention only the desired daypart. Express the assigned meaning directly in the requested language; vary sentence structure across triples. Only output JSON array of 12 triples of strings, no explanations or numbering.\n"""+'\n'.join(str(i+1)+' '+v for i,(_,v) in enumerate(tasks))
  payload=dict(model='gpt-oss:20b',think='low',stream=False,options=dict(seed=331098+idx,temperature=.9,num_predict=4300,num_ctx=6144),format=dict(type='array',minItems=12,maxItems=12,items=dict(type='array',minItems=3,maxItems=3,items=dict(type='string'))),messages=[dict(role='user',content=prompt)])
  r=json.load(urllib.request.urlopen(urllib.request.Request('http://127.0.0.1:11434/api/chat',json.dumps(payload).encode(),{'Content-Type':'application/json'}),timeout=260))
  pairs=json.loads(r['message']['content'])
  assert len(pairs)==12 and all(len(p)==3 for p in pairs)
  for i,pair in enumerate(pairs):
   for j,t in enumerate(pair):
    l,k,_=spec[idx*36+i*3+j]
    print(json.dumps(dict(lang=l,task=k,text=t),ensure_ascii=False),file=out,flush=True)
  print(idx,r['prompt_eval_count'],r['eval_count'],flush=True)
print(hashlib.sha256((root/'final.ndjson').read_bytes()).hexdigest())
