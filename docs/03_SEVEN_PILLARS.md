# INPinity Pyramid Chain — sieben Architekturpfeiler

> [Stand 20.12.2026 · Testchain](PROJECT_STATUS_2026-12-20.md#testchain)

- **Status:** Architektur-Zielbild; kein pauschaler Implementierungsauftrag
- **Leitentscheidung:** PYRAMID-FIRST
- **Reihenfolge:** Pyramid-Kern zuerst; alle weiteren Pfeiler bauen darauf auf.
- **Regel:** Jede spätere Konsensfunktion benötigt eine eigene Spezifikation, ADR, deterministische Tests und explizite Freigabe.

## Architekturübersicht

```text
                    Explorer & Data Intelligence
                              |
                    Interoperability Layer
                              |
                  Recovery & Witness Network
                              |
                Reputation & Contribution Engine
                              |
                 Proof-of-Origin & Digital Assets
                              |
                 Slot Ownership & Creator Registry
                              |
                  PYRAMID IDENTITY LAYER
             Genesis / Geometry / Digits / Merkle Root
                              |
                  Cosmos SDK + CometBFT
```

Die Darstellung beschreibt Abhängigkeiten, nicht eine technische Ausführungsreihenfolge pro Block. Cosmos-SDK-Basismodule bleiben Infrastruktur. Der Genesis-Root ist die unveränderliche Identität der ursprünglichen Pyramide.

## Pfeiler 1 — Pyramid Identity Layer

**Zweck:** Kanonische Identität und überprüfbarer Zustandsraum aller Pyramid-Slots.

**Kernbestandteile**
- Genesis Creation Manifest und versioniertes Genesis-Schema.
- Pi-/Phi-Ziffern, Geometrie, Slot-Koordinaten und row-major Index.
- Unveränderlicher `genesis_slot_root`.
- Deterministische Leaf-, Padding- und Internal-Hash-Regeln.
- Read-only `GenesisInfo`-Query für Genesis-Metadaten (implementiert).
- Slot-Metadaten- und Merkle-Proof-Queries (vorgesehen; noch nicht implementiert).
- State- und Genesis-Export/Import.

**Vorgesehene Modulgrenze:** `x/pyramid` (v1.0-Kern).

**Invarianten**
- Ein Slot wird eindeutig durch (row, position) identifiziert.
- Genesis-Daten und Root sind nach Initialisierung unveränderlich.
- Proof-Verifikation leitet den Index selbst aus Koordinaten ab.
- Kein Client-gelieferter Index wird ungeprüft vertraut.

**Abnahme:** Python-/Go-Cross-Tests, vollständiger Root-Abgleich, Init/Export/Import/Restore-Tests und identischer AppHash auf unabhängigen Nodes.

## Pfeiler 2 — Slot Ownership & Creator Registry

**Zweck:** Spätere Zuordnung von Slots zu Personen, Projekten oder Creator-Identitäten, ohne die ursprüngliche Slot-Identität zu verändern.

**Mögliche Bausteine**
- `x/creator`: Creator-Profil, Projekt-Registry und Slot-Referenzen.
- Claim-Status mit eindeutiger Zustandsmaschine.
- Mehrere Slots pro Creator, getrennte Limits für aktive Projekte.
- Delegation oder Teamrollen als spätere, widerrufbare Berechtigungen.
- Ereignisprotokoll für Claim, Transfer (falls je freigegeben), Aufgabe und Moderationsentscheidung.

**Neue Ideen**
- Claim-Receipt mit Slot-ID, Chain-ID, Höhe und Protokollversion.
- Projekt-Namespaces, die nicht mit Wallet-Adressen kollidieren.
- Mehrfachsignatur für Team- oder Organisationskonten.
- Konflikt- und Einspruchsverfahren für doppelte Identitätsansprüche.
- Rate-Limits gegen automatisierte Slot-Claims.

**Grenze:** Ein Claim verändert keine Genesis-Ziffern, keinen Leaf-Hash und keinen Genesis-Root. Claim-Regeln, Gebühren, Transfers und Vesting bleiben OPEN und gehören nicht in v1.0.

## Pfeiler 3 — Proof-of-Origin & Digital Assets

**Zweck:** Nachweisbare Herkunft digitaler Assets und Projekte an eine Pyramid-Slot-Identität binden.

**Mögliche Bausteine**
- Asset-Manifest mit Inhalts-Hash, Format, Ersteller-Referenz und Version.
- Provenance-Kette für Erstellung, Revision, Lizenz und Weitergabe.
- Signierte Creator-Attestationen.
- NFT-/Token-Metadaten als referenzierende Projektion, nicht als Ersatz der Genesis-Identität.
- Verifizierbare Lizenz- und Rechtehinweise.

**Neue Ideen**
- Content-Hash-Registry mit algorithmus- und formatversionierten Hashes.
- Mehrere Herkunftsbelege pro Asset (Creator-Signatur, Zeitstempel, Slot-Proof).
- Versionsgraph statt überschreibender Asset-Metadaten.
- Herkunftsbeleg für KI-unterstützte Assets mit Offenlegung der angegebenen Werkzeuge und menschlichen Beiträge.
- Lizenzstatus als deklarierte Metadaten; keine automatische Rechtsentscheidung durch die Chain.

**Grenze:** Die Chain speichert Hashes und Belege, nicht zwangsläufig große Mediendateien. Ein Hash beweist Integrität einer vorgelegten Datei, aber nicht allein Urheberschaft oder rechtmäßiges Eigentum.

## Pfeiler 4 — Reputation & Contribution Engine

**Zweck:** Beiträge und Zuverlässigkeit nachvollziehbar darstellen, ohne Kapital oder einen einzelnen Score zur alleinigen Wahrheit zu machen.

**Mögliche Bausteine**
- getrennte Beitragskategorien: Code, Dokumentation, Infrastruktur, Moderation, Relaying, Bounties.
- nachvollziehbare Attestationen und Einspruch.
- zeitliche Verläufe statt nur eines undurchsichtigen Gesamtscores.
- Off-chain Analyse mit on-chain Referenzen nur bei klarer Notwendigkeit.

**Neue Ideen**
- Contribution Receipts mit Beleg-Hash und Prüfergebnis.
- getrennte Scores je Aktivitätsdomäne; keine untransparente Einheitsrangliste.
- Sybil-Risikoindikatoren und Mehrfachkonto-Prüfung.
- Reputation-Verfall oder Aktualitätsfenster nur nach klaren Regeln.
- öffentliche Korrektur- und Einspruchshistorie.
- Bounty-Meilensteine mit Review und Escrow als spätere Funktion.

**Grenze:** Keine automatische Änderung von CometBFT Voting Power durch Reputation oder Proof-of-Contribution. Externe Signale dürfen allein keine dauerhafte Sperre oder Vermögensblockade auslösen.

## Pfeiler 5 — Recovery & Witness Network

**Zweck:** Chain-Zustände unabhängig prüfen, archivieren und im Katastrophenfall nachvollziehbar wiederherstellen.

**Mögliche Bausteine**
- Checkpoints mit Chain-ID, Höhe, AppHash, Genesis-Root und Protokollversion.
- Off-chain Witnesses und unabhängige Archivbetreiber.
- Snapshot-Prüfung und Restore-Proben.
- Bitcoin-/Ethereum- oder andere externe Anker erst nach separater Finality-Spezifikation.
- Recovery-Runbooks und signierte Betriebsattestationen.

**Neue Ideen**
- reproduzierbare Snapshot-Manifeste mit Chunk-Hashes.
- mindestens zwei unabhängige Archivpfade mit regelmäßigen Restore-Proben.
- Witness-Status getrennt nach Netzwerk und Finalitätsstufe.
- Alarm bei divergierenden Checkpoints, ohne automatisch Chain-State zu verändern.
- Recovery-Drills und dokumentierte Incident-Timeline.

**Grenze:** Recovery ersetzt nie den ursprünglichen Genesis-Root. Eine notwendige neue Chain erhält eine neue Chain-ID und eine explizite Migrationshistorie. Guardians bleiben außerhalb des Konsenspfads.

## Pfeiler 6 — Interoperability Layer

**Zweck:** Pyramid-Identitäten und ausgewählte Assets sicher mit anderen Netzwerken verbinden.

**Mögliche Bausteine**
- IBC als bevorzugter Cosmos-Interoperabilitätspfad, wenn Versionen und Sicherheitsannahmen geprüft sind.
- light-client-verifizierte Zustandsbelege.
- getrennte Asset-Identität und lokale Repräsentation.
- Bridge-/Relayer-Monitoring und Pause-/Incident-Verfahren.
- EVM-Kompatibilität nur als eigenständige spätere Architekturentscheidung.

**Neue Ideen**
- Cross-chain Slot Reference, die Ursprungs-Chain-ID und Genesis-Root bindet.
- Asset-Mapping-Registry mit expliziter Herkunft und Dezimalpräzision.
- Relayer-Verfügbarkeits- und Verzögerungsmonitoring.
- Replay-Schutz und eindeutige Packet-/Proof-Referenzen.
- keine doppelte Ausgabe durch unklare Mint-/Burn-Verantwortung.

**Grenze:** Ein externer Indexer oder eine einfache RPC-Antwort ist kein Finality-Proof. Keine Bridge wird ohne Threat Model, Light-Client- oder gleichwertige Verifikation und unabhängiges Review aktiviert.

## Pfeiler 7 — Explorer & Data Intelligence

**Zweck:** Die Chain transparent und prüfbar zugänglich machen, ohne den Explorer zur Konsensautorität zu erheben.

**Mögliche Bausteine**
- statischer Genesis-Explorer.
- RPC-/gRPC-Client für Live-Chain-Daten.
- Off-chain Indexer und Such-API.
- Merkle-Proof-Viewer und unabhängige Proof-Prüfung.
- öffentliche Dashboards für Validatoren, Checkpoints, Creator und Netzwerkgesundheit.

**Neue Ideen**
- verifizierbarer Slot-Permalink mit Chain-ID, Root und Koordinaten.
- clientseitige Proof-Verifikation im Browser.
- Indexer-Reconciliation gegen RPC-/AppHash-Daten.
- klare Kennzeichnung von On-chain-Fakten, Off-chain-Analyse und nicht verifizierten Behauptungen.
- exportierbare Audit-Pakete für Slot, Asset und Checkpoint.

**Grenze:** Explorer-Daten sind eine Projektion. Bei Konflikten ist der verifizierte Chain-State maßgeblich; Indexer dürfen keine Konsensentscheidungen treffen.

## Gemeinsame technische Standards

Jeder Pfeiler muss dieselben Grundregeln respektieren:
1. Versionierte Protobuf-Schemas und stabile Modulgrenzen.
2. Deterministische Integer-Arithmetik im Konsenspfad.
3. Domain-Separation und kanonische Bytes für alle Hashes.
4. Keine lokale Zeit, Zufallsquelle oder externe API als unvalidierte Konsens-Eingabe.
5. Begrenzte Eingabegrößen, sichere Dekompression und explizite Fehlerpfade.
6. Unit-, Property-, Fuzz-, Integration- und Replay-Tests passend zum Risiko.
7. Export/Import, Snapshot/Restore und Upgrade-Kompatibilität testen.
8. Jede Konsensänderung benötigt ADR, Migrationsplan und reproduzierbare Testvektoren.

## Reihenfolge der Umsetzung

1. **Bereits integriert:** x/pyramid Genesis-Schema, Validierung, unveränderlicher Genesis-State, Export/Import-Basis und read-only `GenesisInfo`-Query.
2. **Jetzt abnehmen:** Produktions-Genesis-Export/Import, Neustart/Restore, reproduzierbare Protobuf-Generierung, Clean-Checkout-Build und unabhängige AppHash-Prüfung.
3. **Danach spezifizieren:** Proof-/Slot-Queries und Block-zu-Slot-Semantik; keine Konsensimplementierung ohne ADR und Testvektoren.
4. **Später:** Creator Registry und Proof-of-Origin.
5. **Danach:** Recovery/Witness und Explorer-Live-Daten.
6. **Erst nach separaten Freigaben:** INPI-Emission, Tokenfactory, Gebühren, Vesting und Governance-Erweiterungen.

Diese Reihenfolge ist eine Priorisierung, keine Zusage, dass spätere Systeme bereits spezifiziert oder sicher implementiert sind.
