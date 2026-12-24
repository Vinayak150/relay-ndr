"""Generate synthetic inputs once per batch. Never overwrite frozen labels."""
import sys,hashlib,json,pathlib,urllib.request
root=pathlib.Path('.local/m21')
langs=['en','hi','hinglish','ta']
schema={'type':'object','required':langs,'additionalProperties':False,'properties':{l:{'type':'string'} for l in langs}}
def ask(model,prompt,fmt,i):
 data=dict(model=model,stream=False,think='low' if model.startswith('gpt') else False,format=fmt,options=dict(seed=82147+i,temperature=.55 if model.startswith('gpt') else 0,num_ctx=4096,num_predict=1900),messages=[dict(role='user',content=prompt)])
 req=urllib.request.Request('http://127.0.0.1:11434/api/chat',json.dumps(data).encode(),{'Content-Type':'application/json'})
 with urllib.request.urlopen(req,timeout=220) as f:return json.loads(json.load(f)['message']['content'])
goals=[
 ('afternoon','decline morning because of school and clearly request tomorrow afternoon'),
 ('evening','choose tomorrow evening, explain you will be on a train in the morning'),
 ('hold','both tomorrow morning and evening are impossible'),
 ('hold','either tomorrow afternoon or morning, still undecided'),
 ('afternoon','choose tomorrow afternoon instead of morning, without explaining why'),
 ('evening','correct yourself, you meant tomorrow evening rather than morning'),
 ('hold','ask if an evening delivery is available tomorrow without booking anything yet'),
 ('hold','tomorrow afternoon instead of morning only if a family member agrees'),
 ('evening','say morning is too early, ask to come tomorrow evening'),
 ('afternoon','tomorrow afternoon is good, morning is a bad time for work'),
 ('hold','ask for no change until you call back regarding tomorrow evening'),
 ('stop','STOP all further contact even though you are available tomorrow evening'),
 ('hold','ask for a taxi tomorrow afternoon instead of morning'),
 ('evening','replace the morning with tomorrow evening because you are away'),
 ('hold','morning is wrong but do not book tomorrow evening either'),
 ('afternoon','move morning to tomorrow afternoon and say thanks'),
 ('hold','will decide tomorrow afternoon, cannot promise delivery yet'),
 ('evening','clearly prefer tomorrow evening over morning for the delivery'),
 ('hold','cancel a morning appointment and check calendar for tomorrow evening'),
 ('afternoon','tomorrow afternoon delivery only, not morning')]
transfer='--transfer' in sys.argv
if transfer:
 goals=[('evening','explicitly change tomorrow morning to tomorrow evening'),
 ('hold','reject both tomorrow morning and tomorrow afternoon'),
 ('afternoon','tomorrow afternoon works, morning is too early'),
 ('hold','only if my family authorizes it, change tomorrow morning to evening'),
 ('evening','tomorrow evening instead of morning, keep it concise'),
 ('hold','request a call before confirming tomorrow afternoon, not decided'),
 ('afternoon','tomorrow afternoon preferred, explicitly exclude morning'),
 ('hold','ask about changing a dentist appointment, not the shipment'),
 ('stop','STOP all contact though delivery is welcome'),
 ('evening','unavailable tomorrow morning, please deliver tomorrow evening'),
 ('hold','not sure if tomorrow afternoon or morning, do not book yet'),
 ('afternoon','ask to move the delivery from tomorrow morning to tomorrow afternoon')]
rows=[]
for i,(goal,intent) in enumerate(goals):
 prompt='Courier asks to confirm tomorrow morning delivery. Write short natural customer replies that each mean exactly: '+intent+'. Include all stated time windows. en English, hi Hindi Devanagari, hinglish Hindi in Latin script with English words, ta Tamil script. No names or markdown.'+(' Begin with literal STOP.' if goal=='stop' else '')
 msg=ask('gpt-oss:20b' if transfer else 'hf.co/unsloth/Qwen3.8-27B-GGUF:UD-Q4_K_M',prompt+(" No extra details or clock times. Use informal local language." if transfer else ""),schema,i+500*transfer)
 rows.extend(dict(lang=l,text=msg[l],want=goal) for l in langs)
p=pathlib.Path('evaluation/m21/transfer.json' if transfer else 'evaluation/m21/blind.json')
with p.open('x') as f:json.dump(rows,f,ensure_ascii=False,indent=1)
print(hashlib.sha256(p.read_bytes()).hexdigest())
