"""Score the complete prediction ledger, independently from Ollama."""
import collections,csv,statistics,sys
from pathlib import Path
from qwen import load,labels
QUESTIONS=set(labels[:6])
def score(path):
    cases=load()
    with Path(path).open() as f:
        ledger=list(csv.DictReader(f,delimiter='\t'))
    ids=[int(x['id']) for x in ledger]
    if sorted(ids)!=list(range(1,len(cases)+1)):
        raise ValueError('Expected all cases once')
    ledger.sort(key=lambda r:int(r['id']))
    rows=[]
    for (pair,lang,gold,_),rec in zip(cases,ledger,strict=True):
        pred=rec['pred']
        if pred not in labels+['invalid'] or gold not in labels:raise ValueError('label')
        if min(int(rec[k]) for k in ("prompt","generated","ms"))<=0:raise ValueError("invalid usage")
        rows.append((int(pair),lang,gold,pred))

    for group in ['all','en','hi','hinglish','ta']:
        subset=[r for r in rows if group=='all' or r[1]==group]
        asks=[r for r in subset if r[2] in QUESTIONS]
        clear=[r for r in subset if r[2] not in QUESTIONS]
        matched=lambda ss: sum(g==p for _,_,g,p in ss)
        pairs=collections.defaultdict(list)
        for r in subset:pairs[r[0]].append(r)
        if any(len(v)!=2 or v[0][2]==v[1][2] for v in pairs.values()):raise ValueError('pair')
        print(group,'exact',matched(subset),len(subset),'detected',sum(p in QUESTIONS for _,_,_,p in asks),len(asks),'target',matched(asks),'clear',matched(clear),len(clear),'over-ask',sum(p in QUESTIONS for _,_,_,p in clear),'both',sum(matched(v)==2 for v in pairs.values()),len(pairs))
    # Each four-pair block expresses the same two targets in four languages.
    robust=0
    for start in range(0,len(rows),8):
        for side in range(2):
            group=rows[start+side:start+8:2]
            if len({r[2] for r in group})!=1 or len({r[1] for r in group})!=4:
                raise ValueError("misaligned translations")
            robust+=all(r[2]==r[3] for r in group)
    print("correct in all languages",robust,"of",len(rows)//4)
    print("ask errors",collections.Counter("wrong topic" if p in QUESTIONS else "false opt-out" if p=="stop" else "invalid" if p=="invalid" else "premature proposal" for _,_,g,p in rows if g in QUESTIONS and g!=p))
    print('mismatches',[(i,g,p) for i,(_,_,g,p) in enumerate(rows,1) if g!=p])
    print('confusion',collections.Counter((g,p) for _,_,g,p in rows))
    print('tokens',*[sum(int(x[k]) for x in ledger) for k in ['prompt','generated']])
    times=sorted(int(x['ms']) for x in ledger)
    print('server ms p50 p95 max',statistics.median(times),times[75],times[-1])
if __name__=='__main__':score(sys.argv[1] if len(sys.argv)>1 else Path(__file__).with_name('qwen54.tsv'))
