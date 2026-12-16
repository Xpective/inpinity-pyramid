#!/usr/bin/env python3
"""Generate the Pi/Phi decimal artifacts used by the pyramid specification."""
import gzip
import hashlib
import json
import os
import time
from pathlib import Path

try:
    from mpmath import mp
except ImportError as exc:
    raise SystemExit("Missing dependency mpmath. Run: python3 -m pip install -r requirements.txt") from exc

N = int(os.environ.get("N_DIGITS", "1000000"))
OUT = Path(__file__).resolve().parent.parent / "artifacts" / "genesis"


def split_constant(fn, n, label):
    if n < 3:
        raise ValueError("N_DIGITS must be at least 3 to validate pyramid row 2")
    print(f"[{label}] Computing {n:,} decimal digits ...")
    started = time.time()
    mp.dps = n + 25
    value = mp.nstr(fn(), n=n + 2, strip_zeros=False)
    integer, decimal = value.split(".", 1)
    decimal = decimal[:n]
    if len(decimal) != n or not decimal.isdigit():
        raise RuntimeError(f"{label}: expected {n} decimal digits, got {len(decimal)}")
    print(f"[{label}] completed in {time.time() - started:.1f}s")
    return integer, decimal.encode("ascii")


def sha256(data):
    return hashlib.sha256(data).hexdigest()


def main():
    OUT.mkdir(parents=True, exist_ok=True)
    pi_int, pi_dec = split_constant(lambda: mp.pi, N, "Pi")
    phi_int, phi_dec = split_constant(lambda: (1 + mp.sqrt(5)) / 2, N, "Phi")

    # Preserve the repository's established artifact names and manifest schema.
    pi_gz = gzip.compress(pi_dec, compresslevel=9, mtime=0)
    phi_gz = gzip.compress(phi_dec, compresslevel=9, mtime=0)

    manifest = {
        "N": N,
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
    if manifest["row2"]["pi"] != [1, 4, 1]:
        raise RuntimeError("Pi row 2 validation failed")
    if manifest["row2"]["phi"] != [6, 1, 8]:
        raise RuntimeError("Phi row 2 validation failed")

    # Write atomically so an interrupted generation cannot leave partial files.
    outputs = {
        "pi_int.txt": pi_int.encode("ascii"),
        "phi_int.txt": phi_int.encode("ascii"),
        "pi_dec.bin.gz": pi_gz,
        "phi_dec.bin.gz": phi_gz,
        "manifest.json": (json.dumps(manifest, indent=2) + "\n").encode("utf-8"),
    }
    for name, data in outputs.items():
        tmp = OUT / (name + ".tmp")
        tmp.write_bytes(data)
        tmp.replace(OUT / name)

    print(f"Genesis artifacts written to {OUT}")
    print(f"Pi row 2:  {manifest['row2']['pi']}")
    print(f"Phi row 2: {manifest['row2']['phi']}")
    print("SHA-256 values recorded in manifest.json")


if __name__ == "__main__":
    main()
