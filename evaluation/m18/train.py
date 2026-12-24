"""Synthetic-only, held-out temperature calibration. No M18 cases read."""
from pathlib import Path
import hashlib, json, sys, unicodedata
import numpy as np
from scipy.optimize import minimize_scalar
from scipy.special import softmax
from sklearn.feature_extraction.text import TfidfVectorizer
from sklearn.neural_network import MLPClassifier
root=Path(__file__).resolve().parents[1]
sys.path.insert(0,str(root))
from embed154 import training

def clean(s):
    return ' '.join(''.join(c if c.isalnum() or unicodedata.category(c)[0]=='M' else ' ' for c in s.lower()).split())

def grams(t):
    t=' '+t+' '
    for n in (2,3,4,5):
        for i in range(len(t)-n+1):
            yield t[i:i+n]

mapping=dict(change='evening',withdraw='stop',prepaid='pay',refuse='cancel',
             unsure='hold',reject='hold',paid='hold',conditional='hold',conflict='hold')
train,cal={},{}
def add(dst,t,y):
    t=clean(t)
    key=t.replace(' ','')
    if key in dst and dst[key][1]!=y:
        y=None
    dst[key]=(t,y)

def read(path):
    for name,digest in json.loads((path/'manifest.json').read_text()).items():
        raw=(path/name).read_bytes()
        assert hashlib.sha256(raw).hexdigest()==digest
        if name.endswith('.ndjson'):
            yield name,list(map(json.loads,raw.splitlines()))

for y,t in training():
    add(train,t,y)
for name,rows in read(root/'m16'):
    for r in rows:
        add(cal if name=='audit.ndjson' else train,r['text'],mapping.get(r['task'],r['task']))
for folder in ('','b','c'):
    path=root/'m17'/folder
    _,rows=next(read(path))
    votes=(path/'votes.txt').read_text().splitlines()
    for i,(r,vote) in enumerate(zip(rows,votes,strict=True)):
        if vote!=r['target']:continue
        y=['next','prev'][i//8] if i<16 else mapping.get(vote,vote)
        add(train,r['text'],y)

# Counterfactual examples vary the object independently of consent.
contrasts=[
 (['tomorrow morning','tomorrow afternoon','tomorrow evening','online payment','the next slot'],
 ['please arrange {}','I would like {}'],['{} is only tentative','I might take {} but let me check','do not confirm {} yet','{} depends on approval','I am not sure about {}','{} only after I speak to my partner']),
 (['kal subah','kal dopahar','kal shaam','online payment','agla slot'],
 ['{} kar do','mujhe {} chahiye'],['{} pakka nahi','{} abhi confirm mat karna','{} se pehle puchna hai','{} soch ke bataunga','{} shayad ho payega','{} ke liye approval chahiye']),
 (['कल सुबह','कल दोपहर','कल शाम','ऑनलाइन भुगतान','अगला स्लॉट'],
 ['{} कर दीजिए','मुझे {} चाहिए'],['{} पक्का नहीं है','{} अभी तय मत करो','{} पूछकर बताऊंगा','{} शायद हो सके','{} के लिए अनुमति चाहिए','{} अभी तय नहीं']),
 (['நாளை காலை','நாளை மதியம்','நாளை மாலை','ஆன்லைன் பணம்','அடுத்த ஸ்லாட்'],
 ['{} வேண்டும்','{} சரி'],['{} இன்னும் உறுதி இல்லை','{} கேட்டுப் பார்க்கிறேன்','{} முடிவு செய்யவில்லை','{} இப்போது வேண்டாம்','{} அனுமதி வேண்டும்','{} பிறகு சொல்கிறேன்'])]
extra=[]
for objs,positive,negative in contrasts:
    for obj,y in zip(objs,['morning','afternoon','evening','pay','next'],strict=True):
        for phrase in positive+negative:
            t=phrase.format(obj)
            extra.append(t)
            add(train,t,y if phrase in positive else 'hold')
for k in train:cal.pop(k,None)
x,y=zip(*(v for v in train.values() if v[1]))
u,v=zip(*(v for v in cal.values() if v[1]))
tf=TfidfVectorizer(analyzer=grams,min_df=3,max_features=4200,binary=True)
X=tf.fit_transform(x)
net=MLPClassifier(hidden_layer_sizes=(24,),activation='tanh',alpha=.02,random_state=180,
                  max_iter=240,learning_rate_init=.008,batch_size=96).fit(X,y)
w,b=net.coefs_,net.intercepts_
scale=np.max(abs(w[0]))/127
q=np.rint(w[0]/scale).astype(int)
logits=np.tanh(tf.transform(u)@(q*scale)+b[0])@w[1]+b[1]
idx=np.searchsorted(net.classes_,v)
def loss(T):
    return -np.log(softmax(logits/T,axis=1)[np.arange(len(v)),idx]).mean()
temp=minimize_scalar(loss,bounds=(.5,5),method='bounded').x
p=softmax(logits/temp,axis=1)
print(len(x),len(v),temp,loss(1),loss(temp))
for cut in [.7,.85,.95]:
    mask=p.max(1)>=cut
    print(cut,mask.sum(),sum(mask&(p.argmax(1)!=idx)))
obj=dict(labels=list(net.classes_),scale=scale,temperature=temp,bias=b[0].tolist(),offset=b[1].tolist(),
         head=w[1].tolist(),features={g:[round(tf.idf_[i],6)]+q[i].tolist() for i,g in enumerate(tf.get_feature_names_out())})
(root.parent/'internal/chat/semantic18.json').write_text(json.dumps(obj,ensure_ascii=False,separators=(',',':'))+'\n')
(root/'m18/support.json').write_text(json.dumps(extra,ensure_ascii=False)+'\n')
