"""Bounded reverse search over the immutable Genesis coordinate space."""
import unicodedata
from pyramid_language import HE, GR

def encode_word(word, script):
    table = {"he": HE, "gr": GR}[script]
    if not 1 <= len(word) <= 128:
        raise ValueError("word length")
    values = [table[c] for c in unicodedata.normalize("NFD", word.upper())
              if not unicodedata.combining(c)]
    if not values:
        raise ValueError("empty word")
    return {"word": word, "script": script, "values": values,
            "sum": sum(values), "digits": "".join(map(str, values))}

def paths(rows, mode):
    """Zero-based slot indices. Column is centered on each row's axis."""
    if not 1 <= rows <= 1000:
        raise ValueError("row budget")
    if mode == "stream":
        yield range(rows * rows)
    elif mode == "row":
        for r in range(1, rows + 1):
            yield range((r-1)**2, r*r)
    elif mode in ("vertical", "left", "right"):
        step = {"vertical": 0, "left": -1, "right": 1}[mode]
        # Start only where the predecessor is outside the pyramid.
        for r in range(1, rows + 1):
            for col in range(1-r, r):
                if r > 1 and abs(col-step) <= r-2:
                    continue
                path = []
                for rr in range(r, rows+1):
                    cc = col + step*(rr-r)
                    if abs(cc) >= rr:
                        break
                    path.append((rr-1)**2 + rr-1 + cc)
                yield path
    else:
        raise ValueError("unknown path mode")

def search(pi, phi, target, rows=1000, mode="row", source="hybrid",
           reverse=False, limit=100):
    """Exact target matching without enumerating exponentially many hybrids."""
    if not 1 <= len(target) <= 384 or not target.isascii() or not target.isdigit():
        raise ValueError("invalid target")
    if not 1 <= rows <= 1000 or min(len(pi), len(phi)) < rows*rows:
        raise ValueError("invalid rows")
    if source not in ("pi", "phi", "hybrid") or not 1 <= limit <= 1000:
        raise ValueError("invalid search options")
    count = 0
    for path in paths(rows, mode):
        if reverse:
            path = path[::-1]
        for start in range(len(path)-len(target)+1):
            slots = path[start:start+len(target)]
            choices = []
            for slot, digit in zip(slots, target):
                a = source != "phi" and pi[slot] == digit
                b = source != "pi" and phi[slot] == digit
                if not (a or b):
                    break
                choices.append("both" if a and b else "pi" if a else "phi")
            else:
                yield {"slots": [s+1 for s in slots], "sources": choices,
                       "target": target, "mode": mode, "reverse": reverse}
                count += 1
                if count >= limit:
                    return
