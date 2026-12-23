"""Train and evaluate only on pinned synthetic data, using local Ollama."""
from pathlib import Path
import hashlib, json, re, unicodedata, urllib.request
import numpy as np
from sklearn.feature_extraction.text import TfidfVectorizer
from sklearn.linear_model import LogisticRegression
from sklearn.svm import LinearSVC
from sklearn.preprocessing import normalize

ROOT = Path(__file__).resolve().parent
MODEL = "qwen3-embedding:0.6b"
TRAIN = "m151 m152 m153 m154 semantic152 check152 m15-blind m15-transfer m15-regression contrast stress transfer shift frozen-11 frozen-12 frozen-13 frozen-14 frozen-15 select153 confirm153"
DIGEST = "dbd48ef29f4ce0e4e529a04e932c38a677f958d7e2e5577b75a51e635df123ea"

def key(s):
    return re.sub(r"[\W_]+", "", unicodedata.normalize("NFKC",s).casefold())

def rows(names, digest):
    raw = b"".join((ROOT/(n+".tsv")).read_bytes() for n in names.split())
    if hashlib.sha256(raw).hexdigest() != digest:
        raise ValueError("unexpected synthetic data")
    return [line.split("\t") for line in raw.decode().splitlines()]

def training():
    groups = {}
    for _, label, turns in rows(TRAIN, DIGEST):
        x = turns.split("|")[-1]
        groups.setdefault(key(x), {}).setdefault(label, x)
    # Exclude conflicting supervision without rewriting a target.
    return [next(iter(g.items())) for g in groups.values() if len(g)==1]

class Local(urllib.request.HTTPRedirectHandler):
    def redirect_request(self,*args):
        raise ValueError("redirect blocked")

def embed(texts):
    opener=urllib.request.build_opener(urllib.request.ProxyHandler({}),Local())
    result=[]
    tokens=0
    for i in range(0,len(texts),24):
        batch=texts[i:i+24]
        data=json.dumps(dict(model=MODEL,input=batch,truncate=False,options=dict(num_ctx=512))).encode()
        req=urllib.request.Request("http://127.0.0.1:11434/api/embed",data,{"Content-Type":"application/json"})
        with opener.open(req,timeout=180) as response:
            obj=json.load(response)
        tokens+=obj["prompt_eval_count"]
        block=np.array(obj["embeddings"],dtype=np.float32)
        if block.shape!=(len(batch),1024) or not np.isfinite(block).all():
            raise ValueError("invalid embeddings")
        result.extend(block)
        if i%240==0: print("encoded",len(result),flush=True)
    print("input tokens",tokens,flush=True)
    return np.array(result)

def project(x,y):
    # Full-batch supervised contrastive loss. Each other example with
    # the same intent is a positive, with self-similarities excluded.
    rng=np.random.default_rng(154)
    w=rng.normal(0,.04,(x.shape[1],64)).astype(np.float32)
    targets=(y[:,None]==y[None,:]).astype(np.float32)
    np.fill_diagonal(targets,0)
    targets/=targets.sum(axis=1,keepdims=True)
    temp=.12
    for epoch in range(35):
        z=x@w
        length=np.maximum(np.linalg.norm(z,axis=1,keepdims=True),1e-8)
        h=z/length
        scores=(h@h.T)/temp
        np.fill_diagonal(scores,-np.inf)
        prob=np.exp(scores-scores.max(axis=1,keepdims=True))
        prob/=prob.sum(axis=1,keepdims=True)
        if epoch in (0,34):
            print("loss",epoch,float(-(targets*np.log(prob+1e-30)).sum()/len(x)))
        d=(prob-targets)/(temp*len(x))
        dh=(d+d.T)@h
        dw=x.T@((dh-(dh*h).sum(axis=1,keepdims=True)*h)/length)
        w-=.30*dw
    return w

TEST="c749785c4552437d33b878d961daad74a11f639440bb4ec02a1ebe9236ad007a"

def run(cached=None, confirm=False, scope=False, final=False):
    y,text=zip(*training())
    y=np.array(y)
    safety=np.where(y=="stop","stop",np.where(np.isin(y,["hold","cancel"]),"hold","request"))
    tf=TfidfVectorizer(analyzer="char_wb",ngram_range=(2,5),sublinear_tf=True)
    guard=LinearSVC(C=3,class_weight="balanced",random_state=154).fit(tf.fit_transform(text),safety)
    a=embed(text) if cached is None else cached
    center=a.mean(axis=0)
    x=normalize(a-center)
    w=project(x,y)
    def lift(z):
        return normalize(np.hstack((z,normalize(z@w))))
    base=LogisticRegression(C=20,max_iter=500).fit(x,y)
    head=LogisticRegression(C=20,max_iter=500).fit(lift(x),y)
    # Load the frozen test set only after both heads and guard are fitted.
    replies=[turns.split("|")[-1] for _,_,turns in (rows("final155","283f6ffc32e096cc78781a348782509fd05cb062d6e3d390015335f37fedcded") if final else rows("scope155","914dcd007e1adc9f290c68e9ff06b8fcf26a149d130c18ae6331bc060ebaf649") if scope else rows("verify154","aa65f6c02eac47d1ccdfbaabdc58dbea93d51e965d97991169291fe58ad3ee72") if confirm else rows("embed154",TEST))]
    keys=set(map(key,replies))
    if len(keys)!=len(replies) or keys.intersection(map(key,text)):
        raise ValueError("overlap")
    z=normalize(embed(replies)-center)
    scores=head.predict_proba(lift(z))
    with Path(".local/final155.ndjson" if final else ".local/scope155.ndjson" if scope else ".local/verify154.ndjson" if confirm else ".local/embed154.ndjson").open("x") as out:
        for i,(raw,p,g) in enumerate(zip(base.predict(z),scores,guard.predict(tf.transform(replies)))):
            print(json.dumps(dict(row=i+1,raw=raw,intent=head.classes_[p.argmax()],
                                  confidence=round(float(p.max()),5),guard=g)),file=out)
if __name__=="__main__":
    import argparse
    parser=argparse.ArgumentParser()
    parser.add_argument("--verify", action="store_true")
    parser.add_argument("--scope", action="store_true")
    parser.add_argument("--final",action="store_true")
    args=parser.parse_args()
    run(confirm=args.verify,scope=args.scope,final=args.final)
