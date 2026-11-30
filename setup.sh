#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

printf '\n=== Setup startet in %s ===\n' "$(pwd)"

# 1) Verzeichnisse
mkdir -p docs scripts artifacts/genesis contracts-legacy .github/workflows

# 2) .gitignore
cat > .gitignore << 'X_EOF'
*.key
*.pem
.env
.env.*
!.env.example
inpinity/data/
inpinity/*.log
inpinity/vue/
inpinity/ts-client/
__pycache__/
*.pyc
.DS_Store
X_EOF

# 3) README
cat > README.md << 'X_EOF'
# Inpinity Pyramid Chain

BFT-Kette (CometBFT) mit Pi/Phi-basierter Pyramiden-Zustandsstruktur
als Overlay. Unendlich erweiterbar, on-chain verifizierbar.

## Status

| Phase | Komponente | Status |
|-------|-----------|--------|
| 0 | Docs + Repo | OK |
| 1 | Genesis-Generator | OFFEN |
| 2 | Lokale Testchain | OFFEN |
| 3 | x/pyramid Modul | OFFEN |
| 4 | Raritaet + Spiegelung | OFFEN |
| 5 | tokenfactory | OFFEN |
| 6 | IBC USDC | OFFEN |
| 7 | Testnet + Multisig | OFFEN |

## Spezifikation

- N = 1.000.000 Ziffern pro Konstante
- Hybrid-Slot-Zuweisung (Reihe sequenziell, Position hash)
- 3 Rollen der Spiegelung: Navigation, Raritaet, Recovery
- Details: docs/02_SPEC_PYRAMID.md

## Sicherheit

Keine Keys im Repo. 2-von-3-Multisig Pflicht.
Base-Contracts in contracts-legacy/ sind Referenz, nicht deploybar.

## Lizenz

Apache 2.0
X_EOF

# 4) Vision
cat > docs/00_VISION.md << 'X_EOF'
# Vision

Pyramide mit Pi/Phi-Ziffern als Zustandsraum. Mittelspalte = Symmetrieachse.

## Drei Rollen

1. Navigation: Mittelspalte als roter Faden.
2. Raritaet:
   - A) Intra-Konstante-Symmetrie: Pi-Reihe 2 = [1,4,1] spiegelt.
     Phi-Reihe 2 = [6,1,8] spiegelt NICHT.
   - B) Inter-Konstanten-Match (ultra-rare): Pi-Ziffer == Phi-Ziffer
     am selben Slot. In Reihe 2 keiner.
3. Recovery: Jeder Slot doppelt (Position p und 2n-p).

## Unendlichkeit

On-chain nur aktivierte Slots. Jenseits N=1M: on-demand + Proof.
X_EOF

# 5) Spec
cat > docs/02_SPEC_PYRAMID.md << 'X_EOF'
# Pyramiden-Spezifikation

## Geometrie

Reihe n hat 2n-1 Bloecke. Position p in [1, 2n-1]. Mittelspalte p=n.

| n | Bloecke | Mitte |
|---|---------|-------|
| 1 | 1 | 1 |
| 2 | 3 | 2 |
| 3 | 5 | 3 |
| n | 2n-1 | n |

## Ziffern-Zuordnung

n=1: Ganzzahl-Ziffer (Pi=3, Phi=1).
n>=2: Dezimalstelle (n-1)^2 + p - 1.

Pi-Reihe 2  = [1, 4, 1]  -> spiegelt
Phi-Reihe 2 = [6, 1, 8]  -> spiegelt nicht

## Slot-Zuweisung (Hybrid)

1. n = kleinste Reihe mit freiem Slot
2. p = 1 + (hash(tx) mod (2n-1))
3. Falls belegt: Linear Probing
4. Reihe voll: n = n+1
5. hash(tx) mod 100 == 0 -> Achsen-Slot (p = n)

## Raritaets-Score

PI_MIRROR      +30  (piRow[p] == piRow[2n-p], p != n)
PHI_MIRROR     +30  (phiRow[p] == phiRow[2n-p], p != n)
PI_PHI_MATCH  +100  (piRow[p] == phiRow[p])  ULTRA-RARE
KNOWN_PATTERN  +25  (1,4,1 / 3,1,4 / 6,1,8 etc)
AXIS_ANCHOR    +10  (p == n)
X_EOF

# 6) Security
cat > docs/04_SECURITY.md << 'X_EOF'
# Security

## Vorfall

Deployer 0xcBC1...726f und alle Base-Contracts kompromittiert.
Alle sichtbaren Private Keys und API-Keys sind VERBRANNT.

## Regeln

1. Keine Keys im Repo.
2. .env und *.key sind in .gitignore.
3. 2-von-3-Multisig mit Hardware-Wallets Pflicht.
4. BIP-39-Passphrase fuer Mainnet-Assets.

## Migrations-Checkliste

- [ ] Neue Wallet-Hierarchie
- [ ] Assets migriert
- [ ] Alte Keys als verbrannt markiert
- [ ] GitHub 2FA + neue SSH-Keys
- [ ] Neue Contracts mit UUPS-Proxy geplant
X_EOF

# 7) Legacy-Contracts
cat > contracts-legacy/README.md << 'X_EOF'
# Legacy Base-Contracts (NUR REFERENZ)

NICHT deployen. Deployer kompromittiert.

Solidity-Quellen dienen als Verhaltens-Referenz fuer die Portierung
nach Go (x/pyramid Modul).
X_EOF

# 8) .env.example
cat > .env.example << 'X_EOF'
# NUR Referenz - niemals echte Werte committen
MULTISIG_OWNER_1=0x...
MULTISIG_OWNER_2=0x...
MULTISIG_OWNER_3=0x...
GITHUB_USER=dein-username
X_EOF

# 9) Genesis-Generator
cat > scripts/gen_genesis.py << 'X_EOF'
#!/usr/bin/env python3
import gzip, hashlib, json, os, time
from pathlib import Path
from mpmath import mp

N = int(os.environ.get("N_DIGITS", "10000"))
OUT = Path(__file__).resolve().parent.parent / "artifacts" / "genesis"
OUT.mkdir(parents=True, exist_ok=True)

def gen(fn, n, label):
    print(f"[{label}] Berechne {n:,} Ziffern ...")
    t0 = time.time()
    mp.dps = n + 100
    s = str(fn()).replace(".", "").replace("-", "")
    print(f"[{label}] fertig in {time.time()-t0:.1f}s")
    return s[:n].encode()

def main():
    pi  = gen(lambda: mp.pi, N, "Pi")
    phi = gen(lambda: (1 + mp.sqrt(5)) / 2, N, "Phi")
    pi_gz, phi_gz = gzip.compress(pi, 9), gzip.compress(phi, 9)
    (OUT / "pi.bin.gz").write_bytes(pi_gz)
    (OUT / "phi.bin.gz").write_bytes(phi_gz)
    manifest = {
        "N": N,
        "pi_sha256": hashlib.sha256(pi).hexdigest(),
        "phi_sha256": hashlib.sha256(phi).hexdigest(),
        "pi_size_compressed": len(pi_gz),
        "phi_size_compressed": len(phi_gz),
        "first_10_pi": pi[:10].decode(),
        "first_10_phi": phi[:10].decode(),
    }
    (OUT / "manifest.json").write_text(json.dumps(manifest, indent=2))
    print(f"\nOK -> {OUT}")

if __name__ == "__main__":
    main()
X_EOF

# 10) Testnet-Script
cat > scripts/deploy_testnet.sh << 'X_EOF'
#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../inpinity"
ignite chain serve --reset-once
X_EOF

chmod +x setup.sh scripts/gen_genesis.py scripts/deploy_testnet.sh

# 11) Verifikation
echo
echo "=== Verifikation ==="
FAIL=0
for f in README.md .gitignore .env.example \
         docs/00_VISION.md docs/02_SPEC_PYRAMID.md docs/04_SECURITY.md \
         contracts-legacy/README.md scripts/gen_genesis.py scripts/deploy_testnet.sh; do
  if [ -f "$f" ]; then
    echo "OK    $f"
  else
    echo "FEHLT $f"
    FAIL=1
  fi
done

if [ "$FAIL" -eq 0 ]; then
  echo
  echo "=== Setup erfolgreich ==="
else
  echo
  echo "=== Setup unvollstaendig ==="
  exit 1
fi
