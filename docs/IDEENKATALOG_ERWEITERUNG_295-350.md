# INPinity Pyramid Chain — Ideenkatalog-Erweiterung 295–350

> [Stand 20.12.2026 · Ideen](PROJECT_STATUS_2026-12-20.md#ideen)

- **Status:** Vorschläge zur Architekturvertiefung
- **Geltung:** Ergänzt `docs/IDEENKATALOG.md`; ersetzt keine bestehenden Ideen und friert keine Konsensregeln ein.
- **Leitdokument:** [Sieben Architekturpfeiler](03_SEVEN_PILLARS.md)

## 16. Pyramid Identity & Genesis Integrity (295–302)

295. **Genesis State Fingerprint:** versionierter Fingerprint über Schema-Version, Slot-Anzahl, kanonische Pi-/Phi-Hashes und Genesis-Root.
296. **Genesis Export Round-Trip:** automatisierter Test, dass Export → neue Genesis → Init denselben Root und dieselben kanonischen Ziffernbytes erhält.
297. **Deterministische gzip-Ausgabe:** Export-Kompression mit festgelegten Header-Metadaten, damit identische Eingaben reproduzierbare Artefakte erzeugen.
298. **Genesis Artifact Manifest:** explizite Angabe von Kompressionsformat, unkomprimierter Länge, SHA-256, verwendeter Ziffernspanne und Schema-Version.
299. **Slot Proof Bundle:** transportierbares Paket aus Chain-ID, Genesis-Root, Koordinaten, Leaf und Merkle-Proof.
300. **Genesis State Audit:** CLI-Kommando, das State-Daten erneut hasht und gegen gespeicherte Metadaten prüft.
301. **Immutable Identity Guard:** Tests und API-Design stellen sicher, dass kein Msg-/Keeper-Pfad Root oder Genesis-Ziffern verändert.
302. **Proof Format Versioning:** Proof-Version und Leaf-Encoding-Version getrennt versionieren.

## 17. Slot Ownership & Creator Registry (303–310)

303. **Slot Claim Receipt:** signierter Beleg für einen späteren Claim mit Slot-Koordinaten, Chain-ID, Root und Höhe.
   - [x] [Eigentümerbeleg nach Commit und Neustart](SLOT_CLAIM_SPEC.md) in der SDK-Test-App geprüft.
304. **Creator Namespace:** kollisionssicherer Namensraum für Creator und Projekte, unabhängig von Wallet-Adressen.
   - [x] [Creator- und Projektnamen im SDK-Test gebunden](CREATOR_REGISTRY_MODEL_V1.md).
305. **Project Lifecycle:** Zustandsmaschine für Draft, Active, Paused, Archived und Disputed; genaue Übergänge bleiben zu spezifizieren.
   - [x] [Statuswechsel und Archivfrist im SDK-Test umgesetzt](CREATOR_REGISTRY_MODEL_V1.md).
306. **Team Roles:** delegierbare Rollen mit minimalen Berechtigungen und Widerruf.
   - [x] [Pausen- und Prüfrolle samt Widerruf im SDK-Test umgesetzt](CREATOR_REGISTRY_MODEL_V1.md).
307. **Claim Conflict Registry:** nachvollziehbare Behandlung konkurrierender Ansprüche und Einsprüche.
   - [x] [Einsprüche zu gebundenen Slots](CREATOR_REGISTRY_MODEL_V1.md) im isolierten SDK-Test.
308. **Claim Rate Limits:** Schutz gegen automatisierte Claim-Fluten und Sybil-Angriffe.
   - [x] [Drei Claims pro Konto in zehn Höhen](SLOT_CLAIM_SPEC.md) im isolierten SDK-Test.
   - [x] [Testgrenzen pro Konto, Stapel und SDK-Block](SLOT_CLAIM_SPEC.md) geprüft. Sybil-Schutz offen.
309. **Creator Key Rotation:** Wechsel von Signaturschlüsseln mit nachvollziehbarer Historie und Recovery-Regeln.
   - [x] [Wechsel des Verwaltungskontos mit Wartefrist](CREATOR_REGISTRY_MODEL_V1.md) im isolierten SDK-Test.
310. **Slot/Project Separation:** mehrere Slots pro Creator zulassen, aber Slot-Zahl und aktive Projektzahl getrennt regeln.
   - [x] [Projekt am Ursprungsslot](CREATOR_REGISTRY_MODEL_V1.md) über isoliertes gRPC geprüft.

## 18. Proof-of-Origin & Digital Assets (311–318)

311. **Asset Provenance Graph:** versionierte Herkunftsbeziehungen statt überschreibbarer Metadaten.
   - [x] [Quellen zwischen Projektwerken](CREATOR_REGISTRY_MODEL_V1.md) als Testteilziel.
312. **Content Hash Registry:** Hashes mit Algorithmus-ID, Format, Byte-Länge und Version speichern.
   - [x] [Versionierte Inhaltsreferenz](CREATOR_REGISTRY_MODEL_V1.md) als Testteilziel.
313. **License Declaration:** Rechte-/Lizenzhinweise als deklarierte Metadaten, nicht als automatische Rechtsentscheidung.
   - [x] [Lizenzangabe pro Revision](CREATOR_REGISTRY_MODEL_V1.md) als Testteilziel.
314. **Creator Attestation:** signierte Erklärung, welche Person oder Organisation ein Asset eingereicht hat.
   - [x] [Signierte Angabe zum Einreicher](CREATOR_REGISTRY_MODEL_V1.md) als Testteilziel.
315. **AI-Assisted Disclosure:** optionale Offenlegung menschlicher Beiträge und eingesetzter KI-Werkzeuge.
   - [x] [Freiwillige Offenlegung von KI-Werkzeugen](CREATOR_REGISTRY_MODEL_V1.md) als Testteilziel.
316. **Asset Revision Chain:** nachvollziehbare Revisionen und Verweise auf Vorgängerversionen.
   - [x] [Unveränderliche Revisionsfolge](CREATOR_REGISTRY_MODEL_V1.md) als Testteilziel.
317. **Multi-Evidence Origin:** mehrere unabhängige Belege für Herkunft und Integrität bündeln.
   - [x] [Mehrere signierte Belege](CREATOR_REGISTRY_MODEL_V1.md) als Testteilziel.
318. **Off-chain Media Storage:** große Dateien extern speichern; on-chain nur Content-Hashes und verifizierbare Referenzen.
   - [x] [Externe Dateiablage mit Inhaltsprüfung](CREATOR_REGISTRY_MODEL_V1.md) als Testteilziel.

## 19. Reputation & Contribution (319–326)

319. **Contribution Receipt:** standardisierter Beleg für Code-, Dokumentations-, Infrastruktur-, Moderations- oder Relayer-Beiträge.
   - [x] [Versionierte Beitragsbelege für fünf Bereiche](CONTRIBUTION_REVIEW_V1.md) im Offline-Modell.
320. **Domain-Specific Reputation:** getrennte Reputationsdimensionen statt eines undurchsichtigen Gesamtscores.
   - [x] [Separate Zähler je Bereich](CONTRIBUTION_REVIEW_V1.md) im Offline-Modell.
321. **Evidence Review Workflow:** Einreichung, Review, Einspruch und Korrektur mit nachvollziehbarer Historie.
   - [x] [Einspruch und unabhängige Korrektur](CONTRIBUTION_REVIEW_V1.md) im Offline-Modell.
322. **Sybil Risk Signals:** Risikoindikatoren aus mehreren Quellen; keine einzelne Kennzahl entscheidet automatisch über Sanktionen.
   - [x] [Drei unverbindliche Prüfhinweise](CONTRIBUTION_REVIEW_V1.md) im Offline-Modell.
323. **Reputation Freshness:** Aktualitätsfenster für zeitabhängige Beiträge, ohne historische Leistungen zu löschen.
   - [x] [90-Tage-Fenster mit erhaltener Historie](CONTRIBUTION_REVIEW_V1.md) im Offline-Modell.
324. **Bounty Milestones:** gestufte Bounty-Freigabe nach prüfbaren Ergebnissen und unabhängiger Abnahme.
   - [x] [Gestufte Abnahme mit Testbudget](CONTRIBUTION_REVIEW_V1.md) im Offline-Modell.
325. **Contribution Transparency:** öffentlich sichtbare Bewertungsgrundlagen und Versionen der Bewertungsregeln.
   - [x] [Teilbarer HTML- und JSON-Bericht mit Regelversion](CONTRIBUTION_REVIEW_V1.md) im Offline-Modell.
326. **Consensus Separation:** Reputation und PoC dürfen Voting Power oder Validator-Auswahl nicht ohne eigenständige Sicherheits-ADR beeinflussen.
   - [x] [Getrennte Auswertung ohne Einfluss auf Konsens](CONTRIBUTION_REVIEW_V1.md) im Offline-Modell.

## 20. Recovery & Witness Network (327–334)

327. **Chunked Snapshot Manifest:** Snapshot in Chunks mit Länge, Hash und Gesamt-Commitment.
   - [x] [Geordnete Archivteile mit Länge und Hash](APP_RECOVERY_V1.md) als isoliertes Testteilziel.
328. **Independent Restore Drill:** regelmäßiger Test, dass ein unabhängiger Betreiber aus Snapshot und Genesis-Artefakten einen identischen Zustand wiederherstellt.
   - [x] [CLI-Import aus geprüfter Ersatzkopie](APP_RECOVERY_V1.md) als isoliertes Testteilziel.
329. **Checkpoint Divergence Alarm:** Vergleich mehrerer Witnesses und Alarmierung bei widersprüchlichen Checkpoints.
   - [x] [Abweichende Checkpoints mit Quelle und Höhe melden](APP_RECOVERY_V1.md) als isoliertes Testteilziel.
330. **Witness Finality Labels:** getrennte Statusangaben für submitted, included, confirmed und finalized, netzwerkspezifisch definiert.
   - [x] [Netzwerkspezifische Statusregeln im Modell](APP_RECOVERY_V1.md) als isoliertes Testteilziel.
331. **Archive Redundancy:** mehrere organisatorisch unabhängige Archivpfade mit dokumentierter Verfügbarkeit.
   - [x] [Ausfall einer lokalen Archivkopie simulieren](APP_RECOVERY_V1.md) als isoliertes Testteilziel.
332. **Recovery Incident Timeline:** signierte, append-only Dokumentation eines Recovery-Ereignisses.
   - [x] [Signierte Abschlusschronik mit verknüpften Einträgen](APP_RECOVERY_V1.md) als isoliertes Testteilziel.
333. **Chain-ID Continuity Guard:** neue Chain nach Katastrophe muss neue Chain-ID und explizite Herkunftsreferenz erhalten.
   - [x] [Neue Chain-ID mit Herkunftsreferenz](APP_RECOVERY_V1.md) als isoliertes Testteilziel.
334. **Genesis Root Preservation Test:** Recovery-/Restore-Tests beweisen, dass die ursprüngliche Genesis-Identität unverändert bleibt.
   - [x] [Ursprünglichen Genesis-Root prüfen](APP_RECOVERY_V1.md) als isoliertes Testteilziel.

## 21. Interoperability (335–342)

335. **Cross-chain Slot Reference:** Referenz bindet Ursprungs-Chain-ID, Genesis-Root, Koordinaten und Proof-Version.
   - [x] [Slot-Beleg und Herkunft](INTEROPERABILITY_V1.md) im Offline-Test.
336. **Asset Mapping Registry:** dokumentiert Ursprung, lokale Repräsentation, Dezimalpräzision und Mint-/Burn-Verantwortung.
   - [x] [Eindeutige Asset-Zuordnung](INTEROPERABILITY_V1.md) im Offline-Test.
337. **Relayer Health Monitor:** misst Verzögerung, Fehlerrate und Erreichbarkeit ohne daraus ungeprüfte Finalität abzuleiten.
   - [x] [Relayer-Messwerte](INTEROPERABILITY_V1.md) im Offline-Test.
338. **Replay Protection:** jede Cross-chain-Aktion erhält eindeutige Packet-/Proof-Referenz und Replay-Schutz.
   - [x] [Doppelte Zustellung nach Neustart](INTEROPERABILITY_V1.md) im Offline-Test.
339. **Light Client Upgrade Tests:** Upgrade- und Expiry-Verhalten vor jeder produktiven Verbindung simulieren.
   - [x] [Revisionswechsel und Fristgrenze](INTEROPERABILITY_V1.md) im Offline-Test.
340. **Bridge Threat Model:** jede Verbindung dokumentiert Vertrauensannahmen, Schlüsselrisiken, Pausenmechanismen und Wiederherstellung.
   - [x] [Pausenregel im Risikomodell](INTEROPERABILITY_V1.md) im Offline-Test.
341. **Cross-chain Proof Cache:** Off-chain Cache für bereits geprüfte Proofs, niemals Autorität über den aktuellen Konsenszustand.
   - [x] [Begrenzter Proof-Cache](INTEROPERABILITY_V1.md) im Offline-Test.
342. **Asset Supply Reconciliation:** periodischer Abgleich von Ursprungs- und Repräsentations-Supply mit Alarm bei Abweichung.
   - [x] [Exakte Deckungsprüfung](INTEROPERABILITY_V1.md) im Offline-Test.

## 22. Explorer & Data Intelligence (343–350)

343. **Verifiable Slot URL:** Permalink enthält Chain-ID, Root, Reihe und Position.
   - [x] [Slot-Link mit gebundener Identität](EXPLORER_LIVE_V1.md) lokal im Explorer.
344. **Browser-side Proof Verification:** Merkle-Proof lokal im Browser prüfen, ohne Explorer-Backend als Vertrauensanker.
   - [x] [Lokale Merkle-Prüfung](EXPLORER_LIVE_V1.md) lokal im Explorer.
- [x] [345, 346 und 350 im lokalen Explorer](EXPLORER_LIVE_V1.md) – Index aus der Restore-Probe abgeglichen, Quelle gekennzeichnet und fehlerhafte Reihenfolge mit Rücksetzen der Anzeige geprüft. Dauerüberwachung und externe Vertrauensanker bleiben offen.

345. **Indexer Reconciliation:** Indexer-Bestand regelmäßig gegen RPC, Blockhöhe und AppHash abgleichen.
   - [x] [Importierter Index gegen Header H+1](EXPLORER_LIVE_V1.md) lokal im Explorer.
346. **Data Provenance Labels:** On-chain-Fakt, Off-chain-Index, externe Attestation und unbestätigte Analyse sichtbar unterscheiden.
   - [x] [Quellenkennzeichnung im Dashboard](EXPLORER_LIVE_V1.md) lokal im Explorer.
347. **Audit Export Bundle:** maschinenlesbares Paket aus Slot-Daten, Proof, Manifest und relevanten Events.
   - [x] [JSON-Export mit lokalem Prüfereignis](EXPLORER_LIVE_V1.md) lokal im Explorer.
348. **Network Health Dashboard:** Validator-Teilnahme, Blockzeiten, Peer-Verbindungen und Checkpoint-Status getrennt anzeigen.
   - [x] [Peers, Blockzeit und Profil](EXPLORER_LIVE_V1.md) lokal im Explorer.
349. **Query Cost Controls:** Pagination, Antwortgrößenlimits und Rate Limits für große Slot-/Proof-Abfragen.
   - [x] [Paginierte Proofs und Abruflimits](EXPLORER_LIVE_V1.md) lokal im Explorer.
   - [x] Einzelabfrage mit fünf Feldern im [Creator-Test](CREATOR_REGISTRY_MODEL_V1.md). Creator-Rate-Limits offen.
350. **Explorer Integrity Monitor:** Alarm bei Root-, Manifest- oder Indexer-Abweichungen.
   - [x] [Warnungen für Root, Manifest und Index](EXPLORER_LIVE_V1.md) lokal im Explorer.

## Priorisierung

- **V1-Kern:** 295–302, soweit für Genesis, Export/Import, Root-Unveränderlichkeit und Proof-Format erforderlich.
- **Nach x/pyramid:** 303–318.
- **Nach stabiler Chain:** 327–334 und 343–350.
- **Langfristig:** 319–326 und 335–342.
- **Nicht automatisch freigegeben:** alle neuen Nachrichten, Gebühren, Sanktionen, Transfers, Scores, Bridges und Konsensänderungen.

Jede Idee wird erst nach Spezifikation, Bedrohungsmodell, Testvektoren und expliziter Freigabe implementiert.
