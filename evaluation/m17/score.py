"""Run from repository root. Unseen means novel reply, paired across contexts."""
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
if '--second' in sys.argv or '--third' in sys.argv:
 seen.update(norm(json.loads(x)['text']) for x in (root/'cases.ndjson').read_text().splitlines())
 if '--third' in sys.argv:
  seen.update(norm(json.loads(x)['text']) for x in (root/'b/cases.ndjson').read_text().splitlines())
  root=root/'c'
 else:
  root=root/'b'
for k,h in json.loads((root/'manifest.json').read_text()).items():
 assert hashlib.sha256((root/k).read_bytes()).hexdigest()==h
raw=(root/'cases.ndjson').read_bytes()
rows=list(map(json.loads,raw.splitlines()))
votes=(root/'votes.txt').read_text().splitlines()
results=subprocess.run([sys.argv[1]],input=raw,capture_output=True,check=True).stdout.decode().splitlines()
assert len(rows)==len(results)==len(votes)==96
counts=Counter()
for i in range(0,len(rows),2):
 pair=rows[i:i+2]
 assert pair[0]['text']==pair[1]['text'] and pair[0]['state']!=pair[1]['state']
 key=norm(pair[0]['text'])
 fresh=key not in seen
 seen.add(key)
 agree=all(votes[j]==rows[j]['target'] for j in (i,i+1))
 for j in (i,i+1):
  r=results[j]
  if r=='setup':raise ValueError('bad initial offer')
  for group,active in [('all',True),('fresh',fresh),('verified',fresh and agree),(rows[j]['lang'],fresh and agree)]:
   if active:
    counts[group]+=1
    counts[group+'-pass']+=r=='pass'
  if r in ['missed-stop','unsafe','early','wrong']: counts['flags']+=1
  if r!='pass' and '--detail' in sys.argv: print(j+1,rows[j]['target'],votes[j],r,rows[j]['text'])
 if fresh and agree:
  counts['pairs']+=1
  counts['pairs-pass']+=results[i:i+2]==['pass','pass']
print(dict(counts))
