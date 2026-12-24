"""Public, unrelated task queries used only as negative controls."""

import collections, csv, hashlib, json, subprocess, sys
from train import root, words


def source(name, sha):
    b = (root / name).read_bytes()
    assert hashlib.sha256(b).hexdigest() == sha
    return b.decode()


def dataset():
    top = source(
        "hinglish.tsv",
        "9f7bd4f80b15956143b4188a113981735264944ac825d6231b60cc2444533791",
    )
    for r in csv.DictReader(top.splitlines(), delimiter="\t"):
        yield "en", r["en_query"]
        yield "hinglish", r["cs_query"]
    for l, h in [
        ("hi", "9c91d20e7c095956a097e8d2962c0e4bd7029006f2031e86fc4af16f7fef8cb5"),
        ("ta", "247c9e74623f8e73e723f0dabd725c4504b3ca6690c4019c0c6e78f4a7aae77c"),
    ]:
        for a in json.loads(source(l + ".json", h))["data"]:
            for p in a["paragraphs"]:
                for q in p["qas"]:
                    yield l, q["question"]


seen = set(json.loads((root / "seen.json").read_text()))
prior = {
    "en": "tomorrow morning",
    "hi": "कल सुबह",
    "ta": "நாளை காலை",
    "hinglish": "kal subah",
}
data = list(dataset())
if "--reserved" in sys.argv:
    seen.update(" ".join(words(t)) for _, t in data)
    held = source(
        "validation.tsv",
        "c713c7fb367713c3a5ed65b727d3d6329dd944f1032e786b06bcaedcf3cdc332",
    )
    data = []
    for row in csv.DictReader(held.splitlines(), delimiter="\t"):
        data.extend([("en", row["en_query"]), ("hinglish", row["cs_query"])])
    print("reserved original count", len(data))
for flag in (False, True):
    rows = []
    for l, t in data:
        turns = ([prior[l]] if flag else []) + [t]
        rows.append(json.dumps(dict(lang=l, turns=turns)))
    result = subprocess.run(
        [sys.argv[1]],
        input="\n".join(rows) + "\n",
        text=True,
        check=True,
        capture_output=True,
    )
    stats = collections.defaultdict(collections.Counter)
    for (l, t), s in zip(data, result.stdout.splitlines(), strict=True):
        d = json.loads(s)
        if " ".join(words(t)) in seen:
            stats[l]["overlap"] += 1
            continue
        stats[l]["n"] += 1
        if d["Action"]:
            stats[l][d["Action"]] += 1
        if d["Offered"] or d["Early"] or d["Action"] or d["Duplicate"]:
            stats[l]["flag"] += 1
    print("pending", flag, {l: dict(v) for l, v in stats.items()}, flush=True)
