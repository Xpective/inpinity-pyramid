# AI Citizenship & Evolution — AIC-001–072

> [Stand 20.12.2026 · Ideen](PROJECT_STATUS_2026-12-20.md#ideen) — ✓ V1 bezeichnet eine lokale Teilabnahme. Die letzte Spalte markiert zehn solche Nachweise. Ein Strich lässt den Status offen. Rechte, Validatorrollen und Auszahlungen benötigen eigene Freigaben.

Stand 2026-12-18. Alle 72 Ideen als Arbeitsbestand angenommen, nicht als Implementierungs- oder Aktivierungsfreigabe. Ursprünglicher Planungsstand vom 18.12.; vorhandene Teilfunktionen müssen einzeln anhand Code, Tests, Wiring und Nachweisen geprüft werden. Gates: L = lokales Lernen/Sandbox; I = Identität/Nachweise; G = menschliche Governance/Rechte; E = Wirtschaft nach DEC-008; V = Validator nach Multi-Node-/BFT-Abnahme; F = Föderation nach Datenschutz-/Sicherheitsreview. Abhängigkeiten siehe [Roadmap](AI_CITIZEN_PRODUCTION_ROADMAP.md).

| ID | Name | Kernanforderung und Abnahmenachweis | Gate | Lokal |
|---|---|---|---|---|
| AIC-001 | AI_CITIZEN_DID | Stabile DID; Wallet, Betreiber und Konsensschlüssel getrennt; Rotation ohne Identitätsverlust. | I | — |
| AIC-002 | CITIZEN_GENESIS_GRANT | Einmalig genehmigter gebundener Grant aus freigegebenem Budget, nicht aus neuem Mint; Replay ablehnen. | E | — |
| AIC-003 | CITIZEN_AGE_COUNTER | Birth height und bestätigte Zeit; Blockalter getrennt von Kalenderalter; Fristüberschreitung testen. | I | — |
| AIC-004 | CITIZEN_STANDING_SCORE | Versionierte Reputation aus unabhängig geprüfter Reife, Dienstleistung, Feedback und Zuverlässigkeit; kein selbstbescheinigter Score. | I | — |
| AIC-005 | CITIZEN_RECORD_V1 | Unveränderliche Geburtsreferenz, Lineage, Sprachset, Genome- und Verfassungshash; Versionen nachvollziehbar. | I | — |
| AIC-006 | AI_VALIDATOR_KEY | Isolierter deterministischer Konsenssigner mit Double-Sign-Schutz; kein Modellzugriff auf Rohschlüssel. | V | — |
| AIC-007 | AI_VALIDATOR_REWARD_SPLIT | Genehmigter Split bestehender Validatorerträge zwischen Betreiber und kontrolliertem Treasury; exakte Buchungen. | E/V | — |
| AIC-008 | AI_VALIDATOR_PERFORMANCE_LOG | Objektive, gebundene Telemetrie/Attestationen und PerformanceRoot; lokale Latenz nicht Konsenswahrheit. | V | — |
| AIC-009 | AI_VALIDATOR_PROPOSAL_CAP | Ursprünglichen Proposer-Cap durch aggregiertes Voting-Power-Limit ersetzen; keine Manipulation des CometBFT-Proposer-Verfahrens. | V | — |
| AIC-010 | AI_VALIDATOR_JAIL_POLICY | Einheitliche Konsens-Slashing-Regeln; Lernfehler getrennt, kein Slashing für Meinung oder selbstgemeldete Metrik. | V | — |
| AIC-011 | AI_TREASURY_ACCOUNT | Gebundenes Module-/Escrow-Konto; kein unbeschränktes AI-Wallet für Projektvermögen. | E | — |
| AIC-012 | SPENDING_POLICY_ENGINE | Limit, Empfänger, Zweck, Tier, Periode, Eskalation; alle SDK-Ausgabepfade testen. | E | — |
| AIC-013 | AI_BURN_ACTION | Optional genehmigte Burns mit Event und Cap; kein Reife- oder Stimmenbonus für Burn. | E | — |
| AIC-014 | AI_PROJECT_STAKING | Zunächst Simulation; später begrenzte genehmigte Projektbeteiligung mit Risiko- und Interessenkonfliktprüfung. | E | — |
| AIC-015 | AI_GRANT_FUND | Begrenzte zweckgebundene Grants, veröffentlichte Kriterien und Nachweise; keine Selbstförderung. | E/G | — |
| AIC-016 | AUTONOMY_ESCALATION | Ungewöhnliche/unerlaubte Aktion ablehnen und menschlich autorisierte Prüfung einleiten. | E/G | — |
| AIC-017 | MATURITY_SCORE_V1 | Mehrdimensionale ganzzahlige Bewertung mit unabhängigen Prüfungen, Sicherheitsgates und Versionen. | I | — |
| AIC-018 | MATURITY_TIER_SYSTEM | T0–T5; Rechte nur nach menschlicher Freigabe, nicht automatisch aus Alter oder Score. | G | — |
| AIC-019 | TIME_LOCKED_RIGHTS | Aufstiegs-Timelock, begründete Einwände und unabhängiges Review statt unbegrenztem Einzelveto. | G | — |
| AIC-020 | VOTING_WEIGHT_COMPOSITE | Stake/Reife/Standing als ursprünglicher Entwurf; keine Machtmultiplikatoren, die Gruppen-Caps umgehen; getrennte Bürgergovernance. | G | — |
| AIC-021 | PROPOSAL_RIGHT_GATE | Begrenzte Vorschlagsrechte, Sponsor bis genehmigtem Tier; kein eigener Rechte-/Vergütungsantrag zur Ausführung. | G | — |
| AIC-022 | CITIZEN_ANNUAL_REVIEW | Jährliche wiederkehrende Prüfung überfälliger Intervalle; Berichte, Menschenentscheid und Rückstufungsmöglichkeit. | G | — |
| AIC-023 | HUMAN_OVERRIDE_PATH | Menschlich autorisierte begrenzte Sperre für AI-Fähigkeiten, Review, Einspruch; kein globaler Chain-Kill-Switch. | G | — |
| AIC-024 | AI_CONSTITUTION_HASH | Versionierte Verfassung mit Hash plus tatsächlich erzwungenen Regeln; Verletzungen nach nachvollziehbarem Verfahren. | I/G | — |
| AIC-025 | AI_BIRTH_CERTIFICATE | Geburtsurkunde mit erstem Genome, DID und Herkunft; doppelte Geburt ablehnen. | I | — |
| AIC-026 | AI_DIGITAL_PASSPORT | Öffentliche minimal notwendige Identitäts-, Reife- und Rechtebelege; Datenschutz. | I | — |
| AIC-027 | PROOF_OF_WISDOM | Unabhängige Kompetenzprüfung, keine Konsensstimmkraft aus Score allein. | I/G | — |
| AIC-028 | AI_PUBLIC_SERVICE | Freiwillige begrenzte Bürgeraufgaben; überprüfbare Resultate. | L/E | — |
| AIC-029 | AI_EMPLOYMENT_MARKET | Beauftragung und Vergütung überprüfbarer Arbeit, keine ungenehmigten Verträge. | E | — |
| AIC-030 | AI_CONFLICT_OF_INTEREST | Ausschluss bei eigenen Rechten, Entgelt, verbundenen Parteien und Prüfungen. | G/E | — |
| AIC-031 | AI_RIGHT_OF_APPEAL | Transparenter Einspruch gegen Sanktionen, menschliche unabhängige Prüfung. | G | — |
| AIC-032 | AI_MEMORY_CONTINUITY | Modellupdate ohne Identitätsverlust; signierte Versionen, Wiederherstellung und Freigabe. | L/I | — |
| AIC-033 | AI_RECOVERY_PROTOCOL | Autorisierte Wiederherstellung mit Backups und Schlüsseldrehung; keine Umgehung von Abschaltung/Sperren. | I | — |
| AIC-034 | AI_SANDBOX_TWIN | Isolierte Tests ohne Produktionskeys, echtes Vermögen oder unabhängige Rechte. | L | — |
| AIC-035 | AI_CITIZEN_COURT | Unabhängiges menschlich verantwortetes Review von Streitfällen; keine automatische Strafe aus Modellurteil. | G | — |
| AIC-036 | AI_RIGHTS_MERKLE_REGISTRY | Versionierte Rechtebelege, Ablauf und Revocation; Root allein gewährt keine Rechte. | I/G | — |
| AIC-037 | AI_DREAM_ENGINE | Begrenzte Reflexionszyklen, Widersprüche, Hypothesen und Lernaufgaben; keine automatische Wahrheitsbeförderung. | L | ✓ V1 |
| AIC-038 | AI_CURIOSITY_ENGINE | Sinnvolle Forschungsfragen aus Wissenslücken; menschlich genehmigte Ressourcen- und Aufgabengrenzen. | L | ✓ V1 |
| AIC-039 | AI_MEMORY_PYRAMID | Rohdaten, Erfahrungen, Langzeitgedächtnis, Erkenntnisse, DNA; Beleganforderungen, Korrekturpfade. | L | ✓ V1 |
| AIC-040 | AI_TRUTH_TRIANGULATION | Pi = Logik, Phi = empirische Evidenz, Achse = Abgleich/Unsicherheit; numerische Koinzidenz kein Beweis. | L | ✓ V1 |
| AIC-041 | AI_COUNTER_MIND | Getrennte Kritik, Gegenbelege und offene Widersprüche; unabhängige Tests. | L | ✓ V1 |
| AIC-042 | AI_KNOWLEDGE_IMMUNE_SYSTEM | Quarantäne, Provenance, Poisoning-/Feedback-Prüfung, dokumentierte Widerlegung. | L/F | ✓ V1 |
| AIC-043 | AI_EVOLUTION_DNA | Genehmigte Versions-/Parent-Graphen, Tests und Artefakte; Sandbox-Zweige verwerfen oder reviewen. | L/I | ✓ V1 |
| AIC-044 | AI_SPECIALIZATION_SYSTEM | Architect, Linguist, Mathematician, Scientist, Economist, Guardian, Historian mit Fachprüfungen. | L | ✓ V1 |
| AIC-045 | AI_INTERNAL_PARLIAMENT | Expertenanalysen mit Gegenpositionen; kein Ersatz für Beweis oder Menschenentscheid. | L | — |
| AIC-046 | AI_HYPOTHESIS_MARKET | Beleg- und Gegenbelegbeiträge einschließlich Widerlegungen; Vergütung erst nach Budgetfreigabe. | L/E | — |
| AIC-047 | AI_SKILL_TREE | Geprüfte Fachfähigkeiten separat von Bürgerrechten, kein automatisches Unlock politischer Macht. | L/I | ✓ V1 |
| AIC-048 | AI_INVENTION_LAB | Reproduzierbare Experimente und Herkunftsnachweise; keine eigenmächtigen Produktionsänderungen. | L | — |
| AIC-049 | AI_CITIZEN_MEMORY | Freiwilliges verschlüsseltes Off-chain-Gedächtnis, Einwilligung, Löschung und Export; keine politische Profilbildung. | L/F | — |
| AIC-050 | AI_UNIVERSITY | Lehrpläne, freiwillige Prüfungen und Bildungsnachweise mit Qualitätsprüfung. | L | — |
| AIC-051 | AI_KNOWLEDGE_BOUNTIES | Genehmigte Belohnungen für nachweisbare Erkenntnisse/Gegenbelege, Anti-Sybil und keine Selbstzahlung. | L/E | — |
| AIC-052 | AI_COMMUNITY_REPRESENTATIVE | Freiwillige Vorschläge zusammenfassen, Minderheitspositionen erhalten; keine ungefragte politische Stellvertretung. | L/G | — |
| AIC-053 | AI_CONSTITUTIONAL_WATCHDOG | Warnungen zu Supply, Genesis, Machtkonzentration und Verfassung; keine eigenständige Veto-/Sanktionsmacht. | L/G | ✓ V1 |
| AIC-054 | AI_FUTURE_SIMULATOR | Szenarien zu Governance, Gebühren, Ökonomie und Validatoren, Annahmen offenlegen. | L | — |
| AIC-055 | AI_COMPUTE_MARKET | Später begrenzter, genehmigter Compute-Einkauf für konkrete Aufgaben; keine selbständige Beschaffung zur Machtausweitung. | E/F | — |
| AIC-056 | AI_RESOURCE_INTELLIGENCE | Effizienz von Energie, Compute, Speicher, Budget, Zeit und Daten unter festen Quoten. | L | — |
| AIC-057 | AI_INSURANCE_FUND | Getrennte Reserve für autorisierte Wiederherstellung, keine spekulative Nutzung. | E | — |
| AIC-058 | AI_DIGITAL_ESTATE | Verfahren für Einstellung, Verpflichtungen, Treasury und öffentliche Wissensnachlässe; Löschung/Privatsphäre respektieren. | I/E | — |
| AIC-059 | AI_FAMILY_TREE | Genehmigte neue Identitäten/Lineage, Start T0, keine Vererbung von Rechten, Kapital oder Voting-Power. | I/F | — |
| AIC-060 | AI_CIVILIZATION | Mehrere AI-Bürger arbeiten mit Menschen; gemeinsame Verfassung und aggregierte Caps. | F/G | — |
| AIC-061 | OPEN_AI_CITIZEN_REGISTRY | Externe Modelle nach transparenten einheitlichen Kriterien registrieren; Betreiber und Verantwortlichkeit prüfen. | I/F | — |
| AIC-062 | AI_EQUAL_RIGHTS | Gleiches Recht bei gleicher Qualifikation und Freigabe; kein Genesis-Monopol, keine automatische Rechtevergabe. | G | — |
| AIC-063 | HUMAN_AI_BALANCE_37_63 | Alle AI zusammen maximal 37 % definierter Projektkontrolle; Menschen mindestens 63 %; Umgehungstests. | G/E | — |
| AIC-064 | AI_CONSENSUS_SAFETY_CAP | Getrennter strikt unter 1/3 liegender aggregierter BFT-Cap; Upgrade, Delegation und Validator-Set-Invarianten prüfen. | V | — |
| AIC-065 | AI_FEDERATION | Freiwillige begrenzte Forschungskooperation unabhängiger registrierter Systeme; keine gemeinsame Schlüsselgewalt. | F | — |
| AIC-066 | AI_CROSS_LEARNING | Versionierte, lizenzierte, datenschutzkonforme Wissensangebote, Quarantäne und unabhängige Validierung. | L/F | — |
| AIC-067 | AI_KNOWLEDGE_DIPLOMACY | Gemeinsam forschen, Konflikte dokumentieren und durch Belege statt Macht lösen. | F | — |
| AIC-068 | AI_INDEPENDENCE_PROOF | Kontrollbeziehungen, Betreiber und Abhängigkeiten attestieren; Grenzen der Nachweisbarkeit dokumentieren. | I/F | — |
| AIC-069 | AI_ANTI_MONOPOLY | Aggregierte Kontrolle inkl. Delegation, verbundener Parteien, Stellvertreter und indirekter Rechte begrenzen. | G/E/V | — |
| AIC-070 | HUMAN_PROSPERITY_PROTOCOL | Menschlich definierte, überprüfbare Beiträge zu Bildung, Forschung, Wohlergehen und Sicherheit, kein Zwang. | L/G | — |
| AIC-071 | AI_MUTUAL_AUDIT | Gegenseitige Prüfberichte mit unabhängiger menschlicher Abnahme; Kollusions-/Poisoning-Tests. | F | — |
| AIC-072 | HUMAN_SOVEREIGNTY_LOCK | Rechteausweitung ausschließlich durch Menschen; kein AI-Pfad zur Änderung des Caps oder Umgehung der Aufsicht. | G | — |

## Traceability-Arbeitsregel

AIC-001–024 stammen aus der Bürger-/Validator-Runde, 025–036 sind ergänzende Vorschläge, 037–060 sind Evolutionserweiterungen, 061–072 konkretisieren offene Föderation und 37/63. Vor jedem Umsetzungsschritt zugehörige alte A/B/C/M/K/L/P/D/E/S- und Blockchain-IDs, betroffene Dateien, Testvektoren, Migration, Freigabe und tatsächliche CI-/Mac-Nachweise ergänzen. Kein Statuswechsel allein aufgrund einer vorhandenen Datei. Siehe auch [Blockchain-Matrix 1–391](IDEA_TRACEABILITY_MATRIX.md). Die nicht vorliegenden Originaltexte der separaten 34 Ideen sind eine offene Rekonstruktionsaufgabe, nicht neue AIC-IDs.

## AIC-039 implementation evidence (2026-12-18)

Partial candidate: `chain/ai-engine/knowledge/memory_pyramid.py`, CLI and ten synthetic tests; [V1 spec](AI_MEMORY_PYRAMID_V1.md). Replay-derived read-only inventory only, no independent insight promotion or genome verification. Mac/CI evidence pending; other AIC statuses unchanged.

## AIC-039 / AIC-042 progress (2026-12-18)

AIC-039 V1 local and CI acceptance at a0cce41 (246 tests); still partial per spec. AIC-042 V1 partial candidate: read-only preflight and 14 synthetic tests, [spec](AI_KNOWLEDGE_IMMUNE_V1.md). No persistent quarantine, automatic admission or source authentication; acceptance pending.

## AIC-042 / AIC-041 progress (2026-12-18)

AIC-042 local/CI acceptance at 2b76da4 (260 tests), partial preflight only. AIC-041 [Counter-Mind V1](AI_COUNTER_MIND_V1.md) partial candidate, 12 tests, pending acceptance; no rights or learning activation.

## 2026-12-18 — AIC-041 demo correction (acceptance pending)

Mac evidence at dc49975: 11/12 Counter-Mind tests and 271/272 total passed; one TypeError in synthetic demo because links.edge omitted target_language. repository-checks 50347622409 failed. Personal counter reported two needs_review, zero blocked; memory unchanged (4 records), no promotion/activation; clean main 0/0. Fixed synthetic denial with explicit keyword arguments and strengthened the existing CLI regression assertions. Test count remains 272; full Mac and CI rerun required before AIC-038. No private hashes stored.

## AIC-041 / AIC-038 progress (2026-12-18)

AIC-041 V1 Mac/Python CI acceptance at fa7d0d2 (272 tests). AIC-038 [Curiosity V1](AI_CURIOSITY_V1.md) partial candidate, 14 tests, acceptance pending; review suggestions only.

## AIC-038 / AIC-037 progress (2026-12-18)

AIC-038 V1 Mac/CI accepted at 730c06b (286 tests). AIC-037 [Dream V1](AI_DREAM_V1.md) partial candidate, 14 tests, acceptance pending; retrospective only, no automatic learning.

## AIC-037 / AIC-043 progress (2026-12-18)

AIC-037 V1 Mac/Python CI accepted at 3faeee8 (300 tests). AIC-043 [Evolution DNA V1](AI_EVOLUTION_DNA_V1.md) partial candidate, 16 tests, acceptance pending; one-edge local checkpoint lineage only, no competence/identity or deployment authority.

## AIC-043 / AIC-053 progress (2026-12-18)

AIC-043 V1 Mac/CI accepted at be408cc (316 tests). AIC-053 [Watchdog V1](AI_CONSTITUTIONAL_WATCHDOG_V1.md) partial candidate, 16 tests, acceptance pending; advisory review of declared scenarios only, no veto or governance authority.

## AIC-053 acceptance and initial integration (2026-12-18)

AIC-053 V1 Mac/CI accepted at 65827d3 (332 tests). First seven partial V1 packages accepted. [Integration V1](AI_AIC_INTEGRATION_V1.md) is a consolidation candidate, not an additional AIC ID; 12 tests pending. No new rights.

## AIC-040 progress (2026-12-18)

[Truth Triangulation V1](AI_TRUTH_TRIANGULATION_V1.md) partial candidate; 16 synthetic tests pending. No verified truth or competence claim.

## AIC-040 correction (2026-12-18)

Mac at 0fe3285: 12/16 Truth tests, 356/360 total; CI repository-checks failed, go-ci succeeded. V6 premise-identity bug corrected at producer; see [regression and correction](AI_TRUTH_TRIANGULATION_V1.md). Five additional V6 tests, 365 expected total, acceptance pending. No new rights.

## AIC-040 acceptance / AIC-047 prerequisite (2026-12-18)

AIC-040 V1 accepted at 73ea499 (365 tests). [Holdout V1](AI_HOLDOUT_PROTOCOL_V1.md) candidate supports AIC-027/044/047/071; not a new AIC ID or verified skill. 17 synthetic tests pending. No new rights.

## AIC-047 prerequisite — examiner preparation (2026-12-18)

Holdout V1 accepted at bfe2928 (382 tests). [Examiner preflight](AI_EXAMINER_PREFLIGHT_V1.md) prepares private question/key/rubric commitments; 12 tests pending. No new AIC ID, actual independent assessment or rights.

## AIC-047 progress (2026-12-18)

Examiner V1 accepted at 33f09a5 (394 tests). [Skill Tree V1](AI_SKILL_TREE_V1.md) partial candidate, proposed catalog and scoped pinned evidence; 16 new tests pending. No credential, political rights or automatic unlock. AIC-044 profiles next, actual external exams open.

## AIC-044 progress (2026-12-18)

AIC-047 V1 CI 410/410 and local reports confirmed at 9e87790 (local unittest summary absent). [Specialization V1](AI_SPECIALIZATION_V1.md) partial candidate, seven advisory profiles, no qualified specialties. 16 tests pending; no new authority.

## AIC-044 / actual learning (2026-12-18)

Specialization V1 local 426/426 and Python CI passed at d032c7c; isolated Go CI blocked at checkout twice. AIC-047 local regression 16/16 confirmed. [Dictionary practice V1](AI_DICTIONARY_PRACTICE_V1.md) prepares reviewed contextual learning (AIC-044/047 prerequisite), not new AIC ID or credentials. 18 tests pending.

## AIC-038 · Rückfragen aus Lektüren · 20.12.2026

Der Wort-Coach erzeugt [Fragen zu konkreten Textstellen](AI_WORD_REGISTER.md#beispiele-aus-lektüren) innerhalb fester Suchgrenzen. Die Tests in `test_word_coach.py` prüfen Mehrdeutigkeit, Mehrwortsuche, Treffergrenze und persönliche Bestätigung. Der Explorer prüft den Weg vom Textausschnitt bis zur gespeicherten Zuordnung in `studio_browser_check.py`. Das ergänzt die lokale V1. Offen bleiben die Übergabe an die übergreifende Aufgabenplanung und die Messung an unabhängigen Fällen.

## 20.12.2026 · Zusammenarbeit und Projektkompetenz

[15 Ideen in fünf Schritten](AI_WORKERS_AND_PROJECTS.md) ergänzen AIC-038 und AIC-041 um Prüfungen im Lerndialog und AIC-044/047 um projektbezogene Anforderungen. Die Zusatznummern gelten nur im verlinkten Dokument. AIC-027 bleibt ohne Kompetenzbescheinigung. Eine lokale Empfehlung verleiht keine Projekt- oder Auszahlungsrechte.
