# Inpinity Pyramid Chain

BFT-Blockchain auf Basis von CometBFT und Cosmos SDK mit einer Pi-/Phi-basierten
Pyramiden-Zustandsstruktur als on-chain verifizierbarem Overlay.

## Entwicklungsstatus

| Phase | Komponente | Status |
|---|---|---|
| 0 | Vision, Spezifikation und Repository | Dokumentiert |
| 1 | Pi-/Phi-Genesis-Datensatz und Generator | Vorhanden; Integritätsprüfung erforderlich |
| 2 | Cosmos-SDK-Testchain | Bootstrap vorbereitet; Chain-App noch nicht generiert/gebaut |
| 3 | `x/pyramid` | Noch nicht implementiert |
| 4 | Rarität, Spiegelung und Recovery-Indizes | Spezifiziert, noch nicht implementiert |
| 5 | Native INPI-Tokenomics | Spezifiziert, noch nicht implementiert |
| 6 | Token Factory und Guardian-Regeln | Geplant |
| 7 | IBC, öffentliches Testnet und Multisig | Geplant |

Statusangaben unterscheiden ausdrücklich zwischen Konzept, vorhandenem Code und
nachweislich getesteter Funktion.

## Vision und Pyramiden-Geometrie

Die Pi-/Phi-Ziffern bilden den deterministischen Pyramiden-Zustandsraum.
Reihe `n` besitzt `2n-1` Positionen; die Mittelposition ist `p=n`.
Die Spiegelposition lautet `2n-p`. Die Dezimalindizes und die Sonderbehandlung
der ersten Reihe sind in [docs/02_SPEC_PYRAMID.md](docs/02_SPEC_PYRAMID.md)
definiert.

Die drei vorgesehenen Rollen der Spiegelung bleiben:
1. Navigation entlang der Mittelachse.
2. Raritätsbewertung durch Intra-Konstanten-Symmetrie und Pi/Phi-Matches.
3. Recovery-Unterstützung durch Spiegelindizes und externe Zustandsanker.

Die Vision einer erweiterbaren Pyramide bleibt erhalten: Nur aktivierte Slots
sollen On-chain-State belegen; weiter entfernte Ziffern benötigen später
nachprüfbare Daten-Proofs.

## Lokaler Entwicklungsstart

Voraussetzungen: Git, Python 3, Go und Ignite CLI v30.

```bash
python3 -m pip install -r requirements.txt
bash setup.sh
python3 scripts/test_pyramid_spec.py
python3 -m unittest discover -s tests -v
bash scripts/scaffold_chain.sh
bash scripts/deploy_testnet.sh
```

Das Scaffold-Skript legt eine neue Cosmos-SDK-Anwendung unter `chain/` an und
verweigert das Überschreiben eines vorhandenen Verzeichnisses. Der lokale
Startbefehl setzt vorhandene Chain-Daten nicht zurück. Ein Reset ist nur
explizit mit `bash scripts/deploy_testnet.sh --reset` möglich und darf nur
für einen entbehrlichen lokalen Entwicklungszustand verwendet werden.

Der Scaffold-Standarddenom bleibt vorläufig, bis INPI-Basiseinheit und
Dezimalpräzision verbindlich festgelegt sind.

## Genesis-Daten

Die vorhandenen Pi-/Phi-Artefakte bleiben erhalten. Der Generator verweigert
standardmäßig das Überschreiben vorhandener Ausgaben. Eine bewusste
Neuberechnung erfolgt beispielsweise mit:

```bash
python3 scripts/gen_genesis.py --digits 1000000 --force
```

Prüfe vor einer Neuberechnung die resultierenden Manifest-Hashes. Für den
ersten Chain-Scaffold ist keine Neuberechnung erforderlich.

## Sicherheit und Betrieb

- Niemals private Schlüssel, Mnemonics oder echte Secrets committen.
- Legacy Base Contracts unter `contracts-legacy/` sind Referenzmaterial und
  ausdrücklich nicht zum Deployen bestimmt.
- Lokale Validator-Daten gehören nicht ins Git-Repository.
- Cloudflare ist für DNS, Schutz und öffentliche API-Proxys vorgesehen;
  ein dauerhaft laufender CometBFT-Validator benötigt einen Server/VPS.
- Vor einem öffentlichen Testnet sind Validator-Key-Management, Firewall,
  RPC-Zugriff, Snapshots, Monitoring und Wiederherstellung zu testen.

## Lizenz

Apache 2.0 (Lizenzdatei im Repository prüfen/ergänzen, bevor Code veröffentlicht
oder weiterverteilt wird).
