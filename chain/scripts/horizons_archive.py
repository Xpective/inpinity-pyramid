"""Explicit, offline-first JPL Horizons archive adapter (not consensus).

Capture uses HTTPS only on explicit CLI invocation. Offline reconstruction
checks exact response bytes against an independently retained archive pin.
Provider-shaped synthetic fixtures are never observational evidence.
"""
import argparse
import csv
from decimal import Decimal, ROUND_HALF_UP, localcontext
import hashlib
import io
import json
from pathlib import Path
import re
import urllib.parse
import urllib.request

API = "https://ssd.jpl.nasa.gov/api/horizons.api"
VERSION = "1.3"
BODIES = ("10", "199", "299", "301", "499", "599", "699")
SCHEMA = "inpinity.celestial.horizons-archive.v1"
EPHEMERIS = "inpinity.celestial.ephemeris.v1"
PROFILE = "geocentric-icrf-astrometric-tt-j2000-seconds-v1"
MAX_BYTES = 2 * 1024 * 1024
MAX_DAYS = 32
DECIMAL = re.compile(r"[+-]?[0-9]{1,10}(?:\.[0-9]{1,16})?\Z")


def canonical(obj):
    return json.dumps(obj, ensure_ascii=True, separators=(",", ":"), sort_keys=True).encode("ascii")


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def pin(domain, raw):
    return sha(domain.encode("ascii") + b"\x00" + raw)


def strict_json(raw):
    def pairs(items):
        result = {}
        for key, value in items:
            if key in result:
                raise ValueError("duplicate JSON field")
            result[key] = value
        return result
    return json.loads(raw, object_pairs_hook=pairs, parse_constant=lambda x: (_ for _ in ()).throw(ValueError(x)))


def validate_days(days):
    if not isinstance(days, list) or not 1 <= len(days) <= MAX_DAYS:
        raise ValueError("day count")
    if any(type(d) is not int or abs(d) > 36525 for d in days) or days != sorted(set(days)):
        raise ValueError("days must be unique, sorted integers within +/-36525")
    return days


def request_url(body, days):
    validate_days(days)
    if body not in BODIES:
        raise ValueError("unsupported target")
    options = {
        "format": "json", "COMMAND": body, "MAKE_EPHEM": "YES",
        "OBJ_DATA": "NO", "EPHEM_TYPE": "OBSERVER", "CENTER": "500@399",
        "TIME_TYPE": "TT", "TLIST_TYPE": "JD",
        "TLIST": " ".join("'" + str(2451545 + d) + ".0'" for d in days),
        "CAL_FORMAT": "JD", "TIME_DIGITS": "SECONDS",
        "REF_SYSTEM": "ICRF", "QUANTITIES": "1", "ANG_FORMAT": "DEG",
        "EXTRA_PREC": "YES", "CSV_FORMAT": "YES",
    }
    return API + "?" + urllib.parse.urlencode(options)


def number(value):
    if not DECIMAL.fullmatch(value):
        raise ValueError("unsupported decimal")
    return Decimal(value)


def angle_mas(value, low, high, ra=False):
    d = number(value)
    if not Decimal(low) <= d <= Decimal(high) or (ra and d == high):
        raise ValueError("angular range")
    with localcontext() as ctx:
        ctx.prec = 40
        result = int((d * 3600000).to_integral_value(rounding=ROUND_HALF_UP))
    return result % 1296000000 if ra else result


def fields(line):
    parts = [p.strip() for p in next(csv.reader([line], strict=True))]
    # Horizons CSV emits a trailing delimiter; preserve empty flags inside.
    if parts and parts[-1] == "":
        parts.pop()
    return parts


def parse_response(raw, body, days):
    """Fail closed on unknown provider format; do not infer missing metadata."""
    if not 0 < len(raw) <= MAX_BYTES:
        raise ValueError("response byte budget")
    obj = strict_json(raw)
    if not isinstance(obj, dict) or obj.get("error"):
        raise ValueError("Horizons response error")
    sig = obj.get("signature")
    if not isinstance(sig, dict) or sig.get("version") != VERSION or sig.get("source") != "NASA/JPL Horizons API":
        raise ValueError("unrecognized Horizons API signature")
    text = obj.get("result")
    if not isinstance(text, str):
        raise ValueError("missing Horizons result")
    lines = text.splitlines()
    starts = [i for i, line in enumerate(lines) if line.strip() == "$$SOE"]
    ends = [i for i, line in enumerate(lines) if line.strip() == "$$EOE"]
    if len(starts) != 1 or len(ends) != 1 or starts[0] >= ends[0]:
        raise ValueError("ephemeris markers")
    start, end = starts[0], ends[0]
    meta = "\n".join(lines[:start])
    for pattern in (
        r"(?m)^\s*Target body name:\s*[^(\r\n]+\(" + body + r"\)",
        r"(?m)^\s*Center body name:\s*Earth\s*\(399\)",
        r"(?mi)^\s*Center-site name:\s*GEOCENTRIC\s*$",
        r"(?mi)^\s*RA format\s*:\s*DEG\s*$",
    ):
        if not re.search(pattern, meta):
            raise ValueError("unexpected Horizons target, center or angle format")
    headers = [fields(line) for line in lines[:start] if "JDTT" in line and "," in line]
    if len(headers) != 1:
        raise ValueError("missing JDTT table header")
    header = headers[0]
    # Require exactly JDTT, two blank/status fields, ICRF RA, DEC.
    if (len(header) != 5 or not re.fullmatch(r"Date_+JDTT", header[0])
            or header[1:3] != ["", ""]
            or not re.fullmatch(r"R\.A\._*\(ICRF\)_*", header[3])
            or header[4] != "DEC"):
        raise ValueError("unsupported astrometric CSV header")
    rows = []
    for line in lines[start + 1:end]:
        r = fields(line)
        if len(r) != 5 or r[1:3] != ["", ""]:
            raise ValueError("unexpected observer row")
        jd = number(r[0])
        day = jd - Decimal(2451545)
        if day != day.to_integral_value():
            raise ValueError("nonintegral requested J2000 day")
        rows.append((int(day), angle_mas(r[3], 0, 360, True), angle_mas(r[4], -90, 90)))
    if [r[0] for r in rows] != days:
        raise ValueError("missing, reordered or unexpected ephemeris times")
    return rows


