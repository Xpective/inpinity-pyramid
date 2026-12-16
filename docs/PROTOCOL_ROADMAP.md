# Protokoll-Roadmap und Abnahmekriterien

Diese Roadmap ist eine technische Reihenfolge, keine Zusage eines Veröffentlichungsdatums. Ein Schritt gilt erst als abgeschlossen, wenn die genannten Nachweise vorliegen.

## Gate 0 — Repository und Spezifikation

- [x] Pi/Phi-Pyramiden-Geometrie dokumentiert.
- [x] INPI-Supply- und Präzisionsziel dokumentiert.
- [x] Sicherheits- und Determinismus-Leitplanken dokumentiert.
- [ ] Alle Dokumente auf widersprüchliche Begriffe und Statusangaben prüfen.
- [ ] Protokollentscheidungen versionieren und offene Punkte als ADRs führen.

**Abnahme:** README, Master-Konzept, Konfigurations- und Pyramiden-Spezifikation widersprechen einander nicht.

## Gate 1 — Reproduzierbare lokale Chain

- [ ] Ignite-Demo-Konten und Demo-Denominationen aus dem generierten lokalen Profil entfernen.
- [ ] INPI-Genesis-Profil mit uinpi, Testkonten und Validator-Self-Delegationen definieren.
- [ ] Bond-Denom, Bank-Genesis, Staking-Genesis, Mint-Genesis und Mindestgebühren gemeinsam validieren.
- [ ] Genesis-Validierungs-Script und CI-Test hinzufügen.
- [ ] Lokale Chain initialisieren und mindestens 100 Blöcke erzeugen.
- [ ] Chain-ID, Genesis-Hash und App-Version dokumentieren.

**Abnahme:** Ein sauberer Checkout kann die lokale Chain ohne manuelle Nachkorrektur starten; falsche Denominationen werden abgelehnt.

## Gate 2 — Pyramiden-Protokoll

- [ ] Kanonische Slot-ID und Indexabbildung definieren.
- [ ] Hash-Domain, Transaktionsbytes, Reihenfolge und Kollisionen spezifizieren.
- [ ] Spiegel- und Raritätsregeln einfrieren.
- [ ] Property-/Fuzz-Tests für Geometrie, Indizes und Kollisionen ergänzen.
- [ ] x/pyramid minimal implementieren und State-Queries bereitstellen.
- [ ] Reproduzierbare Replay-Tests über zwei Nodes durchführen.

**Abnahme:** Identische Blöcke führen auf unabhängigen Nodes zum identischen App-Hash.

## Gate 3 — Native INPI-Ökonomie

- [ ] Emissionssimulation für Halving und 100-Mrd.-Cap erstellen.
- [ ] Rundungsrest-Regel und Verteilungsbuchungen festlegen.
- [ ] Supply-Zähler und Mint-Cap als Konsenszustand implementieren.
- [ ] Halving-Grenzen, Cap-Erschöpfung, Überlauf und Genesis-Allokation testen.
- [ ] Treasury-Ausgaben mit Timelock und öffentlichem Audit-Trail definieren.

**Abnahme:** Keine Mint- oder Transfersequenz kann den Supply-Cap verletzen; alle Reward-Anteile buchen exakt.

## Gate 4 — Creator und Guardian

- [ ] Ein-Projekt-Regel und Creator-Identität spezifizieren.
- [ ] Risikoindikatoren zunächst nur als Warn-/Flag-System starten.
- [ ] Einspruchs- und Review-Verfahren implementieren.
- [ ] Sanktionen an klare Governance-Regeln und Timelocks binden.
- [ ] Sybil-, Manipulations- und Datenschutzrisiken prüfen.

**Abnahme:** Keine KI-Ausgabe kann allein Vermögen einfrieren oder Konsenszustand ändern.

## Gate 5 — Recovery und Interoperabilität

- [ ] Merkle-Format, Domain-Separation und Proof-Vektoren veröffentlichen.
- [ ] Recovery-Verfahren ohne rückwirkende Umschreibung finalisierter Historie testen.
- [ ] IBC-Light-Client- und Upgrade-Risiken prüfen.
- [ ] Externe Witnesses unabhängig verifizieren.

**Abnahme:** Proofs sind reproduzierbar; externe Systeme können keine unbestätigten Zustände autorisieren.

## Gate 6 — Öffentliches Testnet und Mainnet

- [ ] Mindestens drei unabhängige Betreiber und getrennte Signier-Infrastruktur.
- [ ] Monitoring, Snapshots, Wiederherstellung und Incident-Response.
- [ ] Externes Sicherheitsreview und dokumentierte Behebung aller kritischen Findings.
- [ ] Genesis, Binaries, Source-Commit und Hashes reproduzierbar veröffentlichen.
- [ ] Governance- und Upgrade-Probe erfolgreich abschließen.

**Abnahme:** Unabhängige Betreiber können das Netzwerk anhand veröffentlichter Artefakte reproduzieren und sicher betreiben.

## Dauerhafte Qualitätsregeln

- Keine Konsensfunktion ohne Spezifikation und deterministische Tests.
- Keine Tokenomics-Aussage als implementiert kennzeichnen, bevor Code und Tests existieren.
- Keine Mainnet-Schlüssel oder echten Vermögenswerte für Entwicklungs- und Testzwecke.
- Jede Protokolländerung braucht Review, Migration und nachvollziehbare Versionshistorie.
