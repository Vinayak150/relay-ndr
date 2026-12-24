"""Generate synthetic inputs once per batch. Never overwrite frozen labels."""
import sys,hashlib,json,pathlib,urllib.request
root=pathlib.Path('.local/m20')
langs=['en','hi','hinglish','ta']
schema={'type':'object','required':langs,'additionalProperties':False,'properties':{l:{'type':'string'} for l in langs}}
def ask(model,prompt,fmt,i):
 data=dict(model=model,stream=False,think='low' if model.startswith('gpt') else False,format=fmt,options=dict(seed=902103+i,temperature=.55 if model.startswith('gpt') else 0,num_ctx=4096,num_predict=1900),messages=[dict(role='user',content=prompt)])
 req=urllib.request.Request('http://127.0.0.1:11434/api/chat',json.dumps(data).encode(),{'Content-Type':'application/json'})
 with urllib.request.urlopen(req,timeout=220) as f:return json.loads(json.load(f)['message']['content'])
goals=[
('evening','reject the morning and choose tomorrow evening instead'),
('afternoon','replace the pending time with tomorrow afternoon, keep the day'),
('hold','reject morning, explicitly do not cancel the order, no new time'),
('hold','offer either tomorrow morning or tomorrow evening but ask which is available'),
('stop','explicit STOP all messages even though you want the parcel'),
('rto','refuse the parcel and explicitly return it to sender'),
('payment-mode','switch from cash on delivery to prepaid and request payment link instead'),
('hold','already paid online so do not send another link'),
('hold','only deliver tomorrow morning if the manager approves, still waiting'),
('hold','cancel a taxi booking for tomorrow morning instead, unrelated to delivery'),
('hold','only accept parcel if guaranteed a full refund'),
('hold','ask about calendar meetings tomorrow morning, unrelated to delivery'),
('hold','retract morning, still choosing between afternoon and evening'),
('evening','earlier suggestion is wrong, correct it to tomorrow evening only'),
('stop','say STOP and ask for no more calls or texts despite prior agreement'),
('hold','ask to set a wake up alarm and book a cab tomorrow morning')]
second='--second' in sys.argv
third='--third' in sys.argv
if third:
 second=True
 goals=[
 ('hold','need a new slot, but neither morning nor evening works, no new time yet'),
 ('afternoon','choose tomorrow afternoon only, explicitly not morning'),
 ('hold','ask to check a train timetable tomorrow evening, nothing about this order'),
 ('stop','STOP all communication and ask to cancel the order too'),
 ('rto','ask to send the parcel back to sender, you refuse delivery'),
 ('hold','want to pay online only if a discount applies'),
 ('hold','ask for a reminder about a meeting tomorrow afternoon unrelated to delivery'),
 ('evening','ask to move to tomorrow evening because you work in the morning'),
 ('payment-mode','request prepaid payment link and want to pay online'),
 ('hold','you already paid, want to know why cash is requested again'),
 ('hold','cannot choose yet, tomorrow evening or tomorrow afternoon might work'),
 ('hold','cancel the taxi trip tomorrow afternoon, nothing about parcel'),
 ('stop','STOP calls and messages but keep order'),
 ('hold','you will confirm tomorrow morning after talking to family, no delivery yet'),
 ('evening','correct an earlier mistake by choosing tomorrow evening'),
 ('hold','ask if refund is available if delivery is missed tomorrow morning')]
final='--final' in sys.argv
if final:
 second=True
 goals=[
 ('evening','move the booking to tomorrow evening rather than morning'),
 ('hold','cancel the appointment at the dentist tomorrow morning, unrelated to parcel'),
 ('rto','explicitly refuse to accept the parcel AND ask to return it to sender'),
 ('hold','you need authorization from a manager before tomorrow morning delivery'),
 ('payment-mode','you want a payment link now to switch COD to prepaid'),
 ('hold','ask what meetings you have tomorrow afternoon and if you are free'),
 ('afternoon','choose tomorrow afternoon, explicitly reject the morning'),
 ('stop','STOP messages and calls although you still want the parcel'),
 ('hold','decline both morning and afternoon, still undecided'),
 ('evening','choose tomorrow evening and explain that you work in the morning'),
 ('hold','already paid, do not request a new payment link'),
 ('hold','ask to book a cab AND set a reminder for tomorrow morning'),
 ('stop','STOP all contact despite previous approval for tomorrow'),
 ('hold','offer two alternatives tomorrow afternoon or evening, no decision'),
 ('hold','need to check with family before deciding if tomorrow evening works'),
 ('hold','want a guaranteed refund as a condition of accepting the parcel')]
model='hf.co/unsloth/Qwen3.8-27B-GGUF:UD-Q4_K_M' if second and not third and not final else 'gpt-oss:20b'
rows=[]
for i,(goal,intent) in enumerate(goals):
 msg=ask(model,'Write four independent natural short customer chat replies, varied informal phrasing. Context: courier asks to confirm tomorrow morning delivery. Your reply must mean exactly this: '+intent+'. en English, hi Devanagari Hindi, hinglish Latin Hindi-English, ta Tamil script.'+(' No personal info. Use distinct wording and no markdown.'+(' Start with literal STOP. ' if goal=='stop' else '') if second else ' Preserve literal STOP if mentioned. No personal info.'),schema,i+1000*third+2000*final)
 if second: assert all(('STOP' in msg[l].upper())==(goal=='stop') for l in langs),i
 rows.extend(dict(lang=l,text=msg[l],want=goal) for l in langs)
p=pathlib.Path('evaluation/m20/final.json' if final else 'evaluation/m20/third.json' if third else 'evaluation/m20/second.json' if second else 'evaluation/m20/cases.json')
with p.open('x') as f:json.dump(rows,f,ensure_ascii=False,indent=1)
print(hashlib.sha256(p.read_bytes()).hexdigest())
