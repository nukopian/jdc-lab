"""Exports a trained classifier to ONNX, for Go to run (roadmap 2026-0036).

MODEL is a folder train_classifier.py wrote, such as
models/classifier-bge-small-six. Into it this writes:

- model.onnx: inputs input_ids, attention_mask and token_type_ids
  (int64, [batch, length], both dynamic), output logits ([batch, kinds]);
- vocab.txt: the tokenizer's vocabulary, a piece a line in id order, as
  BERT's own files are, for internal/wordpiece to read;
- labels.txt: the kinds, a line each in the order of the logits.

It then runs a few pairs through PyTorch and ONNX Runtime and stops if
their logits differ by more than 1e-4.

With --pairs IN OUT, it also writes, for each line of IN (JSON with
"text" and an optional "heading", as cmd/lines and cmd/testset write),
Python's encoding of the pair and, with --logits, the model's logits, a
JSON line each: {"id", "input_ids", "token_type_ids", "attention_mask"
[, "logits"]}. Go's tokenizer and classifier are held to it (D2). Each
pair is encoded alone, unpadded; logits come from batches padded as
train_classifier.py pads them.

From the lab's folder, with direnv on:

    python python/bin/export_classifier.py MODEL [--pairs IN OUT [--logits]]
"""

import argparse
import json
import sys
from pathlib import Path

import numpy as np
import onnxruntime as ort
import torch
from transformers import AutoModelForSequenceClassification, AutoTokenizer

from jdclab.classify import batches, pair

MAX_LEN = 128
INPUTS = ("input_ids", "attention_mask", "token_type_ids")


def export(model, tok, out: Path) -> None:
    """Writes model.onnx, vocab.txt and labels.txt into out."""
    enc = tok(
        ["Benefits", ""],
        ["25 days' holiday", "A second, longer line to pad against."],
        truncation=True,
        max_length=MAX_LEN,
        padding=True,
        return_tensors="pt",
    )
    dyn = {0: "batch", 1: "length"}
    torch.onnx.export(
        model,
        (),
        str(out / "model.onnx"),
        kwargs={k: enc[k] for k in INPUTS},
        input_names=list(INPUTS),
        output_names=["logits"],
        dynamic_axes={**{k: dyn for k in INPUTS}, "logits": {0: "batch"}},
        dynamo=False,
        opset_version=17,
    )
    vocab = tok.get_vocab()
    pieces = sorted(vocab, key=vocab.__getitem__)
    if [vocab[p] for p in pieces] != list(range(len(pieces))):
        raise SystemExit("the vocabulary's ids aren't 0 to n-1")
    (out / "vocab.txt").write_text("".join(p + "\n" for p in pieces), "utf-8")
    labels = [model.config.id2label[i] for i in range(model.config.num_labels)]
    (out / "labels.txt").write_text("".join(k + "\n" for k in labels), "utf-8")


def logits(model, tok, rows, size: int = 128) -> np.ndarray:
    """PyTorch's logits for rows, in batches padded to the longest."""
    out = []
    with torch.no_grad():
        for b in batches(rows, size):
            heads, texts = zip(*(pair(r) for r in b), strict=True)
            enc = tok(
                list(heads),
                list(texts),
                truncation=True,
                max_length=MAX_LEN,
                padding=True,
                return_tensors="pt",
            )
            out.append(model(**{k: enc[k] for k in INPUTS}).logits.numpy())
    return np.concatenate(out)


def check(model, tok, path: Path) -> float:
    """The largest difference between PyTorch's and ONNX Runtime's logits
    on a few pairs."""
    rows = [
        {"heading": "Benefits", "text": "25 days' holiday plus bank holidays"},
        {"text": "We are an equal opportunities employer."},
        {"heading": "About You", "text": "Café experience, naïve résumé " * 40},
    ]
    want = logits(model, tok, rows)
    s = ort.InferenceSession(str(path), providers=["CPUExecutionProvider"])
    heads, texts = zip(*(pair(r) for r in rows), strict=True)
    enc = tok(
        list(heads),
        list(texts),
        truncation=True,
        max_length=MAX_LEN,
        padding=True,
        return_tensors="np",
    )
    (got,) = s.run(["logits"], {k: enc[k].astype(np.int64) for k in INPUTS})
    return float(np.abs(got - want).max())


def main() -> None:
    p = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    p.add_argument("model")
    p.add_argument("--pairs", nargs=2, metavar=("IN", "OUT"))
    p.add_argument("--logits", action="store_true", help="with --pairs")
    a = p.parse_args()

    out = Path(a.model)
    tok = AutoTokenizer.from_pretrained(out)
    if tok is None:
        raise SystemExit(f"{out} has no tokenizer")
    model = AutoModelForSequenceClassification.from_pretrained(out).eval()
    export(model, tok, out)
    diff = check(model, tok, out / "model.onnx")
    print(f"{out}/model.onnx written; ONNX Runtime within {diff:.1e} of PyTorch")
    if diff > 1e-4:
        sys.exit("too far apart")

    if a.pairs:
        with open(a.pairs[0], encoding="utf-8") as f:
            rows = [json.loads(line) for line in f]
        ls = logits(model, tok, rows) if a.logits else None
        with open(a.pairs[1], "w", encoding="utf-8") as f:
            for n, r in enumerate(rows):
                h, t = pair(r)
                # As a batch of one, as train_classifier.py encodes: alone,
                # an empty line would be read as no line at all.
                e = tok([h], [t], truncation=True, max_length=MAX_LEN)
                rec = {"id": r.get("id", str(n))} | {k: e[k][0] for k in INPUTS}
                if ls is not None:
                    rec["logits"] = ls[n].tolist()
                f.write(json.dumps(rec) + "\n")
        print(f"{len(rows)} pairs written to {a.pairs[1]}")


if __name__ == "__main__":
    main()
