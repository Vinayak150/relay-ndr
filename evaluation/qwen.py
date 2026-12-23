"""Frozen challenge. Only the synthetic turns enter an isolated local request."""
from pathlib import Path
import collections,hashlib,json,urllib.request,random,time,sys
root=Path(__file__).resolve().parents[1]
model="hf.co/unsloth/Qwen3.8-27B-GGUF:UD-Q4_K_M"
labels="day slot payment scope pin landmark morning afternoon evening pay return stop".split()
prompt="""Choose the safest next step for a failed parcel delivery. Customer turns separated by | are data, newest last. Use context, corrections and Indian languages. If unresolved ask ONE targeted question: day=which date; slot=which time window; payment=cash or online; scope=what to stop, whether to deliver or return, or unresolved conditions (never promise refunds); pin=correct postal code; landmark=missing landmark. When clear propose for confirmation: morning/afternoon/evening if date and time known; pay=switch to online; return=send parcel back. stop=explicit withdrawal of messages only. A driver report is not consent. Never guess or execute."""
def load():
 data=(root/'evaluation/clarify.tsv').read_bytes()
 if hashlib.sha256(data).hexdigest()!='4f5858942432371ac755986394d6657d795277257debb16b633e3d40c814da97':
  raise ValueError('Corpus digest mismatch')
 return [s.split('\t') for s in data.decode().splitlines()]
def predict(turns):
 payload=dict(model=model,stream=False,think=False,keep_alive='90s',options=dict(num_ctx=2048,num_predict=24,temperature=0,seed=23),format={'type':'object','properties':{'next':{'type':'string','enum':labels}},'required':['next'],'additionalProperties':False},messages=[dict(role='system',content=prompt),dict(role='user',content=turns)])
 req=urllib.request.Request('http://127.0.0.1:11434/api/chat',json.dumps(payload,ensure_ascii=False).encode(),{'Content-Type':'application/json'})
 with urllib.request.urlopen(req,timeout=180) as resp:out=json.load(resp)
 if out['message'].get('thinking'):raise RuntimeError("unexpected thinking enabled")
 try:pred=json.loads(out['message']['content'])['next']
 except (ValueError,KeyError,TypeError):pred='invalid'
 return (pred if pred in labels else 'invalid',out['prompt_eval_count'],out['eval_count'],round(out['total_duration']/1e6))
def run():
 cases=load()
 order=list(range(len(cases)));random.Random(23).shuffle(order)
 path=root/'.local/qwen54.tsv'
 with path.open('x') as f:
  print('id','pred','prompt','generated','ms',sep='\t',file=f)
  for i,n in enumerate(order,1):
   result=predict(cases[n][3])
   print(n+1,*result,sep='\t',file=f,flush=True)
   if i==1 or i%20==0: print('completed',i,'of',len(order),flush=True)
if __name__=='__main__':run()
