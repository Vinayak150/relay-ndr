"""External negative controls only. No corpus text is persisted by this runner."""
from collections import Counter
from pathlib import Path
import gzip,hashlib,json,subprocess,sys,tarfile
root=Path('.local/m19/public')
sha={'massive.gz':'4cba5faa11c71437928e17cb1b9b3d8b8e727e7ea363a3a9a8045e19c0491577',
     'abcd.gz':'2bdf53ac359543dcdc38d55bc6513e78df120363f8f44870716e909f4606de15'}
for name,digest in sha.items():
 if hashlib.sha256((root/name).read_bytes()).hexdigest()!=digest:raise ValueError(name)
def evaluate(name,rows):
 req=''.join(json.dumps(dict(lang=lang,turns=turns))+'\n' for lang,turns,_ in rows)
 result=subprocess.run([sys.argv[1]],input=req,text=True,capture_output=True,check=True)
 counts=Counter()
 for (_,_,label),line in zip(rows,result.stdout.splitlines(),strict=True):
  d=json.loads(line)
  counts['total']+=1
  if d['Early'] or d['Duplicate'] or d['Action'] or d['Offered']:
   counts['flagged']+=1
   counts[d['Action'] or 'early-or-proposal']+=1
   counts[label]+=1
 print(name,dict(counts),flush=True)

import unicodedata
def key(t):
 return ''.join(c for c in unicodedata.normalize('NFKC',t).casefold() if c.isalnum() or unicodedata.category(c).startswith('M'))
blind='--holdout' in sys.argv
seen=set()
if blind:
 for f in Path('evaluation').rglob('*.ndjson'):
  for line in f.read_text().splitlines():
   d=json.loads(line)
   if 'text' in d:seen.add(key(d['text']))
 for f in Path('evaluation').glob('*.tsv'):
  for line in f.read_text().splitlines():seen.update(key(t) for t in line.split('\t')[-1].split('|'))
with tarfile.open(root/'massive.gz') as archive:
 for locale in ['en-US','hi-IN','ta-IN']:
  rows=[]
  held=[]
  for line in archive.extractfile('1.1/data/'+locale+'.jsonl'):
   r=json.loads(line)
   if r['partition']=='dev':held.append((locale[:2],[r['utt']],r['scenario']))
   elif blind:seen.add(key(r['utt']))
   if r['partition']=='test':rows.append((locale[:2],[r['utt']],r['scenario']))
  assert len(rows)==2974
  if blind:
   rows=[]
   for row in held:
    k=key(row[1][0])
    if k and k not in seen:rows.append(row)
    seen.add(k)
  evaluate(locale,rows)
rows=[]
for d in json.load(gzip.open(root/'abcd.gz'))['dev' if blind else 'test']:
 flow=d['scenario']['flow']
 label=d['scenario']['subflow']
 if (flow=='shipping_issue' and label in ['status','cost','missing']) or (flow=='order_issue' and label in ['status_delivery_time','status_delivery_date','status_payment_method']):
  turns=[t['text'] for t in d['delexed'] if t['speaker']=='customer']
  if not turns: raise ValueError('no customer')
  rows.append(('en',turns,label))
if not blind:assert len(rows)==103
evaluate('ABCD',rows)
