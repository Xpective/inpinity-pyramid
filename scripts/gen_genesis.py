#!/usr/bin/env python3
"""Generate the Pi/Phi decimal digit artifacts and their manifest.

The integer part is stored separately. N_DIGITS counts decimal digits only.
"""
import gzip
import hashlib
import json
import os
import time
from pathlib import Path

from mpmath import mp

N = int(os.environ.get("N_DIGITS", "1000000"))
OUT = Path(__file__).resolve().parent.parent / "artifacts" / "genesis"


def split_constant(fn, n, label):
    if n < 3:
        raise ValueError("N_DIGITS must be at least 3")
    print(f"[{label}] Computing {n:,} decimal digits ...")
    started = time.time()
    mp.dps = n + 32
    rendered = mp.nstr(fn(), n=n + 2, strip_zeros=False)
    integer_part, decimal_part = rendered.split(".", 1)
    decimal_part = decimal_part[:n]
    if len(decimal_part) != n or not decimal_part.isdigit():
        raise RuntimeError(f"{label}: expected {n} decimal digits, got {len(decimal_part)}")
    print(f"[{label}] completed in {time.time() - started:.1f}s")
    return integer_part, decimal_part.encode("ascii")


def main():
    OUT.mkdir(parents=True, exist_ok=True)
    pi_int, pi_dec = split_constant(lambda: mp.pi, N, "Pi")
    phi_int, phi_dec = split_constant(lambda: (1 + mp.sqrt(5)) / 2, N, "Phi")

    # mtime=0 makes the compressed output reproducible across runs.
    pi_gz = gzip.compress(pi_dec, compresslevel=9, mtime=0)
    phi_gz = gzip.compress(phi_dec, compresslevel=9, mtime=0)

    (OUT / "pi_int.txt").write_text(pi_int + "\n", encoding="ascii")
    (OUT / "phi_int.txt").write_text(phi_int + "\n", encoding="ascii")
    (OUT / "pi_dec.bin.gz").write_bytes(pi_gz)
    (OUT / "phi_dec.bin.gz").write_bytes(phi_gz)

    manifest = {
        "schema_version": 1,
        "N": N,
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
    (OUT / "manifest.json").write_text(
        json.dumps(manifest, indent=2, sort_keys=True) + "\n", encoding="utf-8"
    )

    assert manifest["genesis_slot"]["pi_digit"] == 3
    assert manifest["genesis_slot"]["phi_digit"] == 1
    assert manifest["row2"]["pi"] == [1, 4, 1]
    assert manifest["row2"]["phi"] == [6, 1, 8]
    print(f"\nOK -> {OUT}")
    print(f"Pi row 2:  {manifest['row2']['pi']}")
    print(f"Phi row 2: {manifest['row2']['phi']}")


if __name__ == "__main__":
    main()
