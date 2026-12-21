# Beiträge prüfen und Etappen abnehmen

Die Ideen 149–153 und 319–326 sind als Offline-Modell in
[`contribution_review.py`](../chain/scripts/contribution_review.py) umgesetzt.
Es verarbeitet ein vorgegebenes Protokoll und zeigt, welche Beiträge
anerkannt wurden, wer sie geprüft hat und wie die Entscheidung zustande kam.
Die Testeinheiten haben keinen Geldwert. Weder Wallet noch Node sind erforderlich.

## Beispiel aus dem Repository

Im [Beispiel](../chain/scripts/testdata/contributions_v1.json) erhält das
Konto `dev` für eine Codeänderung die erste Abnahme. Für die Anleitung fehlt
nach Ansicht der ersten Prüferin ein Link. Der Einreicher legt Einspruch ein.
Ein zweiter Prüfer bestätigt den Link. Erst danach gibt eine separate Person
die zweite Etappe frei. Der Bericht an Tag 100 ergibt folgende Werte.

| Ergebnis | Anerkannt | Aktuell | Freigegebene Testeinheiten |
|---|---:|---:|---:|
| Codeänderung an Tag 1 | 1 | 0 | 30 |
| Anleitung an Tag 55 | 1 | 1 | 50 |
| Infrastruktur, Moderation und Relayer zusammen | 4 | 4 | 0 |

Von 100 Testeinheiten sind 80 freigegeben, 0 für offene Etappen reserviert
und 20 unverplant. Zwei Beiträge verweisen auf dasselbe Forum. Der Bericht
markiert beide für eine mögliche Prüfung. Beide bleiben anerkannt.

Aus dem Repository-Stamm erstellt dieser Aufruf einen lokalen HTML-Bericht.
Ohne `--html` liefert das Programm JSON.

```bash
python3 -B chain/scripts/contribution_review.py chain/scripts/testdata/contributions_v1.json \
  --expect-report fc308abda757f52fd9b225e2c54b2bceb1b1c174e26d5465849995bd76b5f3e7 \
  --html > /tmp/inpinity-contributions.html
python3 -B -m unittest discover -s chain/scripts -p test_contribution_review.py -v
```

## Regeln der Version inpinity.contributions.v1

- [x] **319, 149–152** Jeder Beleg bindet ID, Konto, Tag, Bereich, Quelle,
  Ergebnis und einen SHA-256-Verweis auf die Unterlagen. Code verwendet
  `github:owner/repository@<40-stellige Commit-ID>`. Der Prüfer muss den
  Inhalt außerhalb des Modells prüfen. Die übrigen Bereiche verwenden
  pseudonyme Quellenkürzel. Ein Beleg kann höchstens eine Etappe erfüllen.
- [x] **320, 153** Für Code, Dokumentation, Infrastruktur, Moderation und
  Relayer gibt es getrennte Zähler für anerkannte und aktuelle Beiträge
  sowie abgenommene Etappen. Es gibt keinen Gesamtwert.
- [x] **321** Auf `submit` folgt `review`. Nach Ablehnung kann ausschließlich
  der Einreicher einmal `appeal` einlegen. Ein anderer zugelassener Prüfer
  entscheidet über `resolve`. Er kann die Ablehnung bestätigen oder korrigieren.
  Das Protokoll bewahrt die Begründungskürzel und die ursprüngliche Entscheidung.
- [x] **322** Gemeinsame Quellen, wiederverwendete Belege und mindestens
  drei Prüfungen desselben Kontos durch dieselbe Prüferkennung liefern
  Hinweise. Keiner beeinflusst die Bewertung automatisch. Davon getrennt
  verhindert die Einmalzählung, dass derselbe Beleg oder derselbe Git-Commit
  über mehrere Konten oder Forks mehrfach anerkannt wird.
- [x] **323** Ein Beitrag bleibt vom Einreichungstag bis einschließlich
  Tag +89 aktuell. Ab Tag +90 bleibt er im historischen Zähler sichtbar.
  Eine späte Prüfung startet die Frist nicht erneut.
- [x] **324** Der Plan legt Reihenfolge, Ergebnis, Bereich und positive ganze
  Einheiten vorab fest. Die Summe darf das Budget nicht übersteigen.
  Nur eine separate Freigaberolle darf `approve` ausführen. Eigenprüfung,
  Selbstfreigabe und Überspringen einer Etappe sind ausgeschlossen.
- [x] **325** JSON und HTML enthalten Regelversion, Plan, Begründungen,
  Einzelnachweise und Historie. Die Prüfsumme jeder Zeile bindet die vorige
  Prüfsumme und das Ereignis. Der Startwert bindet Regeln und Plan.
  `--expect-report` prüft zusätzlich den gesamten Bericht samt Stichtag
  gegen einen unabhängig aufbewahrten Wert.
- [x] **326** Der Auswerter verwendet ausschließlich die Python-Standardbibliothek.
  Eingaben für Stake, Validatoren, Stimmgewicht und Zahlungen werden abgewiesen.
  Die Go-App liest diese Berichte nicht. Idee 148 bleibt gesperrt.

## Grenzen

Die Eingabe enthält höchstens 10.000 chronologisch geordnete Ereignisse
und höchstens 8 MB. Der Stichtag muss mindestens dem letzten Ereignistag
entsprechen. Für eine frühere Auswertung ist ein entsprechendes Präfix nötig.
Die Testwerte für Frist und Prüfhinweise sind keine beschlossenen Chain-Regeln.

Die Eingabe ist eine vertrauenswürdige Simulation. Der Auswerter authentifiziert
keine Personen und lädt keine externen Belege. Unterschiedliche Konten können
derselben Person gehören. Ein komplett ersetztes Protokoll lässt sich ohne
extern gesicherten Vergleichswert nicht erkennen. Vor Veröffentlichung des
Berichts müssen Betreiber alle Angaben prüfen und personenbezogene Daten
entfernen. Es gibt keine automatische Veröffentlichung, kein Escrow und keine
Anbindung an Validatorenauswahl, Governance oder Bank.

144–156: Chain-Evolution-Bericht verwendet das vorhandene Replay mit
separaten Domänenwerten und simulierten Bounty-Beträgen. Kein Gesamt-
PoC-Score, kein Stake-Multiplikator. GitHub-/Relayer-/Reviewer-Nachweise
sind nicht extern authentifiziert; Governance-Bounty-Ledger nicht als
zweite Quelle derselben Leistung doppelt gezählt. Echte Bindung offen.
