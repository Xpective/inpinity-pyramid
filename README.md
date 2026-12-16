# Inpinity Pyramid Chain

INPinity Pyramid ist eine geplante, eigenständige BFT-Blockchain auf Basis von CometBFT und Cosmos SDK. Ihr grundlegendes Identitäts- und Zustandsmodell ist eine deterministische Pi-/Phi-Pyramide mit einem kanonischen Genesis-Merkle-Commitment.

## Verbindliche Architektur

**PYRAMID-FIRST — bestätigt am 16.12.2026.**

Die Pyramide ist das Fundament der Chain, keine optionale Anwendung. x/pyramid wird das erste Custom-Modul. Tokenökonomie, Claims, Creator-Funktionen und Recovery-Erweiterungen bauen erst darauf auf, wenn x/pyramid implementiert, getestet und in einer lokalen Chain ausgeführt wurde.

- [ADR-0001: PYRAMID-FIRST](docs/ADR-0001-PYRAMID-FIRST.md)
- [Architektur und technische Leitlinien](docs/ARCHITECTURE.md)
- [Pyramiden- und Genesis-Spezifikation](docs/02_SPEC_PYRAMID.md)
- [Recovery Protocol](docs/RECOVERY_PROTOCOL.md)
- [Slot Claim Specification](docs/SLOT_CLAIM_SPEC.md)
- [Vollständiger Ideen- und Anforderungskatalog](docs/IDEENKATALOG.md)
- [v1.0 Implementierungsplan und Abnahme-Gates](docs/V1_IMPLEMENTATION_PLAN.md)
- [Tokenomics-Draft und Rechenmodell](docs/ECONOMICS_DRAFT.md)
- [Sicherheits- und Betriebsgrundlagen](docs/SECURITY_AND_OPERATIONS.md)
- [Offenes Entscheidungsregister](docs/OPEN_DECISIONS.md)
- [Protokoll-Roadmap und Abnahmekriterien](docs/PROTOCOL_ROADMAP.md)

## Genesis und Geometrie

- 1.000.000 Genesis-Slots in den vollständigen Reihen 1 bis 1.000.
- Reihe n enthält 2n−1 Positionen.
- Reihe 1 verwendet Pi=3 und Phi=1.
- Reihen 2 bis 1.000 verwenden die fraktionalen Pi-/Phi-Ziffern.
- Globaler Leaf-Index: (row−1)² + (position−1).
- Dezimalziffernindex ab Reihe 2: (row−1)² + position−2.
- Ein einziger kanonischer Genesis-Merkle-Root; keine zweite Spiegel- oder Recovery-Wahrheit.

Die Genesis-Artefakte liegen unter **artifacts/genesis/**. Der Explorer unter **explorer/** ist derzeit eine statische, read-only Visualisierung und keine Live-RPC-Anbindung.

## Technischer Ist-Stand — 16.12.2026

### Im Git-Branch versioniert

- Python-Genesis-Generator und Integritätsprüfung.
- Genesis-Artefakte und Manifest.
- Statischer read-only Explorer.
- Reine Go-Geometriebibliothek unter **chain/x/pyramid/geometry/** mit Unit-Tests.
- Recovery- und Slot-Claim-Drafts.

### Lokal vorhanden, aber noch nicht im Git-Branch versioniert

Der lokale, untracked Cosmos-SDK-Scaffold verwendet laut lokaler Bestandsaufnahme:

- Cosmos SDK v0.55.2
- CometBFT v0.40.1
- IBC-Go v11.2.0
- Go-Direktive 1.26.11; lokal Go 1.27.4 darwin/amd64
- generisches x/chain-Beispielmodul und CLI chaind

Laut den im Projektverlauf gezeigten Terminalausgaben bestanden:

- go test -count=1 -mod=readonly ./...
- go build -mod=readonly -o /tmp/inpinity-chaind-check ./cmd/chaind

Eine isolierte lokale Genesis mit Chain-ID **inpinity-local-1** wurde unter **/tmp/inpinity-local-testnet-20261216** initialisiert.

Noch nicht nachgewiesen:

- Start eines lokalen Nodes;
- Produktion des ersten Blocks;
- Das Cosmos-SDK-Modul x/pyramid ist noch nicht implementiert;
- registriertes Cosmos-SDK-Modul x/pyramid;
- Pyramid-Genesis im App-State und AppHash-Bindung;
- Python-/Go-Cross-Verification des vollständigen Merkle-Roots;
- reproduzierbare Protobuf-Generierung;
- Clean-Checkout-Build und CI für den vollständigen Scaffold.

Die erfolgreichen lokalen Tests und der Build sind kein Nachweis für Blockproduktion oder Produktionsreife. Der lokale Scaffold muss vor gemeinsamer Weiterentwicklung geprüft und gezielt versioniert werden.

## Native Denomination — Designziel, noch nicht implementiert

Der Konfigurationsentwurf dokumentiert `uinpi` als vorgesehene Basiseinheit mit 18 Dezimalstellen: 1 INPI = 10^18 uinpi. Diese Denomination ist im lokalen SDK-Scaffold noch nicht aktiviert; dort steht weiterhin `stake`. Die endgültige Freigabe, Genesis-Abstimmung und Implementierung bleiben offen (siehe DEC-008 und docs/CHAIN_CONFIGURATION.md). Bis dahin dürfen `uinpi`-Beträge nicht als bereits aktive Chain-Konfiguration ausgegeben werden.

## Entwicklungsreihenfolge

1. x/pyramid als erstes Custom-Modul spezifizieren und implementieren.
2. Genesis-Artefakte, Merkle-Root und Proofs zwischen Python und Go cross-verifizieren.
3. x/pyramid in die Cosmos-App integrieren; Export/Import und AppHash-Bindung testen.
4. Lokale Chain mit x/pyramid starten und Blockproduktion nachweisen.
5. Erst danach separate Module wie x/creator und x/emission nach eigener Spezifikation entwickeln.
6. Recovery, externe Witnesses, öffentliche Testnetze und Audits später ergänzen.

## Sicherheitsleitlinien

- Keine privaten Schlüssel, Mnemonics, API-Tokens oder echten Secrets committen.
- Lokale Validator-Daten, Schlüssel, Datenbanken und Testnet-Homes nicht ins Git-Repository aufnehmen.
- Öffentlich gewordene Secrets als kompromittiert behandeln.
- Keine externen Netzwerkaufrufe, Systemzeit oder Zufallsquellen in Konsenspfaden.
- Keine automatische Änderung der ursprünglichen Genesis-Identität durch Governance oder Recovery.
- Keine Behauptung über Build, Tests, CI, Testnet oder Mainnet ohne reproduzierbaren Nachweis.

## Lokale Entwicklung

Die vollständige Cosmos-SDK-Anwendung liegt derzeit nur im lokalen, untracked **chain/**-Verzeichnis. Vor dem Versionieren müssen Dateien, Secrets, generierte Artefakte, Toolchain und Lizenz geprüft werden. Keine pauschalen Git-Add- oder Löschoperationen verwenden.

Für spätere Änderungen an Protobuf-Quellen in einem bereits vorhandenen Scaffold ist `bash scripts/proto_gen.sh` vom Repository-Hauptverzeichnis aus vorgesehen. Das Skript kapselt Ignite's `go tool`-Aufrufe mit temporär bereitgestellten, gepinnten Buf-/goimports-Versionen. Details und Grenzen stehen in [Local Testchain Bootstrap](docs/01_TESTCHAIN_BOOTSTRAP.md). Die reproduzierbare Neu-Generierung ist noch nicht durch einen Clean-Checkout-Test bestätigt.
