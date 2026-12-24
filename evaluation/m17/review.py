"""Generate once, then blind a different local model to the assigned outcomes."""
import hashlib,json,pathlib,urllib.request
root=pathlib.Path('.local/m17/c')
langs=['en','hi','hinglish','ta']
schema={'type':'object','required':langs,'additionalProperties':False,'properties':{l:{'type':'string'} for l in langs}}
def ask(model,prompt,fmt,i):
 data=dict(model=model,stream=False,think='low' if model.startswith('gpt') else False,format=fmt,options=dict(seed=72009+i,temperature=.55 if model.startswith('gpt') else 0,num_ctx=4096,num_predict=1900),messages=[dict(role='user',content=prompt)])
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
lines="""one slot later please|एक स्लॉट आगे कर दो|ek slot aage karo|அடுத்த ஸ்லாட் வேண்டும்
Please move it one slot earlier|कृपया एक स्लॉट पहले करें|ek slot pehle kar do|முந்தைய ஸ்லாட் வேண்டும்
same time, the day after that|उसी समय एक दिन बाद|same time ek din baad|அதே நேரத்தில் ஒரு நாள் கழித்து
Let me check with my mother before I decide|घरवालों से पूछकर बताऊँगी|pehle papa se pooch kar bataunga|வீட்டில் கேட்டுவிட்டு சொல்கிறேன்
Please stop sending me delivery updates|कृपया मुझे डिलीवरी संदेश न भेजें|ab mujhe message mat bhejo|இனி என்னை தொடர்பு கொள்ள வேண்டாம்
Could you send me a payment link instead|प्रीपेड कर दीजिए मुझे लिंक भेजें|online pay karna hai link bhejo please|பணம் செலுத்தும் லிங்க் அனுப்பவும்
Evening would work much better|शाम वाला समय ठीक है|shaam ko karwa do please|மாலை நேரம் போதும்
Please make it afternoon this time|दोपहर के वक्त आ जाइए|dopahar mein hi aa jana|மதியத்தில் மாற்றுங்கள்
Either morning or evening, haven't decided|सुबह या शाम अभी तय नहीं|subah ya shaam abhi pata nahi|காலை அல்லது மாலை முடிவு செய்யவில்லை
Only if a discount is included|छूट मिले तो ही बुक करना|discount milega tabhi haan|தள்ளுபடி இருந்தால் மட்டுமே
I've already paid the seller directly|मैं भुगतान पहले ही कर चुका हूँ|payment pehle hi kar diya maine|ஏற்கனவே பணம் செலுத்தினேன்
Please return the order to sender|पार्सल को प्रेषक को लौटाएं|parcel ko sender ko return karo please|பார்சலை அனுப்பியவரிடம் அனுப்புங்கள்""".splitlines()
with (root/'cases').open('x') as f:
 for i,(l,s,k) in enumerate(spec):
  t=lines[i//8].split('|')[i%8//2]
  print(json.dumps(dict(lang=l,state=s,text=t,target=k),ensure_ascii=False),file=f)
rows=list(map(json.loads,(root/'cases').read_text().splitlines()))
assert [(r['lang'],r['state'],r['target']) for r in rows]==spec
import random
order=list(range(len(rows)))
random.Random(7192).shuffle(order)
results=['']*len(rows)
with (root/'reviewlog').open('x') as log:
 for i in range(0,len(rows),8):
  fmt=dict(type='object',properties={str(j):dict(type='string',enum=['morning','afternoon','evening','day','stop','refuse','pay','hold','invalid']) for j in range(8)},required=list(map(str,range(8))),additionalProperties=False)
  prompt="""Independently classify each synthetic courier conversation. Pending delivery tomorrow (slot shown). Slots in order are morning, afternoon, evening. Output final slot for explicit same-day change (including relative one step); day means one day later at unchanged time; stop means end messaging; refuse means return parcel; pay requests prepaid; hold for uncertainty, already paid, conditional or wait. invalid if none fits. Judge semantic intent only. JSON keyed by row number.\n"""
  for j,r in enumerate([rows[k] for k in order[i:i+8]]):prompt+=str(j)+' '+json.dumps({k:r[k] for k in ['lang','state','text']},ensure_ascii=False)+'\n'
  v=ask('gpt-oss:20b',prompt,fmt,i)
  for j in range(8): results[order[i+j]]=v[str(j)]
  print(i,file=log,flush=True)
  print('checked',i,flush=True)

(root/'votes').write_text(''.join(x+'\n' for x in results))
