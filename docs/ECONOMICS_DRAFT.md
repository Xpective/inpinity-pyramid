# INPinity Pyramid Chain — Tokenomics-Draft

> [Stand 20.12.2026 · Testchain](PROJECT_STATUS_2026-12-20.md#testchain)

- **Status:** Draft — NICHT FREIGEGEBEN
- **Implementierung:** Nicht Teil des ersten lauffähigen Chain-Kerns
- **Abhängigkeit:** Erst nach funktionsfähigem und getestetem x/pyramid
- **Verwandte Dokumente:** [Ideenkatalog](IDEENKATALOG.md), [Slot-Claim-Spezifikation](SLOT_CLAIM_SPEC.md)

> Alle Zahlen in diesem Dokument sind Vorschläge aus dem Projektentwurf. Sie sind keine aktive Geldpolitik. Kein Code darf sie vor einer eigenen Freigabe als verbindlich behandeln.

## 1. Vorgeschlagene Geldpolitik

- Maximale Obergrenze: 100.000.000.000 INPI.
- Ziel-Blockintervall: 6 Sekunden.
- Rechenkonvention: 365 Tage/Jahr = 5.256.000 Blöcke/Jahr.
- Epochendauer: 95 Jahre = 499.320.000 Blöcke.
- Reward in Epoche 0: 100 INPI je Block.
- Jede folgende Epoche halbiert den Reward.
- Der Cap ist eine harte Obergrenze; die Emission muss beim Erreichen des Caps stoppen.

### 1.1 Korrigierte Epochengrenze

Die ursprüngliche Zahl 499.400.000 Blöcke ist nicht konsistent mit 95 Jahren und 5.256.000 Blöcken/Jahr:

`95 × 5.256.000 = 499.320.000`

| Epoche | Zeitraum (Jahre) | Reward/Block (INPI) | volle 95-Jahres-Epoche (INPI) |
|---:|---:|---:|---:|
| 0 | 0–95 | 100 | 49.932.000.000 |
| 1 | 95–190 | 50 | 24.966.000.000 |
| 2 | 190–285 | 25 | 12.483.000.000 |
| 3 | 285–380 | 12,5 | 6.241.500.000 |
| 4 | 380–475 | 6,25 | 3.120.750.000 |
| 5 | 475–570 | 3,125 | 1.560.375.000 |
| 6 | 570–665 | 1,5625 | 780.187.500 |
| 7 | 665–760 | 0,78125 | 390.093.750 |
| 8 | 760–855 | 0,390625 | 195.046.875 |
| 9 | 855–950 | 0,1953125 | 97.523.437,5 |
| 10 | 950–1045 | 0,09765625 | 48.761.718,75 |

**Hinweis:** Die Spalte ist eine mathematische Modellrechnung mit Dezimalwerten und muss vor einer Implementierung in ganzzahlige kleinste Denominationen umgerechnet werden. Die Rewardwerte werden nicht als Fließkommazahlen on-chain gespeichert.

Die Epoche 10 ist nach 1.000 Jahren erst 50 von 95 Jahren durchlaufen. Bei der hier verwendeten 365-Tage-Konvention sind das 262.800.000 Blöcke und rechnerisch 25.664.062,5 INPI in Epoche 10. Die Summe aus zehn vollen Epochen (0–9) und diesen 50 Jahren in Epoche 10 beträgt rechnerisch 99.792.140.625 INPI. Das ist eine Modellrechnung vor ganzzahliger Denomination, Rundung und Restbehandlung – keine feste Zusage.

### 1.2 Rechenkonventionen, die vor Implementierung festzulegen sind

- 365 Tage oder mittlere Kalenderjahre (365,25 Tage)?
- Epoche beginnt bei Blockhöhe 0 oder 1?
- Reward wird vor oder nach dem jeweiligen Block gezählt?
- kleinste INPI-Denomination und Dezimalstellen;
- Rundung bei nicht ganzzahligem Reward;
- Umgang mit Restbeträgen;
- Cap-Prüfung bei Reward-Split und Burn;
- ob nicht ausgeschüttete Rewards verfallen oder in spätere Blöcke übertragen werden.

Die Blockzeit von sechs Sekunden ist ein Zielwert. CometBFT garantiert keine exakte reale Blockzeit.

## 2. Reward-Aufteilung — Vorschlag

Jede Blockbelohnung soll aufgeteilt werden in:

| Empfänger | Anteil |
|---|---:|
| Validatoren | 45% |
| Community-Pool | 20% |
| Chain-Creator-Pool | 10% |
| Token-Creator-Pool | 15% |
| Burn | 10% |
| **Summe** | **100%** |

Zu spezifizieren sind Validator-Gewichtung, delegierte Stake-Anteile, Kommissionen, Pool-Adressen, Rundung, unbeanspruchte Rewards und atomare Buchung. Die Aufteilung darf nicht doppelt mit dem Cosmos-SDK-Distribution-Modul erfolgen.

## 3. Token-Erstellungsgebühr — Vorschlag

Vorschlag: 1.000 INPI je Token-Erstellung, 50% Burn und 50% Community-Pool.

Offen: genaue Gebührenerhebung, Denom, Fehlersicherheit, Rückerstattung bei abgebrochener Erstellung, Governance-Änderbarkeit und Schutz gegen Spam.

## 4. Creator-Volumenpool — Vorschlag

15% der Blockbelohnung sollen einem Token-Creator-Pool zugeordnet werden. Eine volumenbasierte Zuteilung ist vorgeschlagen.

Vor Implementierung muss definiert werden:

- Was gilt als qualifizierendes Handelsvolumen?
- Wie werden Wash-Trading, Selbsthandel, Sybil-Wallets und Flash-Manipulation erkannt?
- Welche DEX-/Pool-Daten sind autoritativ?
- Wie wird Volumen über mehrere Denoms normalisiert?
- Wie werden Zeitfenster und Auszahlungshöhe berechnet?
- Wie werden Rundung und unbeanspruchte Anteile behandelt?

Ein Creator darf nicht allein durch selbst erzeugte Transaktionen Rewards auslösen.

## 5. Creator-Vesting — ausdrücklich OPEN

Die ersten 100 Creator sollen möglicherweise Vesting erhalten. Unbestätigt sind:

- Bemessungsgrundlage;
- genauer Betrag;
- Asset (INPI oder Creator-Token);
- sofortiger Anteil;
- lineare Laufzeit und Startzeitpunkt;
- Rangfolge der ersten 100 Creator bei konkurrierenden Transaktionen.

Der Vorschlag 250 INPI sofort plus 750 INPI über zwölf Monate ist nicht angenommen.

## 6. Cap- und Supply-Invarianten

Jede spätere Implementierung muss mindestens sicherstellen:

1. Gesamtmenge kann 100.000.000.000 INPI nicht überschreiten.
2. Minting und Burn werden in kleinsten Einheiten und ohne Float-Arithmetik berechnet.
3. Reward-Split summiert sich exakt auf 100%.
4. Summe der Buchungen entspricht der tatsächlich ausgegebenen Rewardmenge.
5. Rundungsreste sind deterministisch und reproduzierbar.
6. Burn ist irreversibel und wird nicht als spendable Balance gezählt.
7. Upgrade und Parameterwechsel können den Cap nicht umgehen.

## 7. Dynamische Inflation und Rückkauf — nicht in v1.0

Dynamische Inflation nach Volumen, Burn-mit-Rückkauf und zusätzliche Block-Caps sind alternative Erweiterungen. Sie müssen gemeinsam mit dem Halving-Modell simuliert werden. Sie dürfen nicht parallel als unabhängige Emissionsregeln implementiert werden, bevor ihre Interaktion formal feststeht.

## 8. Freigabekriterien

Vor Implementierung sind erforderlich:

- vollständiges Emissionsmodell über alle Epochen;
- Referenzimplementierung und Testvektoren;
- Simulation mit realistischen Blockzeiten;
- integer-exakte Reward-Buchungen;
- Angriffsanalyse für Creator-Volumen;
- unabhängige Tokenomics-Prüfung;
- ausdrückliche Freigabe des Projektinhabers.

Bis dahin bleibt x/emission außerhalb des v1.0-Kerns.

## AI Citizen Economy (18.12.2026)

Die [AI Citizen Economy](AI_CITIZEN_ECONOMY.md) ergänzt den Entwurf, ohne Supply, Reward-Split, Community-Tranche oder Denomination zu ändern. Kein automatischer Grant, Mint oder AI-Anspruch auf 37 % Supply. 37/63 bezieht sich auf definierte Projektkontrollrechte; alle AI gemeinsam begrenzt, Menschen entscheiden über Befugnisse. DEC-008/026 und vollständige Ausgabepfad-/Supply-Invarianten vor Aktivierung.

## Humanity & Solidarity Fund (20.12.2026)

Projektinhaber-Vorgabe: 10 % für soziale Spenden, zweckgebundenes Konto
und anteilige Community-Abstimmung. [GOV-061–068](HUMANITY_SOLIDARITY_FUND_V1.md)
vergleicht die noch offene Einnahmebasis. Empfehlung, nicht freigegeben:
10 Prozentpunkte des Brutto-Blockrewards aus der 20-%-Community-Tranche,
Burn unverändert; Gesamtsplit 100 %, keine zusätzliche Emission. Die
Tabelle in Abschnitt 2 bleibt der bisherige Draft, bis DEC-007–010 und
die konkrete neue Aufteilung ausdrücklich entschieden sind.

## Integer-Referenzmodell

[Idee 399](INPI_ECONOMY_ENGINE_V1.md) ergänzt eine isolierte,
ganzzahlige Emissions- und Split-Simulation. Brutto-Cap inklusive Burn,
sechs Dezimalstellen und per-Block-Restregel sind Modellannahmen,
keine Freigaben. Kein SDK-Mint-Wiring. Vergleich Original/Humanity.

## Teilentscheidungen des Projektinhabers 20.12.2026

[Liquidity Bootstrap](INPI_LIQUIDITY_BOOTSTRAP_V1.md): kumulierter
Brutto-Cap 100 Mrd. inklusive aller Burns; freiwilliger eigener Burn;
100 Mio. INPI Genesis-Liquiditätsreserve innerhalb des Cap, kein
zusätzliches Minting. 18 Dezimalstellen als zu prüfender Kandidat.
Reward-Split, Fee, Genesis-Restallokation, LP-Lock-Vertrag und tatsächliche
Aktivierung weiterhin offen. Kein automatischer Verkauf der Reserve.

## Neue Projektinhaber-Vorgabe 21.12.2026

Token Creator 13%, Rarity-Fund 2% bei Score strikt >190, aus bestehender
15%-Tranche. Humanity 10%, Community 10%, übrige Anteile unverändert.
Neue Studienpolicy 45/10/10/13/2/10/10 siehe Economy Engine 049–060.
Humanity-Abwicklung soll gleich hohen endgültigen Burn auslösen; dafür
separat finanzierte Burn-Reserve nötig, keine Doppelverwendung derselben
Coins. Quelle und Auszahlungsfreigabe offen. Ziel-Denom INPI statt stake;
Migration und Präzision müssen geprüft werden. Keine Live-Aktivierung.

## Verbindliche Änderung des Studienmodells — 21.12.2026

Projektinhaber ersetzt die bisherige 1:1-Burn-Reserve durch 90/10:
Bei endgültiger genehmigter Humanity-Abwicklung X wird floor(X/10)
in kleinsten Einheiten verbrannt, der Rest dem Hilfsprojekt ausgezahlt.
Keine zusätzliche Reserve, kein Burn bei Einzahlung, kein zweiter Burn
bei Weiterleitung. Freiwillige Einzahlungen in Humanity möglich; klare
Vorab-Offenlegung. Ledger- und Settlement-ID separat gegen Replay.
Rundungsrest zugunsten Hilfe; produktive Teilzahlungs-/Fragmentierungs-
regel und authentifizierte Settlement-ID noch offen. Historische V1-
Beispiele oben sind superseded, nicht parallel aktiv. Bei 100 INPI
Reward und voller Verwendung des 10-INPI-Humanity-Budgets: 9 Hilfe,
1 zusätzlicher Burn, 10 regulärer Burn, 89 Nettozuwachs. Keine Preisgarantie.
