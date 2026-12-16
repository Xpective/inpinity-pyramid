# Protokoll-Roadmap und Abnahmekriterien

Diese Roadmap ist eine technische Reihenfolge, keine Zusage eines Veröffentlichungsdatums. Ein Schritt gilt erst als abgeschlossen, wenn die genannten Nachweise vorliegen.

## Arbeitsstand — 16.12.2026

- Branch work/testchain-bootstrap enthält die getestete Geometriebibliothek und den statischen, read-only Explorer; lokale Checkouts müssen den aktuellen Branch-Head abrufen.
- Der lokale Cosmos-SDK-Scaffold befindet sich in `chain/`, ist aber noch untracked und
  daher noch nicht Bestandteil des GitHub-Repositorys.
- Lokale Prüfungen laut Entwicklerbericht: `go build ./...` und `go test ./...`
  erfolgreich; 13 Python-Unit-Tests und 12 Genesis-Integritätsprüfungen bestanden.
- Protobuf-Ausgaben wurden lokal normalisiert. Eine erneute Generierung auf einem
  sauberen Checkout mit byte-identischem Ergebnis ist noch nicht nachgewiesen.
- Scaffold-Versionen: Cosmos SDK v0.55.2, CometBFT v0.40.1,
  `go.mod`-Direktive Go 1.26.11; lokal installiert ist Go 1.27.4.
- `app/config.go` verwendet noch `stake`; `config.yml` enthält Ignite-Demo-Konten,
  `stake` und `token`. Eine produktive INPI-Genesis existiert noch nicht.
- Es wurde noch kein lokales Testnet gestartet und keine Blockproduktion nachgewiesen.

Die lokalen Testergebnisse sind kein CI-, Clean-Checkout-, Genesis- oder Testnet-Nachweis.

## Gate 0 — Repository und Spezifikation

- [x] Pi/Phi-Pyramiden-Geometrie dokumentiert.
- [x] INPI-Supply- und Präzisionsziel dokumentiert.
- [x] Sicherheits- und Determinismus-Leitplanken dokumentiert.
- [ ] Alle Dokumente auf widersprüchliche Begriffe und Statusangaben prüfen.
- [ ] Protokollentscheidungen versionieren und offene Punkte als ADRs führen.

**Abnahme:** README, Master-Konzept, Konfigurations- und Pyramiden-Spezifikation widersprechen einander nicht.

## Gate 1 — Cosmos-SDK-Abhängigkeiten und Protobuf-Generierung festlegen

1. [~] Lokale Go-Version und Toolchain-Situation erfasst: Go 1.27.4 installiert,
   `go.mod` deklariert Go 1.26.11; verbindliche CI-Version noch offen.
2. [~] Cosmos SDK v0.55.2 und CometBFT v0.40.1 im lokalen Scaffold erfasst;
   Kompatibilitäts- und Versionsmatrix einschließlich Ignite/Go noch verbindlich prüfen.
3. [~] Lokales protoc 29.3 und Buf-v2-Konfiguration erfasst; der wiederverwendbare
   Wrapper pinnt Buf v1.50.0 und goimports v0.36.0. Die Version des lokalen
   protoc-gen-gocosmos-Plugins und die vollständige Toolchain-Matrix sind noch offen.
4. [~] `scripts/proto_gen.sh` ergänzt den wiederholbaren Generator-Aufruf für
   vorhandene Scaffolds; Lauf auf dem lokalen Scaffold und byte-identische
   Neu-Generierung auf einem Clean Checkout sind noch nicht nachgewiesen.
5. [~] Bekannte doppelte Ausgabe wurde lokal entfernt; vollständige Prüfung nach sauberer Neu-Generierung noch offen.
6. [~] Lokaler Build und Go-Tests bestehen; Clean-Checkout und Protobuf-Generierung auf frischem Checkout noch offen.

**Abnahme:** Noch offen. Lokaler Build/Test sind bestanden, aber der Scaffold ist nicht eingecheckt und die Clean-Checkout-/Protobuf-Reproduzierbarkeit ist nicht belegt.

## Gate 2 — Native Denomination uinpi konsistent konfigurieren

1. 18 Dezimalstellen und die Umrechnung 1 INPI = 10^18 uinpi als verbindliche Einheit festhalten.
2. SDK-Bond-Denomination auf uinpi umstellen.
3. CLI-Defaults, Gebührenkonfiguration, Ignite-Profil, Faucet und Dokumentation synchronisieren.
4. Demo-Denominationen stake und token aus dem INPI-Profil entfernen.
5. Tests ergänzen, die unerwartete Denominationen ablehnen.

**Abnahme:** Alle Geldbeträge verwenden ganzzahlige uinpi-Einheiten; keine aktive Konfiguration verwendet stake oder token als INPI-Einheit.

## Gate 3 — Bank- und Staking-Genesis aufeinander abstimmen

1. Versioniertes lokales Genesis-Profil mit Chain-ID, Konten und Testbeträgen festlegen.
2. Bank-Genesis und Modul-Konten mit uinpi-Salden konfigurieren.
3. Validator-Self-Delegationen und Bonded-Pool-Bestand mit derselben Denomination konfigurieren.
4. Staking-Parameter, Mindestgebühren und Mint-Genesis auf Konsistenz prüfen.
5. Genesis-Validierung für Salden, Delegationen, Denominationen und Supply-Invarianten implementieren.
6. Keine Produktionsschlüssel oder echten Vermögenswerte verwenden.

