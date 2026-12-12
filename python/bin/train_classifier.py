"""Trains a small classifier of a line's kind, and runs it on the test lines.

It fine-tunes BASE, an encoder such as BAAI/bge-small-en-v1.5 or
distilbert-base-uncased, with a head for docs/KINDS.md's eight kinds, or
with --kinds 6 the six of roadmap 2026-0079's sieve, its labels mapped
to them, on
TRAIN, the examples cmd/trainset wrote (it was retired with the chunker,
roadmap 2026-0111; its files are kept): each line read with its
heading, as a pair. It trains on the examples whose split is train, and
after each pass over them measures the share of the val examples it
places rightly, keeping the best pass's model in OUT.

With --test LINES, the judged test set's lines as cmd/testset wrote
them, it then places each and writes OUT/test-labels.jsonl, one
{"id", "kind"} a line, as label_lines.py writes a model's labels, to be
scored the same way (roadmap 2026-0040, steps 5 and 6). It never trains
or tunes on those lines (D3).

The work is in jdclab.classify, which python/tests/test_classify.py
tests. From the lab's folder, with direnv on:

    python python/bin/train_classifier.py [--kinds 8|6] [--epochs N] [--limit N] [--device D] BASE TRAIN OUT [--test LINES]
"""

import argparse
import json
import random
import sys
import time
from pathlib import Path

import torch
from transformers import (
    AutoModelForSequenceClassification,
    AutoTokenizer,
    get_linear_schedule_with_warmup,
)

from jdclab.classify import batches, kinds, pair, per_kind, six


def read(path: str) -> list[dict]:
    with open(path, encoding="utf-8") as f:
        return [json.loads(line) for line in f]


class Classifier:
    """An encoder with a head for the eight kinds, and its tokenizer."""

    def __init__(self, base: str, device: str, max_len: int, labels: tuple[str, ...]):
        tok = AutoTokenizer.from_pretrained(base)
        if tok is None:
            raise SystemExit(f"{base} has no tokenizer")
        self.tok = tok
        self.model = AutoModelForSequenceClassification.from_pretrained(
            base,
            num_labels=len(labels),
            id2label=dict(enumerate(labels)),
            label2id={k: i for i, k in enumerate(labels)},
        ).to(device)
        self.labels = labels
        self.device = device
        self.max_len = max_len

    def encode(self, rows):
        heads, texts = zip(*(pair(r) for r in rows), strict=True)
        enc = self.tok(
            list(heads),
            list(texts),
            truncation=True,
            max_length=self.max_len,
            padding=True,
            return_tensors="pt",
        )
        return {k: v.to(self.device) for k, v in enc.items()}

    @torch.no_grad()
    def place(self, rows, size: int = 128) -> list[str]:
        self.model.eval()
        out: list[str] = []
        for b in batches(rows, size):
            logits = self.model(**self.encode(b)).logits
            out.extend(self.labels[i] for i in logits.argmax(-1).tolist())
        return out


def main() -> None:
    p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    p.add_argument("base")
    p.add_argument("train")
    p.add_argument("out")
    p.add_argument("--test", help="the judged test lines, to place once trained")
    p.add_argument(
        "--kinds",
        type=int,
        default=8,
        choices=(8, 6),
        help="eight kinds, or the sieve's six",
    )
    p.add_argument("--epochs", type=int, default=3)
    p.add_argument("--batch", type=int, default=32)
    p.add_argument("--lr", type=float, default=5e-5)
    p.add_argument("--max-len", type=int, default=128)
    p.add_argument("--seed", type=int, default=4006)
    p.add_argument(
        "--limit",
        type=int,
        default=0,
        help="train on this many examples only, to try it out",
    )
    p.add_argument(
        "--device", default="mps" if torch.backends.mps.is_available() else "cpu"
    )
    a = p.parse_args()

    random.seed(a.seed)
    torch.manual_seed(a.seed)
    labels = kinds(a.kinds)
    rows = read(a.train)
    if a.kinds == 6:
        rows = [{**r, "kind": six(r["kind"])} for r in rows]
    ids = {k: i for i, k in enumerate(labels)}
    train = [r for r in rows if r["split"] == "train"]
    val = [r for r in rows if r["split"] == "val"]
    if a.limit:
        random.shuffle(train)
        train, val = train[: a.limit], val[: max(a.limit // 10, 1)]
    print(
        f"{len(train)} to train on, {len(val)} to check against, on {a.device}",
        flush=True,
    )

    c = Classifier(a.base, a.device, a.max_len, labels)
    opt = torch.optim.AdamW(c.model.parameters(), lr=a.lr)
    steps = a.epochs * ((len(train) + a.batch - 1) // a.batch)
    sched = get_linear_schedule_with_warmup(opt, steps // 10, steps)
    out = Path(a.out)
    best = -1.0
    for epoch in range(1, a.epochs + 1):
        c.model.train()
        random.shuffle(train)
        start, total = time.time(), 0.0
        for i, b in enumerate(batches(train, a.batch), 1):
            y = torch.tensor([ids[r["kind"]] for r in b], device=a.device)
            loss = c.model(**c.encode(b), labels=y).loss
            loss.backward()
            opt.step()
            sched.step()
            opt.zero_grad()
            total += loss.item()
            if i % 200 == 0:
                print(
                    f"  epoch {epoch}, batch {i}, loss {total / i:.3f}, {time.time() - start:.0f} s",
                    flush=True,
                )
        guess = c.place(val)
        acc = sum(g == r["kind"] for g, r in zip(guess, val, strict=True)) / len(val)
        print(
            f"epoch {epoch}: val {100 * acc:.1f}% right, {time.time() - start:.0f} s",
            flush=True,
        )
        for k, (right, n) in per_kind((r["kind"] for r in val), guess).items():
            print(f"  {k:17} {right:5d} of {n:5d}")
        if acc > best:
            best = acc
            c.model.save_pretrained(out)
            c.tok.save_pretrained(out)
    print(f"best val {100 * best:.1f}%, kept in {out}", flush=True)

    if a.test:
        c.model = AutoModelForSequenceClassification.from_pretrained(out).to(a.device)
        lines = read(a.test)
        with open(out / "test-labels.jsonl", "w", encoding="utf-8") as f:
            for r, k in zip(lines, c.place(lines), strict=True):
                f.write(json.dumps({"id": r["id"], "kind": k}) + "\n")
        print(f"{len(lines)} test lines placed, in {out / 'test-labels.jsonl'}")


if __name__ == "__main__":
    sys.exit(main())
