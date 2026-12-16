# Architektur und technische Leitlinien

## Erste ausführbare Protokollprimitive

Der Branch enthält jetzt `chain/x/pyramid/geometry`: eine reine Go-Bibliothek für Reihenbreite, Koordinatenvalidierung, row-major Slotindex, Pi/Phi-Dezimalindex und Spiegelposition. Dazu gehören Tests für die mathematischen Invarianten und uint64-Überläufe. Das ist der erste ausführbare Teil der Pyramiden-Vision, aber noch **kein** registriertes Cosmos-SDK-Modul: Keeper, Store, Msg/Query-Services, Slotbelegung und Proof-Verankerung fehlen weiterhin. Der vollständige SDK-Scaffold einschließlich `chain/go.mod` liegt weiterhin nur lokal.

## Implementierungsstand — 16.12.2026

Der lokale Cosmos-SDK-Scaffold verwendet SDK v0.55.2 und CometBFT v0.40.1.
Sein Modul `x/chain` ist derzeit ein einfaches Params-Beispielmodul und nicht
das geplante Pyramiden-Protokoll. Lokaler Build und Go-Tests wurden erfolgreich
ausgeführt. Der Scaffold liegt noch untracked in `chain/` und ist noch nicht
Teil des GitHub-Branches. Ein sauberer Checkout, reproduzierbare Protobuf-
Generierung, lokale Genesis-Validierung und Blockproduktion sind noch offen.

Die aktuelle Scaffold-Konfiguration nutzt noch `stake` als Bond-Denomination
und Ignite-Demo-Werte `stake`/`token`. Die Umstellung auf `uinpi` ist ein
eigenständiges, zusammenhängendes Konfigurations- und Genesis-Gate.

## Zielbild

Inpinity Pyramid ist eine Cosmos-SDK-Anwendung mit einem deterministischen Pyramiden-Zustandsraum. Die Architektur soll klein und überprüfbar starten. Zusätzliche Module werden erst hinzugefügt, wenn ihre Zustandsübergänge und Sicherheitsgrenzen spezifiziert sind.

## Schichten

| Schicht | Verantwortung | Darf Konsens bestimmen? |
|---|---|---|
| CometBFT | Blockreihenfolge und BFT-Finalität | Ja, über geordnete Blöcke |
| Cosmos SDK Basismodule | Konten, Bank, Staking, Governance, Gebühren | Ja |
| x/pyramid (geplant) | Slot-Identität, Zuweisung, Spiegelrelation, Proof-Root | Ja, nach Spezifikations-Freeze |
| x/emission (geplant) | Supply-Cap, Halving und Reward-Buchungen | Ja, nach ökonomischer Spezifikation |
| x/creator (geplant) | Creator-Registrierung und Projektzustand | Ja, nur regelbasierte Zustände |
| x/guardian (geplant) | Flags, Einsprüche und Risikosignale | Nur nach transparenter Governance |
| Indexer/API/UI | Suche, Darstellung, Analytics, Benachrichtigungen | Nein |
| Witness/IBC (später) | Externe Verifikation und Interoperabilität | Nur über verifizierte Light Clients |

Der vollständige lokale Code enthält ein Cosmos-SDK-Gerüst und ein einfaches benutzerdefiniertes Modul. Im Git-Branch ist bislang nur die isolierte Go-Geometriebibliothek versioniert; die oben genannten vollständigen SDK-Module sind nicht als vorhanden zu verstehen.

## Zustandsmodell

- Konsenszustand ist minimal, explizit versioniert und über Queries prüfbar.
- Große unveränderliche Datenmengen werden über Hash-Wurzeln referenziert, nicht unnötig vollständig repliziert.
- Jede Slot-ID enthält Schema-Version, Reihe und Position.
- Events sind Hinweise für Indexer; der autoritative Zustand bleibt der deterministische App-State.
- Indexer müssen jederzeit aus Genesis und finalisierten Blöcken neu aufgebaut werden können.

## Determinismus

Jeder Validator muss aus denselben geordneten Transaktionen denselben Zustand erzeugen. Daher:

- keine HTTP-/RPC-Aufrufe während BeginBlock, DeliverTx/FinalizeBlock oder EndBlock;
- keine Systemzeit, Zufallsquelle oder Float-Arithmetik in Konsenspfaden;
- feste Hash-Domain und kanonische Bytes;
- explizite Sortierung aller zustandsrelevanten Iterationen;
- begrenzte Eingabegrößen und sichere Integer-Arithmetik;
- identische Fehlerregeln auf allen Nodes.

## Module und Schnittstellen

Module kommunizieren über klar definierte Keeper-Interfaces. Keine direkte Abhängigkeit von internen Store-Strukturen anderer Module. Jede Änderung an persistentem Zustand erhöht bei Bedarf die ConsensusVersion und enthält Migrationstests.

Empfohlene Reihenfolge:
1. Genesis-/Bank-/Staking-Konfiguration stabilisieren.
2. x/pyramid: Slot-ID, Spiegelabbildung, Queries und Proof-Wurzel.
3. x/emission: isolierte Mint-/Cap-/Halving-Logik.
4. x/creator: Registrierungs- und Treasury-Anträge.
5. x/guardian: erklärbare Flags, Einspruch und Governance-Autorisierung.
6. IBC/Witnesses erst nach Testnet- und Sicherheitsfreigabe.

## Verifizierbarkeit und Betrieb

- Reproduzierbare Builds und gesperrte Dependency-Versionen.
- CI mit Unit-, Integration-, Race- und deterministischen Replay-Tests.
- Zwei unabhängige Nodes müssen denselben App-Hash bei identischen Blöcken erhalten.
- Snapshot-Restore und State-Export/-Import regelmäßig testen.
- Release-Artefakte, Genesis-Hash, Chain-ID und Source-Commit veröffentlichen.
- RPC/REST getrennt vom Validator-Signer betreiben; Zugriff begrenzen und überwachen.

## Designprinzipien

1. Proof statt blindem Vertrauen.
2. Minimaler Konsenszustand statt maximaler On-chain-Datenmenge.
3. Governance mit Timelock, Einspruch und nachvollziehbaren Grenzen.
4. Keine automatische Sanktion allein aufgrund eines KI-Scores.
5. Keine Rendite- oder Preisgarantie durch Rarität oder Reputation.
6. Neue Module nur mit Testvektoren, Migration und Sicherheitsreview.