def make_archive(days, responses, evidence):
    validate_days(days)
    if set(responses) != set(BODIES) or evidence not in ("synthetic-test", "normalized-unreviewed"):
        raise ValueError("archive coverage/evidence")
    entries = []
    for body in BODIES:
        raw = responses[body]
        parse_response(raw, body, days)
        entries.append({"body": body, "request": request_url(body, days),
                        "bytes": len(raw), "sha256": sha(raw)})
    return {"schema": SCHEMA, "api_version": VERSION, "days": days,
            "evidence": evidence, "license": "unreviewed", "responses": entries}


def normalize(manifest, trusted_pin, responses):
    raw = canonical(manifest)
    if pin(SCHEMA, raw) != trusted_pin:
        raise ValueError("archive pin mismatch")
    if manifest != make_archive(manifest["days"], responses, manifest["evidence"]):
        raise ValueError("archive manifest mismatch")
    data = {body: parse_response(responses[body], body, manifest["days"]) for body in BODIES}
    out = io.StringIO(newline="")
    writer = csv.writer(out, lineterminator="\n")
    writer.writerow(("tt_seconds_j2000", "body_id", "ra_mas", "dec_mas"))
    for i, day in enumerate(manifest["days"]):
        for body in BODIES:
            _, ra, dec = data[body][i]
            writer.writerow((day * 86400, "naif:" + body, ra, dec))
    csv_bytes = out.getvalue().encode("ascii")
    # Field order and string integers match the existing Go manifest.
    ephem = {"schema": EPHEMERIS, "profile": PROFILE,
             "dataset_id": "horizons-" + trusted_pin[:24], "revision": "1",
             "previous_sha256": "", "source_url": API,
             "source_revision": "api-" + VERSION + ";archive:" + trusted_pin,
             "evidence": manifest["evidence"], "license": manifest["license"],
             "bytes": str(len(csv_bytes)), "sha256": sha(csv_bytes)}
    ephem_bytes = json.dumps(ephem, ensure_ascii=True, separators=(",", ":")).encode("ascii")
    return csv_bytes, ephem_bytes, pin(EPHEMERIS, ephem_bytes)


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        raise ValueError("unexpected Horizons redirect")


def capture(days, directory):
    # Explicit user command only; no automatic fetching from CI or a node.
    if directory.exists():
        raise ValueError("archive directory already exists")
    opener = urllib.request.build_opener(NoRedirect())
    responses = {}
    for body in BODIES:
        req = urllib.request.Request(request_url(body, days), headers={"Accept": "application/json"})
        with opener.open(req, timeout=45) as response:
            if response.status != 200:
                raise ValueError("Horizons HTTP status")
            responses[body] = response.read(MAX_BYTES + 1)
        parse_response(responses[body], body, days)
    manifest = make_archive(days, responses, "normalized-unreviewed")
    directory.mkdir(parents=True, exist_ok=False)
    for body, raw in responses.items():
        (directory / (body + ".json")).write_bytes(raw)
    manifest_bytes = canonical(manifest)
    (directory / "archive.json").write_bytes(manifest_bytes)
    print("Archive pin:", pin(SCHEMA, manifest_bytes))


def bounded_read(path):
    with path.open("rb") as f:
        raw = f.read(MAX_BYTES + 1)
    if len(raw) > MAX_BYTES:
        raise ValueError("archive file too large")
    return raw


def restore(directory, trusted, output):
    if output.exists():
        raise ValueError("output directory already exists")
    raw = bounded_read(directory / "archive.json")
    if pin(SCHEMA, raw) != trusted:
        raise ValueError("archive pin mismatch")
    manifest = strict_json(raw)
    if canonical(manifest) != raw:
        raise ValueError("noncanonical archive")
    responses = {body: bounded_read(directory / (body + ".json")) for body in BODIES}
    table, meta, ep = normalize(manifest, trusted, responses)
    output.mkdir(parents=True, exist_ok=False)
    (output / "ephemeris.csv").write_bytes(table)
    (output / "ephemeris.json").write_bytes(meta)
    print("Ephemeris pin:", ep)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="command", required=True)
    fetch = sub.add_parser("capture")
    fetch.add_argument("--day", type=int, action="append", required=True)
    fetch.add_argument("--archive", type=Path, required=True)
    norm = sub.add_parser("normalize")
    norm.add_argument("--archive", type=Path, required=True)
    norm.add_argument("--expect", required=True)
    norm.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if args.command == "capture":
        capture(validate_days(args.day), args.archive)
    else:
        restore(args.archive, args.expect, args.output)


if __name__ == "__main__":
    main()
