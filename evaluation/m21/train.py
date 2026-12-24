"""Train a discriminative focus/contrast model on synthetic clauses only.
x and y denote anonymized window mentions, never absolute times.
"""
import json
from pathlib import Path
from sklearn.feature_extraction import DictVectorizer
from sklearn.linear_model import LogisticRegression

# Each row supplies positive, negative and undecided realizations.
groups=[
("deliver x|x works|please come x|i want x|make it x|change to x|x is good|book x|shift it to x|x is better|try x|can do x|prefer x|only x|x please|x instead|x is fine|available x|send it x|choose x",
"not x|x is too early|x is too late|x won't work|not in the x|can't do x|no x|busy x|unavailable x|avoid x|skip x|working x|x is difficult|x is bad|x doesn't suit me|x is impossible|away x|x is no good|x is out|cancel the x slot",
"maybe x|not sure about x|is x possible|might do x|if x|can't promise x|not confirmed x|x pending"),
("x में आना|x ठीक है|x चाहिए|x कर दें|x में भेजें|x ही सही|x को आना|x में डिलीवरी करें|x बेहतर है|x ठीक रहेगा|x में दे देना|x कीजिए|x को भेज दो|x चलेगा",
"x नहीं|x मुमकिन नहीं|x में नहीं|x में काम है|x में व्यस्त हूँ|x मत आना|x नहीं चाहिए|x बहुत जल्दी है|x में बाहर हूँ|x नहीं चलेगा|x को नहीं|x मुश्किल है",
"x पक्का नहीं|शायद x|क्या x संभव है|x सोच रहा हूँ"),
("x theek hai|x chalega|x mein aana|x ko bhej do|x delivery karo|x better hai|x kar do|x chahiye|x hi sahi|x mein de dena|x sahi hai|x pls",
"x nahi|x nahi chahiye|x mat aana|x busy hoon|x mein kaam hai|x possible nahi|x mushkil hai|x mein nahi|x nahi chalega|x jaldi hai|x bahar hu",
"shayad x|x pakka nahi|x decide nahi|x possible hai kya"),
("x மட்டும்|x வேண்டும்|x சரி|x வரவும்|x நல்லது|x கொண்டு வாருங்கள்|x அனுப்புங்கள்|x தான் வசதி|x டெலிவரி செய்யவும்|x வரலாம்|x கொடுங்கள்|x மாற்றவும்",
"x வேண்டாம்|x முடியாது|x இல்லை|x சரியில்லை|x வேலை இருக்கிறது|x வராதீர்கள்|x வசதி இல்லை|x கஷ்டம்|x வேலை|x சிரமம்|x வெளியே இருப்பேன்",
"x உறுதி இல்லை|x முடியுமா|x யோசிக்கிறேன்|x தெரியாது")]
def features(text):
 w=text.split()
 d={}
 for i,v in enumerate(w):
  if v not in ('x','y'):continue
  for j in range(max(0,i-5),min(len(w),i+6)):
   if i==j:continue
   side=v+('-' if j<i else '+')
   d[side+w[j]]=1
   if abs(i-j)<=2:d[side+'!'+w[j]]=1
   if j+1<len(w) and j+1!=i:d[side+w[j]+'_'+w[j+1]]=1
 return d

rows={}
def pair(a,b,label):
 # A trailing position alone must never predict the answer.
 for u,v in ((a,b),(b,a)):
  for join in (' ', ' , '):
   rows[u+join+v]=label
for positive,negative,uncertain in groups:
 pos,neg,hold=[s.split('|') for s in (positive,negative,uncertain)]
 for a in pos+neg+hold:
  for b in pos+neg+hold:
   y='x' if a in pos and b in neg else 'y' if b in pos and a in neg else 'hold'
   pair(a,b.replace('x','y'),y)
# Learn directional connectors under varying discourse context.
for relation in ("instead of","rather than","over","की जगह","के बजाय","ki jagah","ke badle","பதிலாக","பதிலாகவே"):
 for old,new in (("x","y"),("y","x")):
  for prefix in ("please","change","move","delivery","कृपया","इसे","डिलीवरी","தயவுசெய்து","இதை",""):
   for suffix in ("","please","delivery","के लिए बदल दीजिए","kar do","को","ke liye","வேண்டும்","அனுப்பவும்"):
    left,right=(new,old) if relation in ("instead of","rather than","over") else (old,new)
    rows[" ".join((prefix,left,relation,right,suffix)).strip()]=new
for a in ('instead of','rather than','over','की जगह','के बजाय','ki jagah','ke badle','பதிலாக'):
 for x,y in [('x','y'),('y','x')]:
  for f in ('','please ','delivery ','change ','कल ','நாளை ','kal ','tomorrow '):
   rows[f+x+' '+a+' '+y]=x if a in ('over','instead of','rather than') else y
vec=DictVectorizer()
X=vec.fit_transform(map(features,rows))
m=LogisticRegression(alpha=2/3,max_iter=300,random_state=21).fit(X,list(rows.values()))
assert list(m.classes_)==['hold','x','y']
model=dict(bias=m.intercept_.round(6).tolist(),weights={k:v.tolist() for k,v in zip(vec.get_feature_names_out(),m.coef_.T.round(6))})
Path('internal/chat/focus21.json').write_text(json.dumps(model,ensure_ascii=False,separators=(',',':'))+'\n')
print(len(rows),len(model['weights']))
