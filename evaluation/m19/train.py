"""Learn a veto on unrelated assistant requests. See README for attribution."""
from pathlib import Path
import hashlib,json,sys,tarfile,unicodedata
from sklearn.feature_extraction.text import TfidfVectorizer
from sklearn.linear_model import LogisticRegression
import numpy as np
root=Path(__file__).resolve().parents[1]
sys.path.insert(0,str(root))
from embed154 import training

def norm(t):
 return ' '.join(''.join(c if c.isalnum() or unicodedata.category(c)[0]=='M' else ' ' for c in t.lower()).split())
def grams(t):
 t=' '+t+' '
 for n in (2,3,4):
  for i in range(len(t)-n+1):
   yield t[i:i+n]
path=Path('.local/m19/public/massive.gz')
assert hashlib.sha256(path.read_bytes()).hexdigest()=='4cba5faa11c71437928e17cb1b9b3d8b8e727e7ea363a3a9a8045e19c0491577'
inside={norm(t) for _,t in training()}
for folder in ['m16','m161','m17','m18']:
 for file in (root/folder).rglob('*.ndjson'):
  inside.update(norm(json.loads(l)['text']) for l in file.read_text().splitlines())
inside.update(map(norm,json.loads((root/'m18/support.json').read_text())))
outside=set()
with tarfile.open(path) as archive:
 for locale in ['en-US','hi-IN','ta-IN']:
  for line in archive.extractfile('1.1/data/'+locale+'.jsonl'):
   r=json.loads(line)
   if r['partition']=='train':outside.add(norm(r['utt']))
outside-=inside
X=sorted(inside)+sorted(outside)
y=np.arange(len(X))>=len(inside)
tf=TfidfVectorizer(analyzer=grams,min_df=8,max_features=16000,binary=True)
z=tf.fit_transform(X)
m=LogisticRegression(C=14,class_weight='balanced',max_iter=400).fit(z,y)
score=m.decision_function(z[:len(inside)])
# Keep a margin above the highest in-domain training score.
threshold=max(1.5,float(score.max())+.25)
print(len(inside),len(outside),threshold,m.intercept_[0],score.max())
data=dict(bias=m.intercept_[0],threshold=threshold,grams={g:[round(tf.idf_[i],6),round(m.coef_[0,i],6)] for i,g in enumerate(tf.get_feature_names_out())})
(root.parent/'internal/chat/domain19.json').write_text(json.dumps(data,ensure_ascii=False,separators=(',',':'))+'\n')
