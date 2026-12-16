# Inpinity Pyramid Chain

Eine eigenständige BFT-Blockchain auf Basis von Cosmos SDK und CometBFT mit einer Pi-/Phi-basierten Pyramiden-Zustandsstruktur. Die Pyramide ist als on-chain verifizierbares Overlay konzipiert: Nur aktivierte Slots werden gespeichert; spätere Bereiche sollen mit überprüfbaren Beweisen erschlossen werden.

> **Projektstatus:** Spezifikation und Genesis-Daten sind vorhanden. Eine ausführbare Chain und die anwendungsspezifischen Module sind noch nicht fertiggestellt. Dieses Repository kennzeichnet geplante Funktionen ausdrücklich als geplant, bis sie implementiert und getestet sind.

## Architektur und Vision

- Pyramiden-Geometrie und Pi-/Phi-Ziffern: `docs/00_VISION.md`, `docs/02_SPEC_PYRAMID.md`
- Sicherheits- und Recovery-Leitlinien: `docs/04_SECURITY.md`
- Gesamtkonzept und Tokenomics-Vision: `MASTER_CONCEPT.md`
- Legacy Base Contracts sind ausschließlich Referenz und dürfen nicht deployt werden: `contracts-legacy/README.md`

## Implementierungsstatus

| Bereich | Status |
|---|---|
| Vision und Spezifikation | Dokumentiert |
| Pi-/Phi-Genesis-Artefakte | Vorhanden; Hashes im Manifest prüfen |
| Sicherer Genesis-Generator | Implementiert; Tests folgen/werden erweitert |
| Cosmos SDK / CometBFT Chain-App | Noch zu scaffolden |
| Lokaler Blockbetrieb | Noch nicht verifiziert |
| `x/pyramid` | Geplant |
| Rarität und Spiegelung | Spezifiziert, nicht on-chain implementiert |
| INPI-Tokenomics / Guardian / Recovery | Konzept, nicht implementiert |
| IBC und öffentliches Testnet | Spätere Phase |

## Voraussetzungen

- Go toolchain passend zur verwendeten Cosmos SDK-Version
- Ignite CLI v30.x
- Python 3.10+ und `mpmath` für die optionale Genesis-Neuberechnung

Die Ignite-v30-Cosmos-Kommandos verwenden den Namespace `ignite cosmos`. Die v30-Chain-Vorlage basiert auf Cosmos SDK v0.55.x und IBC-Go v11.2.x. Versionen werden im erzeugten `chain/go.mod` geprüft und im CI gebaut, bevor ein öffentliches Testnet geplant wird.

## Lokale Entwicklungsumgebung

1. Prüfe Werkzeuge: `bash setup.sh`
2. Installiere Python-Abhängigkeiten bei Bedarf: `python3 -m pip install -r requirements.txt`
3. Erzeuge die Chain-App: `bash scripts/scaffold_chain.sh`
4. Starte die lokale Chain: `bash scripts/deploy_testnet.sh`
5. Nur wenn du den lokalen Entwicklungszustand bewusst löschen willst: `bash scripts/deploy_testnet.sh --reset`

Der Scaffold-Schritt erstellt den Code unter `chain/`. Er überschreibt keine Vision-, Konzept- oder Genesis-Dateien. Die erste Chain ist ein SDK-Basisgerüst; sie enthält noch nicht die vollständige Inpinity-Pyramidenlogik.

## Genesis-Artefakte

Die vorhandenen Artefakte sind wertvolle Projektgrundlage. Der Generator verweigert standardmäßig das Überschreiben bereits vorhandener Ausgaben. Eine bewusste Neuberechnung erfolgt beispielsweise mit:

```bash
python3 scripts/gen_genesis.py --digits 1000000 --force
```

Prüfe vor einer Neuberechnung die resultierenden Manifest-Hashes und vergleiche sie mit dem eingecheckten Manifest.

## Sicherheit

- Niemals private Schlüssel, Mnemonics oder echte Zugangsdaten committen.
- Legacy Base Contracts nicht deployen.
- Lokale Testschlüssel und Testnet-Schlüssel strikt von Mainnet-Schlüsseln trennen.
- Validator-P2P und private RPC-Endpunkte nicht ungeschützt ins Internet stellen.
- Die im Master-Konzept beschriebenen Multisig-, Guardian- und Recovery-Verfahren sind Ziele, keine bereits aktiven Schutzmechanismen.

## Lizenz

Apache 2.0 (siehe Lizenzdatei, sofern im Repository vorhanden).
