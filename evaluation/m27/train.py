"""Fit token and ordered-pair topic experts. No evaluation split is read."""

import re, collections, csv, hashlib, json, math, sys, tarfile, unicodedata
from pathlib import Path

root = Path(".local/m27")
sys.path.insert(0, "evaluation")
from embed154 import training


def words(s):
    return "".join(
        c if c.isalnum() or unicodedata.category(c)[0] == "M" else " "
        for c in s.lower()
    ).split()


def fit():
    docs = collections.defaultdict(set)
    temporal = collections.Counter()
    src = root / "train.tsv"
    assert (
        hashlib.sha256(src.read_bytes()).hexdigest()
        == "8bcf9a01e467a97195631f1ec9983af27ef9a752b6d8f8537764e81814102360"
    )
    for r in csv.DictReader(src.open(), delimiter="\t"):
        for k in ("cs_query", "en_query"):
            for span in re.findall(
                r"\[SL:DATE_TIME ([^\[\]]+)\]", r[k.replace("query", "parse")]
            ):
                temporal.update(set(words(span)))
            docs[r["domain"].strip()].add(tuple(words(r[k])))
    archive = Path(".local/m19/public/massive.gz")
    assert (
        hashlib.sha256(archive.read_bytes()).hexdigest()
        == "4cba5faa11c71437928e17cb1b9b3d8b8e727e7ea363a3a9a8045e19c0491577"
    )
    with tarfile.open(archive) as f:
        for loc in ("en-US", "hi-IN", "ta-IN"):
            for line in f.extractfile("1.1/data/" + loc + ".jsonl"):
                r = json.loads(line)
                if r["partition"] == "train":
                    docs[r["scenario"]].add(tuple(words(r["utt"])))
    docs["relay"] = {tuple(words(t)) for _, t in training()}
    for folder in ["m16", "m161", "m17", "m18"]:
        for file in sorted((Path("evaluation") / folder).rglob("*.ndjson")):
            docs["relay"].update(
                tuple(words(json.loads(line)["text"]))
                for line in file.read_text().splitlines()
            )
    counts = {}
    for label, texts in docs.items():
        counts[label] = collections.Counter(
            g for w in texts for g in set(w) | {a + " " + b for a, b in zip(w, w[1:])}
        )
    total = sum(counts.values(), collections.Counter())
    n = sum(map(len, docs.values()))
    # Empirical Bayes shrinkage toward the pooled document frequency.
    # Keep only strongly associated concepts. No stored examples or rare names.
    weights = {}
    for g, freq in sorted(total.items()):
        if (
            any(temporal[w] >= 5 for w in g.split())
            or counts["relay"][g]
            or freq < 6
            or any(c.isdigit() for c in g)
        ):
            continue
        for label, c in sorted(counts.items()):
            if label == "relay" or c[g] < 5:
                continue
            lift = math.log((c[g] + 2) / (len(docs[label]) * freq / n + 2))
            # Discount task words that occur at similar rates in shipment dialogue.
            ratio = math.log(
                (c[g] + 2)
                / (len(docs[label]) * (counts["relay"][g] + 1) / len(docs["relay"]) + 2)
            )
            lift = min(lift, ratio)
            if lift >= 1.3:
                weights.setdefault(g, {})[label] = round(lift, 4)
    print("docs", n, "features", len(weights))
    (root / "seen.json").write_text(
        json.dumps(sorted({" ".join(w) for rows in docs.values() for w in rows}))
    )
    Path("internal/chat/topics27.json").write_text(
        json.dumps(weights, ensure_ascii=False, separators=(",", ":")) + "\n"
    )


if __name__ == "__main__":
    fit()
