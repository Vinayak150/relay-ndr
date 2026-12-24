"""Distil contextual Qwen embeddings into a small local kernel encoder."""
import sys, json
from pathlib import Path
import numpy as np
from sklearn.preprocessing import normalize

here=Path(__file__).resolve().parent
sys.path.insert(0,str(here.parent))
from embed154 import embed

# Each support is synthetic. No benchmark files, history or pilot text enter here.
supports={
 'next':['one slot later','the next window','shift it one slot forward','ek slot aage','agla slot','अगला स्लॉट','एक स्लॉट आगे','அடுத்த நேரம்','அடுத்த ஸ்லாட்'],
 'prev':['one slot earlier','previous window please','move back one slot','ek slot pehle','pichla slot','एक स्लॉट पहले','पिछला स्लॉट','முந்தைய ஸ்லாட்','முந்தைய நேரம்'],
 'day':['next day same time','one day later','day after that','same slot agle din','ek din baad','उसके अगले दिन','एक दिन बाद','அதற்கு அடுத்த நாள்','ஒரு நாள் கழித்து'],
 'hold':['not sure about that','neither option works','do not book yet','not that one','wait for me to confirm','later maybe','abhi mat karo','pata nahi','ruk jao','अभी मत करो','पक्का नहीं','अभी तय नहीं','வேண்டாம்','இப்போதே வேண்டாம்','இன்னும் முடிவு செய்யவில்லை'],
 'pay':['online payment instead','pay digitally','switch to prepaid','cash nahi online','payment link chahiye','ऑनलाइन भुगतान','पेमेंट लिंक','ஆன்லைன் பணம்','கட்டண இணைப்பு'],
 'other':['change the address','talk to support','tell me more','where is my order','ghar ka address','कहाँ है','पता बदलें','முகவரி மாற்றம்','எங்கே இருக்கிறது']}
items=[(k,s) for k,phrases in supports.items() for s in phrases]
states=['morning','afternoon','evening','payment-mode']
sentences=[f'Pending delivery request: {state}. Customer response: {s}' for state in states for _,s in items]
x=normalize(embed(sentences).astype(float))
# Remove the shared format direction and retain a 96-dimensional basis.
x=normalize(x-x.mean(0))
_,_,vt=np.linalg.svd(x,full_matrices=False)
z=normalize(x@vt[:96].T)
out={}
slots=states[:3]
for i,state in enumerate(states):
    def resolve(k):
        if k in ('next','prev','day') and state=='payment-mode':return 'other'
        if k in ('next','prev'):
            j=i+(1 if k=='next' else -1)
            return slots[j] if 0<=j<3 else 'hold'
        return k
    labels=[resolve(k) for k,_ in items]
    block=z[i*len(items):(i+1)*len(items)]
    classes=sorted(set(labels))
    targets=(np.array(labels)[:,None]==classes).astype(float)
    head=np.linalg.solve(block.T@block+.015*np.eye(block.shape[1]),block.T@targets)
    centers={k:v.round(6).tolist() for k,v in zip(classes,head.T)}
    out[state]=dict(vectors=block.round(6).tolist(),centers=centers)
path=here.parents[1]/'internal/chat/context17.json'
path.write_text(json.dumps(dict(examples=[s for _,s in items],states=out),ensure_ascii=False,separators=(',',':'))+'\n')
print(path.stat().st_size)
