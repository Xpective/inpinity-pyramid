# Inpinity Pyramid Chain

BFT-Blockchain auf Basis von CometBFT und Cosmos SDK mit einer Pi-/Phi-basierten
Pyramiden-Zustandsstruktur als deterministischem, on-chain verifizierbarem
Overlay. Die Chain ist als langfristig erweiterbare Infrastruktur konzipiert;
die Vision ist von bereits implementierten Funktionen klar getrennt.

## Entwicklungsstatus

| Phase | Komponente | Status |
|---|---|---|
| 0 | Vision, Spezifikation und Repository | Dokumentiert |
| 1 | Pi-/Phi-Genesis-Datensatz und Generator | Vorhanden; Integritätsprüfung separat ausführen |
| 2 | Cosmos-SDK-Basis | Lokaler Build und Go-Tests erfolgreich; lokaler Start/Genesis noch offen |
| 3 | x/pyramid | Spezifiziert, noch nicht implementiert |
| 4 | Rarität, Spiegelung und Recovery-Indizes | Spezifiziert, noch nicht implementiert |
| 5 | Native INPI-Tokenomics | Im Master-Konzept spezifiziert, noch nicht implementiert |
| 6 | Token Factory und Guardian-Regeln | Geplant |
| 7 | IBC, öffentliches Testnet und Multisig | Geplant |

Statusangaben unterscheiden ausdrücklich zwischen Konzept, vorhandenem Code,
lokal ausgeführten Tests und nachweislich aktivierter Chain-Funktionalität.
Ein erfolgreicher Go-Build bedeutet noch nicht, dass die Chain initialisiert
wurde oder Blöcke produziert.

## Architektur und Pyramiden-Geometrie

Die Pi-/Phi-Ziffern bilden den deterministischen Pyramiden-Zustandsraum.
Reihe n besitzt 2n-1 Positionen; die Mittelposition ist p=n.
Die Spiegelposition lautet 2n-p. Dezimalindizes und die Sonderbehandlung
der ersten Reihe sind in docs/02_SPEC_PYRAMID.md definiert.

Die drei vorgesehenen Rollen:
1. **Navigation:** Die Mittelachse dient als Orientierung im Zustandsraum.
2. **Rarität:** Intra-Konstanten-Symmetrie, Pi/Phi-Matches und versionierte Muster.
3. **Recovery:** Spiegelindizes unterstützen Proofs; sie bedeuten nicht, dass
   jeder Slot physisch doppelt gespeichert wird.

Nur aktivierte Slots sollen On-chain-State belegen. Erweiterungen über die
vorhandenen Genesis-Daten hinaus benötigen später definierte Datenquellen,
kanonische Berechnungen und kryptografisch prüfbare Proofs.

## Native INPI-Einheit und Chain-Konfiguration

Die Master-Spezifikation legt INPI als natives Asset fest. Für die Cosmos-SDK-
Konfiguration ist uinpi als technische Basiseinheit mit 18 Dezimalstellen festgelegt:
1 INPI = 10^18 uinpi. Alle monetären Konsensberechnungen müssen Integer-
basiert erfolgen. Die Regeln für Rundungsreste und Reward-Verteilung müssen
vor der Implementierung noch verbindlich festgelegt werden.

Die aktuelle Konfigurationsentscheidung und offene Parameter stehen in
docs/CHAIN_CONFIGURATION.md. Ignite-Beispielwerte wie stake und token sind
keine Bestandteile der INPI-Ökonomie und müssen aus der Chain-Konfiguration
entfernt werden.

## Lokaler Entwicklungsstart

Voraussetzungen: Git, Python 3, Go und Ignite CLI v30. Die lokale
Scaffold-Installation kann wegen der Go-/Buf-Tool-Aufrufkette zusätzliche
Umgebungsschritte benötigen.

```bash
python3 -m pip install -r requirements.txt
bash setup.sh
python3 scripts/test_pyramid_spec.py
python3 -m unittest discover -s tests -v
bash scripts/scaffold_chain.sh
bash scripts/deploy_testnet.sh
```

Das Scaffold-Skript legt eine neue Cosmos-SDK-Anwendung unter chain/ an und
verweigert das Überschreiben eines vorhandenen Verzeichnisses. Der lokale
Startbefehl setzt vorhandene Chain-Daten nicht zurück. Ein Reset ist nur
explizit mit bash scripts/deploy_testnet.sh --reset möglich und darf nur
für einen entbehrlichen lokalen Entwicklungszustand verwendet werden.

## Genesis-Daten

Die vorhandenen Pi-/Phi-Artefakte bleiben erhalten. Der Generator verweigert
standardmäßig das Überschreiben vorhandener Ausgaben. Eine bewusste
Neuberechnung erfolgt beispielsweise mit:

```bash
python3 scripts/gen_genesis.py --digits 1000000 --force
```

Vor einer Neuberechnung sind die resultierenden Manifest-Hashes zu prüfen.
Für den ersten Chain-Scaffold ist keine Neuberechnung erforderlich.

## Sicherheit und Betrieb

- Niemals private Schlüssel, Mnemonics oder echte Secrets committen.
- Lokale Validator-Daten, Schlüssel, Datenbanken und .local-testnet/ gehören
  nicht ins Git-Repository.
- Legacy Base Contracts unter contracts-legacy/ sind Referenzmaterial und
  ausdrücklich nicht zum Deployen bestimmt.
- Cloudflare ist für DNS, Schutz und öffentliche API-Proxys vorgesehen; ein
  dauerhaft laufender CometBFT-Validator benötigt einen Server/VPS.
- Vor einem öffentlichen Testnet sind Validator-Key-Management, Firewall,
  RPC-Zugriff, Snapshots, Monitoring und Wiederherstellung zu testen.

## Lizenz

Apache 2.0 (Lizenzdatei im Repository prüfen/ergänzen, bevor Code veröffentlicht
oder weiterverteilt wird).
