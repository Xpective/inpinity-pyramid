#!/usr/bin/env python3
"""Genesis-Generator: trennt Ganzzahl und Dezimalstellen sauber."""
import gzip, hashlib, json, os, time
from pathlib import Path
from mpmath import mp

N = int(os.environ.get("N_DIGITS", "10000"))
OUT = Path(__file__).resolve().parent.parent / "artifacts" / "genesis"
OUT.mkdir(parents=True, exist_ok=True)

def split_constant(fn, n, label):
    """Gibt (Ganzzahl, Dezimalstellen) zurueck."""
    print(f"[{label}] Berechne {n:,} Ziffern ...")
    t0 = time.time()
    mp.dps = n + 100
    s = str(fn())
    int_part, dec_part = s.split(".")
    dec_part = dec_part[:n]
    if len(dec_part) < n:
        raise RuntimeError(f"{label}: nur {len(dec_part)} Dezimalstellen, {n} verlangt")
    print(f"[{label}] fertig in {time.time()-t0:.1f}s")
    return int_part, dec_part.encode()

def main():
    pi_int,  pi_dec  = split_constant(lambda: mp.pi, N, "Pi")
    phi_int, phi_dec = split_constant(lambda: (1 + mp.sqrt(5)) / 2, N, "Phi")

    pi_gz  = gzip.compress(pi_dec, 9)
    phi_gz = gzip.compress(phi_dec, 9)

    (OUT / "pi_int.txt").write_text(pi_int)
    (OUT / "phi_int.txt").write_text(phi_int)
    (OUT / "pi_dec.bin.gz").write_bytes(pi_gz)
    (OUT / "phi_dec.bin.gz").write_bytes(phi_gz)

    manifest = {
        "N": N,
        "pi_int": pi_int,
        "phi_int": phi_int,
        "pi_dec_first_10":  pi_dec[:10].decode(),
        "phi_dec_first_10": phi_dec[:10].decode(),
        "pi_dec_sha256":  hashlib.sha256(pi_dec).hexdigest(),
        "phi_dec_sha256": hashlib.sha256(phi_dec).hexdigest(),
        "pi_dec_size_gz":  len(pi_gz),
        "phi_dec_size_gz": len(phi_gz),
        "genesis_slot": {"n": 1, "p": 1, "pi_digit": int(pi_int), "phi_digit": int(phi_int)},
        "row2": {
            "pi":  [int(c) for c in pi_dec[:3].decode()],
            "phi": [int(c) for c in phi_dec[:3].decode()],
        },
    }
    (OUT / "manifest.json").write_text(json.dumps(manifest, indent=2))

    print(f"\nOK -> {OUT}")
    print(f"   Pi-Reihe 2:  {manifest['row2']['pi']}   (erwartet: [1, 4, 1])")
    print(f"   Phi-Reihe 2: {manifest['row2']['phi']}   (erwartet: [6, 1, 8])")

if __name__ == "__main__":
    main()
