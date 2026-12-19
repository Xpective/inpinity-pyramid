# Lernkern V6 – lokale Schlussregeln

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Im Verzeichnis `chain/ai-engine` liest der folgende Aufruf beide Speicher.
Der optionale Wortfilter sucht im Ausgangssubjekt und im Fokuswort.

```bash
python -B ai_core.py reason --word Jesus
```

Der Bericht enthält beide Speicherstände und einen Berichtshash.
Bei genau einer offenen Bezugsfrage kann man diese selbst bewerten.

```bash
python -B ai_core.py reason --word Jesus --review-as sergej
```

Nur ja oder nein schreibt eine Unterstützung oder Ablehnung des Bezugs
unter der angegebenen Quellenkennung. Enter überspringt. Die Fundstelle
besteht aus reason/ und der Fall-ID. Eine Korrektur ist über den
[V3-Befehl link](AI_LINKS_V3.md) mit denselben Feldern und Fundstelle
möglich. Die Prüfung beider Speicherstände vor dem Schreiben ist keine
gemeinsame Transaktion. --expected bezieht sich auf den Lektionskopf.
Ein neuer Netzstand ändert auch die Bindung späterer Forschungsberichte.

## Regeln und Grenzen

* focus_reference stellt eine Frage zu einem mehrteiligen Subjekt eines
  deutschen ist-Satzes. Voraussetzung sind das enthaltene Fokuswort, eine
  eindeutige aktive Wortlektion im Kontext und ein gespeicherter DNA-Hash.
  Der Hash wird hier nicht erneut gegen das Wörterbuch geprüft.
* reference_transfer kombiniert einen explizit gespeicherten refers_to-Bezug
  mit einer ist-Aussage über das Bezugsziel im selben nichtleeren Satz.
* class_membership kombiniert instance_of und subclass_of bei gleichem
  Kontext. Auch zwei leere Satzfelder gelten hier als gleicher Kontext.

Alle Kanten einer Regel müssen dieselbe Sprache haben. Die Verknüpfung
benutzt exakte Zeichenketten. Nur die Suche nach Gegenangaben ignoriert
bei ist und refers_to einen abschließenden Punkt in Satz und Objekt.
Gegenangaben sind aktive explizite denies zur Prämisse oder zur Folgerung.
Andere Formulierungen und externe Quellen werden nicht untersucht.
Bei mehreren Ableitungen desselben Falls blockiert vorsichtshalber ein
Gegenbeleg zu einer beteiligten Prämisse den gesamten Fall.

hypothesis ist ein offener Vorschlag. recorded zeigt eine vorhandene
Unterstützung, blocked eine Gegenangabe. Quellenkennungen sind Selbstauskünfte.
Die Versionsnummern verweisen auf links --history und links --proof.
Die Regeln schreiben keine Folgerungen automatisch zurück und verwenden
keine Ergebnisse derselben Runde als neue Prämissen. Das Limit beträgt
500 Fälle. Zahlenwerte und Pfadhäufigkeiten wirken an keiner Regel mit.
