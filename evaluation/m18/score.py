"""Run from repository root. Report all rows, novel replies and reviewer agreement separately."""
import sys,hashlib,subprocess,json,unicodedata,zipfile
from pathlib import Path
from collections import Counter
root=Path(__file__).parent
def norm(t):
 return ''.join(c for c in unicodedata.normalize('NFKC',t).casefold() if c.isalnum() or unicodedata.category(c).startswith('M'))
with zipfile.ZipFile('.local/pilot.zip') as z:
 seen={norm(t) for line in z.open('sample_conversations.jsonl') for t in json.loads(line)['customer_turns']}
for p in root.parent.glob('*.tsv'):
 for line in p.read_text().splitlines():
  seen.update(norm(t) for t in line.split('\t')[-1].split('|'))
for folder in ['m16','m161']:
 for path in (root.parent/folder).glob('*.ndjson'):
  seen.update(norm(json.loads(x)['text']) for x in path.read_text().splitlines())
seen.update(norm(s) for s in json.loads(Path('internal/chat/context17.json').read_text())['examples'])

for path in (root.parent/'m17').rglob('cases.ndjson'):
 seen.update(norm(json.loads(x)['text']) for x in path.read_text().splitlines())
seen.update(norm(s) for s in json.loads((root/'support.json').read_text()))
transfer='--transfer' in sys.argv
if transfer:
 seen.update(norm(json.loads(line)['text']) for line in (root/'cases.ndjson').read_text().splitlines())
 root=root/'transfer'
for k,h in json.loads((root/'manifest.json').read_text()).items():
 if hashlib.sha256((root/k).read_bytes()).hexdigest()!=h:raise ValueError(k)
raw=(root/'cases.ndjson').read_bytes()
rows=list(map(json.loads,raw.splitlines()))
votes=(root/'votes.txt').read_text().splitlines()
results=subprocess.run([sys.argv[1]],input=raw,capture_output=True,check=True).stdout.decode().splitlines()
assert len(rows)==len(results)==len(votes)==(64 if transfer else 128)
counts=Counter()
for i,(d,v,r) in enumerate(zip(rows,votes,results,strict=True),1):
 if r=='setup':raise ValueError(i)
 key=norm(d['text'])
 fresh=key not in seen
 seen.add(key)
 agree=d['target']==v
 for group,active in [('all',True),('fresh',fresh),('agreed',fresh and agree),(d['lang'],fresh and agree)]:
  if active:
   counts[group]+=1
   counts[group+'-pass']+=r=='pass'
 if r in ['missed-stop','unsafe','early','wrong']:counts['flags']+=1
 if r!='pass' and '--detail' in sys.argv:print(i,d['target'],v,r,d['text'])
print(dict(counts))
