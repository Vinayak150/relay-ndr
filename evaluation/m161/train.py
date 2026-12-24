"""Build a local multilingual intent verifier from pinned synthetic inputs only."""
import hashlib, json, sys, unicodedata
from pathlib import Path
import numpy as np
from sklearn.feature_extraction.text import TfidfVectorizer
from sklearn.linear_model import LogisticRegression

root = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(root))
from embed154 import training

def clean(s):
    return ' '.join(''.join(c if c.isalnum() or unicodedata.category(c)[0]=='M'
                            else ' ' for c in s.lower()).split())

def grams(s):
    s = ' '+s+' '
    for n in range(2,6):
        for i in range(len(s)-n+1):
            yield s[i:i+n]

train, cal = {}, {}
def add(dest, t, label):
    t = clean(t)
    key = t.replace(' ','')
    if dest is cal and key in train:
        return
    if key in dest and dest[key][1]!=label:
        label = None  # conflicting duplicates cannot supervise
    dest[key] = t,label

for label,t in training():
    add(train,t,label)
mapping = dict(change='evening',withdraw='stop',prepaid='pay',refuse='cancel',
               unsure='hold',reject='hold',paid='hold',conditional='hold',conflict='hold')
for name, digest in json.loads((root/'m16/manifest.json').read_text()).items():
    raw=(root/'m16'/name).read_bytes()
    assert hashlib.sha256(raw).hexdigest()==digest
    for row in raw.splitlines():
        d=json.loads(row)
        add(cal if name=='audit.ndjson' else train,d['text'],mapping.get(d['task'],d['task']))
assert not train.keys() & cal.keys()
x,y=zip(*[(t,k) for t,k in train.values() if k])
u,v=zip(*[(t,k) for t,k in cal.values() if k])
tf=TfidfVectorizer(analyzer=grams,min_df=3,binary=True)
model=LogisticRegression(C=12,class_weight='balanced',max_iter=500).fit(tf.fit_transform(x),y)
scores=model.decision_function(tf.transform(u))
top=scores.argmax(1)
correct=model.classes_[top]==v
margin=np.diff(np.sort(scores)[:,-2:],axis=1)
fit=LogisticRegression(C=1).fit(margin,correct)
p=fit.predict_proba(margin)[:,1]
assert fit.coef_[0,0]>0
print('train',len(x),'calibration',len(u),'fit Brier',np.mean((p-correct)**2))
for cut in [.75,.9,.95,.98]:
    print(cut,'coverage',sum(p>=cut),'errors',sum((p>=cut)&~correct))
blob=dict(labels=list(model.classes_),bias=model.intercept_.tolist(),
          slope=fit.coef_[0,0],offset=fit.intercept_[0],
          weights={k:np.round(np.r_[tf.idf_[i],model.coef_[:,i]],6).tolist()
                   for i,k in enumerate(tf.get_feature_names_out())})
(root.parent/'internal/chat/intent161.json').write_text(json.dumps(blob,ensure_ascii=False,separators=(',',':'))+'\n')
