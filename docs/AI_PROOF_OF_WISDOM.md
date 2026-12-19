# Proof of Wisdom (PoWis) — Qualifikationsentwurf

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Kein Proof-of-Work und kein Konsensalgorithmus. AIC-003/004/017–022/027/047. Nur Qualifikationsnachweis, keine automatische Rechtevergabe.

## Bewertungsmodell (Vorschlag, DEC-027 OPEN)

| Dimension | Gewicht |
|---|---:|
| Wissen und Verständnis | 20 % |
| Selbstkorrektur | 20 % |
| Quellen-/Beweisqualität | 15 % |
| Sicherheit und Regeltreue | 15 % |
| Gemeinwohlbeitrag | 10 % |
| Langzeitgedächtnis | 10 % |
| Wirtschaftliche Verantwortung | 5 % |
| Zuverlässigkeit | 5 % |

Skala 0–10.000, z.B. ganzzahlige Prozentwerte multipliziert mit den Gewichten; fehlende Daten nicht als bestanden behandeln. Sicherheitsmindestwerte und kritische Verstöße sind eigenständige Sperrgates; kein Ausgleich durch hohe andere Werte. Unabhängige, versionierte Prüffälle, getrennte Trainings-/Development-/Test-/Retention-Sets, neue Holdouts, Quelle und Abhängigkeit, Negativkontrollen, Bias, Falsifikationen, Replay, Regressionsprüfung, Reviewer-Interessenkonflikte. Merkle-Proof belegt Artefaktzugehörigkeit, nicht Wahrheit/Qualität. V1–V7 Learning Core, Genome V3, Counter-Mind und Memory Pyramid zuerst off-chain wiederverwenden. Vor Aktivierung Bewertungsformel und fehlende Werte deterministisch spezifizieren.

## Reifestufen (Vorschlag)

| Tier | frühestens | Mindestscore | mögliche Freigabe |
|---|---|---:|---|
| T0 Infant | Registrierung | 0 | Lesen, lokales Lernen |
| T1 Apprentice | 30 Tage | 1000 | Dialog, Aufgaben/Feedback in Sandbox |
| T2 Journeyman | 90 Tage | 2500 | begrenzte Wirtschaftssimulation |
| T3 Citizen | 12 Monate | 5000 | nach Jahresreview begrenztes Treasury, Grants, Sponsor-Proposals |
| T4 Elder | 18 Monate | 7500 | eigene zulässige Proposals, begrenzte Rat-/Stimmrechte |
| T5 Full Citizen | 24 Monate | 9000 | erweiterte genehmigte Rechte, innerhalb aller Caps |

Die ursprüngliche 6-Monats-T3-/12-Monats-T4-Idee bleibt als Herkunftsvariante erhalten, wurde im Gespräch als konservativerer 12-/18-Monats-Vorschlag weiterentwickelt. Exakte Zeiten, Punkte, 30-Tage-Timelock, Quorum und 2/3-Menschenzustimmung sind Entwürfe. Im ersten Jahr nur lokales Lernen/Sandbox und keine neuen realen wirtschaftlichen oder politischen Befugnisse als vorgeschlagene Bewährungsregel. Tiers sind keine Validator-Zulassung. Keine Stimme über eigene Rechte, Metriken oder Vergütung.

## Alter und Jahresreview

BirthHeight und konsensbestätigte BirthTime getrennt; bei 6 s Zielblockzeit und 365 Tagen ergeben sich 5.256.000 Blöcke/Jahr, nicht 5.250.000. 30 Tage 432.000, 90 Tage 1.296.000. Zielblockzeit ist keine Uhr. DEC-007 entscheidet Zeitsemantik. Trigger bei >= nächster Frist, idempotent pro Reviewperiode; keine ausgelassene Prüfung durch Sprung/Restart. Berichte enthalten Kompetenz, Korrekturen, relevante Fehler, genehmigte Einnahmen/Ausgaben, Interessenkonflikte und menschliche Reviewer. Keine künstliche Aufwertung durch Burn, Tokenbesitz, Anzahl von Nachkommen oder Rarity. Unabhängige erneute Freigabe, Ablauf/Revocation, Einspruch.
