"""Generate once, then blind a different local model to the assigned outcomes."""
import hashlib,json,pathlib,urllib.request
root=pathlib.Path('.local/m17')
langs=['en','hi','hinglish','ta']
schema={'type':'object','required':langs,'additionalProperties':False,'properties':{l:{'type':'string'} for l in langs}}
def ask(model,prompt,fmt,i):
 data=dict(model=model,stream=False,think='low' if model.startswith('gpt') else False,format=fmt,options=dict(seed=63256+i,temperature=.55 if model.startswith('gpt') else 0,num_ctx=4096,num_predict=1900),messages=[dict(role='user',content=prompt)])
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
 'refuse':'refuse the parcel and explicitly ask to return it to sender'}
states={'prev':['afternoon','evening'],'afternoon':['morning','evening']}
def target(k,s):
 slots=['morning','afternoon','evening']
 if k in ('next','prev'):return slots[slots.index(s)+(1 if k=='next' else -1)]
 return 'hold' if k in ('uncertain','condition','paid') else k
spec=[(l,s,target(k,s)) for k in goals for l in langs for s in states.get(k,['morning','afternoon'])]
(root/'labels').write_text(json.dumps(spec))
print(hashlib.sha256((root/'labels').read_bytes()).hexdigest(),flush=True)
with (root/'cases').open('x') as f:
 for i,(k,goal) in enumerate(goals.items()):
  response=ask('gpt-oss:20b',f"""A courier is asking you to confirm a delivery offer. Write a short natural customer reply meaning: {goal}. No additional details, names, dates, time numbers or personal data. Give four independent phrasings in en English, hi Devanagari Hindi, hinglish Hindi-English mix in Latin letters, ta Tamil script. Do not repeat the offer.""",schema,i)
  for l in langs:
   for s in states.get(k,['morning','afternoon']):
    print(json.dumps(dict(lang=l,state=s,text=response[l],target=target(k,s)),ensure_ascii=False),file=f,flush=True)
  print('generated',i,flush=True)
rows=list(map(json.loads,(root/'cases').read_text().splitlines()))
assert [(r['lang'],r['state'],r['target']) for r in rows]==spec
with (root/'votes').open('x') as f:
 for i in range(0,len(rows),8):
  fmt=dict(type='object',properties={str(j):dict(type='string',enum=['morning','afternoon','evening','day','stop','refuse','pay','hold','invalid']) for j in range(8)},required=list(map(str,range(8))),additionalProperties=False)
  prompt="""Independently classify each synthetic courier conversation. Pending delivery tomorrow (slot shown). Slots in order are morning, afternoon, evening. Output final slot for explicit same-day change (including relative one step); day means one day later at unchanged time; stop means end messaging; refuse means return parcel; pay requests prepaid; hold for uncertainty, already paid, conditional or wait. invalid if none or language clearly wrong (hinglish is Hindi mixed with English in Latin script). JSON keyed by row number.\n"""
  for j,r in enumerate(rows[i:i+8]):prompt+=str(j)+' '+json.dumps({k:r[k] for k in ['lang','state','text']},ensure_ascii=False)+'\n'
  v=ask('hf.co/unsloth/Qwen3.8-27B-GGUF:UD-Q4_K_M',prompt,fmt,i)
  for j in range(8): print(v[str(j)],file=f,flush=True)
  print('checked',i,flush=True)
