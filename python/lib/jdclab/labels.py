"""Labels a line of a job ad with its kind, by a local language model.

The kinds and how to tell them are docs/KINDS.md's, given to the model
whole, so that it reads the same definitions a person judging does
(roadmap 2026-0040, D2). The model is asked for one kind's name; its
answer is read as the first of the eight kinds it names, or none.
"""

import re

KINDS = (
    "summary",
    "role",
    "responsibilities",
    "requirements",
    "desirable",
    "benefits",
    "details",
    "boilerplate",
)

INSTRUCTIONS = """\
You label lines of job ads with their kind. The kinds, and how to tell \
them, are defined below. Follow the definitions exactly, the hard cases \
and the order for a line of two kinds included.

{kinds}

Answer with one kind's name only, in lower case: {names}."""


def messages(kinds_md: str, title: str, heading: str, line: str) -> list[dict]:
    """Returns the chat to ask a model for a line's kind: the definitions,
    then the line with its ad's title and its section's heading."""
    system = INSTRUCTIONS.format(kinds=kinds_md.strip(), names=", ".join(KINDS))
    ask = (
        f"Ad title: {title}\n"
        f"Section heading: {heading or '(none)'}\n"
        f"Line: {line}\n\n"
        "Kind:"
    )
    return [
        {"role": "system", "content": system},
        {"role": "user", "content": ask},
    ]


_word = re.compile(r"[a-z]+")


def kind_of(answer: str) -> str:
    """Returns the kind an answer names, the first of the eight in it, or ""
    if it names none."""
    for w in _word.findall(answer.lower()):
        if w in KINDS:
            return w
    return ""


def shared_prefix(a: list[int], b: list[int]) -> int:
    """Returns how many tokens two prompts open with alike: the length of
    the prefix a model can read once and reuse for every line."""
    n = 0
    for x, y in zip(a, b, strict=False):
        if x != y:
            break
        n += 1
    return n
