# Geführter Lerndialog V2

> [Stand 20.12.2026 · Lernkern](PROJECT_STATUS_2026-12-20.md#lernkern)

Im Ordner `chain/ai-engine` mit der vorhandenen Python-Umgebung starten.

```bash
python -B ai_core.py dialog --source sergej --sandbox
```

Der Probelauf startet mit leerem Gedächtnis. Das vorhandene Wörterbuch
wird schreibgeschützt geöffnet. Die temporären Lektionen verschwinden beim
Beenden. Für dauerhafte Lektionen denselben Befehl ohne `--sandbox` ausführen.
Die Sätze liegen dann lokal im Klartext im [V1-Speicher](AI_LEARNING_CORE_V1.md).
Die Quellenkennung ist eine Selbstauskunft.

1. Sprache de, Wort Liebe und Satz „Liebe verbindet Menschen“ eingeben.
2. Eine passende Bedeutung anhand der Glosse wählen. Enter überspringt.
3. Nur „ja“ bestätigt die angezeigte Zuordnung. Gespeichert wird die
   Bedeutungs-ID. Eine Nummer gilt nur für die aktuelle Liste.
4. „Liebe verbindet Generationen“ prüfen. Eine Übertragung trägt den
   Hinweis „aus Kontext“. Enter lässt die Vorhersage unbestätigt.
5. Für eine Korrektur denselben Satz und dieselbe Quelle erneut verwenden.
   Jede Bestätigung ist eine eigene Wiederholung. Eine abweichende
   zweite Quelle führt bei diesem Kontext zum Konflikt.
6. Ein leeres Sprachfeld beendet die Sitzung. Der Abschluss zeigt den
   letzten Zustand. Für gespeicherte IDs funktioniert `history --id`.

Vor dem Speichern werden die Wort-DNA und der Lernstand erneut geprüft.
Eine erkannte Änderung verwirft die Auswahl. Die zwei Datenbanken haben
keine gemeinsame Transaktion. Das Wörterbuch bleibt eine externe Quelle.
Bei unklarem Kontext ist Überspringen sinnvoll. Der Dialog ist auf die
Bedeutungswahl für ein einmal vorkommendes Fokuswort beschränkt.

## Warum der Artikel wichtig ist

Im Mac-Lauf gab es bei „ὁ λόγος“ sechs Bedeutungen. Nur das Beispiel
zur theologischen Lesart teilte das Wort „ὁ“ mit der Eingabe. Das reicht
für diese Lesart allein nicht aus. Die ursprüngliche Word-DNA bleibt
reproduzierbar. `ask --dictionary` gibt den ursprünglichen Hinweis als
`raw_example_suggestion` aus. Für `example_suggestion` wird die Überlappung
aller Kandidaten ohne die gelisteten Artikelformen neu verglichen.
Nur ein eindeutiges positives Maximum liefert einen Hinweis.

Die Regel `article-filter-v2` gilt auch für die Übertragung von
Bedeutungslektionen und die Prüfung. Sie entfernt gelistete Formen in de,
en, el und grc einschließlich der Nachbarmerkmale. Exakte bestätigte Sätze
bleiben abrufbar. Die Liste ist eine Heuristik und kann etwa Pronomen
ausblenden. Hebräische Vorsilben bleiben unzerlegt. Wortarten, Absichten,
Zahlenwerte und Wortfortsetzung sind vom Filter getrennt. V1 bleibt für
die Berechnung der Wiederholungsintervalle erhalten. Beim Vergleich von
Prüfungen neben Kopf und Prüfhash auch die Vorhersageregel beachten.
