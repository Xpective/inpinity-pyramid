# Inpinity Pyramid Chain

Inpinity Pyramid ist eine geplante, eigenständige BFT-Blockchain auf Basis von CometBFT und Cosmos SDK. Ihr Kernkonzept verbindet eine Pi-/Phi-basierte Pyramiden-Geometrie mit einer deterministischen, on-chain verifizierbaren Zustandsmaschine. INPI ist als natives Asset vorgesehen.

**Leitprinzip:** Erst formal spezifizieren, dann deterministisch implementieren, anschließend testen und unabhängig verifizieren. Eine Idee in einem Dokument ist keine aktive Chain-Funktion.

## Entwicklungsstatus

| Bereich | Status |
|---|---|
| Pi-/Phi-Genesis-Datensatz und Generator | Generator vorhanden; Integritätsprüfungen separat ausführen |
| Cosmos-SDK-Basis | Lokaler Build und Go-Tests wurden ausgeführt; lokale Genesis/Blockproduktion noch nicht nachgewiesen |
| Pyramiden-Geometrie | Spezifiziert; On-chain-Modul noch nicht implementiert |
| Slot-Zuweisung und Rarität | Konzept/Spezifikationsentwurf; Konsensregeln offen |
| INPI-Tokenomics | Im Master-Konzept beschrieben; nicht implementiert |
| Creator-/Guardian-System | Konzept; nicht implementiert |
| Recovery-Anker | Konzept; nicht implementiert |
| IBC und öffentliches Testnet | Geplant |
| Audit und Mainnet | Nicht begonnen |

Statusangaben müssen in Code, Tests, CI und reproduzierbaren Netzwerknachweisen begründet sein. Ein erfolgreicher Build beweist weder Genesis-Validität noch Blockproduktion oder wirtschaftliche Sicherheit.

## Architektur

- **CometBFT:** Konsens und Blockreihenfolge.
- **Cosmos SDK:** Konten, Bank, Staking, Governance, Gebühren und Upgrades.
- **x/chain (aktueller Scaffold):** derzeitiges Beispiel-/Modulgerüst; kein bereits fertiges Pyramiden-Protokoll.
- **Geplantes x/pyramid:** kanonische Slot-Zuweisung, Pi/Phi-Referenzen, Spiegelrelationen und Proof-Metadaten.
- **Geplantes x/emission:** begrenzte INPI-Emission, Halving und Verteilungsregeln.
- **Geplantes x/creator und x/guardian:** Creator-Registrierung, Risikoindikatoren, Einspruch und Governance.
- **Off-chain Indexer/UI:** Suche, Visualisierung und Analytics; niemals Quelle von Konsenswahrheit.

Details: [Architektur](docs/ARCHITECTURE.md), [Pyramiden-Spezifikation](docs/02_SPEC_PYRAMID.md), [Chain-Konfiguration](docs/CHAIN_CONFIGURATION.md), [Sicherheitsleitlinien](docs/04_SECURITY.md), [Protokoll-Roadmap](docs/PROTOCOL_ROADMAP.md).

## Pyramiden-Geometrie

Reihe n enthält 2n-1 Positionen; die Mittelposition ist p=n. Die Spiegelposition lautet 2n-p. Die erste Reihe verwendet die Ganzzahlziffern Pi=3 und Phi=1; spätere Reihen referenzieren die festgelegten Dezimalfolgen.

Die Spiegelung ist eine mathematische Beziehung, keine doppelte Speicherung. Nur tatsächlich aktivierte Zustände sollen On-chain-Speicher belegen. Die vollständige Slot- und Hash-Spezifikation muss vor Konsensintegration eingefroren und versioniert werden.

## INPI-Einheit und Ökonomie

Das Design sieht 100.000.000.000 INPI maximalen Supply und 18 Dezimalstellen vor: 1 INPI = 10^18 uinpi. Alle Geldbeträge und Konsensberechnungen müssen ganzzahlig in uinpi erfolgen.

Die aktuelle lokale SDK-Konfiguration ist noch nicht auf uinpi umgestellt. Ignite-Demo-Werte wie stake/token und Alice/Bob sind keine INPI-Ökonomie. Sie dürfen nicht als produktionsfähige Genesis übernommen werden. Siehe [Chain-Konfiguration](docs/CHAIN_CONFIGURATION.md).

## Lokale Entwicklung

Voraussetzungen: Git, Python 3, Go und Ignite CLI. Die Scaffold-Installation kann wegen der Go-/Buf-Tool-Aufrufkette zusätzliche Umgebungsschritte benötigen.

```bash
python3 -m pip install -r requirements.txt
bash setup.sh
python3 scripts/test_pyramid_spec.py
python3 -m unittest discover -s tests -v
bash scripts/scaffold_chain.sh
```

Das Scaffold-Skript verweigert das Überschreiben eines vorhandenen chain/-Verzeichnisses. Vor einem lokalen Start müssen die Genesis-Konfiguration, Chain-ID, Denomination und Validator-Beträge ausdrücklich geprüft werden. Ein Reset darf ausschließlich für entbehrliche lokale Testdaten erfolgen.

## Genesis-Artefakte

Die vorhandenen Pi-/Phi-Artefakte bleiben erhalten. Der Generator überschreibt bestehende Ausgaben standardmäßig nicht. Eine bewusste Neuberechnung erfolgt beispielsweise mit:

```bash
python3 scripts/gen_genesis.py --digits 1000000 --force
```

Nach jeder Neuberechnung sind Manifest-Hashes und Integritätsprüfungen zu verifizieren. Für den bestehenden Scaffold ist keine Neuberechnung erforderlich.

## Sicherheitsgrundsätze

- Niemals private Schlüssel, Mnemonics, API-Tokens oder echte Secrets committen.
- Bereits öffentlich gewordene Secrets gelten dauerhaft als kompromittiert und dürfen nicht wiederverwendet werden.
- Lokale Validator-Daten, Schlüssel, Datenbanken und `.local-testnet/` gehören nicht ins Git-Repository.
- Governance und Recovery dürfen keine beliebige rückwirkende Änderung finalisierter Konsenshistorie erlauben.
- Legacy Base Contracts unter `contracts-legacy/` sind Referenzmaterial und nicht zum Deployen bestimmt.
- Ein öffentliches Testnet benötigt getrennte Schlüssel, Firewall-Regeln, RPC-Limits, Backups, Monitoring und Incident-Response.

## Lizenz

Vor einer Weiterverteilung ist die im Repository vorhandene Lizenzdatei maßgeblich zu prüfen.
