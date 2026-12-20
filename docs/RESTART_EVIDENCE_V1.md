# Idee 394 – Restart Continuity & Recovery Evidence V1

Bezug: Ideen 358, 359, 390, 392, Gate 5 und
[Recovery Protocol](RECOVERY_PROTOCOL.md). Read-only Betriebsprüfung,
keine Änderung an Genesis, Konsens oder Validator-Schlüsseln.

### 394. Restart Continuity Certificate

Vor einem kontrollierten Neustart werden die letzten 100 kanonischen
historischen RPC-Blockdatensätze, Genesis-Dateihash, Node-ID und ein
Fingerprint des verwalteten Prozesses erfasst. Nach dem Neustart werden
dieselben 100 Datensätze plus zwei weitere erfasst. Der letzte Datensatz
liegt damit mindestens einen Block über der ursprünglich beobachteten
Tip-Höhe. Der Header-AppHash bleibt der Hash des vorherigen Zustands.

Die Prüfung verlangt identische Genesis-Dateibytes und RPC-Genesis,
dieselbe CometBFT-Node-ID, eine veränderte lokale Prozessidentität,
identische historische Datensätze und eine durchgehend verknüpfte
Erweiterung. Beide Beobachtungen und ihr Vergleich bilden ein
versioniertes, offline prüfbares JSON-Paket. Dateien werden nicht
überschrieben. Der Prüfer selbst startet oder stoppt keine Prozesse.

## Operator-Ablauf

1. `python3 -B chain/scripts/restart_evidence.py before --output BEFORE.json`
2. Vor dem Stop sicherstellen, dass der verwaltete lokale Testnode gemeint
   ist. Nur `bash chain/scripts/stop_testchain.sh` verwenden; bei Fehler
   nicht erzwingen. Anschließend `bash chain/scripts/start_testchain.sh`.
3. Sobald die ausgegebene erforderliche RPC-Höhe erreicht ist:
   `python3 -B chain/scripts/restart_evidence.py after --before BEFORE.json --output REPORT.json`
4. `python3 -B chain/scripts/restart_evidence.py verify REPORT.json`

Der Vorher-Nachweis muss vor dem Stop erfolgreich sein. Bei einem zu frühen
Nachher-Lauf ist ein erneuter Aufruf möglich. Der Explorer bleibt unberührt.
Kein Reset, keine Datenbankkopie, kein Export/Import oder Signer-Wechsel.

## Grenzen

Lokale RPC-/Prozessbeobachtung, kein kryptografischer Beweis, dass genau
ein bestimmter Stop stattfand. Blöcke können zwischen Vorher-Aufnahme und
Stop entstanden sein. Ein veränderter Prozess und erweiterte Historie
sind belegt; um Blockproduktion nach dem tatsächlichen Start separat
nachzuweisen, muss der Operator die RPC-Höhe direkt nach Start erfassen
und später eine höhere Höhe beobachten. Kein Snapshot-Restore,
unabhängiger Replay, Signaturprüfung oder Mainnet-Freeze. Extern
aufbewahrte Hashes nötig, um nachträgliche Manipulation zu erkennen.

## Traceability (Fortsetzung)

| ID | Status | Code / Abnahme | Offene Grenze |
|---|---|---|---|
| 394 | Lokale Restart-Abnahme bestanden | chain/scripts/restart_evidence.py; Regressionstests und lokaler kontrollierter Restart | Snapshot-Restore, unabhängiger Replay, kryptografische Commit-Prüfung |

## Lokaler Nachweis 20.12.2026

Bei `f8ddf29`: 27/27 Skripttests, Audit 225/225, Vorher-Spanne
9335–9434, nach kontrolliertem Stop/Start PID 7584 → 10126 und
RPC-Höhe 9435 → 9437, zwei neue Blöcke nach Start beobachtet.
Historie bis 9436 geprüft; Offline-Verifikation PASS. Report-SHA256:
`06146ce863b5ac46ffd1ccc36489a7f89b1c7cc2935826d1e68bc69940ffcb17`.
Snapshot-Restore und unabhängiger Replay unverändert offen.
