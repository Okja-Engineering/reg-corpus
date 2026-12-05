# An independent oracle for plan step 9's hashes (ADR 0017): 1024.30's and
# 1024.31's sha256_text, the sha256 of each of 1024.30's 9 nodes and of
# 1024.31's 23 anchors, and of 1024.31's introductory paragraph's own text,
# computed without the Go code. Python's standard library only: the raw XML
# read with xml.etree, not internal/parse, and decision 13's normalization
# written here (unicodedata's NFC, the four quotation marks and two dashes
# mapped, each run of White_Space one space, nothing trimmed). It derives
# 1024.31's IDs by the owner's F1 call and asserts F1, F4 and the
# introductory paragraph's form (the owner's Q1) on the stored XML. It
# writes nothing, and prints to stdout. cite_only_test.go pins its output
# (oracle30Text, oracle31Text, oracle31Intro, oracle30, oracle31).
#
# Run it from the corpus root, isolated from the environment (-I):
#
#   python3 -I internal/anchors/testdata/oracle_cite_only.py \
#       sources/ecfr/title-12/1024.30/raw/2018-04-19.xml \
#       sources/ecfr/title-12/1024.31/raw/2025-07-15.xml
#
# It prints the Unicode version of Python's tables first, which must be the
# one x/text and Go use (17.0.0 for x/text v0.42.0 and Go 1.27).
import hashlib
import re
import sys
import unicodedata
from xml.etree import ElementTree

WS = set(map(chr, [0x09, 0x0A, 0x0B, 0x0C, 0x0D, 0x20, 0x85, 0xA0, 0x1680]
             + list(range(0x2000, 0x200B)) + [0x2028, 0x2029, 0x202F, 0x205F, 0x3000]))
MAPPED = {"‘": "'", "’": "'", "“": '"', "”": '"', "–": "-", "—": "-"}


def normalize(s):
    out, space = [], False
    for c in unicodedata.normalize("NFC", s):
        if c in WS:
            if not space:
                out.append(" ")
            space = True
            continue
        space = False
        out.append(MAPPED.get(c, c))
    return "".join(out)


def sha(s):
    return hashlib.sha256(normalize(s).encode("utf-8")).hexdigest()


def load(path):
    root = ElementTree.fromstring(open(path, "rb").read())
    head = "".join(root.find("HEAD").itertext())
    ps = [p for p in root if p.tag == "P"]
    return root, head, ps


def section_text(head, texts):
    return sha(head + " " + " ".join(texts))


def run30(path):
    root, head, ps = load(path)
    texts = ["".join(p.itertext()) for p in ps]
    print("== 1024.30", root.attrib["N"], "paragraphs", len(ps))
    print("sha256_text", section_text(head, texts))
    # nodes: own texts. P6 holds (c), its heading, then (1).
    p6 = texts[5]
    i = p6.index("(1)")
    own = {
        "1024-30-a": texts[0], "1024-30-b": texts[1], "1024-30-b-1": texts[2],
        "1024-30-b-2": texts[3], "1024-30-b-3": texts[4], "1024-30-c": p6[:i],
        "1024-30-c-1": p6[i:], "1024-30-c-2": texts[6], "1024-30-d": texts[7],
    }
    for k, v in own.items():
        print(k, sha(v), repr(v[:48]))


def slug(term):
    assert re.fullmatch(r"[A-Za-z]+( [A-Za-z]+)*", term), term
    s = term.lower().replace(" ", "-")
    words = s.split("-")
    assert "or" not in words and "interp" not in words, term
    return s


def run31(path):
    root, head, ps = load(path)
    texts = ["".join(p.itertext()) for p in ps]
    print("== 1024.31", root.attrib["N"], "paragraphs", len(ps))
    print("sha256_text", section_text(head, texts))
    ids, current, seen = [], None, set()
    for n, (p, t) in enumerate(zip(ps, texts), 1):
        first_i = len(p) > 0 and not p.text and p[0].tag == "I"
        m = re.match(r"\(([0-9]+)\) ", t)
        if n == 1:
            assert not first_i and len(p) == 0 and t.startswith("For purposes of ") and t.endswith(":"), t
            print("intro P1", sha(t), repr(t))
            continue
        if first_i:
            term = p[0].text
            tail = p[0].tail or ""
            assert tail.startswith(" means ") or tail.startswith(" has the meaning "), (term, tail[:20])
            s = slug(term)
            assert s not in seen, s
            seen.add(s)
            current = "1024-31-" + s
            ids.append((current, n, t))
            continue
        assert m and current, (n, t[:30])
        ids.append((current + "-" + m.group(1), n, t))
    print("anchors", len(ids))
    for i, n, t in ids:
        print(i, "P%d" % n, sha(t))
    # day: own text, and its word count
    day = [t for i, n, t in ids if i == "1024-31-day"][0]
    print("day text", repr(day), "words", len(normalize(day).split(" ")))
    # every anchor's own text joined, plus the intro, gives sha256_text
    print("intro+anchors join == sha256_text:",
          section_text(head, [texts[0]] + [t for _, _, t in ids]) == section_text(head, texts))


if __name__ == "__main__":
    print("unicodedata.unidata_version", unicodedata.unidata_version)
    run30(sys.argv[1])
    run31(sys.argv[2])
