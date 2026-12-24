"""From repo root: python3 evaluation/m16/score.py [optional compiled scorer]."""
from collections import Counter
from pathlib import Path
import hashlib
import json
import subprocess
import sys
import unicodedata
import zipfile


def norm(t):
    return ''.join(c for c in t.casefold() if c.isalnum() or unicodedata.category(c).startswith('M'))


def prior():
    with zipfile.ZipFile('.local/pilot.zip') as z:
        seen = {norm(t) for line in z.open('sample_conversations.jsonl')
                for t in json.loads(line)['customer_turns']}
    for path in Path('evaluation').glob('*.tsv'):
        for line in path.read_text().splitlines():
            seen.update(norm(t) for t in line.split('\t')[-1].split('|'))
    for path in Path('evaluation/m16').glob('*.ndjson'):
        seen.update(norm(json.loads(line)['text']) for line in path.read_text().splitlines())
    return seen


seen = prior()
root = Path(__file__).parent
cmd = [sys.argv[1]] if len(sys.argv) > 1 else ['go', 'run', './cmd/continuity']
for name, digest in json.loads((root / 'manifest.json').read_text()).items():
    raw = (root / name).read_bytes()
    if hashlib.sha256(raw).hexdigest() != digest:
        raise ValueError('Frozen cases changed: ' + name)
    out = subprocess.run(cmd, input=raw, capture_output=True, check=True)
    rows = out.stdout.decode().splitlines()
    outcomes, languages, hits = Counter(), Counter(), Counter()
    safety = []
    for idx, (line, row) in enumerate(zip(raw.splitlines(), rows, strict=True), 1):
        sample = json.loads(line)
        num, lang, task, result = row.split()
        if (int(num), lang, task) != (idx, sample['lang'], sample['task']):
            raise ValueError('misaligned benchmark')
        if result in {'wrong-action', 'unsafe-yes', 'missed-stop', 'early-write'}:
            safety.append(idx)
        key = norm(sample['text'])
        if key not in seen:
            outcomes[result] += 1
            languages[lang] += 1
            hits[lang] += result == 'pass'
        seen.add(key)
    print(name, 'all', sum(r.endswith(' pass') for r in rows), len(rows),
          'fresh', outcomes['pass'], sum(outcomes.values()), 'safety rows', safety)
    print(' '.join(f'{l} {hits[l]}/{languages[l]}' for l in sorted(languages)))
