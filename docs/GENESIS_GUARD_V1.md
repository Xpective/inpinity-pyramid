# Idee 396 – Genesis Integrity Guard / Cross-Language Proof V1

Bezug: 295–302, 352, 366, 370, 374, 376, 381–384, 395.
[Keeper-Audit](PYRAMID_MODULE_OPTIMIZATION_372-384.md) und
[Encoding-Audit](MERKLE_ENCODING_AUDIT.md) bleiben erhalten.

### 396. Dual-Reference Genesis Guard

Python erzeugt sechs unabhängige vollständige Draft-Proof-Pfade aus
validierten Git-Genesis-Artefakten. Der erwartete Millionenprofil-Root
ist der bestehende bekannte Draft-Root. Go baut seinen eigenen Baum,
vergleicht Slot-Daten und alle 120 Geschwisterhashes bytegenau und
verifiziert die Pfade. Kein neues Hash-Encoding.

Optional gleicht der Python-Prüfer sieben Felder des bestehenden
GenesisInfo-REST-Queries ab: Geometrie, Root, beide gespeicherten
Ziffernlängen und SHA-256-Digests. Die kanonischen gespeicherten
Ziffernfolgen umfassen jeweils 999.999 ASCII-Nachkommastellen; der
zusätzliche Artefakt-Digit gehört nicht zum Keeper-State. RPC-Status
muss zur lokalen Testchain passen. Kein neuer RPC-Endpunkt.

```bash
python3 -B -m unittest discover -s chain/scripts -p test_genesis_guard.py -v
DIR="$(mktemp -d)"
python3 -B chain/scripts/genesis_guard.py --live --output "$DIR/vectors.json"
(cd chain && INPINITY_PROOF_VECTORS="$DIR/vectors.json" go test ./x/pyramid/merkle -run '^TestDraftProofPythonCrossCheck$' -count=1 -v)
```

CI führt denselben Offline-Cross-Check ohne --live aus. Die normale
Go-Suite benötigt kein Python und überspringt den expliziten Cross-Check
ohne Vektordatei. Keine Konsensänderung und keine neue State-Speicherung.
Eine lokale REST-Antwort ist keine kryptografische State-Proof-Antwort.
Die Go/Python-Prüfung ist eine unabhängige Implementierung innerhalb
desselben Projekts, keine unabhängige externe Sicherheitsprüfung.
Proof-Format-Freeze, DEC-002 und Snapshot-Restore bleiben offen.

| ID | Status | Code / Abnahme | Offene Grenze |
|---|---|---|---|
| 396 | Draft lokal abgenommen | chain/scripts/genesis_guard.py; chain/x/pyramid/merkle/proof_cross_test.go; Python/Go und Live-Abgleich | unabhängiges Review, authentifizierte State-Proofs und Freeze |

Lokale Abnahme 20.12.2026 bei `6c190ce`: 30/30 Skripttests, sechs
Python/Go-Slotpfade mit 120 Geschwisterhashes, sieben Live-GenesisInfo-Felder
bei Höhe 9560, vollständige Go-Suite, Vet, Build und Mod Verify bestanden.
Cross-Check 0,78 s. Kein Format-Freeze oder unabhängiges Review.

## Nachtrag 007–013

Der lesende Node-Slot-Transport ergänzt den vorhandenen Offline-Guard.
Er pinnt den bisherigen Produktionsroot, verlangt exakt die kanonischen
Präfixlängen, berechnet beide SHA-256 und prüft den Baum gegen den Root.
Bei Descriptor-Drift wird keine weitere Ausgabe freigegeben. Die Hashes
sind lokal berechnet und keine unabhängigen Trust Anchors; der bestehende
Artefaktvergleich bleibt maßgeblich. Neue CI/Live-Abnahme offen.

176–190: genesis_integrity.py erzeugt kompakten Proof aus vorhandenen
unabhängigen Python-Pfaden, bindet fünf Artefaktdateien, rekonstruiert eine
lokale Kopie und vergleicht optional Live GenesisInfo. Der bestehende
Produktionsroot bleibt unverändert. Lokale Kopie belegt keine unabhängige
Storage-Verfügbarkeit oder AppHash-Recovery.
