# Inpinity Pyramid Chain — Konfigurationsentscheidungen

> [Stand 20.12.2026 · Testchain](PROJECT_STATUS_2026-12-20.md#testchain)

Dieses Dokument trennt bestätigte Designziele, den tatsächlich versionierten Chain-Konfigurationsstand und offene Parameter. Die aufgeführten ökonomischen Zielwerte sind nicht automatisch implementierte oder freigegebene Konsensregeln.

## Bestätigte Designziele

- Natives Asset: INPI.
- Maximaler Supply: 100.000.000.000 INPI.
- Dezimalpräzision: 18 Stellen.
- Basiseinheit: uinpi.
- Umrechnung: 1 INPI = 1.000.000.000.000.000.000 uinpi.
- Maximaler Supply in Basiseinheiten: 10^29 uinpi.
- Ziel-Blockintervall: 6 Sekunden; kein garantierter CometBFT-Takt.
- Ziel-Emission Epoche 0: 100 INPI pro Block.
- Halving-Intervall: 499.320.000 Blöcke (95 × 5.256.000; Designwert, Emissionsregel weiterhin offen).
- Ziel-Verteilung: 45% Validatoren, 20% Community-Pool, 10% Chain-Creator-Pool, 15% Token-Creator-Pool, 10% Burn.
- Account-Präfix: inpi.
- Alle monetären Konsensberechnungen verwenden Integer-Basiseinheiten. Gleitkomma ist verboten.

## Tatsächlich beobachteter Chain-Stand

Aktualisiert am 17.12.2026. Der folgende Status beschreibt den versionierten Quellbaum unter `chain/` und die nachgewiesenen lokalen Prüfungen; er ist keine Freigabe der Tokenökonomie.

- Cosmos SDK v0.55.2 und CometBFT v0.40.1.
- `chain/go.mod` deklariert Go 1.26.11; auf dem Entwickler-Mac ist Go 1.27.4 installiert.
- `app/config.go` setzt weiterhin `sdk.DefaultBondDenom = "stake"`.
- `chain/config.yml` enthält Ignite-Demo-Konten Alice/Bob, die Denominationen
  `stake` und `token`, Faucet-Demo-Werte und Demo-Validatoren.
- Das App-Präfix ist `inpi`; Coin Type ist 118.
- Der vollständige Cosmos-SDK-Quellbaum unter `chain/` ist auf `main` versioniert; `x/pyramid` ist in der App integriert.
- `x/pyramid` enthält Genesis-Validierung, Keeper-State sowie Export-/Import-Logik. Das generische `x/chain`-Modul ist weiterhin vorhanden und enthält noch keine INPI-Emissionslogik.
- `chain/app/config.go` verwendet weiterhin `stake` als lokale Bond-Denomination. `uinpi` ist nicht als Produktions-Denomination aktiviert.
- Die Go-Tests und `go vet` liefen lokal unter Go 1.27.4 erfolgreich; Buf 1.50.0 `lint` und `build` bestanden.
- Ein separater lokaler Ein-Validator-Produktions-Genesis-Kandidat mit 1.000.000 Slots wurde unter Chain-ID `inpinity-pyramid-1` gestartet. Er ist kein öffentliches Testnet oder Mainnet.

Vor einer Denominationsänderung müssen weiterhin alle Bank-, Staking-, Mint-, Gebühren- und Genesis-Pfade gemeinsam geprüft und getestet werden.

## Sicherheitsregel für die Umstellung auf uinpi

Nicht nur `DefaultBondDenom` ändern. Vor der Umstellung müssen alle folgenden Elemente zusammenpassen:

1. SDK-Bond-Denomination und Staking-Genesis.
2. Bank-Genesis, Kontosalden und Modul-Konten.
3. Validator-Self-Delegation und Bonded-Pool-Bestand.
4. Mint-Genesis und Mint-Modulparameter.
5. Mindestgebühren in `app.toml` bzw. CLI-Konfiguration.
6. Faucet-, Testnet- und Multi-Node-Generatoren.
7. CLI-Defaults, Dokumentation und Tests.
8. Genesis-Validierung, die falsche Denominationen ablehnt.

Eine Änderung an nur einer Stelle kann zu einer Chain führen, die kompiliert, aber beim Genesis-Start scheitert oder inkonsistente Token-Einheiten verwendet.

## Provisorische lokale Entwicklungswerte

- Chain-ID: `inpinity-pyramid-local-1`.
- Node-Home: `chain/.local-testnet` (muss ignoriert bleiben).
- Alle lokalen Konten und Beträge sind wegwerfbare Testdaten.
- Keine Produktionsschlüssel und keine echten Gelder.
- `stake` und `token` dürfen nicht als INPI-Einheiten ausgegeben werden.

**Start-Gate:** Lokale Genesis erst erzeugen, wenn ein versioniertes Genesis-Profil mit Denomination, Validator-Beträgen, Gebühren und Chain-ID vorliegt und automatisiert validiert wird. Bestehende lokale Daten nicht ohne ausdrückliche Entscheidung zurücksetzen.

## Monetäre Invarianten

1. Jeder Betrag ist ein nichtnegativer Integer in uinpi.
2. Kein Mint darf den Supply-Cap von 10^29 uinpi überschreiten.
3. Reward-Anteile werden mit deterministischer Integer-Arithmetik berechnet.
4. Ein expliziter Resteverteilungsalgorithmus verhindert verlorene oder neu erzeugte Einheiten.
5. Überläufe und Werte außerhalb des gültigen Bereichs führen zu einem Fehler.
6. Emissions-Epoche und kumulativ gemintete Menge sind persistenter Konsenszustand.
7. Halving-Grenzen werden bei Höhe H-1, H und H+1 getestet.
8. Cap-Erschöpfung, Genesis-Allokationen, Upgrades und Export/Import werden getestet.
9. Die Summe aller Verteilungsanteile muss exakt 100% ergeben.

## Noch nicht entschieden — nicht hard-coden

1. Genesis-Allokationen und Validator-Self-Delegationen.
2. Mainnet-Chain-ID und Genesis-Zeitpunkt.
3. Mindest-Self-Delegation, Unbonding- und Slashing-Policy.
4. Ob sechs Sekunden Zielwert oder betriebliche SLO sind.
5. Empfänger und Algorithmus für Rundungsreste.
6. Ob ein zusätzlicher jährlicher 1%-Supply-Cap aktiv werden soll.
7. Ob dynamische transaktionsvolumenabhängige Inflation beibehalten wird.
8. Kanonische Transaktionsbytes und Hash-Domain für Slot-Zuweisung.
9. Gebührenmarkt, Spam-Limits und Ressourcenpreise.
10. Validator-Kommissionen und genaue Verteilung der 45%-Validatoren-Komponente.

Ein jährlicher 1%-Cap und das Halving dürfen nicht kombiniert werden, bevor eine reproduzierbare Emissionssimulation die gewünschte Kurve und Cap-Erreichung bestätigt.

## Konsens- und Sicherheitsregeln

- Identische geordnete Eingaben müssen bei allen Validatoren identische Zustandsübergänge erzeugen.
- Keine Wall-Clock-Zeit, externen APIs, Float-Arithmetik oder nichtdeterministische Map-Iteration in Konsenspfaden.
- Slot-Zuweisung benötigt kanonische Bytes, Hash-Domain, Kollisionsregeln, Probing-Reihenfolge und klare Achsenpriorität.
- Off-chain Indexer dürfen Daten indizieren, aber keine Konsensentscheidung treffen.
- Recovery darf finalisierte Historie nicht außerhalb eines expliziten, versionierten Konsens-Upgrades umschreiben.
- Governance-Parameteränderungen brauchen Aktivierungshöhe, Migration, Replay-Schutz und Rollback-Plan.
- Genesis und statische Pi/Phi-Quellen müssen im Manifest mit Hash, Format, Version und Provenienz verankert sein.
- Neue Datenquellen jenseits der vorhandenen Million Ziffern benötigen einen separaten Verifikationsstandard.

## Betriebs-Sicherheit

Keine privaten Schlüssel, Mnemonics, Node-Datenbanken, lokalen Validator-Zustände oder `chain/.local-testnet` committen. Ein lokales Entwicklungsnetz ist weder öffentliches Testnet noch Mainnet.
