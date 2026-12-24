"""Induce residual topic evidence from training slots, excluding dates and personal entities."""
import collections
import csv
import hashlib
import re
import sys
from pathlib import Path

sys.path.insert(0, 'evaluation/m27')
from train import words, training

source = Path('.local/m27/train.tsv')
assert hashlib.sha256(source.read_bytes()).hexdigest() == '8bcf9a01e467a97195631f1ec9983af27ef9a752b6d8f8537764e81814102360'
excluded = {w for _, text in training() for w in words(text)}
signals = collections.Counter()
total = collections.Counter()
for row in csv.DictReader(source.open(), delimiter='\t'):
    for lang in ('en', 'cs'):
        total.update(set(words(row[lang+'_query'])))
        for tag, span in re.findall(r'\[SL:(\w+) ([^\[\]]+)\]', row[lang+'_parse']):
            tokens = words(span)
            if tag.startswith('DATE_TIME'):
                excluded.update(tokens)
            elif tag.startswith(('WEATHER_', 'ROAD_CONDITION','WEATHER_TEMPERATURE_UNIT')):
                signals.update(set(tokens))
# Require that the concept usually acts as an argument of an unrelated task.
vocab = sorted(w for w,n in signals.items() if n>=2 and n*2>=total[w] and len(w)>=3 and w not in excluded and w.isalpha())
Path('internal/chat/support29.txt').write_text('\n'.join(vocab)+'\n')
