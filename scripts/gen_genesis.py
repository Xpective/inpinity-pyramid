#!/usr/bin/env python3
"""Generate the Pi/Phi digit artifacts without changing their format accidentally.

The integer part is stored separately; decimal files contain exactly N digits.
Existing artifacts are protected unless --force is supplied.
"""
from __future__ import annotations

import argparse
import gzip
import hashlib
import json
import os
import time
from pathlib import Path

from mpmath import mp

ROOT = Path(__file__).resolve().parent.parent
OUT = ROOT / "artifacts" / "genesis"


def split_constant(fn, n: int, label: str) -> tuple[str, bytes]:
    print(f"[{label}] Calculating {n:,} decimal digits ...")
    started = time.monotonic()
    mp.dps = n + 25
    text = mp.nstr(fn(), n=n + 2, strip_zeros=False)
    integer, decimal = text.split(".", 1)
    digits = decimal[:n]
    if len(digits) != n or not digits.isdigit():
        raise RuntimeError(f"{label}: expected exactly {n} decimal digits, got {len(digits)}")
    print(f"[{label}] done in {time.monotonic() - started:.1f}s")
    return integer, digits.encode("ascii")


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--digits", type=int, default=int(os.environ.get("N_DIGITS", "10000")))
    parser.add_argument("--force", action="store_true", help="replace existing genesis artifacts")
    args = parser.parse_args()
    if args.digits < 3:
        parser.error("--digits must be at least 3")

    files = [OUT / name for name in (
        "pi_int.txt", "phi_int.txt", "pi_dec.bin.gz", "phi_dec.bin.gz", "manifest.json"
    )]
    if not args.force and any(path.exists() for path in files):
        raise SystemExit(
            "Genesis artifacts already exist. Refusing to overwrite them. "
            "Use --force only when you intentionally want to regenerate them."
        )

    OUT.mkdir(parents=True, exist_ok=True)
    pi_int, pi_dec = split_constant(lambda: mp.pi, args.digits, "Pi")
    phi_int, phi_dec = split_constant(lambda: (1 + mp.sqrt(5)) / 2, args.digits, "Phi")

    # mtime=0 makes compressed output reproducible across runs.
    pi_gz = gzip.compress(pi_dec, compresslevel=9, mtime=0)
    phi_gz = gzip.compress(phi_dec, compresslevel=9, mtime=0)

    manifest = {
        "format_version": 1,
        "N": args.digits,
        "pi_int": pi_int,
        "phi_int": phi_int,
        "pi_dec_first_10": pi_dec[:10].decode("ascii"),
        "phi_dec_first_10": phi_dec[:10].decode("ascii"),
        "pi_dec_sha256": sha256(pi_dec),
        "phi_dec_sha256": sha256(phi_dec),
        "pi_dec_size_gz": len(pi_gz),
        "phi_dec_size_gz": len(phi_gz),
        "genesis_slot": {"n": 1, "p": 1, "pi_digit": int(pi_int), "phi_digit": int(phi_int)},
        "row2": {
            "pi": [int(c) for c in pi_dec[:3].decode("ascii")],
            "phi": [int(c) for c in phi_dec[:3].decode("ascii")],
        },
    }

    (OUT / "pi_int.txt").write_text(pi_int + "\n", encoding="ascii")
    (OUT / "phi_int.txt").write_text(phi_int + "\n", encoding="ascii")
    (OUT / "pi_dec.bin.gz").write_bytes(pi_gz)
    (OUT / "phi_dec.bin.gz").write_bytes(phi_gz)
    (OUT / "manifest.json").write_text(json.dumps(manifest, indent=2) + "\n", encoding="utf-8")

    assert manifest["genesis_slot"] == {"n": 1, "p": 1, "pi_digit": 3, "phi_digit": 1}
    assert manifest["row2"]["pi"] == [1, 4, 1]
    assert manifest["row2"]["phi"] == [6, 1, 8]
    print(f"Genesis artifacts written to {OUT}")
    print(f"Pi row 2:  {manifest['row2']['pi']}")
    print(f"Phi row 2: {manifest['row2']['phi']}")


if __name__ == "__main__":
    main()
