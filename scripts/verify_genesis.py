#!/usr/bin/env python3
"""Verify committed Pi/Phi compressed artifacts against the genesis manifest."""
import gzip
import hashlib
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
GENESIS = ROOT / "artifacts" / "genesis"


def sha256(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def main() -> None:
    manifest = json.loads((GENESIS / "manifest.json").read_text(encoding="utf-8"))
    pi = gzip.decompress((GENESIS / "pi_dec.bin.gz").read_bytes())
    phi = gzip.decompress((GENESIS / "phi_dec.bin.gz").read_bytes())
    pi_int = (GENESIS / "pi_int.txt").read_text(encoding="ascii").strip()
    phi_int = (GENESIS / "phi_int.txt").read_text(encoding="ascii").strip()

    complete_rows = __import__("math").isqrt(manifest["N"] + 1)
    checks = {
        "Manifest schema version": manifest.get("schema_version") == 1,
        "Genesis complete rows": manifest.get("genesis_complete_rows") == complete_rows,
        "Genesis slot count": manifest.get("genesis_slot_count") == complete_rows * complete_rows,
        "Pi digit count": len(pi) == manifest["N"],
        "Phi digit count": len(phi) == manifest["N"],
        "Pi SHA-256": sha256(pi) == manifest["pi_dec_sha256"],
        "Phi SHA-256": sha256(phi) == manifest["phi_dec_sha256"],
        "Pi compressed size": len((GENESIS / "pi_dec.bin.gz").read_bytes()) == manifest["pi_dec_size_gz"],
        "Phi compressed size": len((GENESIS / "phi_dec.bin.gz").read_bytes()) == manifest["phi_dec_size_gz"],
        "Pi integer digit": pi_int == manifest["pi_int"] == "3",
        "Phi integer digit": phi_int == manifest["phi_int"] == "1",
        "Pi first 10": pi[:10].decode("ascii") == manifest["pi_dec_first_10"] == "1415926535",
        "Phi first 10": phi[:10].decode("ascii") == manifest["phi_dec_first_10"] == "6180339887",
        "Pi row 2": [int(c) for c in pi[:3].decode("ascii")] == manifest["row2"]["pi"] == [1, 4, 1],
        "Phi row 2": [int(c) for c in phi[:3].decode("ascii")] == manifest["row2"]["phi"] == [6, 1, 8],
    }
    for label, passed in checks.items():
        print(f"{'PASS' if passed else 'FAIL'} {label}")
    if not all(checks.values()):
        raise SystemExit(1)
    print("Genesis artifact integrity verified.")


if __name__ == "__main__":
    main()
