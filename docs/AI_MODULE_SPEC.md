# INPinity AI Module — technische Spezifikation v0.1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

- Status: Implementierungsentwurf, nicht production-frozen
- Ziel: `chain/x/ai`; Protobuf-Paket: `inpinity.ai.v1`
- Modulname/Store-Key: `ai`; initiale Consensus-Version: 1
- Grundlage: `docs/INPINITY_AI_MASTERPLAN.md`

## Zweck und Systemgrenze
`x/ai` verwaltet deterministisch validierbare Registrierungs- und Commitment-
Daten. Training, Fine-Tuning, Inferenz, Datenanalyse, Dateispeicherung und
Worker bleiben off-chain. Die erste Stufe umfasst Modellidentität, append-only
Modellversionen, Artefakt-Hash, State-Root, Lineage, Lernereignisse, Genesis
und Read-only-Queries.

## Zustandsobjekte
- Model: stabile ID, Name, aktive Version, Status, Höhe und Registrierer.
- ModelVersion: Version, Artefakt-SHA-256, Größe, Format, untrusted URI,
  State-Root, Parent-Version, Höhe und Akteur.
- DatasetCommitment: ID, SHA-256, Schema-Version, Größe und Media-Type.
- Curriculum: ID, Version, SHA-256 und Schema-Version.
- LearningEvent: Event-ID, Modell-ID, alte/neue Version und Roots,
  Dataset-/Curriculum-/Provenance-Commitments, Höhe und Akteur.

Rohdaten, Modellgewichte und Trainingsartefakte werden nicht on-chain
gespeichert. Eigenständige Dataset- und Curriculum-Registrierungsnachrichten
gehören zu Phase 2.

## Zustandsübergänge v1
### RegisterModel
Nur die konfigurierte Authority darf registrieren. Modell-ID muss nichtleer
und eindeutig sein. Artefakt-Hash und State-Root müssen exakt 32 Bytes lang
sein. Erste Version ist immer 1, Parent-Version 0, Status ACTIVE.
Registrierung und erste Version werden atomar gespeichert.

### UpdateModelState
Nur die Authority darf aktualisieren. Modell muss existieren und ACTIVE sein.
`expected_current_version` muss exakt der gespeicherten aktiven Version
entsprechen. Der Keeper berechnet die neue Version als current + 1.
Alte Version und alter State-Root müssen dem gespeicherten Zustand entsprechen.
Neue Hashes müssen exakt 32 Bytes lang sein. Event-ID und Dataset-,
Curriculum- und Provenance-Commitments sind erforderlich. Neue Version,
aktiver Modellzeiger und LearningEvent werden atomar geschrieben.
Historische Versionen und Events werden nie überschrieben oder gelöscht.

## Hash- und Referenzregeln
v1 verwendet SHA-256 über exakt definierte Bytes. Die Off-chain-Kanonisierung
muss dokumentiert und mit Testvektoren abgesichert werden. Eine URI ist nur
ein untrusted Retrieval-Hinweis. Ein Hash belegt Byte-Identität, nicht Qualität,
Sicherheit, Rechtmäßigkeit oder Trainingskorrektheit.

## Authority
Bootstrap v1 nutzt genau eine konfigurierte Modul-Authority; ohne Konfiguration
wird die Governance-Moduladresse verwendet. Ein späteres Rollenmodell mit
Modellbesitzern, Maintainers, Prüfern, Governance und Notfall-Sperre benötigt
eine eigene Spezifikation und Upgrade-Entscheidung.

## Genesis, App und Queries
DefaultGenesis ist leer, schema_version = 1. Validierung prüft eindeutige IDs,
Versionsketten, Hashlängen, Referenzintegrität, Status und aktive Version.
InitGenesis/ExportGenesis müssen stabilen Round-Trip gewährleisten.
Modul wird per depinject registriert und in app_config.go in InitGenesis
aufgenommen; keine BeginBlocker-/EndBlocker-Hooks. ConsensusVersion startet 1.

Queries: Modell samt Versionen, paginierte Modellliste, paginierte Lernereignisse
je Modell. Events nur nach erfolgreichem atomarem Zustandsübergang.

## Ressourcenlimits und Release-Gates
Vor Produktion feste Limits für IDs, Namen, Format, URI, Event-ID, Pagination,
Genesis-Listen und Bytefelder definieren. Keine Floats, Netzwerk-, Datei- oder
Uhrzeitabhängigkeiten im Keeper. Erforderlich sind Unit-/Keeper-Tests für
Berechtigungen, Duplikate, Hashes, Versionskonflikte, Lineage, Event-Atomizität
und Limits; Genesis-Roundtrip; App-/depinject-Integration; vollständige Tests,
go vet und Build.

## Nicht-Ziele
Kein On-chain-Training/-Inferenz, keine automatischen Rewards oder Slashing,
keine Pyramid-Genesis-/Root-/Slot-Änderung, keine Block-zu-Slot-Zuordnung,
Claims, Ownership oder Rarity, kein ZKML in Stufe 1, kein autonomes Committen.

## Future citizenship boundary (2026-12-18)

The [AI Citizen Masterplan](AI_CITIZEN_MASTERPLAN.md) does not activate this module or broaden the current keeper authority. Knowledge receipt is not a citizen right, voting weight or treasury permission. DEC-024–031 govern future identity, rights, governance, federation and treasury; a separate module remains a proposal. All AI jointly at most 37% defined project control; separate BFT cap strictly below one third; human-only rights decisions. Preserve deterministic, bounded commitments and current isolated integration until reviewed migration.
