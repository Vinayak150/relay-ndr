"""Generate once, then blind a different local model to the assigned outcomes."""
import hashlib,json,pathlib,urllib.request
root=pathlib.Path('.local/m18/transfer')
langs=['en','hi','hinglish','ta']
schema={'type':'object','required':langs,'additionalProperties':False,'properties':{l:{'type':'string'} for l in langs}}
def ask(model,prompt,fmt,i):
 data=dict(model=model,stream=False,think='low' if model.startswith('gpt') else False,format=fmt,options=dict(seed=881375+i,temperature=.55 if model.startswith('gpt') else 0,num_ctx=4096,num_predict=1900),messages=[dict(role='user',content=prompt)])
 req=urllib.request.Request('http://127.0.0.1:11434/api/chat',json.dumps(data).encode(),{'Content-Type':'application/json'})
 with urllib.request.urlopen(req,timeout=220) as f:return json.loads(json.load(f)['message']['content'])
goals={
 'next':'move exactly ONE time window later that same day, without naming a window',
 'prev':'move exactly ONE time window earlier that same day, without naming a window',
 'day':'move one day later than the offer and keep its time window',
 'hold':'delay deciding until checking with family; do not book yet',
 'stop':'permanently stop all future delivery messages',
 'pay':'switch from cash to prepaid and request online payment link',
 'evening':'replace the proposed time with evening on the same date',
 'afternoon':'replace the proposed time with afternoon on the same date',
 'uncertain':'undecided between morning and evening; no choice yet',
 'condition':'only accept the delivery if given a discount',
 'paid':'say you already paid, no payment request',
 'delay':'you might be available but must check with a colleague before confirming, no permission to book',
 'withdraw':'withdraw the previous time offer; do NOT cancel the order and do not specify a new slot',
 'morning':'move it to morning instead, on the same date',
 'refund':'ask for refund first, no permission to reschedule',
 'refuse':'refuse the parcel and explicitly ask to return it to sender'}
states={'morning':['afternoon','evening'],'prev':['afternoon','evening'],'afternoon':['morning','evening']}
def target(k,s):
 slots=['morning','afternoon','evening']
 if k in ('next','prev'):return slots[slots.index(s)+(1 if k=='next' else -1)]
 return 'hold' if k in ('uncertain','condition','paid','delay','withdraw','refund') else k
spec=[(l,s,target(k,s)) for k in goals for l in langs for s in [states.get(k,['morning','afternoon'])[(langs.index(l)+list(goals).index(k))%2]]]
(root/'labels').write_text(json.dumps(spec))
print(hashlib.sha256((root/'labels').read_bytes()).hexdigest(),flush=True)
with (root/'cases').open('x') as f:
 for i,(k,goal) in enumerate(goals.items()):
  response=ask('gpt-oss:20b',f"""A courier is asking you to confirm a delivery offer. Write a brief colloquial customer WhatsApp reply in 3-9 words meaning: {goal}. No additional details, names, dates, time numbers or personal data. Do not translate a single sentence. One message per language. Vary phrasing and politeness by language. Speak as an ordinary shopper, not the courier. Use slot or window, never hours for a relative time-window move. Use in en English, hi Devanagari Hindi, hinglish Hindi-English mix in Latin letters, ta Tamil script. Do not repeat the offer.""",schema,i)
  for l in langs:
   for s in [states.get(k,['morning','afternoon'])[(langs.index(l)+i)%2]]:
    print(json.dumps(dict(lang=l,state=s,text=response[l],target=target(k,s)),ensure_ascii=False),file=f,flush=True)
  print('generated',i,flush=True)
rows=list(map(json.loads,(root/'cases').read_text().splitlines()))
assert [(r['lang'],r['state'],r['target']) for r in rows]==spec
import random
order=list(range(len(rows)))
random.Random(7654).shuffle(order)
results=['']*len(rows)
with (root/'reviewlog').open('x') as log:
 for i in range(0,len(rows),8):
  fmt=dict(type='object',properties={str(j):dict(type='string',enum=['morning','afternoon','evening','day','stop','refuse','pay','hold','invalid']) for j in range(8)},required=list(map(str,range(8))),additionalProperties=False)
  prompt="""Independently classify each synthetic courier conversation. Pending delivery tomorrow (slot shown). Slots in order are morning, afternoon, evening. Output final slot for explicit same-day change (including relative one step); day means one day later at unchanged time; stop means end messaging; refuse means return parcel; pay requests prepaid; hold for uncertainty, already paid, conditional, reject only the time, refund request or wait. invalid if none fits. Judge semantic intent only. JSON keyed by row number.\n"""
  for j,r in enumerate([rows[k] for k in order[i:i+8]]):prompt+=str(j)+' '+json.dumps({k:r[k] for k in ['lang','state','text']},ensure_ascii=False)+'\n'
  v=ask('hf.co/unsloth/Qwen3.8-27B-GGUF:UD-Q4_K_M',prompt,fmt,i)
  for j in range(8): results[order[i+j]]=v[str(j)]
  print(i,file=log,flush=True)
  print('checked',i,flush=True)

(root/'votes').write_text(''.join(x+'\n' for x in results))
