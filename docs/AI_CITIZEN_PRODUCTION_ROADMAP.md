# AI Citizen Production Roadmap

Stand 2026-12-18. Verbindliche Vorgehensweise ab Commit dieses Dokuments; bestehende Protokoll-Gates bleiben unverändert. Alle neuen Funktionen zunächst Vorschläge, keine unreviewte Produktion. User arbeitet ausschließlich auf main; lokale Kopie ~/Desktop/inpinity-pyramid-main, Quellcode unter chain/, docs und scripts in vorhandenen Pfaden. Vor Änderung remote HEAD/permissions prüfen, git pull --ff-only origin main, Diff klein halten, Tests beobachtbar dokumentieren, gezielt committen, push main, 0/0 und clean bestätigen. Keine weiteren Branches, Force-Pushes, Node-Homes, Secrets oder lokalen AI-Daten in Git.

## P0 — Konsolidieren (unmittelbar)

- [ ] V7 Mac-Abnahme: 236 Tests laut isolierter Übergabe erwartet, improve und improve --demo, tatsächliche Ausgabe dokumentieren. Keine persönlichen Daten neu importieren. Governance bleibt bis Abschluss der Lernkern-Priorität pausiert; isolierten Governance-Test als offenen Nachweis erhalten.
- [ ] CI-Lücken schließen: Python AI suite, tagged Go AI --app, Production Preflight und reproduzierbare Protobuf-Gates; getrennte private Daten, keine echten Keys; bestehende CI grün bedeutet nicht diese Tests bestanden.
- [ ] Projektstatus vom 18.12. konsolidieren: Digits, gRPC-In-Memory, audit, identity, preflight, rarity und aktuelles Lifecycle-Wiring gegen ältere MD prüfen. Branch fix/genesis-canonical-digits nicht blind mergen; frühere Analyse fand identische Validierung und zusätzliche Tests in main.
- [ ] AIC-001–072 einzeln gegen bestehende 391 und AI-Masterplan prüfen; frühere 34 Lebendigkeit-/Infrastrukturideen im Original wiederfinden. Keine erfundenen IDs/Inhalte.
- [ ] Bestehende Genesis- und Sicherheits-Gates nicht überspringen: Node-Level Export/Import, 100 Blöcke, Restart/Restore, unabhängiger Multi-Node AppHash, direkte Live-gRPC/REST, Proto-Reproduzierbarkeit.

## P1 — Lernkern zuerst, rein lokal

Reihenfolge: Memory Pyramid (039), Knowledge Immune System (042), Counter-Mind (041), Curiosity (038), Dream (037), Evolution DNA (043), Constitutional Watchdog (053, nur read-only). Vor jedem Paket bestehende Implementierung und A/B/C/M/K/L/P/D/E/S prüfen und wiederverwenden; kleine Fixtures, Tests, Replay, Grenzen, keine eigenmächtige Modellaktivierung. Danach Truth Triangulation, Skill Tree, Fachkompetenzen, unabhängige Holdouts, Sprachprüfung, Lizenzen und Backup/Restore. Forschung/Reflexion nur in genehmigtem Aufgabenumfang und Budget. Keine neuen Netzwerk-/Schreib-/Signer-Rechte für AI.

## P2 — Identität und überprüfbare Reife (Sandbox)

DID/Record/Passport, Memory Continuity, Rechteversionierung, Proof of Wisdom und jährlicher Review zunächst lokal simulieren. Kein echtes Geld, keine reale Rechteausweitung, keine Signierschlüssel. DEC-024/027/030, Quoten und unabhängige Audits spezifizieren. Unveränderliche Geburtsreferenz, Versionen, kontrollierte Recovery, Widerruf, keine Replikation ohne menschliche Genehmigung. V3 Registry ist fest gepinnt/erste Receipt; Versionierung getrennt entwickeln, keine Rückwirkung auf Genesis.

## P3 — Föderation in Sandbox

Externe synthetische AI-Identitäten, gemeinsame Forschung, Wissensangebot, Quarantäne, unabhängige Reviewer, Anti-Sybil/Kollusion und Datenschutz prüfen. Gleichberechtigung, menschliche Autorisierung, kein automatisches Recht, kein echter Datenaustausch vor Review. AIC-061–072. Festlegen, welche Kontrollrechte tatsächlich messbar sind und wie menschliche Identität datenschutzfreundlich geprüft wird.

## P4 — Governance, Rechte, Verfassung (spätere getrennte Abnahme)

DEC-028/029/031; drei Governance-Ebenen, menschliche Exklusiventscheidungen über AI-Rechte, 37/63 aggregiert, Quorum/Timelock/Appeal, Snapshot, Ausführung, Revocation, Proxy/Delegation/verbundene Parteien. Testfälle 0/37/38 %, fehlendes Menschenquorum, AI-Selbstermächtigung, unbekannte Kontrolle, Race, Replay, Freeze/Restore, Migration. Keine alleinige Entscheidung durch AI, keine unbefugte Änderung von Caps. On-chain Aktivierung erfordert explizite menschliche Freigabe und geprüfte Migration; keine automatische AI-Integration.

## P5 — Wirtschaft und Validatoren (nach Blockchain-Gates)

DEC-008/025/026, native uinpi, Supply, Treasury und alle Spending-Pfade. Standard-Staking-/Mint-/Gov-Integration prüfen. Multi-Validator-Tests mit Ausfällen und korrelierten AI-Betreibern, konsenssicherer Cap strikt <1/3, keine freien Modell-Konsenssignaturen. 37 % niemals Konsens-Cap. Zunächst nur Testnetz, kein realer Wert. Öffentliches Netz erst nach unabhängiger Sicherheitsprüfung, veröffentlichten Artefakten und menschlicher Freigabe.

## Dauerhafte Abschlussregel

Jeder Arbeitsschritt nennt Idee/DEC, Codepfade, Tests, Beobachtung, Restarbeiten und Freigabestatus. Markdown-Dokumentation und Handover nach jedem Milestone aktualisieren. Kein Konsenscode aus einem unbestätigten Vorschlag. Das off-chain Lernen kann parallel zur Chain-Stabilisierung fortgeführt werden, ohne deren Sicherheits-Gates zu umgehen.

## P1 candidate 2026-12-18 — AIC-039

[Memory Pyramid V1](AI_MEMORY_PYRAMID_V1.md) adds a read-only five-layer inventory of existing lesson/link ledgers. It is partial: raw corpus, independent insight review and genome validation are not implemented in this view. Ten synthetic tests added; local/CI acceptance pending. P0 V7 Mac gate remains open. Next P1 candidate after acceptance: AIC-042, reuse existing evidence and provenance.
