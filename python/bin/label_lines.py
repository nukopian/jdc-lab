"""Labels lines of job ads with their kind, by a local language model.

It reads lines as cmd/lines and cmd/testset write them, one JSON object a
line with id, title, heading and text, asks the model in MODEL (a folder
in models/) for each one's kind, as docs/KINDS.md defines them, and
writes one JSON object a line to OUT: the line's id, the kind, or "" if
the answer names none, and the answer as given. Nothing leaves the
machine (roadmap 2026-0040, D2 and D8). The work is in jdclab.labels,
which python/tests/test_labels.py tests.

From the lab's folder, with direnv on (it puts python/lib on PYTHONPATH):

    python python/bin/label_lines.py models/gemma-4-E2B-it LINES OUT
"""

import json
import sys
import time
from pathlib import Path
from typing import Any, cast

import torch
from transformers import AutoModelForCausalLM, AutoTokenizer, BatchEncoding

from jdclab.labels import kind_of, messages


def ask(model, tokenizer, chat: list[dict], device: str) -> str:
    """Returns the model's answer to a chat, greedily, a few words at most."""
    enc = cast(
        BatchEncoding,
        tokenizer.apply_chat_template(
            chat,
            add_generation_prompt=True,
            return_tensors="pt",
            return_dict=True,
            enable_thinking=False,
        ),
    ).to(device)
    prompt = enc["input_ids"]
    with torch.no_grad():
        got = model.generate(
            input_ids=prompt,
            attention_mask=enc["attention_mask"],
            max_new_tokens=8,
            do_sample=False,
        )
    return str(
        tokenizer.decode(got[0][prompt.shape[1] :], skip_special_tokens=True)
    ).strip()


def main():
    if len(sys.argv) != 4:
        sys.exit("usage: label_lines.py MODEL LINES OUT")
    model_dir, lines_path, out_path = sys.argv[1:]
    kinds_md = Path("docs/KINDS.md").read_text(encoding="utf-8")
    device = "mps" if torch.backends.mps.is_available() else "cpu"
    tokenizer: Any = AutoTokenizer.from_pretrained(model_dir)
    model: Any = AutoModelForCausalLM.from_pretrained(
        model_dir, dtype=torch.bfloat16, device_map=device
    )
    model.eval()

    lines = [
        json.loads(s) for s in Path(lines_path).read_text(encoding="utf-8").splitlines()
    ]
    start = time.monotonic()
    with open(out_path, "w", encoding="utf-8") as out:
        for n, line in enumerate(lines, 1):
            chat = messages(
                kinds_md, line["title"], line.get("heading", ""), line["text"]
            )
            answer = ask(model, tokenizer, chat, device)
            out.write(
                json.dumps(
                    {"id": line["id"], "kind": kind_of(answer), "answer": answer}
                )
                + "\n"
            )
            if n % 25 == 0 or n == len(lines):
                each = (time.monotonic() - start) / n
                print(f"{n} of {len(lines)}, {each:.2f} s each", file=sys.stderr)


if __name__ == "__main__":
    main()
