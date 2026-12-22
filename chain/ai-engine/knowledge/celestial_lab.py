"""Read-only celestial research in the existing knowledge engine.

A finite, predeclared exploratory comparison; never training or promotion.
The four-star catalogue is not an independent holdout or a random sample.
"""
import hashlib
import itertools
import json
import math
from pathlib import Path
import re

from pyramid_language import commitment

SCHEMA = "inpinity.celestial.catalog.v1"
CATALOG = Path(__file__).resolve().parents[2] / "x/pyramid/celestial/testdata/bright_stars_v1.json"
HALF, TURN, POLE = 648000000, 1296000000, 324000000
MAX_SLOTS = (1 << 64) - 1
POLICY = {
    "kind": "inpinity-celestial-lab-policy-v1",
    "profile": "icrs-north-polar-ra-clockwise-v1",
    "angle": "spherical-atan2-cross-dot-nearest-arcsecond",
    "ratio": "longest-over-shortest-rounded-arcsecond-side",
    "targets": {"pi": [314159265, 100000000], "phi": [161803399, 100000000]},
    "tolerance_ppm": 10000,
    "controls": "all-other-three-star-subsets-of-the-same-catalog",
    "max_stars": 24,
    "promotion": "none",
}


def catalogue_pin(raw):
    return hashlib.sha256(SCHEMA.encode("ascii") + b"\x00" + raw).hexdigest()


def integer(value, lo, hi):
    if not isinstance(value, str) or not re.fullmatch(r"0|-?[1-9][0-9]{0,19}", value):
        raise ValueError("invalid decimal integer")
    n = int(value)
    if not lo <= n <= hi:
        raise ValueError("integer range")
    return n


def load(raw, expected):
    if not isinstance(raw, bytes) or not 0 < len(raw) <= 65536 or not isinstance(expected, str) or not re.fullmatch(r"[0-9a-f]{64}", expected) or catalogue_pin(raw) != expected:
        raise ValueError("catalogue bytes or externally supplied pin mismatch")
    def pairs(items):
        out = {}
        for k, v in items:
            if k in out:
                raise ValueError("duplicate key")
            out[k] = v
        return out
    c = json.loads(raw, object_pairs_hook=pairs)
    if not isinstance(c, dict) or c.get("schema") != SCHEMA or c.get("frame") != "ICRS" or c.get("epoch") != "J2000.0" or c.get("evidence") not in ("manual-source-transcription", "synthetic-test"):
        raise ValueError("catalogue profile")
    stars = c.get("stars")
    if not isinstance(stars, list) or not 4 <= len(stars) <= POLICY["max_stars"]:
        raise ValueError("star budget")
    active = {}
    last = ""
    for s in stars:
        if not isinstance(s, dict):
            raise ValueError("star record")
        sid = s.get("id")
        if not isinstance(sid, str) or not re.fullmatch(r"[a-z0-9][a-z0-9:._-]{0,95}", sid) or sid <= last or type(s.get("active")) is not bool:
            raise ValueError("star identity")
        ra, dec = integer(s.get("ra_mas"), 0, TURN-1), integer(s.get("dec_mas"), -POLE, POLE)
        last = sid
        if s["active"]:
            active[sid] = (ra, dec)
    if len(active) < 4:
        raise ValueError("active star budget")
    return c, active


def slot(angles, count):
    if type(count) is not int or not 1 <= count <= MAX_SLOTS:
        raise ValueError("slot extent")
    ra, dec = angles
    rows = math.isqrt(count)
    radius = POLE-dec
    k = (radius*(rows-1)+HALF//2)//HALF
    w = 2*k+1
    phase = ((ra*w+TURN//2)//TURN)%w
    p = k+1+phase if phase <= k else k+1-(w-phase)
    return k*k+p


def separation_arcsec(a, b):
    # Floating-point spherical measurement for descriptive analysis only.
    # Quantization to nearest arcsecond is not a source-accuracy assertion.
    def unit(angles):
        ra, dec = (math.radians(x/3600000) for x in angles)
        return (math.cos(dec)*math.cos(ra), math.cos(dec)*math.sin(ra), math.sin(dec))
    u, v = unit(a), unit(b)
    cross = (u[1]*v[2]-u[2]*v[1], u[2]*v[0]-u[0]*v[2], u[0]*v[1]-u[1]*v[0])
    dot = sum(x*y for x,y in zip(u,v))
    return math.floor(math.degrees(math.atan2(math.hypot(*cross), dot))*3600+0.5)


def ratios(sides):
    short, _, long = sorted(sides)
    if short == 0:
        return None
    result = {}
    for key, (num, den) in POLICY["targets"].items():
        diff = abs(long*den-short*num)
        base = short*num
        result[key] = {"relative_error_ppm_ceil": (diff*1000000+base-1)//base,
                       "within_fixed_tolerance": diff*1000000 <= POLICY["tolerance_ppm"]*base}
    return result


def build(raw, expected, focus, slots=1000000):
    c, active = load(raw, expected)
    if not isinstance(focus, (tuple, list)) or len(focus) != 3 or any(not isinstance(x,str) for x in focus) or len(set(focus)) != 3 or any(x not in active for x in focus):
        raise ValueError("three distinct active focus stars required")
    focus = tuple(sorted(focus))
    addresses = {sid: str(slot(pos, slots)) for sid,pos in active.items()}
    distances = {pair: separation_arcsec(*(active[x] for x in pair)) for pair in itertools.combinations(active,2)}
    pairs = [{"ids": list(pair), "separation_arcsec": d} for pair,d in distances.items()]
    def triangle(ids):
        sides = sorted(distances[p] for p in itertools.combinations(ids,2))
        return {"ids": list(ids), "sides_arcsec": sides, "ratio_checks": ratios(sides)}
    target = triangle(focus)
    controls = [triangle(t) for t in itertools.combinations(active,3) if t != focus]
    summary = {}
    for key in POLICY["targets"]:
        valid = [t["ratio_checks"][key] for t in controls if t["ratio_checks"] is not None]
        observed = target["ratio_checks"][key] if target["ratio_checks"] else None
        summary[key] = {
            "evaluated_controls": len(valid),
            "controls_within_tolerance": sum(x["within_fixed_tolerance"] for x in valid),
            "controls_at_least_as_close": None if observed is None else sum(
                x["relative_error_ppm_ceil"] <= observed["relative_error_ppm_ceil"] for x in valid),
        }
    report = {"schema": 1, "kind": "inpinity-celestial-lab", "policy_sha256": commitment(POLICY),
              "catalog_sha256": expected, "source_evidence": c["evidence"], "view_slots": str(slots),
              "complete_rows": str(math.isqrt(slots)), "projected_slots": addresses, "pairs": pairs,
              "focus": target, "controls": controls, "comparison": summary,
              "limitations": ["shared_catalog_controls_not_independent", "no_held_out_data",
                              "source_authenticity_not_established", "float_angles_descriptive_only",
                              "model_extent_not_authenticated", "no_physical_inference"],
              "decision": "review_required", "learning_mutated": False, "promoted": False,
              "consensus_mutated": False, "reward_reserved": False}
    return dict(report, report_sha256=commitment(report))


def run(path, expected, focus, slots):
    with path.open("rb") as stream:
        return build(stream.read(65537), expected, focus, slots)
