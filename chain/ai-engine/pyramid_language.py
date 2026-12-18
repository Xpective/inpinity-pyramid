"""Off-chain deterministic language research, schema 1; never a consensus rule."""
import gzip
import hashlib
import itertools
import json
import random
import unicodedata
from pathlib import Path

GENESIS = Path(__file__).resolve().parents[2] / "artifacts" / "genesis"
HE = dict(zip("אבגדהוזחטיכלמנסעפצקרשת", [*range(1,10), *range(10,100,10), 100,200,300,400]))
HE.update({c: HE[b] for c,b in zip("ךםןףץ","כמנפצ")})
GR = dict(zip("ΑΒΓΔΕϚΖΗΘΙΚΛΜΝΞΟΠϞΡΣΤΥΦΧΨΩϠ", [*range(1,10), *range(10,100,10), *range(100,1000,100)]))
MAX_DIGITS = 1999
MAX_RESULTS = 10000

def load_genesis(directory=GENESIS):
    m = json.loads((directory / "manifest.json").read_text())
    if m["schema_version"] != 1 or m["N"] != 1000000 or m["genesis_complete_rows"] != 1000 or m["genesis_slot_count"] != 1000000:
        raise ValueError("unexpected genesis schema")
    result = []
    for name, integer in (("pi","3"), ("phi","1")):
        with gzip.open(directory / (name + "_dec.bin.gz"), "rb") as f:
            data = f.read(m["N"] + 1)
        if len(data) != m["N"] or not data.isdigit() or hashlib.sha256(data).hexdigest() != m[name + "_dec_sha256"]:
            raise ValueError("invalid digit artifact")
        if (directory / (name + "_int.txt")).read_text().strip() != integer:
            raise ValueError("invalid integer digit")
        result.append(integer + data.decode("ascii"))
    return tuple(result)

def row_pair(pi, phi, row):
    if not 1 <= row <= 1000 or len(pi) < row*row or len(phi) < row*row:
        raise ValueError("row outside genesis")
    start, end = (row-1)**2, row**2
    return pi[start:end], phi[start:end]

def check_digits(s):
    if not 1 <= len(s) <= MAX_DIGITS or not s.isascii() or not s.isdigit():
        raise ValueError("invalid digits")

def partitions(s, limit=100, max_group=3):
    """Bounded depth-first contiguous partitions; preserve leading zeroes."""
    check_digits(s)
    if not 1 <= limit <= MAX_RESULTS or not 1 <= max_group <= 3:
        raise ValueError("invalid search budget")
    stack = [(0, ())]
    count = 0
    while stack and count < limit:
        i, parts = stack.pop()
        if i == len(s):
            count += 1
            yield parts
            continue
        for n in range(min(max_group, len(s)-i), 0, -1):
            stack.append((i+n, parts+(s[i:i+n],)))

def hybrids(pi, phi, limit=100):
    check_digits(pi)
    check_digits(phi)
    if len(pi) != len(phi) or not 1 <= limit <= MAX_RESULTS:
        raise ValueError("invalid hybrid budget")
    # Unique sequences, choosing either source at each position.
    options = [tuple(dict.fromkeys((a,b))) for a,b in zip(pi,phi)]
    for chars in itertools.islice(itertools.product(*options), limit):
        yield "".join(chars)

def gematria(word, script):
    table = {"he": HE, "gr": GR}[script]
    chars = unicodedata.normalize("NFD", word.upper())
    values = [table[c] for c in chars if not unicodedata.combining(c) and not c.isspace()]
    return sum(values)

def numeral(group, script):
    if not 1 <= len(group) <= 3 or not group.isascii() or not group.isdigit():
        raise ValueError("invalid numeral group")
    n = int(group)
    if n == 0:
        return "∅"
    if script == "gr":
        return "".join(c for v,c in ((n//100*100,"ΡΣΤΥΦΧΨΩϠ"[n//100-1]), (n//10%10*10,"ΙΚΛΜΝΞΟΠϞ"[n//10%10-1]), (n%10,"ΑΒΓΔΕϚΖΗΘ"[n%10-1])) if v)
    if script != "he":
        raise ValueError("unknown script")
    out = "ת" * (n//400)
    n %= 400
    out += ("","ק","ר","ש")[n//100]
    n %= 100
    if n in (15,16):
        return out + ("טו" if n == 15 else "טז")
    return out + ("","י","כ","ל","מ","נ","ס","ע","פ","צ")[n//10] + ("","א","ב","ג","ד","ה","ו","ז","ח","ט")[n%10]

def lexical_matches(digits, words, script, limit=100):
    """Trie over decimal letter values; matches are hypotheses, not etymology."""
    check_digits(digits)
    if not 1 <= limit <= MAX_RESULTS:
        raise ValueError("invalid match budget")
    table = {"he": HE, "gr": GR}[script]
    trie = {}
    for word in sorted(set(words)):
        if not word or len(word) > 128:
            raise ValueError("invalid lexicon entry")
        key = "".join(str(table[c]) for c in unicodedata.normalize("NFD",word.upper()) if not unicodedata.combining(c))
        if not key:
            raise ValueError("empty encoded word")
        node = trie
        for c in key:
            node = node.setdefault(c,{})
        node.setdefault("words",[]).append(word)
    count = 0
    for start in range(len(digits)):
        node = trie
        for end in range(start,len(digits)):
            node = node.get(digits[end])
            if node is None:
                break
            for word in node.get("words",[]):
                yield {"start":start,"end":end+1,"word":word}
                count += 1
                if count >= limit:
                    return

def shuffled_control(digits, seed):
    check_digits(digits)
    chars = list(digits)
    random.Random(seed).shuffle(chars)
    return "".join(chars)

def commitment(record):
    """Off-chain report hash, not the chain's canonical state-root format."""
    raw = json.dumps(record, sort_keys=True, ensure_ascii=False, separators=(",",":"), allow_nan=False).encode("utf-8")
    return hashlib.sha256(b"inpinity-language-report-v1\\0" + raw).hexdigest()
