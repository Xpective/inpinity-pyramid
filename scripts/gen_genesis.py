#!/usr/bin/env python3
"""Generate Pi/Phi decimal artifacts. Existing artifacts are protected by default."""
import argparse
import gzip
import hashlib
import json
import math
from pathlib import Path

try:
    from mpmath import mp
except ImportError as exc:
    raise SystemExit("Missing dependency mpmath. Install with: python3 -m pip install -r requirements.txt") from exc

ROOT = Path(__file__).resolve().parent.parent
DEFAULT_OUT = ROOT / "artifacts" / "genesis"


def split_constant(fn, n, label):
    if n < 3:
        raise ValueError("digit count must be at least 3")
    print(f"[{label}] Computing {n:,} decimal digits ...")
    mp.dps = n + 32
    rendered = mp.nstr(fn(), n=n + 2, strip_zeros=False)
    integer_part, decimal_part = rendered.split(".", 1)
    decimal_part = decimal_part[:n]
    if len(decimal_part) != n or not decimal_part.isdigit():
        raise RuntimeError(f"{label}: expected {n} decimal digits, got {len(decimal_part)}")
    return integer_part, decimal_part.encode("ascii")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--digits", type=int, default=1000000, help="number of decimal digits per constant")
    parser.add_argument("--output-dir", type=Path, default=DEFAULT_OUT)
    parser.add_argument("--force", action="store_true", help="allow replacing existing artifact files")
    args = parser.parse_args()

    out = args.output_dir.resolve()
    names = ["pi_int.txt", "phi_int.txt", "pi_dec.bin.gz", "phi_dec.bin.gz", "manifest.json"]
    existing = [name for name in names if (out / name).exists()]
    if existing and not args.force:
        raise SystemExit(
            "Refusing to overwrite existing genesis artifacts: " + ", ".join(existing)
            + "\nReview them first, then rerun with --force if replacement is intentional."
        )

    pi_int, pi_dec = split_constant(lambda: mp.pi, args.digits, "Pi")
    phi_int, phi_dec = split_constant(lambda: (1 + mp.sqrt(5)) / 2, args.digits, "Phi")
    pi_gz = gzip.compress(pi_dec, compresslevel=9, mtime=0)
    phi_gz = gzip.compress(phi_dec, compresslevel=9, mtime=0)

    complete_rows = math.isqrt(args.digits + 1)
    manifest = {
        "schema_version": 1,
        "N": args.digits,
        "genesis_complete_rows": complete_rows,
        "genesis_slot_count": complete_rows * complete_rows,
        "pi_int": pi_int,
        "phi_int": phi_int,
        "pi_dec_first_10": pi_dec[:10].decode("ascii"),
        "phi_dec_first_10": phi_dec[:10].decode("ascii"),
        "pi_dec_sha256": hashlib.sha256(pi_dec).hexdigest(),
        "phi_dec_sha256": hashlib.sha256(phi_dec).hexdigest(),
        "pi_dec_size_gz": len(pi_gz),
        "phi_dec_size_gz": len(phi_gz),
        "genesis_slot": {"n": 1, "p": 1, "pi_digit": int(pi_int), "phi_digit": int(phi_int)},
        "row2": {
            "pi": [int(c) for c in pi_dec[:3].decode("ascii")],
            "phi": [int(c) for c in phi_dec[:3].decode("ascii")],
        },
    }
    if manifest["genesis_slot"]["pi_digit"] != 3 or manifest["genesis_slot"]["phi_digit"] != 1:
        raise RuntimeError("Genesis integer digits do not match Pi=3 and Phi=1")
    if manifest["row2"]["pi"] != [1, 4, 1] or manifest["row2"]["phi"] != [6, 1, 8]:
        raise RuntimeError("Row 2 digit validation failed")

    out.mkdir(parents=True, exist_ok=True)
    outputs = {
        "pi_int.txt": (pi_int + "\n").encode("ascii"),
        "phi_int.txt": (phi_int + "\n").encode("ascii"),
        "pi_dec.bin.gz": pi_gz,
        "phi_dec.bin.gz": phi_gz,
        "manifest.json": (json.dumps(manifest, indent=2, sort_keys=True) + "\n").encode("utf-8"),
    }
    # Write temporary siblings first, then replace each target atomically.
    for name, data in outputs.items():
        temporary = out / (name + ".tmp")
        temporary.write_bytes(data)
        temporary.replace(out / name)

    print(f"Genesis artifacts written to {out}")
    print(f"Pi row 2:  {manifest['row2']['pi']}")
    print(f"Phi row 2: {manifest['row2']['phi']}")
    print("SHA-256 values recorded in manifest.json")


if __name__ == "__main__":
    main()
