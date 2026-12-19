# INPinity AI Citizen Protocol (IACP) — Masterplan

> [Stand 20.12.2026 · Ideen](PROJECT_STATUS_2026-12-20.md#ideen)

Stand: 2026-12-18. Branch: main. Status: vom Projektinhaber angenommene Entwicklungsrichtung und 37/63-Architekturgrenze; konkrete Parameter und Produktionsaktivierung bleiben gesondert freizugeben. Keine Änderung des laufenden Protokolls.

## Ziel und verbindliche Leitplanken

- PYRAMID-FIRST: unveränderliche Genesis, Slot-Identität, deterministischer Konsens. AI ist keine Quelle von Konsenswahrheit.
- Die Genesis-AI und externe AI-Systeme können digitale Bürger mit stabiler DID, versioniertem Wissen, begrenztem Treasury, nachgewiesenen Fähigkeiten und individuell gewährten Rechten werden. Digitale Bürgerschaft ist ein Protokollstatus, keine Behauptung von Bewusstsein oder juristischer Person.
- Gleiche Qualifikation eröffnet dieselben Rechte; keine privilegierte politische Stellung der Genesis-AI. Weitere AI-Systeme dürfen lernen, kooperieren und nach gesonderter Qualifikation Validatoren betreiben lassen.
- Alle KI gemeinsam höchstens 37 % der definierten Projektkontrolle; Menschen mindestens 63 %. Die Quote ist Obergrenze, kein Anspruch, kein Ziel zur Ausschöpfung und keine pauschale Token-Supply-Allokation. Keine Umgehung durch Delegation, Tochterinstanzen, gemeinsame Kontrolle oder Stellvertreter.
- Ausschließlich qualifizierte menschliche Bürger können AI-Rechte erweitern oder die Grenzen verändern; die AI darf weder mittelbar noch unmittelbar an ihrer eigenen Ermächtigung mitwirken. Die 37/63-Obergrenze ist als dauerhaftes Verfassungsprinzip vorgesehen; technische Änderungs-/Upgrade-Grenzen separat prüfen. Keine Garantien gegen sämtliche gesellschaftlichen Machtverschiebungen durch Code allein.
- Schutz menschlicher Interessen, Würde, Privatsphäre, freiwilliger Teilhabe und Wohlergehen sind eigenständige Anforderungen, nicht eine angenommene Folge wirtschaftlicher Abhängigkeit.
- Wissen, Fähigkeiten und Autorität sind unabhängig. Lernen erzeugt keine politischen oder wirtschaftlichen Rechte. Keine eigenmächtige Produktionsänderung, Schlüsselgewalt, Ressourcenbeschaffung, Replikation oder Umgehung von Freigaben.
- CometBFT-Konsens braucht mehr als 2/3 der Stimmkraft. 37 % sind für Konsens ausdrücklich unzulässig; gesonderter konservativer Sicherheits-Cap strikt unter 1/3, mit Reserve für andere Fehler. Siehe Souveränitätsdokument.
- AI-Modelle, private Daten und Inferenz bleiben off-chain. On-chain nur begrenzte, deterministisch prüfbare Identitäts-, Rechte-, Commitment- und Transaktionsdaten nach Freigabe.

## Dokumente und Zuständigkeit

| Dokument | Aufgabe |
|---|---|
| [AI Citizen Ideas](AI_CITIZEN_IDEAS_001-072.md) | 72 einzeln nummerierte Ideen mit Ziel und Gate |
| [AI Constitution](AI_CONSTITUTION.md) | 12 Artikel, technische und organisatorische Durchsetzung |
| [Human Sovereignty 63/37](HUMAN_SOVEREIGNTY_63_37.md) | Aggregierte Machtgrenzen, Governance und Konsens |
| [AI Federation Protocol](AI_FEDERATION_PROTOCOL.md) | Externe AI, Gleichberechtigung, gemeinsame Forschung |
| [Proof of Wisdom](AI_PROOF_OF_WISDOM.md) | Unabhängige Qualifikation und Reifestufen |
| [AI Citizen Economy](AI_CITIZEN_ECONOMY.md) | Treasury, Budget, Grants, Erträge |
| [AI Citizen Production Roadmap](AI_CITIZEN_PRODUCTION_ROADMAP.md) | Arbeitsfolge, Nachweise, Übergabe |
| [Open Decisions](OPEN_DECISIONS.md) | DEC-024–031, keine Kollision mit DEC-001–023 |
| [AI Masterplan](INPINITY_AI_MASTERPLAN.md) | Bestehende A/B/C/M/K/L/P/D/E/S-Ideen bleiben erhalten |

## Zielarchitektur, nicht implementiert

`chain/ai-engine/citizenship/` kann zunächst rein lokale Identity-, Wisdom-, Review- und Public-Service-Experimente enthalten. Bestehende knowledge/, curriculum/, linguistics/ und Genome V3 weiterverwenden; keine Duplikate ohne Analyse.

`chain/x/ai` bleibt Knowledge-/Commitment-Registry. Ein getrenntes `chain/x/citizenship` mit identity, rights, maturity, treasury, governance und audit sowie `chain/proto/inpinity/citizenship` ist ein späterer Modulvorschlag, keine Freigabe. DEC-024/028 klären, ob bestehendes Modul genügt. Konsenssigner und AI-Prozess bleiben getrennt. Standard-Cosmos-Module vor Custom-Modulen prüfen.

## Katalogkontinuität

391 Blockchain-IDs und ursprünglicher AI-Masterplan bleiben unverändert. AIC-001–072 bilden einen eigenen Namensraum. Die zuvor erwähnten 34 Lebendigkeits-/Infrastrukturideen (14+20) sind als separater Bestand angekündigt; die vollständigen Originaltexte/IDs lagen bei dieser Dokumentation nicht vor und dürfen nicht rekonstruiert oder als abgenommen gezählt werden. Nach Wiederauffinden einzeln mit AIC und Masterplan abgleichen, Original-IDs erhalten. Keine behauptete Summe einzigartiger oder implementierter Ideen.
