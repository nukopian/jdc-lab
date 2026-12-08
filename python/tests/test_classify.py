from jdclab.classify import ID, SIX, batches, kinds, pair, per_kind, six
from jdclab.labels import KINDS


def test_ids_cover_every_kind_in_order():
    assert [ID[k] for k in KINDS] == list(range(8))


def test_pair_puts_the_heading_first_and_allows_none():
    assert pair({"heading": "The Role", "text": "Drive a forklift"}) == (
        "The Role",
        "Drive a forklift",
    )
    assert pair({"text": "£30,000"}) == ("", "£30,000")
    assert pair({"heading": None, "text": "x"}) == ("", "x")


def test_batches_keeps_every_row():
    rows = [{"i": i} for i in range(5)]
    assert [len(b) for b in batches(rows, 2)] == [2, 2, 1]


def test_per_kind_counts_right_of_each_gold_kind():
    got = per_kind(["role", "role", "details"], ["role", "summary", "details"])
    assert got == {"details": (1, 1), "role": (1, 2)}


def test_six_merges_the_pairs_only():
    assert six("responsibilities") == "role"
    assert six("desirable") == "requirements"
    assert [six(k) for k in SIX] == list(SIX)
    assert {six(k) for k in KINDS} == set(SIX)


def test_kinds_are_eight_or_six():
    assert kinds(8) == KINDS
    assert kinds(6) == SIX
    try:
        kinds(7)
    except ValueError:
        pass
    else:
        raise AssertionError("kinds(7) should be refused")
