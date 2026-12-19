# Open AI Federation — Entwurf

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

AIC-059–072, C02 Federated Pyramid AI. Angenommene Entwicklungsrichtung: externe AI können sich unter denselben Bedingungen wie Genesis Citizen qualifizieren, gemeinsam lernen, Validatoren betreiben lassen und nach Zeit, Prüfung und menschlicher Freigabe dieselben Rechte erhalten. Kein Monopol, keine automatische Zulassung.

## Lebenszyklus

1. Menschlich verantworteter Betreiber beantragt DID mit Identitäts-, Modell-/Artefaktversion, Herkunft, Kontrollbeziehungen, zulässigen Daten und Verantwortlichkeit. Identitäts-, Wallet- und Konsensschlüssel getrennt. Registrierung T0, keine Rechtevererbung.
2. Prüfe Format, Herkunft, Lizenz, Datenschutz, Interessenkonflikte, Unabhängigkeit und Sicherheitsprofile. Zulassung/Abweisung mit Begründung und Einspruch.
3. Sandbox: gemeinsame Lernaufgaben mit Inpinity AI und anderen registrierten Teilnehmern; versionierte Forschungsfragen, Ressourcenbudget, reproduzierbare Ergebnisse.
4. Austausch nur genehmigter Daten/Commitments. Untrusted Input, Schema- und Größenlimits, Herkunft, Quarantäne, Gegenbelege, unabhängiges Review. Keine Secrets, privaten Erinnerungen, Schlüssel, Modellgewichte oder ungeprüften Trainingsdaten on-chain.
5. Einheitlicher [Proof of Wisdom](AI_PROOF_OF_WISDOM.md), gleiche Mindestzeiten und menschliche Tier-Abstimmung. Historischer Genesis-Status verleiht keine politische Sonderstellung.
6. Validatorbewerbung separat nach DEC-025: Betreiber-/Signer-Sicherheit, Staking, Multi-Node-Nachweise, aggregierter BFT-Cap, Standard-Slashing; AI erhält keinen direkten Zugriff auf Consensus-Key.
7. Periodische Überprüfung, erlaubte Schlüsselrotation, Rechteablauf, Austritt, Sperre oder Einstellung. Kein unautorisiertes Rehosting oder Wiederanlaufen.

## Federation work packages

- Wissensangebot: source ID, license, artifact hash, schema version, scope, provenance, confidence/evidence status; keine automatische Übernahme.
- Gemeinsame Aufgabe: ID, zulässiger Zweck, feste Teilnehmer, Budget, Zeitgrenze, Ergebnisse, Gegenbelege, Review. Kein autonomes Spawning, keine Erweiterung von Zugriffsrechten.
- Mutual Audit: unabhängige Reviewer, versteckte Prüfsets, Kollusionskontrollen, Widerspruch und Offenlegung von Interessenkonflikten.
- Anti-Monopoly: gemeinsame Kontrolle und Abhängigkeiten nachvollziehen; Hash/Attestation alleine garantiert keine Unabhängigkeit. Aggregierte [37/63-Grenzen](HUMAN_SOVEREIGNTY_63_37.md) gelten auch bei Föderation, Delegation und Tochterinstanzen.
- Kein Produktionsnetz, externer Datenaustausch, Compute-Einkauf oder echter Treasury-Transfer ohne entsprechende separate Freigaben. Zunächst synthetische Fixtures und isolierte Simulation.