**Abnahme:** Ein automatisierter Validator weist inkonsistente Bank-, Staking-, Gebühren- oder Mint-Denominationen zurück. Genesis-Beträge und Validator-Self-Delegationen sind nachvollziehbar und reproduzierbar.

## Gate 4 — Validator-Konfiguration und lokale Genesis-Validierung implementieren

1. Lokales Validator-Profil mit separaten, wegwerfbaren Entwicklungsschlüsseln definieren.
2. Node-Home, Chain-ID, App-Konfiguration und CometBFT-Konfiguration deterministisch erzeugen.
3. Genesis-Datei erzeugen und Hash dokumentieren.
4. Genesis-Validator, Bank- und Staking-Zustand vor dem Start vollständig validieren.
5. Positiv- und Negativtests für gültige und ungültige Genesis-Dateien ergänzen.
6. Sicherstellen, dass lokale Schlüssel, Datenbanken und Node-Zustände ignoriert bleiben und nicht committet werden.

**Abnahme:** Ein sauberer lokaler Datenpfad lässt sich reproduzierbar initialisieren; fehlerhafte Genesis-Dateien werden vor dem Start abgewiesen.

## Explorer (off-chain)

- [x] Statischer Pi/Phi-Explorer mit getrennten Ziffern-Layern, Achsen-/Spiegeloverlay und Slot-Inspektor erstellt.
- [x] Genesis-Manifest und komprimierte Ziffernartefakte werden im Browser geladen; Längen und SHA-256 werden geprüft, soweit Browserfunktionen verfügbar sind.
- [ ] Browserdarstellung lokal auf Desktop und Mobilgerät manuell abnehmen.
- [ ] Optionales read-only RPC-Panel erst nach verfügbarer, verifizierter Node-API ergänzen.

**Abnahme:** Die Anzeige unterscheidet verifizierte Genesis-Daten, begrenzte Vorschau und fehlende Live-Chain-Verbindung sichtbar.

## Gate 5 — Lokales Testnet starten und Blockproduktion nachweisen

- [ ] Erst starten, wenn Gates 1–4 vollständig bestanden sind.
- [ ] Lokales Testnet ohne ungeprüften Reset initialisieren.
- [ ] Mindestens 100 aufeinanderfolgende Blöcke erzeugen.
- [ ] Chain-ID, Genesis-Hash, App-Version und Blockhöhe protokollieren.
- [ ] Neustart und Wiederherstellung aus lokalem Zustand testen.
- [ ] Logs auf Konsens-, Bank-, Staking- und Gebührenfehler prüfen.

**Abnahme:** Das lokale Netz produziert mindestens 100 Blöcke, übersteht einen kontrollierten Neustart und verwendet nachweislich ausschließlich uinpi.

## Gate 6 — Pyramiden-Protokoll

- [x] Reine Go-Geometriebibliothek für Reihenbreite, Spiegelung und Indizes angelegt; SDK-Integration und Ausführung im vollständigen Chain-Modul bleiben offen.
- [ ] Kanonische Slot-ID und Indexabbildung definieren.
- [ ] Hash-Domain, Transaktionsbytes, Reihenfolge und Kollisionen spezifizieren.
- [ ] Spiegel- und Raritätsregeln einfrieren.
- [ ] Property-/Fuzz-Tests für Geometrie, Indizes und Kollisionen ergänzen.
- [ ] x/pyramid minimal implementieren und State-Queries bereitstellen.
- [ ] Reproduzierbare Replay-Tests über zwei Nodes durchführen.

**Abnahme:** Identische Blöcke führen auf unabhängigen Nodes zum identischen App-Hash.

## Gate 7 — Native INPI-Ökonomie

- [ ] Emissionssimulation für Halving und 100-Mrd.-Cap erstellen.
- [ ] Rundungsrest-Regel und Verteilungsbuchungen festlegen.
- [ ] Supply-Zähler und Mint-Cap als Konsenszustand implementieren.
- [ ] Halving-Grenzen, Cap-Erschöpfung, Überlauf und Genesis-Allokation testen.
- [ ] Treasury-Ausgaben mit Timelock und öffentlichem Audit-Trail definieren.

**Abnahme:** Keine Mint- oder Transfersequenz kann den Supply-Cap verletzen; alle Reward-Anteile buchen exakt.

## Gate 8 — Creator und Guardian

- [ ] Ein-Projekt-Regel und Creator-Identität spezifizieren.
- [ ] Risikoindikatoren zunächst nur als Warn-/Flag-System starten.
- [ ] Einspruchs- und Review-Verfahren implementieren.
- [ ] Sanktionen an klare Governance-Regeln und Timelocks binden.
- [ ] Sybil-, Manipulations- und Datenschutzrisiken prüfen.

**Abnahme:** Keine KI-Ausgabe kann allein Vermögen einfrieren oder Konsenszustand ändern.

## Gate 9 — Recovery und Interoperabilität

- [ ] Merkle-Format, Domain-Separation und Proof-Vektoren veröffentlichen.
- [ ] Recovery-Verfahren ohne rückwirkende Umschreibung finalisierter Historie testen.
- [ ] IBC-Light-Client- und Upgrade-Risiken prüfen.
- [ ] Externe Witnesses unabhängig verifizieren.

**Abnahme:** Proofs sind reproduzierbar; externe Systeme können keine unbestätigten Zustände autorisieren.

## Gate 10 — Öffentliches Testnet und Mainnet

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
- Kein lokales Testnet starten, solange die vorherigen Genesis- und Toolchain-Gates nicht bestanden sind.
