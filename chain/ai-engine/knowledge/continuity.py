"""Offline 100-block research archive candidate, not an active AI snapshot.

The public study bytes and requests are retained and their reports replayed.
No scheduler, chain observation, signer, database mutation or promotion.
"""
import base64
import hashlib
import json
from pathlib import Path
import re

from knowledge import celestial_lab, flower_symmetry
import pyramid_language

SCHEMA = "inpinity.knowledge-continuity.study.v1"
CONTENT = "inpinity.knowledge-continuity.content.v1"
MAX_HISTORY = 64
MAX_BYTES = 8 * 1024 * 1024
MAX_HEIGHT = (1 << 64) - 1
FOCUS = ["hip:102098", "hip:91262", "hip:97649"]
PATTERN = [[0, 0], [1, 0], [2, -1], [3, -1]]


def canonical(obj):
    return json.dumps(obj, sort_keys=True, separators=(",", ":"), ensure_ascii=True,
                      allow_nan=False).encode("ascii")


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def pin(domain, obj):
    return sha(domain.encode("ascii") + b"\x00" + canonical(obj))


def hash_ok(value):
    return isinstance(value, str) and re.fullmatch(r"[0-9a-f]{64}", value) is not None


def height(value):
    if not isinstance(value, str) or not re.fullmatch(r"[1-9][0-9]{0,19}", value):
        raise ValueError("invalid window end encoding")
    n = int(value)
    if n > MAX_HEIGHT or n % 100:
        raise ValueError("window must end at a positive multiple of 100")
    return n


def runtime():
    # Fingerprints only: archived compatible software and dependencies are
    # still required. Never execute arbitrary code from a supplied archive.
    modules = {"continuity": __file__, "celestial_lab": celestial_lab.__file__,
               "flower_symmetry": flower_symmetry.__file__,
               "pyramid_language": pyramid_language.__file__}
    return {key: sha(Path(path).read_bytes()) for key, path in modules.items()}


def build_content(raw, catalogue_pin, focus, slots, pattern):
    if not isinstance(raw, bytes) or len(raw) > 65536:
        raise ValueError("catalogue budget")
    sky = celestial_lab.build(raw, catalogue_pin, focus, slots)
    geometry = flower_symmetry.analyze(pattern)
    return {
        "schema": CONTENT,
        "classification": "public-study-candidate",
        "runtime_files_sha256": runtime(),
        "catalogue_base64": base64.b64encode(raw).decode("ascii"),
        "catalogue_sha256": catalogue_pin,
        "celestial_request": {"focus": sky["focus"]["ids"], "slots": str(slots)},
        "flower_request": geometry["input"],
        "celestial_report": sky,
        "flower_report": geometry,
        "active_knowledge": False,
    }


def restore_content(content, expected):
    if not isinstance(content, dict) or not hash_ok(expected) or pin(CONTENT, content) != expected:
        raise ValueError("content pin mismatch")
    if content.get("runtime_files_sha256") != runtime():
        raise ValueError("compatible replay software required")
    encoded = content["catalogue_base64"]
    if not isinstance(encoded, str) or len(encoded) > 87384:
        raise ValueError("catalogue encoding budget")
    raw = base64.b64decode(encoded, validate=True)
    req = content["celestial_request"]
    if not isinstance(req["slots"], str) or not re.fullmatch(r"[1-9][0-9]{0,19}", req["slots"]):
        raise ValueError("invalid view slots")
    points = content["flower_request"]
    if not isinstance(points, list) or not 1 <= len(points) <= 32:
        raise ValueError("flower request budget")
    for p in points:
        if not isinstance(p, list) or len(p) != 2 or any(
                not isinstance(x, str) or not re.fullmatch(r"0|-?[1-9][0-9]{0,9}", x) for x in p):
            raise ValueError("flower request encoding")
    actual = build_content(raw, content["catalogue_sha256"], req["focus"], int(req["slots"]),
                           [tuple(map(int, p)) for p in points])
    if canonical(actual) != canonical(content):
        raise ValueError("replayed content differs")
    return actual


def receipt(chain_id, genesis_root, end, content_pin, previous):
    if not isinstance(chain_id, str) or not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9._-]{0,95}", chain_id):
        raise ValueError("chain identity")
    if not hash_ok(genesis_root) or not hash_ok(content_pin):
        raise ValueError("invalid root or content pin")
    n = height(end)
    before = 0 if previous is None else height(previous["window_end"])
    if previous is not None and (chain_id != previous["chain_id"] or genesis_root != previous["genesis_root"]):
        raise ValueError("chain lineage mismatch")
    if n <= before:
        raise ValueError("window replay or reversal")
    body = {
        "schema": SCHEMA, "chain_id": chain_id, "genesis_root": genesis_root,
        "window_start": str(n-99), "window_end": end,
        "missing_windows_before": str((n-before)//100-1),
        "previous_sha256": "" if previous is None else previous["passport_sha256"],
        "content_sha256": content_pin,
        "change": "initial" if previous is None else (
            "unchanged" if previous["content_sha256"] == content_pin else "changed"),
        "status": "offline-study-only",
        "chain_anchor_verified": False, "stored_on_chain": False,
        "active_knowledge": False, "learning_mutated": False,
    }
    return dict(body, passport_sha256=pin(SCHEMA, body))


def verify_history(history, expected):
    """Replay the full bounded prefix against an externally retained tip."""
    if not isinstance(history, list) or not 1 <= len(history) <= MAX_HISTORY or not hash_ok(expected):
        raise ValueError("history bounds or expected pin")
    if len(canonical(history)) > MAX_BYTES:
        raise ValueError("history byte budget")
    previous = None
    for entry in history:
        if not isinstance(entry, dict) or set(entry) != {"passport", "content"}:
            raise ValueError("invalid archive entry")
        p = entry["passport"]
        restore_content(entry["content"], p["content_sha256"])
        actual = receipt(p["chain_id"], p["genesis_root"], p["window_end"], p["content_sha256"], previous)
        if canonical(actual) != canonical(p):
            raise ValueError("passport lineage mismatch")
        previous = actual
    if previous["passport_sha256"] != expected:
        raise ValueError("history tip mismatch")
    return previous


def append(history, expected_previous, *, chain_id, genesis_root, window_end,
           raw, catalogue_pin, focus, slots, pattern):
    if not isinstance(history, list) or len(history) >= MAX_HISTORY:
        raise ValueError("history budget")
    if history:
        previous = verify_history(history, expected_previous)
    else:
        if expected_previous != "":
            raise ValueError("unexpected predecessor pin")
        previous = None
    content = build_content(raw, catalogue_pin, focus, slots, pattern)
    p = receipt(chain_id, genesis_root, window_end, pin(CONTENT, content), previous)
    result = history + [{"passport": p, "content": content}]
    if len(canonical(result)) > MAX_BYTES:
        raise ValueError("history byte budget")
    return result


def read_history(path):
    with path.open("rb") as stream:
        raw = stream.read(MAX_BYTES + 1)
    if not 0 < len(raw) <= MAX_BYTES:
        raise ValueError("history byte budget")
    obj = json.loads(raw)
    if canonical(obj) != raw:
        raise ValueError("noncanonical archive bytes")
    return obj


def write_new(path, history):
    # Publish a complete file exclusively; no overwrite of a prior archive.
    import os
    import tempfile
    raw = canonical(history)
    if len(raw) > MAX_BYTES:
        raise ValueError("history byte budget")
    with tempfile.NamedTemporaryFile(dir=path.parent) as tmp:
        tmp.write(raw)
        tmp.flush()
        os.fsync(tmp.fileno())
        os.link(tmp.name, path)
