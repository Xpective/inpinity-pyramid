# Inpinity Pyramid · Tagesabschluss 20.12.2026

**Arbeitsstand** [47c776d](https://github.com/Xpective/inpinity-pyramid/commit/47c776df5ad1c7bf235a18a24f554080a1f2336f) auf `main`. Der Mac war vor dem Dokumentationsupdate sauber und synchron (0/0). Die folgende Übergabe ändert ausschließlich Markdown. [Verzeichnis aller Ausgangsdokumente](DOCUMENTATION_INDEX.md) · [Vorheriger Stand](PROJECT_STATUS_2026-12-18.md)

**Ergebnis.** Der lokale Millionen-Kandidat hat die Referenzprüfung bestanden. Der Bildgenerator V11 ist auf dem Mac geprüft. Der Explorer wurde beendet. Der Mac meldete zuletzt Höhe 9250 und abgeschlossene Synchronisation. Nach SIGINT war der Node beendet, RPC-Port 26657 frei und das Home weiterhin vorhanden. Der anschließende Git-Abgleich bei `dd6fbe9` ergab 0/0. Die Wortkontextabfrage im temporären Browserprofil lieferte HTTP 503. Eine positive Abnahme dieses Aufrufs ist noch offen.

## Betrieb

**Aktualisierung nach dem bestätigten Stopp.** Die [fünf Verwaltungsskripte](../chain/readme.md#testchain-und-explorer-auf-dem-mac-verwalten) verwenden das bestehende Testprofil. Der erste echte Wiederanlauf ist offen. Die folgenden manuellen Anweisungen bleiben als Rückfallweg für ältere, manuell gestartete Prozesse erhalten.

Der Explorer ist ein Python-Prozess auf 8001. Der Cosmos-Node stellt RPC auf 26657 und REST auf 1317 bereit. `Explorer stopped.` bestätigt nur den ersten Prozess. Ein einzelner lokaler Validator produziert nach dem Stoppen keine weiteren Blöcke. Der Neustart muss dasselbe Home und denselben aktuellen Validatorzustand verwenden.

**Vordergrund.** Im Terminal des laufenden `chaind start` einmal Ctrl+C drücken. Die Rückkehr zum Prompt abwarten. Die Prüfbefehle unten lassen sich danach auch einzeln verwenden.

**Hintergrund auf macOS.** Dieser Block sendet SIGINT ausschließlich an einen einzelnen eigenen `chaind start` mit erwartetem Netzwerk, passendem Home und RPC-Listener. Bei einem abweichenden Startbefehl oder einem anderen Node bricht er ab. Frühere Testdaten im 4-Slot-Home bleiben unberührt.

```bash
(
  set -eu
  pids=$(lsof -nP -t -a -u "$(id -un)" -iTCP:26657 -sTCP:LISTEN | sort -u)
  case "$pids" in
    '') echo "Kein eigener RPC-Listener auf 26657 gefunden."; exit 0 ;;
    *[!0-9]*) echo "Mehrere Prozesse, bitte einzeln prüfen."; exit 1 ;;
  esac
  cmd=$(ps -ww -p "$pids" -o command=)
  case "$cmd " in
    chaind\ start\ *|*/chaind\ start\ *) ;;
    *) echo "Kein eindeutiger chaind-Start."; exit 1 ;;
  esac
  case "$cmd " in
    *" --home $HOME/inpinity-genesis-validation-1 "*|*" --home=$HOME/inpinity-genesis-validation-1 "*) ;;
    *) echo "Anderes oder unbekanntes Node-Home."; exit 1 ;;
  esac
  network=$(curl -fsS --max-time 4 http://127.0.0.1:26657/status |
    python3 -c 'import json,sys; print(json.load(sys.stdin)["result"]["node_info"]["network"])')
  test "$network" = inpinity-pyramid-1
  test "$(ps -ww -p "$pids" -o command=)" = "$cmd"
  kill -INT "$pids"
  for i in {1..30}; do
    kill -0 "$pids" 2>/dev/null || break
    sleep 1
  done
  if kill -0 "$pids" 2>/dev/null || lsof -nP -iTCP:26657 -sTCP:LISTEN; then
    echo "Stopp noch nicht bestätigt. Node-Log und Prozessverwaltung prüfen."
    exit 1
  fi
  echo "Prozess beendet und RPC-Port frei."
)
```

Prüfung nach dem Stoppen oder bei unbekanntem Startweg

```bash
pgrep -fl 'chaind.*start'
lsof -nP -iTCP:26657 -sTCP:LISTEN
```

Ein freier Port allein schließt einen anders konfigurierten Node nicht aus. Bei automatischem Neustart zuerst den zugehörigen Dienst ermitteln. Kein Reset, kein erneutes Init, keine zweite Validatorinstanz mit demselben Schlüssel. Keine privaten Daten oder Prozessausgaben mit Geheimnissen in Git ablegen.

## Testchain

| Nachweis | Befund | Abgrenzung |
|---|---|---|
| Mac, 20.12. | Drei erfolgreiche Aufrufe von `/api/v1/ai/chain-check` während des Browsertests | Der HTTP-Log nennt keine aktuelle Höhe. Die separate RPC-Abfrage vor dem Stopp ergab 9250. |
| RPC und REST | [Server](../chain/explorer/server.py) und [Prüflogik](../chain/explorer/local_check.py) verlangen `inpinity-pyramid-1`, positive Höhe, abgeschlossene Synchronisation und mindestens einen Validator. | Momentaufnahme. Kein öffentlicher Testnet- oder Multi-Validator-Nachweis. |
| GenesisInfo | 1.000 Reihen, 1.000.000 Slots, Referenz-Root und Hashes für je 999.999 gespeicherte Nachkommastellen stimmen. Slot 1 nutzt die Ganzzahlteile 3 und 1. | Die Artefakte liefern je 1.000.000 Nachkommastellen. Die letzte wird im Millionenprofil nicht verbraucht. Merkle-Format bleibt Entwurf. |
| Digits | Über REST wurden ab Index 0 für π `1415926535` und für φ `6180339887` geprüft. | Kein direkter gRPC-Client-Lauf, keine Proof-Abfrage. |
| Import und Export | Der [App-Test](../chain/app/pyramid_production_genesis_test.go) prüft den Import in eine zweite App. | Separater CLI-Export, isolierter Wiederanlauf, Snapshot-Restore und unabhängiger AppHash-Vergleich bleiben offen. |
| Betrieb | Der hohe historische Blockstand zeigt fortgesetzte Produktion. | Für [Gate 5](PROTOCOL_ROADMAP.md) fehlen 100 lückenlos protokollierte Blöcke mit Chain-ID, Genesis-Hash und App-Version. |

Der kanonische Chain-Code liegt in `chain/`. Das bestehende Web-Frontend bleibt in `explorer/`, Server und Tests in `chain/explorer/`, der lokale Lernkern in `chain/ai-engine/`. Der kleine Node `inpinity-local-1` und der Millionen-Kandidat verwenden getrennte Homes. `x/pyramid` ist eingebunden. `x/ai` wird isoliert getestet. Die native Denomination, Claim-Regeln, Block-Slot-Zuordnung und produktive Vergütung bleiben gesonderte [Entscheidungen](OPEN_DECISIONS.md).

## Ideen

Die Zählung folgt den bestehenden Nummern. Mehrere Nummern können dieselbe Implementierung betreffen. Ein Haken bestätigt nur den beschriebenen Umfang. Keine Hochrechnung auf einen Fertigstellungsgrad.

| Katalog | Abgleich |
|---|---|
| [Chain 1–391](IDEA_TRACEABILITY_MATRIX.md) | 391 eindeutige IDs. 36 belegte Teilziele, 34 ausgewiesene Teilstände, 321 ohne neue Abnahme. Letztere enthalten auch spätere, zurückgestellte und ausgeschlossene Vorschläge. |
| [AI Citizen](AI_CITIZEN_IDEAS_001-072.md) | 72 eindeutige IDs. Zehn lokale V1-Teilabnahmen, 62 ohne entsprechenden Haken. |
| [AI-Masterplan](INPINITY_AI_MASTERPLAN.md) | 24 A-, 12 B- und 7 C-Ideen. Die folgende Übersicht trennt lokale Bausteine und weitergehende Anforderungen. |

### Nachgewiesene Teilziele der Chain

- [x] 2–5, 11 · Reihenbreite, erste Reihe, Wachstum, Grenzen und [Indexberechnung](../chain/x/pyramid/geometry/geometry_test.go).
- [x] 8–10, 12–13, 30–31 · Millionenprofil, Ganzzahlteile, kanonische Ziffern, Kompression und Hashprüfung. Die Unterscheidung zwischen ASCII-Daten und numerischen Leaf-Werten bleibt wichtig.
- [x] 15–18, 20–23, 25 · Spiegelbeziehungen, Pi/Phi-Vergleiche, Muster und [Rarity-Schwellen](../chain/x/pyramid/rarity/rarity_test.go) im Off-chain-Entwurf. Idee 24 bleibt wegen des Achsenbonus und Leitlinie 387 offen.
- [x] 157, 160, 164 · CometBFT, lokale Chain-ID und Einbindung von x/pyramid.
- [x] 295, 296, 361, 372, 373, 375, 377, 379, 381–384 · Identität, App-Round-Trip, Lifecycle, begrenzte Queries, Kompatibilität, Preflight und Provenienz gemäß [Modulkatalog](PYRAMID_MODULE_OPTIMIZATION_372-384.md).
- [ ] 300 und 374 · [AuditGenesis](../chain/x/pyramid/keeper/audit.go) validiert den Export. Ein separat gespeicherter Referenzdigest und die vollständige CLI-Prüfung fehlen.
- [ ] 346, 348–350 · Einzelne Quellenhinweise, Chain-Check und begrenzte Ziffernabfragen sind vorhanden. Kontinuierliche Überwachung, Indexer-Vergleich und vollständige Kostenkontrollen bleiben offen.
- [ ] 354, 358–359, 376, 380, 390 · CLI-Round-Trip, unabhängiger AppHash, Restore, Proofs, Migration und Replay mit mehreren Validatoren.

### KI und Bürgerideen

- [x] AIC-037 bis 043, 044, 047 und 053 · lokale Teilmodule für Reflexion, Fragen, Gedächtnis, Evidenzvergleich, Gegenprüfung, Quellenprüfung, Entwicklung, Spezialisierung, Fähigkeiten und Regelprüfung. Die [Integration](AI_AIC_INTEGRATION_V1.md) verbindet die ersten sieben dafür vorgesehenen Module. Die zehn Einzelabnahmen bedeuten keine Rechteübertragung.
- [x] A06, A07, A09–A13 · begrenzte Zahlenkodierung, Buchstabenpfade, numerische Vergleiche, Sprachbezüge, Musterregister und [Suche](AI_PYRAMID_DISCOVERY_V1.md). Ein Zahlenfund belegt weder Wortbedeutung noch eine sprachgeschichtliche Beziehung.
- [x] A14–A19, C03–C05 · synthetische Kontrollen, TRP1, geometrische Rekonstruktion, Fehlermaße, lokale Wort-Bild-Bezüge und menschliche Korrektur. Offene Teile stehen unter Bildwerkstatt.
- [ ] A01–A05, A21–A22, C01 · lokale Protokolle, Wiederholung, Prüfpfade und Feedback sind Vorarbeiten. Eine vollständige, unabhängige Verifikation des Modelltrainings ist offen.
- [ ] A08, A20, A23–A24, B01–B12 · begrenzte Zeichenerkennung und isolierte Registry-/Governance-Tests reichen für allgemeine Schrifterkennung, Feedback-Runden, produktive Modellregister und Verifier nicht aus.
- [ ] C02, C06, C07 · Föderation, weitergehende Datenschutzverfahren und autonome Governance bleiben eigenständige Vorhaben. Die menschliche Freigabe bleibt maßgeblich.

## Lernkern

[GitHub repository-checks](https://github.com/Xpective/inpinity-pyramid/actions/runs/50553576389) und [go-ci](https://github.com/Xpective/inpinity-pyramid/actions/runs/50553576364) waren bei `47c776d` erfolgreich. Die Jobprotokolle nennen 1.001 KI-Tests und 69 Explorer-Tests. Die Explorer-Suite bestand zusätzlich in einer isolierten Linux-Umgebung. Der Mac-Lauf prüfte JavaScript, Vision und Chromium. Er enthielt keinen erneuten vollständigen Lauf der KI-Suite.

**Wortkontext.** Der Mac meldete für `pyramid-lab` HTTP 200 und für `research-words` HTTP 503. Der [Browsertest](../chain/explorer/studio_browser_check.py) erzeugt ein temporäres HOME mit einer Maus-Lektion. Die [Wortkontextfunktion](../chain/ai-engine/knowledge/pyramid_word_context.py) benötigt zusätzlich `dictionaries.sqlite` und `numeric-index/index.sqlite`. Im separaten leeren Profil war der Aufruf mit `255000000` wegen des fehlenden Index reproduzierbar. Aus dem HTTP-Code allein lässt sich der Zustand des persönlichen Mac-Profils nicht ableiten.

Beim nächsten Termin im persönlichen Profil optional nur lesen

```bash
cd "$HOME/Desktop/inpinity-pyramid-main/chain/ai-engine"
source "$HOME/.inpinity-ai/venv/bin/activate"
for lang in de grc he; do
  python -B ai_core.py numeric-index status --language "$lang"
done
python -B ai_core.py pyramid-word-context --digits=255000000
```

Ein leerer Trefferbestand ist eine gültige Antwort. Ein fehlender Index sollte im Studio als eigener Zustand erkennbar sein. Eine kontrollierte Testdatenbank für den positiven Wortkontextfall fehlt noch. Kein automatischer Neuaufbau. Persönliche Lektionen, Vorschläge und [simulierte Vergütung](AI_PYRAMID_WORD_REWARD_SIM_V1.md) bleiben getrennt. Es erfolgt keine echte INPI-Auszahlung.

## Bildwerkstatt

Einstieg über `/explorer/ai.html#ai-generate` im bisherigen Browserprofil und unter derselben Adresse. Der Generator verwendet bestätigte Beispiele aus dem lokalen Speicher. Ein Wechsel von Hostname, Port oder Profil kann eine leere Sammlung zeigen. [Technische Details V1–V11](AI_VISUAL_LAYERS_V1.md)

- [x] V1–V4 · Farbflächen, Ausschnitte, Textregionen, festes Testalphabet mit LEMONS, Glyphengedächtnis und Beziehungen zwischen Regionen.
- [x] V5–V6 · Rechteck, konkave Polygone und ein Dreiecksnetz mit erhaltenem Loch.
- [x] V7–V8 · Rekonstruktion aus gespeicherten Farbmodellen und Silhouetten, Varianten und explizite Zwischenformen.
- [x] V9 · unvollständige Ansichtengruppe gesperrt, Testwürfel aus drei Ansichten mit 512 belegten Volumenzellen, 768 Dreiecken und OBJ-Export. Eine visuelle Hülle kann verdeckte Vertiefungen nicht zuverlässig rekonstruieren.
- [x] V10–V11 · Motivabruf nach Neuladen, unbekannte Motive, Spiegelung, Parameterwechsel, Formvergleich, PNG und SVG. Die gespeicherten Beispiele blieben unverändert.

Der [Formtest](../chain/explorer/test_vision.js) klassifizierte 36 von 36 synthetischen Fällen korrekt. Der reine Farbvergleich lieferte 3 richtige, 2 falsche und 31 zurückgehaltene Antworten. Das spricht in dieser Testreihe für die Kontur als primäres Signal. Reale Fotos, freie OCR und neuartige Bildinhalte sind damit nicht abgenommen. Der Vergleich eines Renderings kann sein eigenes Vorbild enthalten. Die ausgegebene Überdeckung ist ein geometrisches Maß.

### Nächste Sitzung

1. Den tatsächlichen Node-Status feststellen. Nur bei Bedarf dieselbe Instanz im bestehenden Home starten. Vorher kein zweites Exemplar erzeugen.
2. Nach dem Synchronisieren den Wortkontext getrennt von der Bilderkennung prüfen. Für die Bildwerkstatt allein ist keine laufende Chain erforderlich.
3. Als Vorschlag für V12 zwei ausdrücklich ausgewählte, bestätigte Motive in einer Szene platzieren. Als erste Tests Position, Überdeckung, Transparenz, identischen Export bei gleichen Einstellungen und unverändertes Bildgedächtnis vorsehen.
4. V13–V16 bleiben Vorschläge für Objekterkennung in Szenen, Merkmale, reproduzierbare Varianten aus π/φ und menschlich bestätigte Verbesserungen. Vor einer Qualitätsaussage unbekannte Bilder und konkurrierende Begriffe getrennt messen.

## Ergänzung zum Tagesabschluss

[20 Lernideen und vier übergreifende Vorschläge](AI_LEARNING_EPOCHS.md) sind als Entwurf erfasst. Der Git-Zweig `main` und die Chain-ID sind getrennt. Der separat bestätigte Node-Stopp erfolgte nach dem Schließen des ursprünglichen Terminalfensters. Vor einem Neustart zuerst den [Betriebsabschnitt](#betrieb) prüfen.
