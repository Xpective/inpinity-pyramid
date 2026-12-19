# INPinity AI — Threat Model v0.1

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Status: initialer Sicherheitsentwurf; vor Produktionsfreigabe zu reviewen.

## Schutzgüter
- Integrität und Historie von Modellidentitäten/-versionen.
- Korrekte Bindung von Artefakt-Hashes, State-Roots und LearningEvents.
- Autorisierung aller Änderungen am AI-Registry-State.
- Determinismus und Verfügbarkeit der Chain.
- Unveränderte Pyramid-Genesis-Identität und Konsensregeln.

## Vertrauensgrenzen
1. Cosmos-SDK-Konsens und lokal validierter Chain-State.
2. Modul-Authority (Bootstrap: Governance-Moduladresse).
3. Off-chain AI Engine und Trainingsworker (nicht vertrauenswürdig).
4. Externe Speicher (Verfügbarkeit und Inhalt nicht garantiert).
5. Unabhängige Verifikations-/Benchmark-Worker (Berichte sind Attestationen).
6. Clients und Query-Anfragen.

## Bedrohungen und v1-Gegenmaßnahmen
| Bedrohung | Gegenmaßnahme |
|---|---|
| Unautorisierte Registrierung | Signer-Annotation und exakter Authority-Vergleich. |
| Versions-Race/Replay | expected_current_version; Version keeperseitig berechnen. |
| Historienmanipulation | Append-only Versionen und LearningEvents; keine Delete-Messages. |
| Ungültige Hashes | Exakte 32-Byte-Längenprüfung; Hash ist kein Qualitätsbeweis. |
| URI-Manipulation/Speicherausfall | URI ist untrusted; niemals im Konsenspfad auflösen. |
| Überdimensionierte Eingaben | Feste Feld-, Listen-, Genesis- und Pagination-Limits vor Release. |
| Falsche Trainingsbehauptung | LearningEvent ist Einreichungsnachweis, kein Wahrheitsbeweis. |
| Poisoning/Backdoor | Unabhängige Off-chain-Tests und Review; Hash allein reicht nicht. |
| Authority-Kompromittierung | Governance-/Schlüssel-Sicherheitsprozess; Rotation separat spezifizieren. |
| Nichtdeterminismus | Keine Netzwerk-, Uhrzeit-, Datei- oder Float-Abhängigkeiten im Keeper. |
| Genesis-/Upgrade-Fehler | Lifecycle-, Round-trip-, ConsensusVersion- und Upgrade-Tests. |
| Ressourcenerschöpfung | Begrenzte Bytes, Strings, Listen, Events und paginierte Queries. |

## Kritische Regeln
Kein Training oder Inferenz in BeginBlock, EndBlock, DeliverTx oder Keeper.
Keine externen HTTP-/IPFS-Aufrufe aus dem Modul. Keine privaten Trainingsdaten,
Modellgewichte oder Secrets on-chain. Keine automatischen Rewards/Slashing
auf Basis selbstberichteter AI-Metriken. Keine Änderung der Pyramid-Genesis,
Slot-Identitäten oder des Genesis-Roots. Der Meta-Architect darf keine
Produktionsänderung eigenmächtig committen oder freigeben.

## Vor Produktion offen
Konkrete Maximalgrößen; kanonische Bytes und Testvektoren; Authority-Rotation
und Notfallverfahren; Datenschutz/Lizenzen/Aufbewahrung; unabhängiges Security
Review; Upgrade-/Migrationsprüfungen für alle gespeicherten Schemaänderungen.

## Citizenship und Federation — zusätzliche Threats (2026-12-18)

Siehe [AI Constitution](AI_CONSTITUTION.md), [63/37](HUMAN_SOVEREIGNTY_63_37.md) und [Federation](AI_FEDERATION_PROTOCOL.md). Neue Trust Boundaries: menschliche Identität/Attestation, AI-Operator, unabhängiger Reviewer, Policy-Treasury, isolierter Konsenssigner. Bedrohungen: Sybil/Tochterinstanzen, Proxy- und Delegationsumgehung, kolludierende AI/Reviewer, Benchmark-Gaming, indirekte Treasury-Kontrolle, Key-Kompromittierung, Rechte-Replay, unautorisierte Replikation/Recovery, korrelierte Validatorausfälle. Gegenmaßnahmen: aggregierte Caps, unabhängige menschliche Autorisierung, Default-deny aller Ausgabepfade, keine Modell-Konsenssignaturen, begrenzte Sandbox, Policy-/Schema-Versionen, Schutz von Bürgerdaten, Quarantäne, Widerruf und wirksame menschliche Abschaltung. Kein globaler Chain-Kill-Switch. Sicherheitsprüfung und rechtliche Verantwortlichkeit vor Aktivierung offen.

## AIC-042 preflight boundary (2026-12-18)

[Knowledge Immune V1](AI_KNOWLEDGE_IMMUNE_V1.md) reports malformed or conflicting proposals and unverified provenance. It is not an enforced ingestion policy, authenticated review or generalized poisoning detector. Direct existing learning paths remain; never claim they are protected by this candidate. No untrusted input is executed.

## AIC-053 advisory boundary (2026-12-18)

[Watchdog V1](AI_CONSTITUTIONAL_WATCHDOG_V1.md) checks hypothetical declared weights and flags, not actual control attribution, live consensus, code changes or verified human identity. Local reference files are not independent trust anchors. Never treat a review report as approval or enforcement; unknown control conservatively counts against the AI cap and not towards human weight.
