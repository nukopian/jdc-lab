"""A small classifier of a line's kind: the pieces python/bin/train_classifier.py
trains and runs it with (roadmap 2026-0040, step 6).

A line is read with its section's heading, as a pair, heading first, so
that the heading informs the line as it does a reader (D1). The kinds
are docs/KINDS.md's eight, in jdclab.labels' order.
"""

from collections import Counter
from collections.abc import Iterable, Iterator, Sequence

from jdclab.labels import KINDS

ID = {k: i for i, k in enumerate(KINDS)}


def pair(row: dict) -> tuple[str, str]:
    """Returns a line's heading and text, the pair the classifier reads; a
    line with no heading has an empty one."""
    return row.get("heading") or "", row["text"]


def batches(rows: Sequence[dict], size: int) -> Iterator[Sequence[dict]]:
    """Yields rows in runs of size, the last perhaps shorter."""
    for i in range(0, len(rows), size):
        yield rows[i : i + size]


def per_kind(gold: Iterable[str], guess: Iterable[str]) -> dict[str, tuple[int, int]]:
    """Returns, for each kind in gold, how many lines of it were guessed
    right, and how many there were."""
    right: Counter[str] = Counter()
    seen: Counter[str] = Counter()
    for g, p in zip(gold, guess, strict=True):
        seen[g] += 1
        right[g] += g == p
    return {k: (right[k], seen[k]) for k in sorted(seen)}
