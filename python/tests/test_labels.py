from jdclab.labels import KINDS, kind_of, messages, shared_prefix


def test_kinds_are_kinds_md_eight():
    assert len(KINDS) == 8
    assert "boilerplate" in KINDS and "desirable" in KINDS


def test_kind_of_reads_the_first_kind_named():
    assert kind_of("benefits") == "benefits"
    assert kind_of("Requirements.") == "requirements"
    assert kind_of("**Kind:** details") == "details"
    assert kind_of("role, or responsibilities") == "role"
    assert kind_of("I can't tell") == ""
    assert kind_of("") == ""


def test_messages_give_the_definitions_and_the_line():
    ms = messages("# What each kind of line is\n", "Welder", "", "MIG welding")
    assert [m["role"] for m in ms] == ["system", "user"]
    assert "# What each kind of line is" in ms[0]["content"]
    assert "boilerplate" in ms[0]["content"]
    assert "Ad title: Welder" in ms[1]["content"]
    assert "Section heading: (none)" in ms[1]["content"]
    assert "Line: MIG welding" in ms[1]["content"]


def test_shared_prefix_counts_the_tokens_two_prompts_open_with():
    assert shared_prefix([1, 2, 3, 4], [1, 2, 9, 4]) == 2
    assert shared_prefix([1, 2], [1, 2, 3]) == 2
    assert shared_prefix([5], [6]) == 0
    assert shared_prefix([], [1]) == 0
