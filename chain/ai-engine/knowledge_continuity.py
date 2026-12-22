"""Explicit local study archive; no chain writes or private database access."""
import argparse
import json
from pathlib import Path

from knowledge import continuity as c
from knowledge import celestial_lab


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    sub = parser.add_subparsers(dest="action", required=True)
    a = sub.add_parser("append-demo")
    a.add_argument("--chain-id", required=True)
    a.add_argument("--genesis-root", required=True)
    a.add_argument("--window-end", required=True)
    a.add_argument("--catalogue-pin", required=True)
    a.add_argument("--slots", type=int, default=1000000)
    a.add_argument("--prior", type=Path)
    a.add_argument("--expect", default="")
    a.add_argument("--output", type=Path, required=True)
    v = sub.add_parser("verify")
    v.add_argument("archive", type=Path)
    v.add_argument("--expect", required=True)
    args = parser.parse_args()
    try:
        if args.action == "verify":
            report = c.verify_history(c.read_history(args.archive), args.expect)
        else:
            history = c.read_history(args.prior) if args.prior else []
            with celestial_lab.CATALOG.open("rb") as stream:
                raw = stream.read(65537)
            history = c.append(history, args.expect, chain_id=args.chain_id,
                genesis_root=args.genesis_root, window_end=args.window_end,
                raw=raw, catalogue_pin=args.catalogue_pin, focus=c.FOCUS,
                slots=args.slots, pattern=c.PATTERN)
            report = history[-1]["passport"]
            c.verify_history(history, report["passport_sha256"])
            c.write_new(args.output, history)
        print(json.dumps(report, indent=2, sort_keys=True))
    except (ValueError, KeyError, TypeError, OSError) as exc:
        parser.error(str(exc))


if __name__ == "__main__":
    main()
