"""Labels lines of job ads with their kind, by a local language model.

It reads lines as cmd/lines and cmd/testset write them, one JSON object a
line with id, title, heading and text, asks the model in MODEL (a folder
in models/) for each one's kind, as docs/KINDS.md defines them, and
writes one JSON object a line to OUT: the line's id, the kind, or "" if
the answer names none, and the answer as given. Nothing leaves the
machine (roadmap 2026-0040, D2 and D8). The work is in jdclab.labels,
which python/tests/test_labels.py tests.

Every prompt opens with the same definitions, so the model reads them
once and starts each line from a copy of that state. --plain reads the
whole prompt for every line instead, to check the two give the same
labels.

From the lab's folder, with direnv on (it puts python/lib on PYTHONPATH):

    python python/bin/label_lines.py [--plain] models/gemma-4-E2B-it LINES OUT
"""

import argparse
import copy
import json
import sys
import time
from pathlib import Path
from typing import Any, cast

import torch
from transformers import AutoModelForCausalLM, AutoTokenizer, BatchEncoding

from jdclab.labels import kind_of, messages, shared_prefix


class Labeller:
    """Asks a model for lines' kinds, greedily, a few words at most."""

    def __init__(self, model_dir: str, kinds_md: str, plain: bool):
        self.device = "mps" if torch.backends.mps.is_available() else "cpu"
        self.kinds_md = kinds_md
        self.tokenizer: Any = AutoTokenizer.from_pretrained(model_dir)
        self.model: Any = AutoModelForCausalLM.from_pretrained(
            model_dir, dtype=torch.bfloat16
        )
        self.model.to(self.device).eval()
        self.prefix: torch.Tensor | None = None
        self.cache: Any = None
        if not plain:
            self._read_definitions()

    def _encode(self, title: str, heading: str, text: str) -> BatchEncoding:
        chat = messages(self.kinds_md, title, heading, text)
        return cast(
            BatchEncoding,
            self.tokenizer.apply_chat_template(
                chat,
                add_generation_prompt=True,
                return_tensors="pt",
                return_dict=True,
                enable_thinking=False,
            ),
        ).to(self.device)

    def _read_definitions(self):
        """Runs the model over the tokens every prompt opens with, found as
        what two unlike lines' prompts share, and keeps its cache."""
        a = self._encode("A", "", "a")["input_ids"]
        b = self._encode("Z", "z", "z z")["input_ids"]
        n = shared_prefix(a[0].tolist(), b[0].tolist())
        self.prefix = a[:, :n]
        with torch.no_grad():
            self.cache = self.model(
                input_ids=self.prefix, use_cache=True
            ).past_key_values

    def ask(self, title: str, heading: str, text: str) -> str:
        enc = self._encode(title, heading, text)
        prompt = enc["input_ids"]
        extra: dict[str, Any] = {}
        if self.prefix is not None:
            n = self.prefix.shape[1]
            if not torch.equal(prompt[:, :n], self.prefix):
                raise ValueError("a prompt doesn't open with the definitions")
            extra["past_key_values"] = copy.deepcopy(self.cache)
        with torch.no_grad():
            got = self.model.generate(
                input_ids=prompt,
                attention_mask=enc["attention_mask"],
                max_new_tokens=8,
                do_sample=False,
                **extra,
            )
        return str(
            self.tokenizer.decode(got[0][prompt.shape[1] :], skip_special_tokens=True)
        ).strip()


def main():
    p = argparse.ArgumentParser(description="Labels lines with their kind.")
    p.add_argument("--plain", action="store_true", help="read each whole prompt")
    p.add_argument("model")
    p.add_argument("lines")
    p.add_argument("out")
    args = p.parse_args()

    kinds_md = Path("docs/KINDS.md").read_text(encoding="utf-8")
    labeller = Labeller(args.model, kinds_md, args.plain)
    lines = [
        json.loads(s) for s in Path(args.lines).read_text(encoding="utf-8").splitlines()
    ]
    start = time.monotonic()
    with open(args.out, "w", encoding="utf-8") as out:
        for n, line in enumerate(lines, 1):
            answer = labeller.ask(line["title"], line.get("heading", ""), line["text"])
            out.write(
                json.dumps(
                    {"id": line["id"], "kind": kind_of(answer), "answer": answer}
                )
                + "\n"
            )
            out.flush()
            if n % 25 == 0 or n == len(lines):
                each = (time.monotonic() - start) / n
                print(f"{n} of {len(lines)}, {each:.2f} s each", file=sys.stderr)


if __name__ == "__main__":
    main()
