# Lernfortschritt, menschliche Prüfung und Nachweise im 12-Block-Takt

20.12.2026 · Ideenergänzung zum [KI-Masterplan](INPINITY_AI_MASTERPLAN.md) auf Basis von `d8009b0`. Die Nummern 1–20 und S1–S4 gelten nur hier. Alle Vorschläge sind erfasst. Ihre Umsetzung und Freigabe bleiben offen. Bestehende Katalognummern und Abnahmen bleiben erhalten.

**Verbesserungsziel.** Die KI soll neue Aufgaben mit weniger falschen Antworten lösen, frühere Fähigkeiten behalten und ihre Unsicherheit verständlich erklären. Wer eine schwierige Frage übernimmt, soll sehen, welche Belege fehlen und warum die KI nachfragt. Ein größerer Datensatz oder eine höhere Blockzahl allein zeigen keinen Lernfortschritt.

## Was bereits vorhanden ist

- [Evolution DNA](AI_EVOLUTION_DNA_V1.md) prüft lokal einen Elternbezug und frühere Stände der Lernprotokolle. Eine vollständige bestätigte Folge von Modellversionen fehlt.
- [Counter-Mind](AI_COUNTER_MIND_V1.md) sucht Gegenbelege. [Curiosity](AI_CURIOSITY_V1.md), [Antwortprüfung](EXPLORER_AI_ANSWER_REVIEW_V1.md) und [Quellenprüfung](AI_KNOWLEDGE_IMMUNE_V1.md) liefern Vorarbeiten für das menschliche Review. Ein zweites unabhängiges Modell und ein Prüfergremium fehlen.
- [Holdout](AI_HOLDOUT_PROTOCOL_V1.md) trennt Prüfaufgaben von Antworten. [Watchdog](AI_CONSTITUTIONAL_WATCHDOG_V1.md) prüft Szenarien beratend. Die [Go-Prüfung](AI_COMMITMENT_BRIDGE_V1.md) deckt ein bestimmtes Genome-V3-Paket ab. Keine dieser Komponenten aktiviert selbst einen neuen Stand.

## 20 Vorschläge und ihre Abnahmekriterien

| Nr. | Vorschlag | Empfehlung für INPinity und prüfbarer nächster Nachweis |
|---:|---|---|
| 1 | Protokollierte Lernepochen | Für jede Epoche Ausgangsstand, freigegebene Datenauswahl, Regeln, Softwareversion und Ergebnis binden. Bei reinem Wissenslernen den Wissensstand ausweisen. Einen Modell-Hash nur bei vorhandenem Modellartefakt melden. |
| 2 | Kuratierte Lernwarteschlange | Aufnahme, Freigabe, Ablehnung und Widerruf protokollieren. Testen, dass abgelehnte und doppelte Beispiele nie in den nächsten Lauf gelangen. |
| 3 | Konfidenz und Quarantäne | Schwellen je Aufgabe an unabhängigen Fällen prüfen. Hohe Konfidenz ersetzt weder Herkunft noch Nutzungsrecht oder Freigabe. Unklare Quellen zurückstellen. |
| 4 | Kontinuierliche Evaluation | Versionierten festen Vergleichssatz mit wechselnden verdeckten Aufgaben kombinieren. Alte und neue Version auf denselben Aufgaben vergleichen. Prüfbeispiele vom Training trennen. |
| 5 | Wissensgraph mit Merkle-Root | Knoten, Beziehungen, Quellen und Widerrufe versionieren. Eine einzelne Änderung muss sich im neuen Root und im überprüfbaren Änderungsprotokoll wiederfinden. |
| 6 | Widersprüche | Gegenbelege und abweichende Kontexte erhalten. Pro Fall einen privaten Verlauf führen und öffentlich nur zulässige gebündelte Nachweise zeigen. |
| 7 | Quittierung vor der nächsten Epoche | Erste Epoche an einen menschlich bestätigten Ausgangsstand binden. Danach nur einen bestätigten Vorgänger zulassen. Fehlende Quittung sperrt die nächste verbindliche Epoche. Fragen sammeln bleibt möglich. |
| 8 | Eskalation bei Unsicherheit | Fehlende Belege, widersprüchliche Quellen oder ein ungewohntes Motiv erzeugen eine gezielte Rückfrage. Ohne Freigabe keine Weitergabe persönlicher Eingaben an Dritte. |
| 9 | Uneinigkeit mehrerer Modelle | Unabhängigkeit und gemeinsame Fehler messen. Zwei Modelle können dieselbe falsche Quelle übernehmen. Uneinigkeit gegen Einzelmodell-Konfidenz auf zurückgehaltenen Daten testen. |
| 10 | Drei Prüfstufen | Eigenständige Antwort, zusätzliche Gegenprüfung, menschliche Entscheidung. Bei hohem Risiko direkt zur menschlichen Prüfung. Zeitüberschreitung führt zur Enthaltung. |
| 11 | Reputation der Prüfer | Fachgebiet, geprüfte Treffer, Einsprüche und Interessenkonflikte berücksichtigen. Keine automatische Vergütung, öffentlichen Personenprofile oder Stimmrechte aus Aktivität ableiten. |
| 12 | Ausdrückliche Enthaltung | Gründe wie fehlende Evidenz, unbekanntes Motiv und Mehrdeutigkeit getrennt zählen. Auch unnötige Enthaltungen bei lösbaren Fällen messen. |
| 13 | Aus gelösten Fällen lernen | Eine menschliche Antwort wird zunächst Lernkandidat. Quellen, Zweitprüfung bei Konflikten und Nutzungsrechte prüfen. Mit neuen Varianten testen, ob die Korrektur übertragbar ist. |
| 14 | Nachweis alle zwölf Blöcke | Zunächst lokal simulieren. Pro aktiver Instanz und Fenster höchstens einen Bericht akzeptieren. Unveränderte Stände und ausgefallene Fenster sichtbar unterscheiden. |
| 15 | Änderungen statt Gesamtkopie | Vollständigen Ergebnis-Root, Vorgänger und Verweis auf das Änderungspaket binden. Berechtigte Prüfer müssen aus einer gesicherten Basis und den Änderungen den Zielstand herstellen können. |
| 16 | Einheitliche Ereignisse | Ereignistyp, Schemaversion, laufende Nummer, Berechtigung und Belegreferenz festhalten. Aktionen lokal sammeln und gebündelt verankern. Blockzeit und lokale Erfassungszeit unterscheiden. |
| 17 | Unabhängige Prüfung | Separates Prüfprogramm mit bekannten Positiv- und Negativfällen. Abweichenden Vorgänger, falsches Netzwerk und fehlende Pakete erkennen. Inhaltliche Richtigkeit separat bewerten. |
| 18 | Öffentliches Dashboard | Zunächst lokal im Explorer. Pro Aufgabe Verlauf, Stichprobengröße, Fehler, Enthaltungen, Prüfverzug und fehlende Daten zeigen. Öffentliche Ausgabe erst nach Datenschutzprüfung. |
| 19 | Lernpause bei Auffälligkeiten | Vorab definierte Auslöser sperren die Freigabe des Kandidaten. Der letzte geprüfte Stand bleibt nutzbar. Wiederaufnahme nur durch dokumentierte menschliche Freigabe. |
| 20 | Prüfhistorie | Regelmäßig einen älteren zulässigen Zustand in einer getrennten Umgebung wiederherstellen. Bei gelöschten oder fehlenden Artefakten nur den noch verfügbaren Nachweis ausweisen. |

## Vier übergreifende Ideen

**S1 · Wach-Schlaf-Protokoll.** Im Wachbetrieb bleiben die aktiven Regeln und der bestätigte Wissensstand stabil. Die KI sammelt offene Fälle. In der Konsolidierung arbeitet sie mit einer eingefrorenen Auswahl freigegebener Fälle. Erst nach Vergleich, Prüfung und menschlicher Freigabe kann die neue Version aktiv werden. Eine Ablehnung erhält den bisherigen Stand. So lassen sich Fehler dem jeweiligen Lernschritt zuordnen.

**S2 · Human-Oracle-DAO.** Mit einem lokalen Prüferverfahren beginnen. Bei widersprüchlichen Antworten erst voneinander unabhängige Einschätzungen einholen, dann Begründungen vergleichen. Befangenheit, Enthaltung, fehlendes Quorum und Einspruch ausdrücklich abbilden. Die ursprüngliche Entscheidung bleibt als historischer Beleg erhalten. Eine spätere Korrektur kann sie ablösen. Öffentliche Einzelstimmen sind bei privaten Fällen ausgeschlossen.

**S3 · Intelligenz-Thermometer.** Im Explorer getrennte Kurven je Fähigkeit führen. Beispiel mit 100 identischen Prüfaufgaben: Version A beantwortet 90, davon 81 richtig. Version B beantwortet 50, davon 49 richtig. Die Trefferquote unter beantworteten Aufgaben steigt von 90 auf 98 Prozent, gleichzeitig sinkt die Zahl richtiger Antworten von 81 auf 49. Deshalb Abdeckung, Fehler, angemessene Enthaltungen und Wissenserhalt gemeinsam zeigen. Ein neuer Prüfdatensatz beginnt eine eigene Vergleichsreihe.

**S4 · Konfliktgedächtnis.** Beispiel aus Vision V11: Eine Kontur passt sowohl zu „Ring“ als auch zu „Reifen“. Die KI fragt nach Kontext, etwa ob das Objekt an einem Fahrzeug montiert ist. Die Antwort gilt für diesen Fall. Eine ähnliche Kontur erhält keine pauschale Umbenennung. Zustände: offen, in Prüfung, durch Menschen geklärt, durch neue Evidenz geklärt, wiedereröffnet. Begründungen und sensible Bilder bleiben lokal.

## Zwölf Blöcke als Berichtsintervall

Beim geplanten [Sechs-Sekunden-Ziel](CHAIN_CONFIGURATION.md) ergeben zwölf Blöcke rechnerisch 72 Sekunden, 1.200 Fenster täglich und 438.000 jährlich je Instanz bei 365 Tagen. Die tatsächliche Dauer hängt von der Blockproduktion ab. Für mehrere Instanzen sollten spätere Sammelnachweise geprüft werden.

| Blockhöhe | Sollverhalten im lokalen Versuch |
|---|---|
| 1–11 | Bestätigter Ausgangsstand ist aktiv. Rückfragen dürfen gesammelt werden. |
| 12 | Fenster 1 schließt. Ein Bericht nennt den letzten abgeschlossenen Test samt Alter. Ohne neuen Test bleibt der alte Messzeitpunkt erhalten. |
| 13–23 | Eine freigegebene Auswahl darf nach bestätigtem Vorgänger in einer isolierten Epoche bearbeitet werden. Ein Bericht allein gibt keine Epoche frei. |
| 24 | Fenster 2 meldet den Kandidaten getrennt vom aktiven Stand. Bei fehlender Prüfung bleibt der Kandidat gesperrt. |
| Ausfall und Neustart | Ohne neue Blöcke keine neue Fensterhöhe. Nach einem Ausfall verpasste Fenster als Lücke melden. Keine erfundenen Messwerte oder doppelten Einträge. |

**Vorgeschlagener Bericht.** Version, Netzwerk und Genesis-Referenz, Instanz, Fensterende, tatsächliche Aufnahmehöhe, Vorgänger, aktive Version, optionale Kandidatenversion, Wissens- und Daten-Root, Verweis auf Änderungen, Prüfversion und Messzeitpunkt, aggregierte Konflikt- und Eskalationszahlen, Freigabestatus. Ein Eintrag für das abgeschlossene Fenster kann erst später in einen Block aufgenommen werden. Der Berichterstatter arbeitet außerhalb des Konsenses. Die KI besitzt keinen Validator- oder Freigabeschlüssel.

**Grenzen.** Ein Root belegt die Bindung an Daten. Die Verfügbarkeit der Daten, die Qualität des Trainings und die Richtigkeit einer Antwort brauchen jeweils eigene Nachweise. Keine Rohfragen, Bilddaten, Klarnamen, privaten Antworten oder leicht erratbaren Einzel-Hashes veröffentlichen. Kleine Gruppen bei Bedarf zusammenfassen. Die [63/37-Regel](HUMAN_SOVEREIGNTY_63_37.md) begrenzt definierte Kontrollrechte. Sie bestimmt weder die Wahrheit einer Antwort noch eine Abstimmungsschwelle für jeden Fall. Rechteausweitung bleibt rein menschlich. Aus diesem Entwurf folgt keine KI-Beteiligung am Konsens.

## Empfohlene erste Abnahme

- [ ] Einen unbekannten und einen mehrdeutigen Bildfall aus einem getrennten Testsatz korrekt zurückstellen.
- [ ] Eine menschliche Korrektur prüfen und nur für den passenden Kontext freigeben. Einen abgelehnten Fall ausschließen.
- [ ] Einen unabhängigen neuen Fall besser lösen, dabei zuvor gelöste Kontrollfälle und sinnvolle Enthaltungen erhalten. Bei zu kleiner Stichprobe keine allgemeine Verbesserung behaupten.
- [ ] Mit künstlichen Blockhöhen 11, 12, 12, 23, 24 und 48 genau drei unterschiedliche Berichte für 12, 24 und 48 sowie eine Lücke für 36 erzeugen.
- [ ] Bei fehlender Quittung, widersprüchlichem Vorgänger oder schlechtem Prüfergebnis die Aktivierung sperren. Neustart ohne doppelte Aufnahme prüfen.

Die erste Erprobung braucht weder einen laufenden Node noch eine Transaktion, einen Token-Transfer oder eine Änderung an der Genesis.

## Teilstand zu 8 und 13 · 20.12.2026

[Beispiele aus Lektüren](AI_WORD_REGISTER.md#beispiele-aus-lektüren) liefern lokale Rückfragen mit Quellenbezug und können nach Bestätigung als persönliche Belege wieder erscheinen. Das Wiedererkennen desselben Satzes prüft den Abruf. Für einen Transfernachweis fehlen unabhängige neue Sätze und ein Vergleich mit dem vorherigen Stand.


## 100-Block-Wissensstand und Recovery (Part 2)

22.12.2026 · Projektinhaber bestätigt 100-Block-Commitments als Ziel.
Die 12-Block-Lernberichte bleiben eine getrennte Beobachtungsebene;
die 100er-Grenze ist die Wiederherstellungs- und Verankerungsebene.
Bei 6 s Zielintervall sind das nominal 10 Minuten. Ausfall oder
verzögerte Aufnahme verändern nicht rückwirkend die Fenstergrenze.

**Knowledge Continuity Passport (zusätzliche Super-Idee):** Ein
versioniertes, domain-separiertes Commitment verbindet den tatsächlich
freigegebenen Wissensstand mit dem vorherigen Checkpoint, dem
Quellenregister, den Lern-/Bewertungsnachweisen und einem separat
verifizierten Wiederherstellungspaket. Ein zusätzlicher Checkpoint
kann einen älteren geprüften Stand wieder aktivieren, ohne Geschichte
zu überschreiben. Ein unveränderter Wissensstand bekommt keinen
erfundenen Lerngewinn; ein fehlendes Fenster bleibt als Lücke sichtbar.

- Katalog für modulare Quellenadapter: stabile Quellen-ID, Revision,
  Integritätsdigest, Schema, Lizenz/Zugriffsregel, Widerrufsstatus,
  Herkunft. Neue oder geänderte Quellen erst prüfen, dann eine neue
  Revision zulassen. Rohdaten, private Einzelhashes und Geheimnisse
  nicht auf die öffentliche Chain schreiben.
- Wiederherstellungspaket: Wissensgraph, erlaubte Quellenartefakte,
  Index/Schema, Modell- oder Konfigurationsartefakte soweit vorhanden,
  Laufzeit-/Abhängigkeitsversionen, freigegebene Regeln, Prüfberichte.
  Ein Hash ist kein Backup. Benötigt abrufbare, berechtigte Replikate,
  externe Pins und regelmäßige Restore-Drills. Bei fehlenden Artefakten
  keinen vollständigen Wiederaufbau behaupten.
- Kandidat und aktiver Stand getrennt; nur menschlich autorisierte
  Aktivierung nach Holdout, Counter-Mind und Regressionstest.
- Ziel für On-chain: Chain-/Genesis-Identität, Instanz, Schema, Fenster,
  tatsächliche Aufnahmehöhe, Vorgänger und gebündelte öffentliche
  Commitments. Kein Modelltraining, Netzwerkzugriff oder private
  Datenbeschaffung im Konsens; keine Validator- oder Mintrechte.
- Vor der ersten Aktivierung: kanonische Bytes und Go/Python-Vektoren,
  authentifizierter Signer, begrenzter Msg-/Keeper-/Genesis-Vertrag,
  Replay-/Lücken-/Rollback-/Versionsprüfung, Datenverfügbarkeit und
  unabhängige AppHash-Abnahme. Reuse bestehender Knowledge Genome V3,
  Registry, Bridge, Temporal Guard und Checkpoint-Vorarbeiten.

Der 100-Block-Takt legt keine physische Zeitgarantie fest. Ein
Checkpoint des abgeschlossenen Fensters kann erst in einer späteren
Höhe aufgenommen werden. Keine erzwungene Blockade der Blockproduktion
bei fehlender KI-Evidenz. Entwicklung zunächst offline, anschließend
isolierte native Testchain und erst nach separater Freigabe on-chain.


### Celestial Geometry Evidence Passport

[PFCS / CAF V1](FLOWER_OF_LIFE_COORDINATE_SYSTEM_V1.md) ergänzt die vorgesehenen 100-Block-Commitments um separat versionierte Geometrie-, Quellen-, Sternbild- und Ephemeriden-Nachweise. Die 12-Block-Berichte bleiben unverändert. Kein neuer Pflicht-State oder On-chain-Wiring in dieser Phase.


### Wachsende Auflösung und historische Sternkarten

[Celestial Resolution Lineage](FLOWER_OF_LIFE_COORDINATE_SYSTEM_V1.md#8-wachsender-himmel--progressive-celestial-resolution) ergänzt die vorgesehenen 100-Block-Passports um reproduzierbare View-Präfixe und Katalogreferenzen. Neue Ringe verbessern die mögliche Gitterauflösung, nicht die Quellenmessung. Historische Karten bleiben aus verifizierten Artefakten rekonstruierbar; kein On-chain-Wiring.


### Offline Celestial Recovery Passport candidate

[PFCS section 11](FLOWER_OF_LIFE_COORDINATE_SYSTEM_V1.md#11-celestial-source--recovery-engine) provides a bounded source/catalog/atlas/map recovery receipt. It may become one artifact of a future 100-block Knowledge Continuity Passport; it is not itself that checkpoint or a proof of source truth. Preserve original bytes, external pins and historical view extent.


### Zeitabhängiger Himmelsnachweis

[PFCS section 12](FLOWER_OF_LIFE_COORDINATE_SYSTEM_V1.md#12-wandering-stars--temporal-geometry-v1) adds a separately pinned ephemeris and exact TT time to the static recovery candidate. Astronomical times are not derived from the 100-block checkpoint clock. Original data availability and actual chain inclusion remain separate gates.


### Constellation reference evidence

[PFCS section 14](FLOWER_OF_LIFE_COORDINATE_SYSTEM_V1.md#14-constellation-engine--88-regionen-und-roman-atlas) supplies a candidate region-atlas pin for future knowledge receipts. It is not a chain state proof, and a classification requires a correctly transformed B1875 coordinate.


### Celestial hypothesis receipts

PFCS section 18 adds a local read-only report using existing commitment primitives, fixed ratio policy and same-catalog alternative triples. No independent holdout, training or promotion. Future checkpoint evidence must distinguish descriptive results from reviewed knowledge.


### Exact Flower symmetry evidence

PFCS section 20 adds a read-only D6 pattern fingerprint and exact invariant report. Same fingerprint means equivalence under the defined origin-centered dihedral operations, not equivalence of physical or linguistic meaning. No automatic knowledge promotion or on-chain integration.


### Knowledge Continuity Engine V1 — replayable research archive

Implemented in chain/ai-engine/knowledge/continuity.py and the explicit
local CLI knowledge_continuity.py. This first adapter covers the public
Celestial Lab and Flower symmetry studies, NOT the complete active AI,
private databases or model weights. Existing Genome V3 and registry
remain unchanged and are not yet imported into this format.

A capsule stores original catalogue bytes (base64), the catalogue pin,
normalized study requests, complete reports, and SHA-256 fingerprints of
the four participating Python source files. Replay requires compatible
software and regenerates both reports before accepting exact canonical
content. Software bytes and dependency environment are not archived by
this adapter; source fingerprints alone cannot restore the runtime.
The celestial calculation still uses descriptive floating point; a
different runtime may fail closed. No archive-supplied code is executed.

A separate versioned passport binds the content pin, claimed chain ID
and genesis root, window start/end, predecessor pin, number of missing
windows and initial/unchanged/changed status. Positive multiples of 100
only, no repeated or reversed windows, no cross-chain substitution.
A later window can reference earlier content without rewriting history.
No claimed learning gain, authenticated chain height, signature, inclusion,
active state or on-chain activation. 12-block reports are unaffected.

**Super-Idee — Replay-before-accept:** a valid hash is insufficient:
recalculate every archived study and reject semantic mismatches even
when somebody recomputes the outer hash. Verify the entire bounded
history against a separately retained tip. Maximum 64 entries / 8 MiB;
no in-place rewrite, exclusive local publication. This is a finite
prototype, not a production archival retention strategy. Next steps:
paged archival lineage, Genome V3 recovery adapter, explicit reviewed
active snapshot policy, Go cross-language envelope checks, signed
header anchoring and isolated keeper integration. No automatic uploads.

CLI from repo root: python3 -B chain/ai-engine/knowledge_continuity.py
append-demo --help ; verify --help. append-demo takes an explicit chain
identity, genesis root, study window end, independently retained
catalogue pin and new output path. Subsequent append requires prior
archive and its expected tip. No node connection. Keep archive and
tip in independent backups. Tests cover gaps, unchanged content,
recovery, changed inputs, semantic forgery, truncation, replay,
identity mismatches and exclusive publication. New CI required.


### Genome V3 recovery adapter — selected snapshot only

The new knowledge/genome_recovery.py and knowledge_genome_recovery.py
reuse the frozen V3 pin set, existing manifest, semantic validation,
proof generator and local commitment registry. The archive retains all
26 selected artifact contents (JSON values, not the original whitespace),
including the embedded V1 fallback, and rebuilds the exact V3 manifest,
proof bundle and receipt. Independent expected genome and recovery pins
are required; CLI fixes the existing reviewed genome identity. No new
genome or Merkle rules. Bounded files (8 MiB each) and archive (64 MiB).
Local-only: selected artifacts may contain sensitive or licensed content;
do not commit or publish recovered data. No archive-supplied paths or
executable code are used. Capture is explicit; restore requires a new
directory, rechecks the recovered tree through check_snapshot, and writes
a success marker only on completion. A failed/interrupted restore is
not an active snapshot; keep the original and a separate verified backup.

**Super-Idee — Dual Recovery Link:** a separate domain-separated link
binds a replay-verified 100-block study passport to the recovered Genome
V3 root and archive pin without rewriting any existing passport. This
is a local association, not proof the genome existed at that chain height.
The study history and frozen V3 hashes remain unchanged. Actual active
learning DBs, full runtime, source availability, model weights, signer,
chain inclusion, activation and retention at scale remain separate gates.

CLI: python3 -B chain/ai-engine/knowledge_genome_recovery.py --help
(capture, verify, restore, bind-study). Tests use the existing synthetic
V3 fixture and verify all 26 artifacts/proofs, semantic tamper rejection,
new-directory restore and replayed study binding. Real frozen artifact
contents remain on the owner's Mac and have not been accessed here.
New CI required.


### Infinite Knowledge Archive V1 — paged, content-addressed study history

The new knowledge/continuity_pages.py and knowledge_continuity_pages.py
reuse the unchanged V1 study receipt and semantic content replay rules.
The finite legacy archive can be imported without modifying its
passport pins. Each immutable page contains up to 128 original
passports and the previous page pin. Full study content is stored once
per content pin in a separate object directory. Repeated content,
including a historical return to an older content pin, does not
duplicate the content file. This applies to the public study adapter,
not the full private Genome V3 recovery bundle.

**Super-Idee — Content Reuse Ledger:** the original 100-block passport
remains the identity of a historical observation, while the independent
page pin selects an archive lineage and content pins identify reusable
payloads. No mutable HEAD, automatic fork choice or chain anchoring.
Retain the expected tail page pin independently. An old pin verifies an
old prefix, not necessarily the latest history. Exclusive publication
does not overwrite existing objects; interrupted writes may leave
unreferenced content blobs. No automatic deletion or garbage collection.

Verification walks the ancestry backwards, validates page sequence
and exact canonical bytes, recomputes every original passport, and
replays content with at most one adjacent-content cache. Historic
window lookup verifies the full selected prefix; a missing window is
not fabricated. Memory is bounded by page/content budgets, not by
history length. Verification remains linear, and append re-verifies
the preceding history. No authenticated random-access Merkle index,
production-scale performance claim, or distributed retention yet.
Page budget 256 KiB / 128 passports; content and distinct input content
per append 8 MiB. Default traversal limit 4096 pages, explicitly
configurable up to 1,000,000. The limits are engineering safeguards,
not a new monetary/chain maximum.

CLI: python3 -B chain/ai-engine/knowledge_continuity_pages.py --help
(import-v1, append-demo, verify, lookup). All operations local; append
requires explicit previous page pin (empty only for initial lineage).
Tests cover 131 original passports across three pages with one content
file, original passport preservation, a missing window, changed and
reused contents, truncated/missing pages, corruption, rehashed
semantic forgery, idempotent retry and scan limits. New CI required.

Next: Go cross-language envelope verification, authenticated history
index and independent chain anchors; private Genome recovery remains
separate. No active AI state, automatic scheduler, on-chain write,
reward or migration.


### Independent Go study verification

The existing x/ai/commitment package and knowledgeverify CLI now
accept the Python paged study archive through --study-pages ROOT
EXPECTED_TAIL. The Go verifier reads bounded content-addressed pages,
checks exact canonical ASCII/integer JSON (the current study profile),
SHA-256 domain separation, page sequence, passport reconstruction,
100-block window arithmetic, chain/genesis identity, gaps, change
labels and referenced content hashes. Duplicate keys, alternative
encodings, missing or corrupted objects and rehashed forged passport
fields fail closed. No mutable head or external network access.
The legacy Genome V3 proof and registry receipt verifier is unchanged.

**Super-Idee — Two-language verification boundary:** Go proves envelope
integrity relative to an external archive tail. Python separately
replays the actual celestial and Flower computations. The Go result
explicitly sets semantic_replay_verified=false, chain_anchor_verified=false
and stored_on_chain=false. Integrity is not a source-truth, availability
or learning-activation claim. The current content adapter uses only
ASCII strings and integer JSON numbers; other profiles must be versioned.

A fresh Python vector generator creates three pages, four passports
(windows 100,200,400,500), two unique contents and a historical return.
Go CI consumes those actual files, not a manually copied fixture.
Canonical encoding and corruption/rehashed-passport tests added.
The Go CLI uses a 4096-page scan limit; the library accepts a bounded
configurable limit. Linear verification remains a prototype, not
an authenticated random-access index. No consensus or migration.


### Knowledge Merkle Index V1 — verified archive membership

The new knowledge/continuity_index.py builds an exclusive local SQLite
index from a fully semantically replayed study-page prefix. The second
pass reads the same content-addressed pages, in reverse order, and
indexes records in ascending window order. Each record binds the
versioned row domain, window end, original passport pin, original
content pin and containing page pin. Reuses existing ordered-v1
Merkle leaf (0x00) and parent (0x01) rules; independent accumulator and
stored subtree root must agree. No passport/page hash changes.

The derived index stores aligned complete subtree hashes and an exact
window lookup. Proof generation retrieves the selected row and its
siblings without rescanning the historical archive. A partially filled
right subtree is reconstructed from aligned stored subtrees.
The manifest pins the root, count, archive tail, chain/genesis identity,
tip passport and last window. Keep this manifest pin independently;
a proof relative to a supplied arbitrary root is not trusted.
The builder must be trusted or independently rebuilt from the archive;
the manifest is not itself an authenticated chain anchor.

**Super-Idee — Portable Knowledge Witness:** Python exports a compact
historical membership proof; Go independently verifies the same
manifest pin, requested window, record identity, proof directions,
count and Merkle path. Verification needs neither the SQLite file
nor historical archive. Content availability and semantic replay
remain separate; no authenticated nonmembership proof yet.
A missing local row is explicitly not evidence that the window did
not exist. No active AI state, chain inclusion or activation.

CLI: python3 -B chain/ai-engine/knowledge_continuity_index.py --help
(build, prove, verify). Build requires explicit archive tail and new
SQLite path. Prove requires expected index pin and window; verify
accepts the exported proof JSON. Go CLI adds --study-index PROOF.json
EXPECTED_INDEX WINDOW. Tests compare all nine irregular-window proofs
against the existing ordered-v1 reference, reject wrong windows/pins,
mutations and corrupt nodes, rebuild the index, and verify a proof
after deleting the index. Fresh Python-to-Go CI vectors extend the
existing cross-check with an actual index proof.

Index creation still performs full-prefix semantic replay, stores
O(n) derived rows/nodes, and is bounded by the existing page traversal
limits. No incremental authenticated index updates, nonmembership
proofs, multi-machine benchmark, distributed retention, or mainnet
performance claim. New CI required. Next: authenticated signed
block anchors and explicit keeper/signer policy, after CI review.


### Signed Knowledge Anchor V1 — historical association, not publication

The existing checkpointverify command now supports
--knowledge-anchor SUCCESSOR INDEX NETWORK GENESIS WINDOW, accepting
a portable study index witness plus signed CometBFT commits and validator
sets for H and H+1. The expected successor hash, index manifest pin,
chain identity, configured pyramid genesis root and window are explicit
caller inputs. H must be a positive multiple of 100. The existing Go
membership verifier and signed-header verifier are reused without new
consensus rules. Checks cover exact heights, block and commit linkage,
next-validator-set hash, signed voting power and increasing header time.
The successor's AppHash represents state after H, not the AppHash
contained in H itself.

**Super-Idee — Dual Anchor Receipt:** separately bind the authenticated
header pair (relative to the retained successor) and the portable study
witness into a domain-separated association digest. Both input pins
must be retained independently. The receipt expressly does not prove
that a study existed at H, that the index builder was authorized, that
the supplied genesis root is proven by application state, or that any
knowledge hash was included on chain. It does not acquire an independent
trust root or perform light-client freshness/state sync checks.
Semantic replay, signer authorization, actual transaction inclusion,
keeper state and application-state proof remain distinct gates.

The cold-restore CI drill now generates an actual Python study witness
for window 100, captures signed blocks 100/101 from its disposable
node and peer, compares both Go-verified associations and checks the
successor AppHash. Negative cases include corrupted vote signature,
wrong successor/index/genesis/window and repeated header. Test design
uses existing signed testchain infrastructure; new execution evidence
and CI are required before acceptance. No live node access or migration.


### Native Knowledge Keeper V1 — isolated storage transition

The existing AI keeper now owns an additional private collections map
at new prefix 7. Window zero is reserved for its head pointer (8-byte
big endian); positive multiples of 100 address immutable checkpoint
records. The existing V3 receipt, model and learning-event prefixes
and hashes are unchanged. No protobuf message, service, EndBlock
scheduler or regular production app wiring is added.

The private submitCheckpoint transition compares the configured
authority, accepts only a positive window strictly earlier than the
current SDK block height, requires the expected prior registered
record pin, rejects duplicate/reversed windows and decreasing inclusion
heights, and independently verifies an existing portable Merkle witness
against the authority-supplied index pin. The witness manifest must
match SDK ChainID and the existing committed Pyramid genesis slot root.
The authority comparison is not SDK signer authentication. Index pins
are authority-approved assertions, not independently authenticated
archive construction, semantic replay, data availability, or proof of
historical knowledge existence. No use of network, Python, floating
point, signing, or private archive bytes in the state transition.

**Super-Idee — Dual Height Ledger:** retain historical window end and
actual inclusion height separately; bind the index, passport, content,
page and tail pins, authority, chain identity and previous registered
checkpoint hash in a distinct record digest. Count missing windows
without fabricating records. Future message admission must authenticate
the signer independently and define gas limits, policy and actual
execution mode; no automatic training/reward/activation. Cache-context
writes of the record and head are atomic, including outer rollback.

The old tagged KnowledgeGenesis export fails closed if any checkpoint
row exists (including an orphan head). It cannot silently lose new
state. Versioned checkpoint export/import with full history validation,
authenticated proof keys, signed transaction routing, a state proof
against H+1 for the ACTUAL inclusion height H, and disposable app
integration remain release prerequisites. No production migration.
Tests cover authority, invalid proof/pin/identity, earlier/future/repeated
windows, stale predecessor, gaps, rollback, record/head corruption,
legacy receipt coexistence and export refusal. Tests use synthetic
membership witnesses; real signed transaction and application-state
proofs are not yet exercised by this change. New CI required.


### Versioned Knowledge Checkpoint Recovery V1

The tagged AI keeper candidate now has separate ExportCheckpointGenesis
and InitCheckpointGenesis methods. They use canonical Go JSON with an
explicit archive schema, chain identity, configured Pyramid genesis
slot root, export height, existing validated KnowledgeGenesis protobuf
bytes (base64 in JSON), ordered checkpoint records and final record pin.
A detached domain-separated SHA-256 pin must be retained independently.
The old record digest, storage keys, original inclusion/window heights
and Genome V3 receipt are unchanged. The old AppModule genesis hook
still refuses populated checkpoint state; this is a separate candidate
codec, not an activated migration or replacement app genesis format.

**Super-Idee — Roundtrip Recovery Seal:** check full predecessor lineage,
window and inclusion height ordering, exact missing-window arithmetic,
record digests, fixed authority, network/root identity and final head.
Export validates the actual store head against its final ordered row;
orphan/stale heads are rejected. Import checks the expected archive
pin and canonical bytes, validates legacy state and all records,
requires an empty destination, and stages writes in a single cache.
Before committing, export the staged state at the ORIGINAL export
height and require byte-for-byte identity and the same detached pin.
No synthetic learning/checkpoint events are created during restoration.
A later import height is allowed on the same chain, never an earlier
height or a changed chain identity. Height resets, authority changes
and cross-chain migrations remain separate policies.

Limits: 100,000 checkpoint records / 64 MiB combined archive; the
existing legacy row budget also applies. These are candidate operational
limits, not long-term retention guarantees. This format restores
previously admitted state relative to an externally trusted export pin.
It does not retain the original membership witnesses, independently
authenticate the export against AppHash, or restore underlying research
archives, model weights, private learning stores or runtime dependencies.
A rehashed internally consistent counterfeit with a newly trusted pin
is not an independently proven state. Future authenticated state proof
and signed export authority remain mandatory.

Tests prepared for exact export/import/export, preserved legacy receipt,
historical heights, continuation after recovery, wrong pin/identity,
earlier import height, duplicate/missing/out-of-order rows, forged
predecessor/authority/height with recalculated digests, corrupt legacy
protobuf, stale/missing head and outer rollback. Empty archive supported.
No public transaction service, new app wiring, scheduler, on-chain
activation or live migration. New CI required. Next: authenticated SDK
message admission, disposable signed transaction tests, actual inclusion
height state proof, and explicit app genesis codec integration.


### Authenticated knowledge message candidate V1

Extend the existing tagged KnowledgeMsg and KnowledgeQuery protobuf
services with SubmitKnowledgeCheckpoint and exact-window Checkpoint.
Keep all existing message field numbers and service names unchanged.
The authority field has the Cosmos SDK signer annotation; the existing
message-service descriptor and isolated app registration generate and
register the new messages through the temporary Buf overlay. No generated
candidate bindings are committed over the existing generated files.
Regular production app wiring remains unchanged.

The message calls the private deterministic keeper transition, returns
its record digest and actual inclusion height. The handler rejects
oversized proofs (64 KiB), oversized authority strings and malformed
digest lengths before expensive verification. A provisional deterministic
verification gas charge of 50,000 + 10 per proof byte is added to normal
SDK/store gas. This is a candidate cost policy, not a measured or approved
mainnet fee schedule. Actual transaction authentication must be enforced
by SDK ante or authorized governance routing; the keeper does not infer
authority from an arbitrary valid signature. The query checks record
integrity, chain identity and inclusion height relative to its SDK
context and returns canonical record bytes, digest and inclusion height.
A query response alone is not a cryptographic state proof.

**Super-Idee — Witness Admission Envelope:** bind authority, historical
window, expected previous record, index pin and complete proof to a
single SDK sign document. The test signs and decodes real DIRECT-mode
transaction bytes using an ephemeral key; changing the chain or predecessor
invalidates the signature, and a valid signature does not grant the
default governance authority. Separate tests exercise handler gas
exhaustion without a write, bounds, query and duplicate rejection, and
the isolated app's registered message/query routes with cache rollback.
These tests do not deliver signed bytes through a live node's ante
handler or FinalizeBlock. That remains the next acceptance step.

CI coverage correction: scripts/test_ai_knowledge_tx.sh previously
selected only TestKnowledge in the keeper, excluding tagged
TestCheckpoint recovery tests. Expand the filter to both prefixes,
and explicitly select the new app router test. Therefore prior green
tagged CI is not evidence that the versioned checkpoint archive
roundtrip tests ran. New CI must confirm compilation of the regenerated
protobufs and execution of those tests. The legacy AppModule genesis
export guard remains active; full app recovery codec integration,
signed transaction delivery, real inclusion-height AppHash proofs,
gas calibration, and production authorization are still required.
No live migration.


### Signed Knowledge Transaction Drill V1

The existing temporary AI app overlay now runs a second, separate
test subprocess with an explicitly configured disposable account
authority instead of the default governance module authority.
The fixture uses the publicly known secp256k1 scalar 1 solely in the
test overlay and in-memory test genesis; never use this key or address
for production funds or authority. The ordinary app config and default
governance tests remain unchanged. A real Python-generated portable
knowledge witness for window 100 is passed into the test.

**Super-Idee — Transaction-to-Recovery Evidence Loop:** the isolated
ABCI app initializes the existing production Pyramid genesis fixture
with funded test accounts and a validator set, commits blocks 1–99,
then tests actual signed transaction bytes through SDK ante,
FinalizeBlock and Commit. Reject same-window admission (100), a
wrong-chain signature (101), a different valid account lacking authority
(102), insufficient gas (103), and a two-message duplicate that must
roll back both checkpoint writes (104). Admit the valid witness at
105, check gas, paid fee, account sequence, stored passport/content/
index identities and actual inclusion height. Reject raw transaction
replay and a freshly signed duplicate at 106–107. Copy the committed
synthetic DB to a fresh app, verify the record and commit ID and compare
AppHashes after block 108. Existing bank supply checks remain in place.

This is a prepared in-process SDK/ABCI integration test, not a live
CometBFT network broadcast or a signed consensus-header proof for its
blocks. The genesis file, production config and owner node are not
changed. The previous checkpoint archive roundtrip tests must also
run under the expanded tagged filter. New CI execution evidence is
required; do not infer acceptance from the test source. Actual
governance proposal delivery, production authority policy, gas
calibration, committed store-key/ICS23 membership proof against a
signed H+1 header, explicit application genesis codec integration and
multi-node recovery remain open. No automatic knowledge scheduler,
activation or live migration.


### Knowledge State Proof V1 — exact committed record

The new x/ai/stateproof package derives the exact collections key from
the existing checkpoint prefix and Uint64Key codec. Window 100 uses
070000000000000064 in the fixed AI store. It checks IAVL and multistore
membership against a separately retained 32-byte AppHash, fixed
store/key, bounded value and proof operations. It decodes the canonical
stored KnowledgeCheckpoint record, verifies its existing digest and
basic lineage fields, matches explicit expected network, genesis root,
authority, index/record pins, window and inclusion height, and verifies
the portable study witness against the stored passport/content/page
and tail pins. Original record digests and store layout are unchanged.

**Super-Idee — Inclusion Height Evidence Seal:** distinguish historical
study window W from actual inclusion height H. A proof of committed
state after H is rooted in the AppHash carried by signed block H+1.
The existing checkpointverify command now offers --knowledge-state
SUCCESSOR NETWORK GENESIS AUTHORITY INDEX RECORD WINDOW INCLUDED_HEIGHT
with a JSON evidence envelope (following, state, witness). It checks
the existing CometBFT signed-header verifier, external successor pin
and exact successor height before verifying the committed record.
The signer/authority, index and record pins are explicit expected
inputs, not identities learned from the untrusted envelope.

The signed ABCI drill is extended to query /store/ai/key with proof
at actual inclusion height 105, retain the committed root separately,
validate exact raw record bytes, reject altered key/value/root/height/
authority/window/witness and absent proof, and verify historical state
again after cold database restore. This is a prepared test of actual
application store membership, not yet successful CI execution evidence.
The signed-successor CLI has rejection tests; a positive real-network
knowledge submission and signed successor proof are still open.
The association-only verifier for window H/H+1 remains unchanged.

Membership establishes record existence in state relative to the
trusted root. It does not prove first appearance, earlier absence,
transaction inclusion or success, independent chain trust, a proven
genesis state, semantic truth, actual knowledge existence at W, or
active AI restoration. App genesis codec integration, actual network
governance/authority policy, scheduler, and long-term retention
remain separate. No migration or production wiring. New CI required.


### Knowledge Scheduler V1 — explicit offline work planning

The new knowledge/continuity_scheduler.py and knowledge_scheduler.py
provide a one-shot planning and preparation layer, outside consensus.
The existing 12-block learning reports, 100-block study passports,
page hashes, index format and native keeper are unchanged.
Inputs: explicit observed tip, network and genesis identity, independently
retained archive tail, and supplied keeper window and record pin.
None of the height/head observations are independently authenticated.
A window W becomes eligible at observed tip W+2 (the successor exists
and is historical). This deliberately conservative candidate policy
matches the existing recovery scheduler, not a consensus requirement.

Four actions: idle; capture_current (latest eligible window only);
prepare_existing (prioritize the selected archived tip over new capture);
reconcile_archive (keeper observation ahead of selected archive).
Missing windows are counted, never filled retroactively with current
knowledge. A same-window archive/keeper comparison does not authenticate
their content equivalence. There is no global latest-head discovery or
fork choice. An explicitly empty archive pin selects an initial lineage.

**Super-Idee — Gap-aware Knowledge Outbox:** a domain-separated plan
pin binds the supplied observations, selected archive and proposed
action. Explicit capture and prepare rederive the plan and reject
changed inputs. Capture replays the public Celestial/Flower study
and publishes one existing immutable archive page. It does not claim
the contents existed at the historical window. Prepare replays the
selected archive and checks the independently supplied index pin,
tip/count, identity, exact passport/content/page against the archive;
then exports an unsigned work envelope binding the expected previous
keeper record, portable proof and plan pin. It does not authenticate
the whole derived index independently, grant signing authority,
sign/broadcast or advance a mutable cursor. The operator retains
the returned archive pin separately and builds an index using the
existing index CLI. Identical retries are deterministic with identical
inputs; stale supplied observations may still be stale in reality.
Plan pins do not authorize any future capture parameters.

CLI: python3 -B chain/ai-engine/knowledge_scheduler.py --help
(plan, capture, prepare). Capture and prepare are explicit invocations;
prepare uses exclusive local output publication. No network calls,
background loop, automatic transaction, private learning database,
full active Genome capture or app changes. Tests cover 100/101/102
boundaries, missing windows after downtime, replay-safe identical retry,
pending archive priority, index binding, changed plan, wrong identity,
and keeper-ahead reconciliation. New CI required. Next: read-only
authenticated observation adapter, proof-backed keeper reconciliation,
operator approval and a local Explorer history/outbox view. Actual
scheduler polling, authority assignment, transaction inclusion and
signed network state proof require further acceptance.


### Proof-backed Knowledge Observation V1 — nonempty keeper head

The existing stateproof package verifies a nonempty keeper head
pointer (reserved key 070000000000000000) and its selected record
against the SAME retained AppHash. The fixed eight-byte head pointer
selects a positive 100-block window; record identity is derived from
proven state, and the original witness, record digest, expected
chain/genesis/authority and lineage fields are checked. The existing
inclusion-height-only Verify API is unchanged. The new head verifier
also permits a later state height, without altering the recorded
inclusion height. Empty/absent head is deliberately unsupported
until authenticated nonmembership is implemented.

**Super-Idee — Twin-root Reconciliation Gate:** use the existing
adjacent signed-header verifier with an independently retained
starting hash, explicit verification time/trusting period and
expected last height T (2–129 headers, up to 128 transitions).
Verify the keeper head and record against the AppHash of T,
representing application state after T-1. Compare the locally
replayed archive's passport and content at the proven keeper
window. If missing, behind or conflicting, override the proposed
scheduler action with reconcile_archive, without altering the
original scheduler plan digest or deleting any data. This is a
passport/content comparison, not page-lineage equivalence or
full active-genome verification. The plan remains advisory.

checkpointverify --knowledge-head ANCHOR NETWORK GENESIS AUTHORITY
AS_OF TRUST_SECONDS LAST_HEIGHT accepts entries/head/record/witness.
chain/scripts/knowledge_observation.py --help supports an offline
evidence envelope or read-only loopback RPC capture for explicitly
requested historical heights and a supplied witness. The same Go
verification is mandatory in both paths; RPC status is only a
capture preflight. Evidence and observation plan hashes are reported,
no mutable cursor or automatic actions. The operator must independently
retain the anchor, verify actual freshness/time policy and archive
tail, and supply the correct authorized identity. No proof of the
latest global network tip, independent genesis state, absent head,
historical scientific truth, or authorization to execute a plan.
A stale but valid historical observation does not authorize submission.
No automatic signing, polling, broadcast or migration.

Tests extend the isolated signed ABCI drill to actual IAVL/multistore
head and record membership at height 107 (record included at 105),
rejecting altered pointers, mixed roots, record-as-head and earlier
state height. New CLI rejection tests and Python mocked RPC/
reconciliation tests wired into CI. Positive combined signed
network observation and fresh independent trust acquisition remain
open; new CI required. Next: read-only Knowledge History Explorer
with explicit evidence labels, authenticated empty-head handling
and full real-network proof-backed observation acceptance.


### Knowledge History Center V1 — local evidence inspection

The existing local Explorer now links to knowledge-history.html.
The browser accepts only explicitly selected public study page/content
JSON objects and an independently retained tail page pin. No archive
file upload, network lookup, private learning store or keeper access.
The browser recomputes canonical ASCII/integer JSON object pins and
every original passport, verifies the complete selected page ancestry,
identity, window ordering, gap arithmetic, content references and
change labels. Reject incomplete, unrelated, malformed or corrupted
object sets. Limits: 64 pages, 256 files, 8 MiB total, 128 rows per
display page; use the existing CLI for larger archives.

The responsive history view displays exact window search, archived
passport/content/page pins, model extent, catalogue and symmetry
references, counts of unique/changed/unchanged content and missing
windows. These are archive statistics, not a measure of AI intelligence
or proof of absent chain state. An optional portable index witness is
checked in-browser against a separately retained index manifest pin,
selected archive row, count, tip and Merkle path. This is membership,
not full index reconstruction. A changed selection or input invalidates
the previous result. Exported review JSON labels semantic replay,
chain anchor, on-chain storage and active knowledge as unverified/false.
Full Python research replay and Go signed state proofs remain separate
tools; no browser claim of source truth or latest network state.

**Super-Idee — Evidence Lens:** show the archive integrity and optional
membership check separately from semantic replay and on-chain
authentication; never turn a valid file hash into a scientific or
blockchain truth claim. Mobile Chrome CI is extended to generate a real
Python archive/index fixture, import its five content-addressed objects,
check counts, gaps, exact historical lookup, witness, download, selection
reset and tampered/missing objects. Static routes are read-only.
New CI execution required. No live migration, autonomous scheduler,
keeper activation, or new production P0 approval.


### Authenticated Empty Keeper V1 — namespace nonmembership

The existing checkpoint storage prefix 07 remains unchanged. The new
stateproof.VerifyEmpty verifies a direct IAVL nonmembership proof at
the exact lower bound (single byte 07), followed by the AI multistore
membership proof against a separately retained AppHash. Unlike proving
only the absence of the window-zero head pointer, the verifier checks
the authenticated adjacent neighbors: the right neighbor must be
outside the checkpoint prefix (or a verified right edge), and the
left neighbor must be strictly below the lower bound. Consequently
a valid proof of absence of the bare prefix key in a populated
checkpoint namespace is insufficient. All operation types, keys,
proof sizes and empty response value are checked; the existing SDK
proof runtime validates the cryptographic nonmembership and root.

**Super-Idee — Namespace Absence Seal:** an authenticated first-cycle
plan requires proof of absence of every checkpoint key at one
observed historical state, not just a missing pointer or an empty
RPC response. This catches orphaned records as well as a normal
nonempty namespace. The existing --knowledge-head command now
accepts explicit null record and witness fields for this separate
absence mode and returns mutually exclusive nonempty/empty flags.
The signed adjacent header sequence and external anchor requirements
remain unchanged. The read-only knowledge_observation.py --empty
RPC option queries only the namespace lower bound at T-1, and after
Go verification may plan from keeper window zero. Offline evidence
also supports explicit null record and witness. No signing, writes,
submission authority or automatic fallback to empty state.

The isolated signed ABCI test is extended with a valid legacy
knowledge registration at block 2, so the existing AI IAVL store
contains a genuine non-checkpoint leaf before the first checkpoint.
At block 104 after the rejected double message, verify actual
nonmembership; at 107 reject a valid bare-key absence proof whose
adjacent neighbor is in the populated namespace. Reject missing
proof, wrong root/key/value, a membership proof and a stale proof
against a changed root. Recheck historical absence after cold restore.
Python tests exercise explicit absence capture and advisory planning.
New CI execution required.

Limitations: an entirely empty IAVL tree may not generate the required
proof. A missing AI store, unsupported backend, absent proof or RPC
failure is not a certificate. No new sentinel is silently inserted
and no store migration is performed. Proofs establish absence at a
specific retained state root, not global latest tip, genesis identity,
independent anchor trust, or future emptiness. The positive combined
signed network observation, actual first network transaction and
production admission remain open. No P0 gate closed.


### Real Network Knowledge Cycle V1 — disposable four-validator drill

The isolated AI protobuf/app overlay driver now supports --network.
It builds a disposable tagged chaind with an additional exact-home
constructor guard, and a separate ordinary checkpointverify binary.
The new chain/scripts/knowledge_network_drill.py creates four
equal-power validators, a unique fixture chain ID, temporary homes,
loopback ports and the canonical Pyramid genesis fixture. It reuses
the existing publicly known test-only scalar 1 account authority in
the signed overlay, funded only in that disposable genesis. Never
use this account in production. No operator home, RPC, key or
external network target accepted by the drill. Temporary files,
processes and binaries are removed on exit. The regular app, default
governance authority, genesis artifacts and native monetary tests
remain unchanged.

**Super-Idee — End-to-End Knowledge Evidence Circuit:** use a signed
legacy registration to make the AI IAVL store provable before the
first checkpoint, observe the empty checkpoint namespace through
signed historical headers 101/102 and compare two nodes. Run the
actual scheduler and semantic research replay, build the local
archive and Merkle index, then prepare the unsigned work envelope.
The fixture explicitly signs and broadcasts the corresponding SDK
message through the real node CLI and RPC. Record actual inclusion
height H rather than force H=100. Verify transaction inclusion/code
and committed AI store membership against the signed successor H+1,
then verify the keeper head with an adjacent header sequence back to
the initial retained fixture anchor. Compare reports from two
validators, reconcile the local passport/content, reject a newly
signed duplicate and a distinct unauthorized signer, and compare
unchanged record bytes on all four nodes. Output the actual receipt,
record/index/work pins and state proof report only on success.

The fixture uses the existing single-transaction receipt profile
(one isolated transaction in each relevant block), bounded adjacent
header verification and explicit temporary trust anchors acquired
from two local processes. These are not independently administered
validators or independent trust roots. CI adds a bounded 18-minute
step after the isolated app tests. Execution evidence is still
required; the test source is not proof of success. No autonomous
production signing or submission, persistent service, active Genome
checkpoint, signed export authority, live migration or P0 closure.
The next acceptance step is actual green network CI and preservation
of the resulting evidence before extending to multiple 100-block
cycles or active knowledge recovery.


### Continuous Knowledge Evolution V1 — multi-epoch network continuity

Acceptance evidence for the preceding first-cycle fixture:
commit fa9c51c3407289bf39c93d8680149903e1aeae05,
repository run 51138699326 and Go run 51138699266 fully passed.
Job 157928324354 recorded fixture network
inpinity-knowledge-e01d7e1cbcdc, legacy registration at 7,
window 100 included at 105, successor 106, signed power 400/400,
four matching final records.
Record pin 90beff80a7d8ede79ab89358ae92e6f4bc6ab4593ebee5ba9e2c5f25794896db.
Transaction hash 4bef7f29d06510126dd3579557f04f94dbaf25dd6974ace9f22f2ecbc41c370e.
Initial anchor 22901d06486afb0426fd1fe3a34d8331d4e27213d1f6164757251d74191091f1;
inclusion successor e114d432cf0056f36801107fb545608aed8a5fb280987023d351cccd33284f4e.
See https://github.com/Xpective/inpinity-pyramid/actions/runs/51138699266/job/157928324354.
These are reported successful disposable CI results, not an independently
retained mainnet trust certificate or full portable evidence archive.

Extend the same network fixture through windows 200, 400 and 500.
Window 200 uses identical public study inputs as 100, window 300 is
intentionally skipped, 400 changes model extent, and 500 returns to
the initial inputs. The expected archive has four immutable passports,
four pages and only two content-addressed blobs. Content change
labels describe reproducible study inputs, not learned intelligence.
The on-chain keeper records actual inclusion heights and predecessor
pins; missing-window counts agree with the locally replayed archive.
A newly signed stale predecessor for 200 must be rejected before
the correct submission. All four original records are compared
at the final committed height on all four validator processes.
The fourth validator restarts from its existing disposable home
during the deliberately skipped study interval. Its original
historical state proofs are then reverified at each inclusion height.

**Super-Idee — Rolling Verified Knowledge Horizon:** retain the last
successfully verified header hash/height, advance in bounded adjacent
segments of at most 128 transitions and require matching proof reports
from two local nodes before updating the retained reference. The
intermediate observation at 302 advances trust only, without research
capture or checkpoint submission. The next eligible window is 400,
with one missing capture/submission window, never fabricated backfill.
The full chain of retained segment pins links to the original fixture
anchor. The retained cursor is in-memory for this test, not yet a
persistent crash-safe production light-client store. The extended
test additionally verifies original inclusion-height membership
and signed transaction codes, without assuming the later head can
replace earlier records. Original first-cycle summary is retained.

New network CI required for this extension. CI allows a bounded
longer run for 500+ actual blocks. No new consensus code, production
authority, automatic live submission, active learning state, migration,
or P0 closure. Four processes on one host do not constitute independent
administrators. Next acceptance: green multi-epoch network evidence;
then a bounded persistent verified observation/evidence export for
the History Center and the separately reviewed active-knowledge
continuity profile. F1–F6 and H1–H10 remain release priorities.


### Persistent Observation Journal V1 — replayable retained horizon

New chain/scripts/knowledge_observation_store.py stores complete pairs
of public signed-header/AI-state evidence in immutable content-addressed
segment files. The policy fixes network, configured genesis root,
authority, initial anchor height/hash and trusting period; CLI requires
an independently retained policy pin and selected journal tail. Each
segment binds its policy pin, previous segment, sequence, starting
height/hash, terminal height, explicit original verification time,
both evidence captures and the derived report. No mutable HEAD,
automatic branch selection, network access or signing in this tool.

**Super-Idee — Replayable Trust Journal:** recovery traverses the
selected hash lineage and re-runs the ordinary Go observation verifier
on both evidence captures in ascending order, checking their results
against each other and the stored report. Start/terminal heights,
bounded adjacent range, monotonic verification times, network/authority,
record immutability and non-regressing observed keeper window are
checked. A nonempty observed head cannot revert to empty. Observed
successive record links are checked when the new record directly
references the last observed record; unobserved intermediate records
are not claimed verified. The resulting block pin is derived from
cryptographic verification, not trusted from a cached cursor. Append
replays the selected prefix, then verifies each new segment before
exclusive fsync/link publication. The caller retains the new tail
independently; a failed batch may leave unreferenced objects but
cannot overwrite a previous selection. Local trusted directory
assumption applies; no adversarial concurrent filesystem guarantee.

Bounds: 64 segments, 128 adjacent transitions per segment, up to 32 MiB
per evidence capture and 128 MiB aggregate canonical segment bytes.
This is a bounded recovery candidate, not an infinite light-client
database; incremental authenticated compaction/rotation remains open.
The operator must keep original policy and tail independently, and
must verify current freshness before any new action. Replaying a
historical verification time does NOT refresh an expired anchor or
prove the latest network state. Matching evidence captures do not
prove independent peer identities or operators. No production trust
acquisition, authorization, consensus changes or active learning.

CLI: python3 -B chain/scripts/knowledge_observation_store.py --help.
Use explicit policy JSON, --expect-policy and --expect, plus append
with primary/peer evidence, terminal height and verification time,
or verify for offline recovery. The review JSON retains explicit
historical-only/freshness/authority labels. Full transaction receipts,
separate inclusion-height evidence and private model/learning data
are not included in the observation journal. The network drill is
extended to retain actual paired captures, persist an initial prefix,
reload it, append the remaining segments, and verify the whole
journal with the existing Go tool. Unit tests mock only the verifier
boundary for filesystem lineage, rehashed report, peer mismatch,
time regression, rollback and corruption checks. New CI acceptance
required. No migration.


### Knowledge Evidence Vault V1 — portable verified public history

Acceptance of preceding multi-epoch fixture: a09d4f6 repository
51141451705 and Go 51141451781 passed; job 157937969812 reported
network inpinity-knowledge-7b5ef878038e, windows 100/200/400/500
included at 105/209/406/505, two distinct content pins, explicit
gap 300, 16 validator record comparisons and four original historical
proofs on the restarted validator. See
https://github.com/Xpective/inpinity-pyramid/actions/runs/51141451781/job/157937969812.
These are disposable CI results, not independent mainnet trust.
a6e6716 journal repository CI 51143297227 passed; network replay
51143297170 in progress at review.

The new chain/scripts/knowledge_evidence_vault.py builds a bounded
canonical JSON package from explicitly selected research archive
and observation journal tails, original policy, and raw successful
transaction evidence keyed by historical window. Only reachable
public content/page/journal objects are included; no private wallet,
validator, model weights, or active learning stores are collected.
An external policy pin and vault pin select the package. Verify
reconstructs fixed paths in a fresh temporary directory, replays
the entire public research archive and both journal proof streams,
requires an initial proven empty namespace and an exact inclusion
successor observation for each subsequent admitted record. All
observed record predecessor links must be contiguous, and archive
passport/content/page identity and gap arithmetic must match.
Missing research windows are allowed, missing admitted records are not.
No claim of a globally latest history or independent chain trust.

**Super-Idee — Transaction-State-Archive Evidence Seal:** add the
ordinary Go verifier mode --knowledge-tx SUCCESSOR. It verifies
successful single-transaction inclusion and consensus code against
the retained successor, decodes the SDK TxRaw/TxBody/AuthInfo and
requires one direct secp256k1 account signer whose key address
matches the proven authority, one exact canonical protobuf
MsgSubmitKnowledgeCheckpoint, and byte-identical witness, window,
predecessor and index fields. The expected message is reconstructed
from the proven record and admission witness by the vault, not taken
from a transaction description. The transaction and state proofs must
share the same signed successor and AppHash. This deliberately narrow
direct-account fixture profile does not support governance proposals,
multisig or arbitrary protobuf serialization variants. Consensus
success is the ante-authentication source; no independent signature
replay, fee proof or before-state proof of first appearance.

The CLI supports build, verify and restore into a fresh directory.
Verify checks the detached pins and complete selected object coverage;
restore writes only after verification and refuses an existing
destination. Publication of a package is exclusive; restore is not a
crash-atomic filesystem transaction. Limits: 192 MiB canonical JSON,
256 objects, 64 study rows and the original journal limits. Bounded
offline public evidence package only; no live migration, active AI
restoration, independent trust acquisition, full transaction-history
archive or automatic authority. The network drill retains successful
transaction bytes, exports and reads back the package, restores its
objects and checks all four actual transaction hashes. Unit tests
cover message encoding, modified fields, missing/forged objects,
wrong pins and exclusive paths (Python cryptographic boundary mocked;
network uses actual proof tools). New CI required. Next: read-only
verified review import in the History Center and separately reviewed
active learning checkpoint profile. F1–F6 and H1–H10 remain release
priorities.


### Active Lesson Core Snapshot V1 — private recoverable learning

The new knowledge/active_snapshot.py and active_knowledge_snapshot.py
capture an explicitly selected existing lesson-core SQLite database
using one read-only transaction and a separately retained expected
lesson head. They preserve the ordered actual lesson payloads and
every historical head, replay the existing Core.apply transition,
and regenerate its state, context/review index, feature index and
due-review commitments. No change to Core, Genome V3, old research
passports or the public checkpoint schema. Empty existing ledgers
are supported; a missing file is not silently treated as empty.
A bounded 4096-lesson / 64 MiB snapshot uses a detached domain-separated
pin, selected replay source-file hashes, Python implementation/version
and Unicode version. It fails closed for a mismatching runtime.
This fingerprint does not archive a full interpreter, all transitive
dependencies, external databases or model weights.

Restore requires the independent snapshot and lesson head pins,
replays into a newly created fixed lessons.sqlite, then captures the
restored database and demands exact snapshot equality before writing
a recovery review. No existing directory is overwritten. Recovery is
not crash-atomic activation of the active AI. The snapshot contains
PLAINTEXT private lessons and source labels; keep the directory and
file private, do not commit them to Git, upload to the public Vault
or publish them on chain. No encryption or automatic backup service
is provided. Unit tests prepare actual context lessons, conflicting
labels, correction, exact prediction/history/Merkle proof/review
reconstruction, subsequent explicit learning on both copies,
missing ledger, changed source fingerprint, tampering and exclusive
restore/publication tests. New CI acceptance required.

**Super-Idee — Private Learning Continuity Seal:** separate the private
replayable snapshot from the public Knowledge Evidence Vault.
chain/scripts/active_knowledge_link.py independently reruns both
verifiers, selects an exact admitted public window, then creates a
local association containing the private snapshot/head/root/version,
public vault/policy/record/passport pins and a 256-bit random nonce.
The CLI retains the opening locally and prints only the association
hash and public window plus explicit limitation flags. A caller can
verify the same opening with the original snapshot/vault and pins.
No private text or private snapshot pin is added to the public Vault.
The salted association is a future commitment candidate, NOT a
transaction or proof that learning existed at the earlier window.
Never infer historical capture time from a retrospective association.
No signing, activation, on-chain state mutation, automatic learning
or migration. CLI: python3 -B chain/ai-engine/active_knowledge_snapshot.py
--help; python3 -B chain/scripts/active_knowledge_link.py --help.

The existing disposable multi-epoch network test is extended with a
synthetic lesson ledger and local association to its actual verified
window 500. No operator data is read by CI. The Python link unit test
mocks the public verification boundary; the network candidate
exercises the full vault verifier. Remaining work includes the
separate Memory evidence ledger and its referenced artifacts,
dictionary/source snapshots and model artifacts, coherent multi-store
capture, explicit consent/authorization and privacy-preserving native
commitment admission, recovery on a pinned compatible runtime, and
controlled autonomous scheduling. Full active AI state is NOT yet
covered. F1–F6 and H1–H10 remain release priorities; no P0 gate closed.


### Active Knowledge Memory Snapshot V1 — evidence and recall continuity

The new knowledge/memory_snapshot.py and active_memory_snapshot.py
capture an explicitly selected existing Memory SQLite ledger in
a read-only transaction. The original Memory checkpoint pin is
mandatory. Replay uses Memory.append, preserving the existing digest
format, ordered claims, sources, statuses and previous references,
including conflicting reviews. Require contiguous original sequence
numbers, unique digests, exact record fields and matching external
checkpoint; no silent normalization of a damaged ledger. No changes
to the existing Memory implementation, Lesson Core or Genome V3.

**Super-Idee — Recall Dependency Closure:** for the existing
semantic_learning/v1 source_recall_attempt and semantic_learning/v2
source_recall_session profiles, collect the referenced evaluation
and curriculum JSON objects by their original content pins from
the explicitly selected artifact directory. Reject missing, altered,
unrelated or unsafe objects. Recompute the original evaluation from
curriculum and answers, verify session identities, and rebuild the
adaptive schedules using the existing planner. Multiple sessions
with identical answers preserve their distinct session identities.
The original Memory digest and recall reports remain unchanged.
Other evidence record types are preserved in full but their external
artifact dependencies are not resolved; count them separately.
This is source-recall replay, not verification of the original
source's truth, curriculum provenance or semantic mastery.

Snapshot limits: 8192 ledger rows, 4096 distinct recall artifacts,
8 MiB per object, 64 MiB total canonical JSON. Selected runtime
source hashes, Python and Unicode versions are pinned. The runtime
fingerprint does not bundle an interpreter or all dependencies.
The snapshot contains private plaintext claims and answers and
must not be uploaded to Git or the public Evidence Vault.
Use detached snapshot and original Memory checkpoint pins. Restore
into a new directory containing memory.sqlite, recall-artifacts
and RECOVERY_VERIFIED.json, replay and recapture before declaring
success. No live activation, encryption, or crash-atomic switching.
The current ledger and content-addressed artifacts are not captured
in a shared transaction; the explicit pinned references are checked
after the ledger read. No coherent atomic cross-store AI snapshot
is claimed.

CLI: python3 -B chain/ai-engine/active_memory_snapshot.py --help.
Regression tests cover contradictory reviews, legacy recall plus
two distinct sessions, adaptive schedule replay, subsequent matching
session commits, empty existing ledger, missing file/artifacts,
tampering and exclusive restoration. The disposable network fixture
also prepares an isolated Memory database and verifies the recovered
adaptive plan through the actual existing history/planner APIs.
No operator data is read. New CI acceptance required.

Next: dictionary/source and model artifact snapshots, followed by
an explicitly coordinated multi-store manifest and encrypted private
backup profile. A future native privacy-preserving commitment needs
separate admission and network evidence. No automatic publication,
on-chain mutation, live migration or P0 closure. F1–F6 and H1–H10
remain release priorities.


### Local visual knowledge continuity preflight

Before further private Genome components, restore access to the existing InpImage/Vision Studio and make the optional server visual-memory service explicitly selectable. Browser examples and Python visual episodes are separate state stores. Neither is included in the public Vault or the current Lesson Core/Memory snapshots. See [Explorer Live V1](EXPLORER_LIVE_V1.md#local-inpimage-access-and-image-memory-continuity).


### Active Visual Memory Snapshot V1 — private dual-store recovery

The 9eb7fdb Go CI 51150195002 passed. Repository CI 51150195042
failed in the new focused image browser test at the 390px horizontal
overflow assertion, after direct generator navigation, four different
style renders and PNG download had passed. All preceding slot,
celestial and history browser checks passed. The new CSS candidate
bounds the intrinsic grid, selects, action links and construction
canvas without hiding overflow or changing source raster dimensions.
Retain the strict viewport assertion, add offending element
diagnostics and test the original geometric construction as well.
New browser CI acceptance required. 3347934 Memory repository and
network CI both passed.

**Super-Idee — Dual Visual Recovery:** the new private
knowledge/visual_snapshot.py and active_visual_snapshot.py support
explicit capture of either or both existing visual stores:
(1) the Python visual-memory/examples.sqlite database, including
surviving image descriptors, revision IDs, displayed suggestions,
review rows, timestamps and SQLite review sequence watermark;
(2) an existing inpinity-visual-examples-v1 JSON export from the
original browser. The browser data is validated and normalized by
the existing Node Vision mergeExamples implementation (including
mosaics, crops, glyphs and perspective metadata); Node is required
only when browser data is included. Do not mix the stores by
inventing associations or overwrite old browser models. Capture
uses a read-only SQLite transaction, integrity/schema/foreign-key
checks and explicit bounded columns. Materialize in a new database
and compare the captured rows, current review/motif projection and
statistics. Preserve sequence gaps including deleted reviews' high
watermark; do not claim to reconstruct deleted review content or
historical suggestions from incomplete observation history.

Limits: 4096 server images, 8192 surviving reviews, 2 MiB browser
export, 64 MiB total canonical snapshot. Source fingerprints pin the
existing visual-memory, Vision, TriPixel and InpImage implementations.
A detached snapshot SHA-256 pin is required for verification and
restore, not an independently authenticated pre-capture database
root. Snapshot capture is not atomic across browser and server.
No original image rasters or model weights, complete historical
review replay, external source truth, on-chain commitments, or
full active AI state are claimed. Existing private descriptors and
notes are plaintext; keep backups outside Git/public Vault and
do not share them. No encryption or automatic activation.

Local example (after exporting the original browser data through
Bildwerkstatt / Bildwissen sichern):

```bash
umask 077
mkdir -p "$HOME/.inpinity-private-backups"
python3 -B chain/ai-engine/active_visual_snapshot.py capture \
  --db "$HOME/.inpinity-ai/visual-memory/examples.sqlite" \
  --browser-export "$HOME/Downloads/inpinity-bildwissen.json" \
  --output "$HOME/.inpinity-private-backups/visual-v1.json"
```

Omit either input option if that store is not available; never
create a missing input database. Retain the returned snapshot_sha256
separately. Verify with verify --file FILE --expect PIN. Restore with
restore --file FILE --expect PIN --destination NEW_DIRECTORY.
The output contains the selected fixed visual-memory/examples.sqlite
and/or compatible inpinity-bildwissen.json and recovery review.
Browser import is still the explicit existing Bildwissen
zusammenführen action. No automatic copy into an active AI home.
Tests exercise real Python visual observations/corrections, deletion
watermark, motif lookup and continued review on both copies, exact
capture equality, old browser perspective examples, tamper rejection,
missing file and exclusive output. New CI acceptance required.
Next: dictionary/source artifacts and a coherent multi-store
manifest, private encryption and reviewed native commitment profile.
No P0 closure or live migration; F1–F6 and H1–H10 remain binding.


### Active Dictionary Source Recovery V1 — original-source replay

2806d72 repository CI 51153860338 passed, including the corrected
mobile InpImage browser check and visual snapshot tests. Go
51153860382 was still in progress at review. Preserve all existing
dictionary Registry, normalization and JSONL importer semantics.

**Super-Idee — Source-to-Lexicon Replay Seal:** the new
knowledge/dictionary_snapshot.py and active_dictionary_snapshot.py
capture an existing explicitly selected dictionary SQLite registry
in one read-only transaction. Fingerprint all three canonical
tables in primary-key order with domain-separated, length-framed
row SHA-256 streams: source metadata, accepted entries (including
original payload/line/normalized word), and rejected entries.
Require the existing Registry schema, database integrity and no
orphan source records. Capture requires explicit source-ID-to-local-
file mapping covering the entire registry; inventory prints the
registered IDs, hashes, language, attribution and accepted/rejected
counts. No filename guessing, automatic downloads, or upstream
license assertions.

Copy actual original JSONL or gzip-compressed JSONL bytes into
fixed digest-addressed source objects, verifying the registered
raw SHA-256. Deduplicate identical objects of the same format.
Use streaming files instead of embedding large corpora in JSON.
Preflight compressed expansion and individual line sizes, then
rebuild a fresh SQLite registry with the original Registry.ingest
and expected accepted+rejected count. Demand exact equality of
the three ordered table fingerprints before publication of a
canonical manifest. Preserve original language filtering, line
numbers, normalization, rejected records, attribution, and
existing source IDs. Manifest includes selected implementation,
Python and Unicode fingerprints; it does not contain a complete
runtime environment. A separate retained manifest pin is required
for verify and restore. Restore builds a new dictionary.sqlite
and a recovery review; it never replaces the live dictionary.
No untrusted code or archive-supplied path is executed. A local
trusted directory and non-concurrent modification assumption
applies. Package publication is not a crash-atomic transaction.

V1 bounded budgets: 64 source registrations, 8 GiB per raw
object, 32 GiB unique raw objects, 64 GiB expanded source bytes,
20 million expanded lines and up to 20 million accepted/rejected
rows per respective table, 8 MiB per raw line/canonical DB row,
1 MiB manifest. Actual disk and runtime needs depend on the
corpus and may exceed available resources; do not infer production
scale performance from the small synthetic tests. The original
importer's per-source checks remain unchanged. The archive covers
the exact imported source files (including language subsets),
not necessarily the upstream unsplit corpus, PDF sources, model
weights or original external source manifests. No source truth,
license clearance, independently authenticated pre-capture state,
full AI state, live activation or blockchain storage claimed.
Store only locally with appropriate permissions and licensing;
no corpus or private data is published to GitHub.

CLI:
```bash
python3 -B chain/ai-engine/active_dictionary_snapshot.py inventory --db DB
python3 -B chain/ai-engine/active_dictionary_snapshot.py capture --db DB --sources MAP.json --output NEW_PACKAGE
python3 -B chain/ai-engine/active_dictionary_snapshot.py verify --package PACKAGE --expect PIN
python3 -B chain/ai-engine/active_dictionary_snapshot.py restore --package PACKAGE --expect PIN --destination NEW_DIRECTORY
```
MAP.json is a local JSON object mapping every exact registered
source ID to its existing original imported file. Use inventory
to discover those IDs. New tests exercise real German/Hebrew
fixture ingestion, gzip and plain sources, preserved rejected
rows, exact search results after restoration, modified database
rows, altered bytes, absent sources and exclusive destinations.
New CI required. Next: model artifact inventory and dependency
closure, unified multi-store manifest and encrypted local backup.
No P0 closure or live migration; F1–F6 and H1–H10 remain binding.


### Active Model Artifact Recovery V1 — character model dependency replay

2806d72 repository and Go CI fully passed (51153860338 / 51153860382).
38189ee dictionary repository CI 51155848368 passed; Go 51155848183 not fully accepted at review.
The existing learning_cycle.py generates Bigram character model
reports (artifact schema 1); evolution_engine.py generates
generation-2 NGram reports (artifact schema 2, order 2, 3 or 4)
with an original baseline report reference. Preserve these existing
implementations, report hashes, model hashes and historical Genome
V1/V2/V3 formats. These are statistical character models, not
neural language model checkpoints.

**Super-Idee — Model Dependency Replay Seal:** the new
knowledge/model_snapshot.py and active_model_snapshot.py accept
explicit content-addressed model report files and a separately
retained dictionary package manifest pin. Rebuild the dictionary
through the existing source-recovery verifier into an isolated
temporary database. Replay each selected baseline using the
original language and word limit; replay evolved reports only
after their selected baseline is verified, using the original
ordered corpus selection and evolution order. Require exact
canonical report equality including training/test corpus hashes
where present, model counts/vocabulary, cross entropy, perplexity
and benchmark improvement labels. A newly hashed but inaccurate
score is not accepted. Missing parent, corpus mismatch, runtime
mismatch or unsupported model schema fails closed. No auto-discovery
or silent inclusion of other model files.

The private canonical snapshot includes selected report values,
original model_inventory-compatible references, runtime/source
fingerprints and mandatory external dictionary manifest pin.
The dictionary source package is a separate required dependency,
not embedded again in the model snapshot. Capture and verification
use the original model and report commitment algorithm unchanged.
Restore writes original report values with existing persist format
into fresh models/ and evolved-models/ directories, then rechecks
their original pins; arbitrary original JSON whitespace is not
preserved. Existing directories are never overwritten.
The fingerprint does not archive a complete interpreter or libm;
floating evaluation results must replay exactly or fail closed.
64 selected reports, 16 MiB canonical size per report, 64 MiB total
snapshot budget, original word limit 100..200000. Training resource
requirements remain corpus-dependent; no scale benchmark claimed.

CLI:
```bash
python3 -B chain/ai-engine/active_model_snapshot.py \
  --dictionary PACKAGE --expect-dictionary DICTIONARY_PIN \
  capture --report BASELINE.json --report EVOLVED.json --output SNAPSHOT.json
python3 -B chain/ai-engine/active_model_snapshot.py \
  --dictionary PACKAGE --expect-dictionary DICTIONARY_PIN \
  verify --file SNAPSHOT.json --expect SNAPSHOT_PIN
python3 -B chain/ai-engine/active_model_snapshot.py \
  --dictionary PACKAGE --expect-dictionary DICTIONARY_PIN \
  restore --file SNAPSHOT.json --expect SNAPSHOT_PIN --destination NEW_DIRECTORY
```
Report filenames must be their existing report hashes. Additional
--report options select other reports, including required parents.
Tests use 150 actual synthetic dictionary words, baseline and
order-2/3/4 evolved reports, exact model inventory after restore,
re-capture equality, missing parent/source, duplicate selection,
wrong pins and independently rehashed false evaluation. Repository
CI discovers the new Python tests. New CI acceptance required.
No independent benchmark, semantic mastery, model promotion, live
activation, external neural weights or complete active state.
No private data is published. Historical PDF/source pages and other
unresolved evidence dependencies remain separately open; do not
infer their recovery from the character-model profile.
Next: unified manifest for the selected verified components and
explicit unresolved dependency inventory, coordinated capture,
private encryption and reviewed native commitment admission.
No live migration or P0 closure; F1–F6 and H1–H10 remain binding.


### Unified Private Genome Manifest V1 — selected recovery composition

59d2f58 model repository CI 51157238033 passed; Go 51157238124
was still running at review. Dictionary repository 51155848368
passed. Retain all original component formats and Genome V1–V3
commitments; this is a distinct composition schema, not Genome V4.

**Super-Idee — Modular Genome Root:** the new
knowledge/unified_genome.py and active_unified_genome.py bind five
required separately captured recovery components and an optional
historical Genome V3 recovery archive. Each selected component
retains its original detached pin. Lesson and Memory components
also require their independently retained ledger head/checkpoint;
the optional Genome V3 requires its original genome pin. The
model snapshot must replay against the very same selected
dictionary package, not an arbitrary current database.
All other cross-component semantic relationships remain unproven.

Prepare an explicitly selected private directory, outside Git:

```text
components/
  dictionary/
    manifest.json
    sources/
  lessons.json
  memory.json
  visual.json
  models.json
  historical-genome-v3.json  (optional)
```

The selection JSON is a map of component names to detached pins:
dictionary, visual and models each have pin; lessons has pin/head;
memory has pin/checkpoint; optional historical-genome-v3 has
pin/genome. Values are original 64-character lowercase hex pins.
No automatic directory discovery, path supplied by a manifest,
or copying live databases into this directory. The caller prepares
the existing component packages using the previous CLI tools.

Build invokes every selected original verifier, including actual
dictionary source and model training replay. Derive compact
coverage counts, unresolved scope and a domain-separated ordered
Merkle tree over sorted component records (schema, name, pins,
dependency pins, coverage). Publish manifest.json exclusively
only after successful replay. Retain its separate SHA-256 pin.
Verify loads that pin, repeats component verification and requires
exact equality with the recomputed manifest, including coverage and
root. A correctly rehashed false coverage report is rejected.
Proof mode returns a component membership proof under the selected
manifest; it does not verify component availability or payloads.
The proof contains private pins, so it is not a public commitment
or anonymous disclosure mechanism.

Restore creates an exclusive new directory outside the selected
source package and invokes the original component restore
operations under fixed names. No live paths are changed. Final
RECOVERY_VERIFIED.json is written only after all reconstructed
coverage and the complete manifest match; ordinary failure
removes the new destination. A process crash can leave a partial
directory, never an activation. Separate dictionary replay by
the model verifier is deliberately retained; performance is not
optimized. Existing source-package size limits and runtime
compatibility restrictions apply. The manifest itself is limited
to 128 KiB. Local trusted directory/non-concurrent editing
assumption applies.

CLI:
```bash
python3 -B chain/ai-engine/active_unified_genome.py --root COMPONENTS build --selection PINS.json
python3 -B chain/ai-engine/active_unified_genome.py --root COMPONENTS verify --expect MANIFEST_PIN
python3 -B chain/ai-engine/active_unified_genome.py --root COMPONENTS restore --expect MANIFEST_PIN --destination NEW_DIRECTORY
python3 -B chain/ai-engine/active_unified_genome.py --root COMPONENTS proof --expect MANIFEST_PIN --component models
```

Actual synthetic integration tests exercise all five components,
optional historical Genome V3 (26 artifacts), source-dependent
training, restored files, component proof, detached pin mismatch,
forged coverage, missing component, exclusive and outside-package
restore. New repository CI acceptance required. This manifest
does not establish a simultaneous live capture, complete AI state,
encrypted storage, historical existence at any block, or consensus
admission. It is private plaintext, including component pins.
Other unresolved dependencies, historical PDF sources, original
rasters, external neural weights and complete runtime remain
explicitly open. Next: coordinated cross-store capture with
explicit consistency boundary; encrypted private package and
reviewed native commitment later. No P0 closure or migration;
F1–F6 and H1–H10 remain binding.


### Coordinated Private Genome Capture V1 — SQLite writer barrier

048f92b unified repository CI 51158691999 passed, including real
five-component recovery and optional historical Genome V3 tests.
59d2f58 model repository CI 51157238033 passed; preceding Go runs
still pending at initial review. No original component schema or
historical Genome root is changed.

**Super-Idee — Coordinated SQLite Capture Barrier:** explicitly select
the four existing local SQLite databases (dictionary, lessons,
memory, visual), detached lesson head and Memory checkpoint,
original dictionary source mapping, recall artifact directory and
selected content-addressed model reports. Optionally select a
previous browser export. The new coordinated_genome module
acquires BEGIN IMMEDIATE reservations on all four databases in
canonical absolute path order before copying any pages. Normal
SQLite writers cannot commit changes while all reservations are
held. A separate read connection backs up each database to a
private staging file; no logical database mutations are made.
Reject missing, symlink or inode-aliased input files, contention,
copy size mismatch and failed integrity checks. Roll back and close
all reservations on exit, including failure. Original SQLite may
manage its ordinary journal/sidecar files. Requires write access
for reservations and a filesystem supporting normal SQLite locks.

Release every reservation before the potentially expensive
dictionary imports, learning replay, training and manifest
verification. Use the existing capture APIs on the frozen copies.
Original source/evaluation/model objects are checked by their
selected content pins and replay semantics; they are not locked
together with the databases. Browser export is separately selected,
not a simultaneously captured browser memory. Raw database copies
are temporary and removed before unified manifest publication.
The four SQLite copies share a stable interval, but this does not
prove the application's logical multi-database transactions were
complete at the cut. In particular a multi-step writer could have
committed one database and not another before the reservation.
Operator should quiesce application writers before capture; this
is not an application-wide transactional barrier or distributed
snapshot. No external process killing or automatic scheduling.

V1 aggregate copied SQLite page budget 8 GiB. Bounded lock
acquisition and backup progress checks target a 60-second
reservation budget, not a hard real-time guarantee (SQLite
integrity checks or blocking filesystem operations can exceed it).
Expensive replay happens outside the reservation window. Output is
a new private unified component directory with manifest.json and
capture-receipt.json. Receipt records the reported local UTC
interval, elapsed milliseconds, copied page bytes, fixed database
names and manifest pin. Keep both detached capture and manifest
pins. Historical replay validates receipt format and profile and
the original component contents; it cannot independently attest
that the locks were held or authenticate the recorded wall clock.
Flags explicitly distinguish the reported barrier from independent
verification, all-store atomic capture and application consistency.

CLI:
```bash
python3 -B chain/ai-engine/active_coordinated_genome.py capture \
  --dictionary-db DICTIONARY.sqlite --lessons-db LESSONS.sqlite \
  --memory-db MEMORY.sqlite --visual-db VISUAL.sqlite \
  --expect-lesson-head LESSON_PIN --expect-memory-checkpoint MEMORY_PIN \
  --recall-artifacts ARTIFACT_DIRECTORY --dictionary-sources MAP.json \
  --model-report REPORT.json --output NEW_PACKAGE
python3 -B chain/ai-engine/active_coordinated_genome.py verify \
  --root PACKAGE --expect CAPTURE_PIN --expect-manifest MANIFEST_PIN
python3 -B chain/ai-engine/active_coordinated_genome.py restore \
  --root PACKAGE --expect CAPTURE_PIN --expect-manifest MANIFEST_PIN \
  --destination NEW_DIRECTORY
```
Repeat --model-report for selected dependencies. Optional
--browser-export selects an existing export. This coordinated
profile includes the five required components; historical Genome V3
can still be composed separately by the existing unified tool.
No data is uploaded or published. Output is plaintext; use private
storage, retain independent pins, and never add private data to Git.
An ordinary failure removes the newly created destination; a crash
can leave a partial directory and temporary files. No live activation.

Tests prepare real SQLite databases in both journal modes, challenge
all four reservations from separate connections while copying, check
post-release writes and isolated copies, contention/failure cleanup,
aliased inputs, actual five-component capture/restore, wrong ledger
pin and a rehashed receipt with a false all-store atomicity flag.
New CI required. Next: encrypted private backup profile, then
reviewed native commitment and scheduler admission. No production
authorization, F1–F6 or H1–H10 closure, or live migration.


### Encrypted Private Knowledge Vault V1 — native age transport

Coordinated capture 1a439b7 repository and Go CI passed
(51160134467 / 51160134666). Unified manifest 048f92b, model
59d2f58 and dictionary 38189ee repository/Go CI passed as well.
Integrate on top of 7c4404b without changing its offline protocol
vectors. Original Genome, component and capture formats unchanged.

**Super-Idee — Recovery Recipient Seal:** a verified coordinated
private Genome package streams through the established age v1
encryption format with one to eight distinct native X25519 public
recipients. Primary and separately protected recovery identities
can each decrypt independently. This is OR-recipient recovery,
NOT threshold sharing or second-factor authentication; possession
of any selected private identity enables full decryption. No
custom cipher, password, key escrow, upload or autonomous key
management. Operator installs official age and age-keygen; CI
installs the Ubuntu distribution's age package and requires real
cryptographic tests. This is a local tool, not a consensus dependency.

The encrypted payload has a bounded canonical inventory (fixed
magic, four-byte header length, canonical JSON and ordered raw
bytes). This framing is not cryptography. Only the exact existing
coordinated capture layout is permitted: five component packages,
dictionary manifest/digest-named original source objects, unified
manifest and capture receipt. Reject extra files, symlinks,
arbitrary paths and identities; optional historical Genome V3
is not part of this coordinated profile. Inventory the selected
files, rerun the coordinated verifier with detached original pins,
then stream and check every size and SHA-256. No plaintext tar file.
Exclusive temporary ciphertext, fsync and link publication.
Retain ciphertext SHA-256 plus private capture and manifest pins
separately. Seal explicitly does not claim decryption was tested.

Verify the encrypted hash, decrypt with one explicit native age
identity file (0600 or stricter) into a private temporary directory,
require complete age authentication including EOF and successful
process exit, verify every inventory row, and replay the entire
coordinated verifier. A recomputed ciphertext hash cannot bypass
authentication. An authenticated sender can encrypt arbitrary bytes,
but cannot substitute a different valid Genome under independently
retained original pins. age alone does not authenticate a particular
sender. Restore moves the fully verified plaintext package into an
exclusive new directory; use the existing coordinated restore CLI
afterward to reconstruct actual databases. No live activation.

Bounds: 72 files, 128 KiB inner header, original component limits,
34 GiB aggregate plaintext file bytes, ciphertext limit 34 GiB +
64 MiB, 1 MiB stream chunks. Defensive budgets, not measured
large-corpus performance. Trusted local executable and filesystem,
no malicious concurrent modification assumption. Semantic replay
and restore write plaintext (including dictionary replay databases)
to disk and need additional space. Prefer encrypted storage and
set TMPDIR to a protected volume. Ordinary errors clean staging;
crashes may leave plaintext files. No secure deletion, hidden file
size, backup replication, threshold recovery or automatic rotation.
Original plaintext input remains. Never publish keys, private pins
or snapshots to Git/ChatGPT. Added *.age and *.agekey Git ignore;
ignore rules alone are not confidentiality. Keep originals until
both recipient keys are independently tested.

macOS setup (operator only):
```bash
brew install age
umask 077
mkdir -p "$HOME/.inpinity-private-backups/keys"
age-keygen -o "$HOME/.inpinity-private-backups/keys/primary.agekey"
age-keygen -o "$HOME/.inpinity-private-backups/keys/recovery.agekey"
```
Keep recovery identity separately protected after testing; do not
overwrite existing identities. Obtain public recipients via
age-keygen -y KEYFILE. Only public values are passed to seal.

```bash
python3 -B chain/ai-engine/active_encrypted_genome.py seal \
  --root PACKAGE --expect-capture CAPTURE_PIN --expect-manifest MANIFEST_PIN \
  --recipient PRIMARY_PUBLIC --recipient RECOVERY_PUBLIC --output BACKUP.age
python3 -B chain/ai-engine/active_encrypted_genome.py verify \
  --file BACKUP.age --expect CIPHERTEXT_PIN --expect-capture CAPTURE_PIN \
  --expect-manifest MANIFEST_PIN --identity PRIMARY_KEYFILE
python3 -B chain/ai-engine/active_encrypted_genome.py restore \
  --file BACKUP.age --expect CIPHERTEXT_PIN --expect-capture CAPTURE_PIN \
  --expect-manifest MANIFEST_PIN --identity RECOVERY_KEYFILE \
  --destination NEW_PLAINTEXT_PACKAGE
```

Actual tests reuse the synthetic coordinated capture fixture,
generate fresh identities, verify both recipients and reject
unrelated key, modified/truncated/appended ciphertext even with
recomputed hash, wrong detached pins, unsafe paths, extra files,
invalid original package, permissive key permissions and existing
outputs. Compare exact restored inventory and randomized ciphertext.
Tests skip locally if age is absent; encryption CI requires age
and age-keygen and fails rather than skipping. New CI acceptance
required. No private state admission or mainnet authority. Next:
review native privacy-preserving commitment with a distinct schema,
keeper and isolated signed network evidence. F1–F6 and H1–H10
remain binding; no P0 closure or live migration.


### Native Private Genome Commitment candidate V1 — opaque admission core

7d55797 encryption repository CI 51166323629 passed, including
the real age tests in ai-python-checks. Full Go CI 51166324177
was pending at review. Preserve d8386e4 governance burn evidence
and prior 7c4404b protocol vectors. No production module registration.

**Super-Idee — Window-Bound Private Recovery Seal:** after
successful authenticated age decryption and full coordinated
component replay, the local tool constructs an opening:
ordered canonical JSON array of ten ASCII strings:
["inpinity.private-genome.opening.v1", chain ID, configured Pyramid
genesis slot root, authority address, canonical decimal window end,
expected previous private record SHA-256 (empty for first),
ciphertext SHA-256, capture SHA-256, manifest SHA-256,
256-bit CSPRNG nonce as lowercase hex].
Hash domain is the opening schema UTF-8 followed by a real NUL
byte and the compact canonical array. Python and independent Go
opening helpers share a golden test vector. The opening is private:
retain it separately and securely, never include it in a transaction,
Git or public explorer. The public candidate request contains only
network/root, authority, window, previous record pin and opaque
commitment, with false preparation/admission flags. A re-encrypted
copy requires a new opening because the ciphertext identity is bound.
Fresh nonce prevents simple equality comparisons of otherwise identical
private states. This is not a zero-knowledge proof, independent capture
timestamp, or evidence that data existed at the chosen window.
Authority string validation offline is a narrow lowercase ASCII
profile; actual canonical chain address comparison is keeper-side.
Never use the fixture authority as a live wallet.

CLI (explicit local action; use an existing verified encrypted backup):
```bash
python3 -B chain/ai-engine/active_private_genome_commitment.py prepare \
  --archive BACKUP.age --identity KEYFILE --ciphertext CIPHER_PIN \
  --capture CAPTURE_PIN --manifest MANIFEST_PIN --network CHAIN_ID \
  --authority AUTHORITY --window 100 --previous "" \
  --opening-output NEW_PRIVATE_OPENING.json
python3 -B chain/ai-engine/active_private_genome_commitment.py verify \
  --archive BACKUP.age --identity KEYFILE \
  --opening PRIVATE_OPENING.json --expect OPAQUE_PIN
```
Original opening is retained in an exclusive private file; verify
requires the detached opaque pin plus real recovery of the original
ciphertext. Losing the opening loses the ability to demonstrate
the exact binding. No signing or transaction broadcasting.

New isolated Go keeper namespace prefix 8 (existing prefixes
1–7 unchanged). Store immutable PrivateGenomeRecord with schema,
chain ID, configured Pyramid slot root, authority, window,
actual inclusion height, opaque commitment SHA-256, predecessor
window/record, missing-window count and domain-separated record
digest. Head pointer key zero; rows keyed by closed 100-block
window. An accepted window must be positive, divisible by 100,
strictly before inclusion and no more than 100 blocks old.
One record per window; strictly increasing inclusion heights and
windows; no stale backfill, overwrite or fake missing observations.
The first admitted window may be later than 100 and counts gaps.
Compare the existing configured authority; this is not SDK signer
authentication. Store transition and pointer are cache-atomic.
No keys, nonce, private manifest/capture/ciphertext hashes, URIs,
learned content, file sizes or private event payloads enter the
keeper. It cannot verify the hidden opening, backup availability
or semantic replay: acceptance will be an authorized opaque
assertion. The local tool and keeper are separate trust boundaries.
A caller can submit a syntactically valid arbitrary opaque hash
in a future authorized transaction; no cryptographic proof of
recovery is implied by consensus. Chain/genesis metadata and
checkpoint cadence remain public.

Add fail-closed guard to shared legacy genesis export so neither
old AI genesis nor checkpoint archive can silently discard the new
private namespace. Old import is also rejected into populated
private state. A new complete versioned codec, SDK messages with
actual signer authentication, gas schedule, read queries and
IAVL/CometBFT evidence are still required before any registration.
No auto scheduling, private state mutation in consensus,
production admission or live migration. Tests cover real encrypted
backup opening with both recovery recipients, salted non-equality,
public allowlist, altered opening/fields, Python-Go golden vector,
parallel public/private/legacy histories, stale and unauthorized
admission, gaps, rollback, corruption and fail-closed old codecs.
New CI required. Next: versioned export/import and isolated signed
SDK admission, followed by verified 100-block scheduler. F1–F6
and H1–H10 remain binding; no P0 closure.


### Phase 49A — Complete Private Genome Genesis archive candidate

1fd3c68 private commitment repository CI 51168625395 passed
(including the local age opening tests and fixed digest vector).
Go 51168625594 was still running at review. Preserve concurrent P0
changes up to 0caa195. No AppModule registration or live migration.

**Super-Idee — Nested Lineage Preservation Seal:** the complete
versioned archive inpinity.ai.private-genome-genesis.candidate.v1
embeds the exact existing canonical public checkpoint archive
and its original detached pin, together with the private opaque
record history, private head, fixed authority, network identity,
Pyramid genesis slot root and original export height. It preserves
all supported existing AI keeper maps: models, model versions,
learning events, original knowledge receipt, public checkpoints and
private commitments. The unimplemented dataset/curriculum registries
remain rejected by the original legacy validator. No private opening,
ciphertext, learned content or keys enter the new private history.
Existing public model metadata remains unchanged.

Private archive validation checks both complete lineages, canonical
encoding, independently retained outer pin and exact nested pin,
same network/root/authority/height, strict private inclusion and
window order, original 100-block admission range, predecessor links,
gap arithmetic and final head. Limits: 128 MiB complete archive,
64 MiB existing nested public archive, 100000 private records,
existing nested row budgets. Export refuses malformed/missing/stale
head pointer and corrupt row. Archive is an offline trusted state
projection, not an independently authenticated IAVL or CometBFT
proof. A maliciously regenerated internally consistent history
cannot be identified solely by rehashing; retain the authentic pin
independently. No authority rotation, height reset, chain ID change
or arbitrary migration. Exported original public archive bytes and
hash format remain unchanged. The public-only export wrappers
retain fail-closed private namespace guards; only the internal
projection used by the complete codec bypasses that guard.

Import into an empty keeper uses one enclosing cache, existing
nested public import, then exact private records and pointer.
Re-export at the original height and require byte equality and
matching outer pin before committing. No synthetic learning or
checkpoint admissions are replayed. Failure discards the outer
cache. Existing old import/export guards remain in force. Empty
archive can be restored; populated destination is rejected.
The tagged unit tests prepare real legacy model/version/event
state, the historical receipt, two public checkpoints at windows
100/200 and two private checkpoints at 100/300. Round-trip equality,
continued model version 3 and both histories at window 400,
outer rollback, wrong chain/height/pin, rehashed invalid records,
nested height/pin mismatch and corrupt pointer are exercised.
No actual SDK private message, state-proof or network test in this
step. New Go CI required. Next 49B: isolated SDK signer admission,
query/read and gas profile, then state proofs and signed four-node
network acceptance. F1–F6 and H1–H10 remain binding; no P0 closure.


### Phase 49B — Isolated Private Genome SDK admission

Phase 48 1fd3c68 repository 51168625395 and Go 51168625594
completed successfully. Phase 49A f05b0e2 repository 51170227089
passed; Go 51170227049 remained in progress at review. Important
coverage correction: the isolated keeper runner previously selected
only TestKnowledge and TestCheckpoint names; explicitly include
TestPrivateGenome so tagged archive and genesis guard tests are
actually executed. Prior green runs do not establish acceptance of
those previously excluded tagged tests. Preserve concurrent P0
changes through 9308b60.

Three changes: add MsgSubmitPrivateGenome to the existing isolated
KnowledgeMsg protobuf service (SDK signer annotation authority),
add exact-window and head reads to KnowledgeQuery, and add explicit
deterministic admission charge of 25000 gas in addition to SDK ante
and metered store gas. This provisional gas value requires production
calibration; it is not a fixed fee or measured cost. Only authority,
window, expected predecessor and opaque SHA-256 are accepted by
the write message. Strict hash/length checks and the existing keeper
window, authority and predecessor guards apply. No private opening,
URI, backup pin or source payload. The read responses expose only
canonical public record bytes, record digest, inclusion height and
explicit empty/nonempty head status. Missing records, malformed
requests, corrupt state and wrong height/network are distinguished.
Query results are not state proofs, and consensus cannot verify
the hidden opening or recovery availability. Existing governance
authority remains the default; signed test overlay alone uses the
public test account. Existing temporary protobuf generation is
extended through the original service files; no generated source
or app registration in regular mainnet builds.

**Super-Idee — Twin-State Admission Drill:** extend the existing
signed ABCI fixture after its public checkpoint cold recovery,
applying identical private transactions to original and restored
app instances. Check actual SDK signer derivation, wrong signed
chain, unauthorized account, future window, insufficient gas,
failed duplicate-message atomicity, successful window 100 at
planned fixture height 114, fee/sequence, replay, stale predecessor,
and window 200 at planned height 202. Compare execution codes,
gas and committed AppHash on the paired transaction blocks;
public checkpoint bytes must remain unchanged. Unit tests cover
invalid requests, head status, historical context and corrupted
pointer. These are new test expectations, not observed results.
No private state proof or independent validator admission yet.
The next stage must verify prefix-8 IAVL/multistore evidence and
signed headers, then exercise actual four-validator network
transactions and recovery. No production authorization or live
migration; F1–F6 and H1–H10 remain binding.


### Phase 49C — Private Genome cryptographic state proof candidate

49A f05b0e2 repository and Go CI completed successfully; 49B
87d8a2d repository, ordinary Go and native network jobs passed.
Its isolated AI job reached the final public multi-epoch network
drill, after tagged keeper and signed ABCI tests. Final isolated
job conclusion still pending at review. Preserve concurrent P0
changes through d9279f8.

Three proof profiles use the existing IAVL/multistore proof runtime:
(1) PrivateKey(window) is prefix 8 plus big-endian uint64 window;
VerifyPrivateRecord checks membership at actual declared inclusion
height H, expected network, root label, authority, opaque hash,
record digest, canonical encoding, predecessor fields, bounded
window and gap arithmetic.
(2) PrivateHeadKey is prefix 8 plus zero uint64. VerifyPrivateHead
binds the eight-byte pointer and its selected record to one
retained AppHash and observation height. It does not independently
prove the absence of newer orphan rows or a newer network tip.
(3) PrivateEmptyPrefixKey is bare prefix 8. VerifyPrivateEmpty
reuses the existing namespace boundary nonmembership verifier,
including the authenticated adjacent-neighbor check. A missing
head, missing bare key alone, unprovable empty tree, absent store,
or unauthenticated response is insufficient. Prefix 7 public
proofs and prefix 8 private proofs are not interchangeable.

**Super-Idee — Historical Proof Continuity:** extend the real
signed ABCI fixture to obtain actual store proofs after failed
atomic admission at height 113, successful record at 114, and
second private head at 202. Challenge incorrect root, wrong
height/authority/commitment, modified bytes, missing proof,
public-prefix substitution, old record substituted for new
head, and bare prefix absence after population. Perform a second
cold database recovery including both private records, reverify
all three historical proofs, and compare the next committed
AppHash across original, earlier restored and newly restored
instances. These are new test expectations, not measured results.
No state migration or network broadcasting.

Two new offline checkpointverify modes use existing signed header
and adjacent-header verification:
```bash
go run ./cmd/checkpointverify --private-genome-state SUCCESSOR NETWORK GENESIS AUTHORITY COMMITMENT RECORD WINDOW INCLUDED_HEIGHT < evidence.json
go run ./cmd/checkpointverify --private-genome-head ANCHOR NETWORK GENESIS AUTHORITY AS_OF TRUST_SECONDS LAST_HEIGHT < evidence.json
```
Run from chain/. State input has following (existing adjacentEntry
commit/validators format) and state (existing Evidence encoding).
Head input has entries, head and record (explicit null for empty
prefix). No study witness or private opening is submitted. The
first mode checks an externally retained signed H+1 header hash;
the second checks linked signed headers from an externally retained
anchor with explicit verification time, bounded trust period and
final observation height. The last header commits to state after
H=last_height-1. The root must be independently authenticated by
the caller; these tools do not independently establish a genesis
state, latest network tip, first appearance, transaction inclusion,
hidden opening, backup availability or semantic replay. Genesis
root and authority arguments are expected identity metadata, not
independent genesis or authority configuration proofs. CLI negative
envelope tests added; actual private signed-header CLI integration
is a next-step network test, not yet observed. Existing public
proof modes unchanged except shared empty-prefix helper.
New CI required. Next 49D: actual private signed transactions,
externally pinned successor observations and recovery across four
disposable validators. F1–F6 and H1–H10 remain binding; no P0
closure, production registration or live migration.


### Phase 49D — Four-validator private Genome continuity drill

49B 87d8a2d full repository/Go CI passed (51171778888 /
51171779078), including corrected tagged PrivateGenome test
selection and signed paired ABCI admissions. 49C 20290b4
repository CI 51174121461 passed; Go 51174121781 remained
in progress at review. Preserve concurrent P0 changes through
77906d7.

Extend the existing disposable four-validator knowledge network
runner, not the regular chain application. The new
private_genome_network.py shares its existing guarded temporary
binary, local validator homes, actual signed SDK transactions,
transaction inclusion/result verifier and original fixture
anchor. No separate chain, real wallet, operator backup, live
migration or private material in the public reports.

**Super-Idee — Parallel Knowledge Lineage Drill:** prove the empty
prefix-8 namespace from two peers at observed state 101 before
the first private admission. Submit real SDK private commitments
for windows 100, 200 and 400 alongside public windows 100, 200,
400 and 500. Generate synthetic random private opening fields
using the original commitment algorithm; these deliberately do
not represent actual encrypted recovery packages. Verify actual
transaction inclusion and execution codes with the existing
single-transaction verifier. Reject duplicate, unauthorized and
stale predecessor submissions. Verify each private record under
the signed successor hash, compare peer results, and roll forward
the private head from the originally retained fixture anchor via
bounded adjacent signed-header segments. Reject wrong external
anchor, wrong opaque commitment and a misleading bare-prefix
absence proof after population. Observe the unchanged private
head during window 300 and reuse the existing fourth-validator
stop/restart procedure. After the subsequent public window 500,
compare all three private record values across all four validator
RPCs; reverify the original private inclusion proofs and the
initial empty-prefix proof on the restarted node. Query the
skipped window's absence on all four nodes (these individual
RPC absence responses are not separately cryptographically
verified); the gap count and predecessor linkage are authenticated
by the record proofs. Verify the final private head under the
rolling retained anchor. Public history and existing portable
research evidence vault tests remain intact.

The network test must still execute successfully in CI: all
heights, comparisons and proof outcomes above are expectations,
not completed evidence. Three opaque commitments are test
fixtures, not actual private learning checkpoints. The separate
local encrypted recovery tests remain the evidence for real
private archive replay; this drill does not verify a private
opening or backup availability. No external independent
administrators or trust anchors: four validator processes are
on one disposable host. Real CometBFT signatures and proof
verification do not establish an independently trusted mainnet.
The historical private proof modes are exercised end-to-end.
No new regular-app registration, gas calibration, live migration,
or P0 closure. Next 49E: explicit private capture/seal/prepare
outbox, proof-backed scheduling/reconciliation, and separate
signing approval; no unattended production submission.
F1–F6 and H1–H10 remain binding.


### Phase 49E — Proof-backed private knowledge outbox candidate

49C 20290b4 repository/Go CI passed (51174121461 / 51174121781),
including the tagged signed ABCI historical proof and cold recovery
drill. 49D dc2add9 repository 51175862960 passed; Go 51175862956
remained in progress at review. Preserve concurrent P0 changes
through 6500aac. No live chain registration or migration.

**Super-Idee — Persistent Nonce Outbox:** private_genome_cycle.py
combines existing signed-head verification with explicit local
encrypted backup preparation. Every invocation requires two
selected evidence files, independently retained starting header
hash and height, expected network and authority, verification
time, trust duration, and expected final height. Execute the
existing Go private head verifier for both inputs (up to 128
adjacent headers); compare all reported identity, proof and
limitation fields. Peer comparison is not independent trust,
and the signed historical observation is not the latest tip.
No input report is accepted as evidence by the CLI.

Plan uses an explicitly acknowledged local predecessor hash
(empty for no prior head). A mismatch yields reconcile_head.
The latest eligible window is floor(max(0,H-2)/100)*100 for
observed signed header H; only plan a positive newer window
when H < window+100, because the next possible block must
still fit admission. Idle at the conservative boundary until
the next eligible successor is available. Report gaps rather
than fabricate backfill. Pin the exact plan including observed
header, AppHash, target, predecessor and public identity.

Prepare requires that same detached plan pin and an existing
encrypted archive, its three private pins and an identity file.
Run the existing actual age recovery and semantic replay before
creating the private opening and strictly allowlisted unsigned
SDK message body. Use a private, pre-existing outbox directory
(one root per network/authority), an exclusive subdirectory per
window and private opening.json/work.json files. Return detached
work pin; never expose nonce or archive pins in public output.
Existing work refuses replacement even if another preparation
is requested. An ordinary failure removes the new directory;
a process crash can leave incomplete work that requires operator
inspection. No automatic cleanup or key rotation.

Reconcile replays the original work pin and opening, plus two
new cryptographic head observations. A later observation must
link from the original work header hash and height, not merely
share a network label. Same-height conflicts and rollback fail.
Match exact target, opaque hash and predecessor at the observed
head; conflicting commitment, changed predecessor, expired
window or a newer head (historical record proof required) must
not expose an actionable message body. Pending work may expose
the original unsigned message for manual review, never a signed
transaction or execution authorization. Reconciliation checks
the opening binding, not current encrypted archive availability.
It does not establish transaction inclusion. Beyond the bounded
header range use separate historical proof/reconciliation;
there is no automatic trust-anchor rollover in this tool.

CLI:
```bash
python3 -B chain/scripts/private_genome_cycle.py \
  --evidence PEER1.json --evidence PEER2.json \
  --network CHAIN --authority ADDRESS --anchor ANCHOR_PIN \
  --anchor-height A --last-height H --as-of UTC_TIME \
  --trusting-seconds 86400 plan --known-record PREVIOUS_PIN
```
For first window pass --known-record "". With identical observation
parameters replace plan with:
```text
prepare --known-record PREVIOUS_PIN --expect-plan PLAN_PIN
  --outbox PRIVATE_DIRECTORY --archive BACKUP.age --identity KEYFILE
  --ciphertext CIPHER_PIN --capture CAPTURE_PIN --manifest MANIFEST_PIN
```
For later reconciliation provide a new observation beginning at
the original work header and use:
```text
reconcile --work PRIVATE_DIRECTORY/WINDOW --expect-work WORK_PIN
```
Keep original detached pins and private outbox separately protected.
Do not place opening files in Git or a public evidence vault.
Preparation is explicit; capture and encryption still use the
existing coordinated/age CLI tools. No autonomous scheduler,
daemon, live signing, fee payment, transaction broadcasting,
independently authenticated latest tip, or full application
consistency claim. Tests exercise scheduling boundaries, verifier
output guards, retry prevention, exact pending message, expiry,
conflict, head advance, rollback, unrelated anchor and modified
work. Unit tests mock subprocess/recovery boundaries; the existing
actual age and signed-network tests remain separate evidence.
New repository CI required. Next: integrated real encrypted
fixture-to-signed transaction drill and a public read-only
Knowledge Evolution Dashboard, then production admission review.
F1–F6 and H1–H10 remain binding; no P0 closure.


### Phase 49F — Encrypted-to-network recovery integration

49D dc2add9 full repository and Go CI passed (51175862960 /
51175862956), including real private network admissions and
historical proofs on the restarted validator. 49E 6fdaf0d
repository CI 51177668480 passed; Go 51177668579 remained
in progress at review. Preserve concurrent P0 and F6.3 changes
through 1199db1. No regular application registration or migration.

**Super-Idee — Recovery Recipient Network Continuity:** extend
the existing disposable four-validator test, not the user-facing
node. Before starting validators, construct real synthetic lesson,
memory, visual, dictionary and trained model state using the
existing coordinated capture fixture. Capture and replay all five
components, generate two temporary native age identities, seal
the verified package, retain a byte-for-byte encrypted replica
and an exclusive private outbox. No operator paths or user data
accepted. The isolated Go CI installs age and requires the actual
encryption commands; no skip path for this network exercise.

Use the actual dual-peer signed empty private namespace observation
at header 102 as the first-window plan input. The existing private
cycle planner, encrypted recovery-gated prepare and reconciliation
functions create the unsigned message for window 100. Verify the
exact original work pin and message, reject a second preparation
of the same window and require unchanged retry output. The guarded
network fixture (not the outbox) explicitly signs and submits the
message with the public TEST-ONLY account. The existing signed
transaction result, private record and head verification must
succeed. Reconcile from the original work observation header to
the signed inclusion successor and require the exact opaque hash
and predecessor at the head. No actionable message may remain.

After first admission, remove only the locally generated plaintext
fixture, original ciphertext file and primary age key. Retain the
private opening, encrypted replica, second recipient and detached
pins inside the disposable test directory. This is a simulated
loss of generated input, not secure deletion. Private windows
200 and 400 continue to use synthetic random opening fields to
test independent lineage and skipped window 300. They do not
represent independently captured encrypted learning states.

After the existing fourth-validator restart, verify the original
window-100 private record under its retained signed successor
and compare its public opaque commitment to the retained private
opening and exact outbox message. Verify the original encrypted
replica using the recovery key, recover its full coordinated
package, restore the actual supported databases/model files to a
fresh directory and require matching component coverage. The
existing component verifiers perform exact replay of their
respective states and hashes. The network report emits only
booleans/counts for private recovery, not nonce, archive pins,
keys, private data or source paths. Public record and transaction
identities remain available in the existing network report.

These are new integration-test requirements, not observed CI
results. Real cryptography, genuine SDK transactions and actual
synthetic model training are used; the single-host fixture is
not an independently governed validator deployment. The test
cannot prove historical learning existence, general private
backup availability, full AI state, or an independently trusted
network tip. The production outbox remains unsigned and explicit;
capture/encryption are separate operator actions. No unattended
production scheduler, migration or P0 closure. Next: read-only
Knowledge Evolution Dashboard with honest distinctions between
public research checkpoints, opaque private commitments and
locally verified recovery. F1–F6 and H1–H10 remain binding.


### Phase 50A — Knowledge Evolution Dashboard, paired observations

49D dc2add9 full CI passed; 49E 6fdaf0d and 49F e3961e5
repository CI passed (51177668480 / 51178963528).
49F ordinary Go job 158068118349 failed in the concurrently
introduced F6.3 TestRegularNativeReleaseBlockLifecycle
("no validator signing info found"). The targeted fixture fix
246a6a4 is already on main; its Go acceptance remains open.
Preserve concurrent P0 changes through 803d3ea. The isolated
encrypted-to-network integration job is not yet accepted.

Three changes: a local report producer invokes the existing
public and private Go head verifiers on two evidence captures
per namespace, requires the same signed successor and AppHash,
then links subsequent observations from the previous verified
header. Explicit independent input anchor hash/height, network,
authority, verification time and trust period are required.
Maximum eight segments, each up to 128 adjacent transitions,
128 MiB input budget. Reject peer disagreement, incompatible
roots, head rollback, changed immutable head or a conflicting
direct predecessor. A later observed head may skip intermediate
records; the projection is not a complete history.

**Super-Idee — Same-Root Knowledge Observatory:** expose only
allowlisted public fields: observed header and state height,
block and app hash, public/private window, inclusion height,
predecessor and record hash, declared gap count and either
public content hash or opaque private commitment. Decimal
height strings avoid JavaScript integer precision loss.
No private recovery package, opening, nonce, key or ciphertext
pin is read. Locally produce canonical JSON and an independently
retained report SHA-256 (schema domain + NUL + canonical bytes).
The existing Knowledge History Center gets a separate report
import section with distinct observed heads, declared gaps in
selected records, network, height and comparison table.
Browser checks canonical report bytes, profile, chronology and
external pin with WebCrypto, not signed proof replay. No trust
claim is inferred from a report hash alone; a forged report
with a new pin is not evidence that the CLI ran. Counts are
distinct observed records, never all on-chain records or learning
progress. Duplicate unchanged observations count once.
No automatic live RPC, download, transaction signing or upload.

From repository root:
```bash
python3 -B chain/scripts/knowledge_evolution_dashboard.py \
  --network CHAIN --authority ADDRESS --anchor ANCHOR_PIN \
  --anchor-height A --trusting-seconds 86400 \
  --observations OBSERVATIONS.json --output NEW_REPORT.json
```
OBSERVATIONS.json is a bounded array of objects with through_height
(integer), as_of (timezone-aware verification timestamp), public
(two existing knowledge-head evidence objects with witness),
private (two existing private-genome-head evidence objects).
The first pair starts at the retained anchor height; subsequent
pairs begin at the previous final header. Both namespaces must
end at the same header. Open /explorer/knowledge-history.html,
import the new report and supply its returned independent pin.
Existing research archive and membership interface unchanged.
No private archive is needed.

New Python unit tests use mocked verifier boundaries to check
pair/root agreement, chronology and projection. Existing mobile
browser test is extended with a synthetic canonical report,
Python-to-browser pin comparison, counts, selection invalidation,
wrong pin and tamper rejection. These are new tests, not accepted
CI evidence yet. A real network-generated dashboard report export
and automated local evidence acquisition remain next steps.
No independent latest tip, full history, hidden opening, active
learning, backup availability or production admission claim.
F1–F6 and H1–H10 remain binding; no P0 closure or migration.


### Phase 50B — Automatic local knowledge evidence acquisition

50A b860502 full repository and Go CI passed (51180673789 /
51180673421). This includes the actual 49F encrypted recovery
network drill and mobile dashboard import tests. Earlier F6.3
ordinary Go failure corrected by 246a6a4, whose complete CI
51179379074 also passed. No P0 gate closure inferred from CI.

**Super-Idee — Shared Header Collector:** one explicit read-only
CLI invocation collects both public and private namespace proofs
from two distinct operator-selected loopback RPC ports. The
existing RPC client disables proxies and redirects. A retained
anchor hash and height, network, authority, verification time
and trust period remain mandatory; never infer trust from RPC.
Use the lower reported tip minus one, bounded to 128 adjacent
transitions from the anchor, or an explicitly requested historical
end height. Reject unsynchronized nodes, wrong network, invalid
range and proof failures. The result is a historical observation,
not an independently authenticated latest tip. Two local ports
do not establish independent validator governance.

Collect the shared header and validator sequence once per node
for both namespaces. Discover each head from its exact pointer
key with a proof-bearing query. An absent pointer only triggers
collection of a whole-prefix nonmembership proof; a query error,
missing proof or malformed pointer is never treated as absence.
For populated public heads, select the matching local study
witness using the record's IndexSHA256 from an explicit JSON
mapping (up to 64 entries, 64 KiB each); the Go verifier checks
the actual witness. Missing witness stops collection rather than
displaying an unverified public head. Private heads require no
opening or key. Use the existing dashboard builder to replay all
four proof inputs and require identical signed successor/AppHash.
Only after successful verification publish a fresh directory
with observations.json (original replayable evidence),
dashboard.json (canonical compact projection), and COLLECTION.json
(detached domain-separated evidence and dashboard pins, observed
height, limitation flags). Keep returned pins independently.
No automatic overwrite; ordinary failure removes the new directory;
a process crash may leave an incomplete collection without the
final receipt. The aggregate original evidence budget is 128 MiB.
This version captures one bounded segment per explicit invocation;
no automatic rolling trust, unattended polling, daemon or scheduler.

CLI from repository root:
```bash
python3 -B chain/scripts/knowledge_evolution_collect.py \
  --rpc-port PORT1 --rpc-port PORT2 \
  --network CHAIN --authority ADDRESS --anchor RETAINED_HASH \
  --anchor-height A --as-of UTC_TIME --trusting-seconds 86400 \
  --witness-map PUBLIC_WITNESSES.json --output NEW_DIRECTORY
```
Optional --last-height chooses an exact historical successor.
Witness map can be omitted only if the selected public namespace
is empty. It maps a public IndexSHA256 to the matching complete
study index witness JSON object, not a path or a private opening.
Import dashboard.json and the returned dashboard_sha256 in the
existing Knowledge History Center. The original observation
file can also be replayed via knowledge_evolution_dashboard.py.
The regular local node may lack the candidate AI store; fail
closed in that case, never create a fake empty observation.
Requires two reachable read-only RPC sources and retained history.

Unit tests exercise shared header loading, exact keys, witness
selection, empty namespace discovery versus RPC error, height
bounds, verifier failure and exclusive publication. The actual
disposable four-validator drill now collects both namespaces
from node zero and the restarted fourth node, anchored at the
earlier retained private successor; compare both projected heads
and the final signed hash and publish the verified test report.
New CI acceptance required. No mainnet registration, signing,
broadcast, private archive access, independently authenticated
latest tip or migration. Next: 50C actual explorer timeline and
head-detail view using these collected reports; then local
recovery status and explicitly reviewed scheduling. F1–F6 and
H1–H10 remain binding.


### Phase 50C — Exact Knowledge Evolution Timeline

50B f44fbb8 repository CI 51269797119 passed. Its ordinary Go
build/test/vet and both native network jobs passed; isolated AI
network job 51269796769 still running at review. Preserve all
prior P0 work. No live migration.

**Super-Idee — Sparse Epoch Lens:** extend the existing Knowledge
Evolution section, without changing its report schema or adding
an RPC or private archive dependency. Only after canonical report
and detached pin verification, classify each selected closed
100-block window separately for public and private namespaces:
observed record (included in a selected report row), referenced
predecessor (pin asserted by a later observed record, not its own
membership proof), declared gap (strictly inside an observed
record's predecessor interval), or unknown/not observed. The
first-record predecessor zero describes gaps before that record;
a null head at an observed height is not extended to a perpetual
absence claim. Declared gaps inherit the report's trust boundary;
the browser has not independently authenticated the underlying
chain. No inferred missing backup or learning loss.

A page contains at most twelve windows. Exact BigInt page
arithmetic and direct jump avoid iterating over potentially huge
historical gaps, including heights above JavaScript's safe integer
range. Latest closed window uses the last observed state height,
not the local wall clock or unverified RPC tip. Selection shows
available original hashes, previous window, inclusion height,
observation header, block and AppHash, or the referring/declaring
record for non-observed entries. Unknown entries have no fabricated
hashes. Buttons are labelled, keyboard-accessible and distinguish
states by text, not color alone. A separate bar view counts
distinct observed public/private records cumulatively per report
row. Equal row spacing represents observation order, not elapsed
block time, throughput, full history or intelligence growth.
No interpolation of skipped records. Report file or pin changes
immediately clear all derived timeline, chart and detail state.
The previous research archive interface remains unchanged.

New Node tests replay a canonical pinned synthetic report, verify
all four classifications, predecessor and gap links, deduplication,
invalid jumps, empty range and exact bounded pagination at heights
above 2^53. The existing actual mobile Chromium check is extended
with four windows, detail selection, cumulative bars, invalid jump
and stale-state removal. These are new CI test expectations, not
yet measured results. Local: open /explorer/knowledge-history.html,
import dashboard.json and its independently retained pin; no new
server endpoint. No automatic live data feed, private backup
verification, production scheduling or independently verified
latest tip. Next 50D: separately labelled local recovery and
learning status with actual local evidence and privacy boundary.
F1–F6 and H1–H10 remain binding; no P0 closure.


### Phase 50D — Local Knowledge Health Center

50C 17621d1 repository CI 51271979923 passed, including Node
timeline and mobile browser regressions. Ordinary Go and both
native network jobs passed; isolated AI network job 51271979916
still running at review. Preserve concurrent P0 through d04c680.
No live migration.

**Super-Idee — Recovery-First Health Lens:** inspect the contents
of an explicitly selected coordinated backup only after rerunning
its existing full five-component verifier. For an encrypted
backup rerun age authentication and the complete coordinated
semantic replay with independently retained ciphertext, capture
and manifest pins and the selected local identity file. This
is a local verification action, not an always-on live status
probe. Verification can use temporary plaintext and significant
space/time; use protected local storage and TMPDIR. No new
persistent plaintext recovery directory is created. No live
database or application state is inspected or activated.

Project only fixed aggregate fields: selected dictionary sources,
accepted/rejected entries, lesson ledger version and conflicting
labels, memory records/recall artifacts/other unresolved records,
visual server inclusion and optional browser example count,
selected model reports/baseline/evolved counts. Exact decimal
strings preserve counts; null browser example count means not
selected, not zero. Model counts must balance. These counts
are not intelligence scores, accuracy, verified learning
improvement or a comparison to currently running state. The
local review timestamp is reported wall-clock time, not an
authenticated historical capture time. No private pins, keys,
nonce, source labels, filenames, original content or model
weights are exported. Counts and time themselves may be
sensitive; report is private-local-aggregate, not public evidence.
Do not commit, upload or send it unless intentionally disclosed.

From repository root, explicit local action:
```bash
python3 -B chain/ai-engine/knowledge_health.py coordinated \
  --root PACKAGE --expect-capture CAPTURE_PIN \
  --expect-manifest MANIFEST_PIN --output NEW_HEALTH.json
python3 -B chain/ai-engine/knowledge_health.py encrypted \
  --archive BACKUP.age --identity KEYFILE --expect-ciphertext CIPHER_PIN \
  --expect-capture CAPTURE_PIN --expect-manifest MANIFEST_PIN \
  --output NEW_HEALTH.json
```
Original pins must be retained independently; output uses the
existing exclusive private writer and returns a detached
domain-separated health_sha256. For coordinated mode output
must be outside the source package. Run encrypted mode with
a recovery identity to verify that particular recipient.
No automatic key selection or transfer. Existing private
archive and opening formats remain unchanged.

Open /explorer/knowledge-history.html and import the small health
report and its independent pin into the separate Knowledge
Health section. Browser checks canonical ASCII profile, fixed
field allowlist, count bounds, mode consistency, limitations
and WebCrypto digest. It does NOT decrypt or replay the archive
or independently authenticate the report producer; a forged
report with a new hash is not genuine recovery evidence.
No server API, upload, auto-refresh, public dashboard join or
on-chain binding. File/pin changes clear derived data immediately.

New real synthetic coordinated capture/replay and age recovery
recipient tests check metric equality, wrong key/pin rejection,
private fields excluded and exclusive output. Node and mobile
Chromium tests check exact count parsing, missing browser
coverage, false live-state claims, tampering and stale removal.
New CI required. Next: explicit reviewed local orchestration
of capture, seal, recovery verification and proof-backed outbox;
production autonomy and admission require separate policy and
network acceptance. F1–F6 and H1–H10 remain binding; no P0 closure.


### Phase 51A — Explicit private Knowledge Cycle Orchestrator

50C 17621d1 full CI passed (51271979923 / 51271979916).
50D 635cad5 repository CI 51274262160 passed; Go 51274262335
remained in progress at review. Preserve concurrent P0 changes
through c22e4a4. No live migration.

**Super-Idee — Stage-Sealed Knowledge Cycle:** one explicit
operator invocation replays two private signed-head evidence
files with the existing Go verifier and compares the resulting
eligible plan to a retained plan pin. Require a separately
reviewed capture configuration pin, explicit absolute source
paths and original lesson/memory pins. No automatic discovery
of user data, private key generation or trust anchor selection.
Use two distinct native age identities supplied by the operator;
derive their public recipients through age-keygen, seal the
exact captured package, then authenticate and replay with each
identity independently. This is OR-recipient recovery, not
threshold encryption. Compare the selected component coverage,
produce the local health report and prepare the existing
opaque commitment outbox. No unsigned message is returned by
the orchestrator itself: fresh linked head reconciliation
through private_genome_cycle.py is required for subsequent
manual review. No signer, broadcast, fee payment, live state
activation or independently verified latest network tip.

Use a protected pre-existing mode-0700 directory dedicated
to a single network and authority, outside the repository and
live data directories. Reserve one exclusive child per eligible
window. Record five immutable, domain-separated, predecessor-
linked stage receipts (reserved, captured, sealed, recovered,
prepared). CYCLE.json is written exclusively only on completion
and binds plan, last stage, work and health pins. Retain the
returned cycle_sha256 independently. All stage files are
PRIVATE, including capture and ciphertext pins, and the original
protected plaintext package is deliberately retained. No
secure deletion or off-device replication is performed. The
existing age verifier also uses temporary plaintext; select an
encrypted volume and protected TMPDIR. No private artifact
paths, original pins or keys are printed by the CLI. A crash
or failure may leave partial files or an incomplete directory.
Existing window directories are never replaced. This phase
does not yet validate the stage chain on restart, provide
automatic repair/resume or prove complete runtime consistency.
An expired historical plan may still produce a local backup;
it is not permission to submit a transaction.

Capture configuration is an explicit JSON object with exactly:
databases (lessons, memory, dictionary, visual absolute paths),
expected_lesson_head, expected_memory_checkpoint, recall_artifacts
(absolute path), dictionary_sources (source ID to absolute path),
model_reports (list of absolute paths), browser_export (absolute
path or null). It selects existing sources, not private keys.
Review the configuration locally and calculate its pin:
```bash
PYTHONPATH=chain/ai-engine python3 -B -c 'import json,sys; from knowledge import continuity as c,active_snapshot as l; print(c.pin("inpinity.private-knowledge-orchestrator.v1.config",json.load(open(sys.argv[1]),object_pairs_hook=l.unique)))' PRIVATE_CONFIG.json
```
Use the existing private_genome_cycle.py plan command with the
same proof inputs and known predecessor before invoking:
```bash
python3 -B chain/scripts/knowledge_cycle_orchestrator.py \
  --evidence PEER1.json --evidence PEER2.json \
  --network CHAIN --authority ADDRESS --anchor ANCHOR_PIN \
  --anchor-height A --last-height H --as-of UTC_TIME \
  --trusting-seconds 86400 --known-record PREVIOUS_PIN \
  --expect-plan PLAN_PIN --expect-config CONFIG_PIN \
  --config PRIVATE_CONFIG.json --root PRIVATE_CYCLES_DIRECTORY \
  --primary PRIMARY_KEYFILE --recovery RECOVERY_KEYFILE
```
For first window use --known-record "". Output directory contains
the selected plaintext package, backup.age, health.json, private
stage receipts, outbox/WINDOW and CYCLE.json. For manual review use
the existing reconcile command with the returned work pin and
outbox/WINDOW directory, and a fresh linked observation beginning
at the original plan header. Retain the keys and independent
pins outside this cycle directory. Do not copy private cycle
files to Git, public explorer evidence stores or ChatGPT.

New tests perform real synthetic coordinated capture, actual
age encryption, both recipient decryptions, semantic replay,
health projection and immutable outbox generation. Test
stage linkage, final pin, same-window overwrite rejection,
incorrect config pin, duplicate identity and injected seal
failure with retained capture. The unit test uses the existing
synthetic observation fixture rather than a real chain proof;
the CLI verifies actual evidence and the earlier network tests
exercise genuine signed admission separately. New CI required.
Next 51B: verify persisted stage history, fail-closed restart
inspection and explicit safe resume without replacing prepared
nonces. F1–F6 and H1–H10 remain binding; no P0 closure.


### Phase 51B — Persistent Cycle Recovery

50D 635cad5 full repository/Go CI passed (51274262160 /
51274262335). 51A 9a35b9f repository CI 51275765973 passed,
including actual local age orchestration. Go 51275766061
ordinary job failed in the concurrent bilateral IBC test
TestNativeBilateralCommittedIBCClients; the targeted header
hash bytes and timestamp instant comparison fix 06102f8
is on main, acceptance pending at review. Preserve all P0
changes. No production migration.

**Super-Idee — Immutable Recovery Frontier:** continue only
from a complete, explicitly selected stage boundary of the
existing 51A private cycle. New knowledge_cycle_resume.py
supports inspect and resume. Inspect checks exact canonical
private stage receipts, contiguous ordinals, predecessor hashes,
plan pin, reserved window and fixed payload schema, and expected
artifact presence. Its returned candidate stage pin is not an
independent trust source or semantic replay. Resume requires
an externally retained/reviewed stage pin, original plan and
configuration pins, original signed evidence inputs and two
explicit recovery identities. The same historical verification
timestamp is used to reproduce the original observation; it is
not a fresh tip or transaction authorization. Prefer retaining
the expected stage pin independently as stages complete; if
only a locally recomputed pin survives a crash, inspect and
review it explicitly rather than calling it external evidence.

A single cooperating writer lock (flock, nonblocking, private
regular .cycle.lock file) is used by new start and resume
operations on a protected local Unix filesystem. The lock file
is not removed; process exit releases the lock. Inspect CLI
takes the same lock, creating the file if absent. This is not
protection against a malicious local process, unsupported
network filesystem semantics or arbitrary filesystem races.
Keep all sources, pins, archives and cycle state protected.

Safe boundaries:
- Reserved only: stop for operator review; no captured package.
- Captured: replay the original captured package with its exact
  pins, then seal with the two explicitly supplied recipients.
  The original 51A reservation did not bind recipient identities;
  before sealing, operator selection of these recipients is
  therefore required. Once sealed, ciphertext is never replaced.
- Sealed: reauthenticate the original archive and replay all
  five selected components with both distinct identities.
- Recovered: additionally check original health report pin
  and exact aggregate projection (retain original timestamp),
  then prepare the first outbox only if absent.
- Prepared: check the exact retained work pin, original plan,
  opaque commitment and private opening binding to the original
  ciphertext/capture/manifest pins. Never call prepare again.
  Finish a missing CYCLE.json or verify its exact contents.
  Repeated complete verification returns the identical receipt.

Replay the selected plaintext package as well as both encrypted
recipient paths. This resume tool requires the original protected
package; encrypted-only disaster recovery remains the separate
existing recovery tool. No source database recapture or deletion.
If a later artifact exists without its corresponding receipt
(even an empty outbox directory), if receipts have gaps, a
receipt is malformed, the package or ciphertext changed, or
unexpected artifacts are present, stop without adopting them.
A crash between artifact creation and receipt publication is
therefore deliberately not auto-repairable. The next frontier
may have advanced if a new receipt was successfully published
before a later failure. Never regenerate a prepared nonce.
Preserve private files; do not commit them to Git.

From repository root:
```bash
python3 -B chain/scripts/knowledge_cycle_resume.py inspect \
  --folder PRIVATE_CYCLES_DIRECTORY/100
python3 -B chain/scripts/knowledge_cycle_resume.py resume \
  --folder PRIVATE_CYCLES_DIRECTORY/100 \
  --evidence ORIGINAL_PEER1.json --evidence ORIGINAL_PEER2.json \
  --network CHAIN --authority ADDRESS --anchor ANCHOR_PIN \
  --anchor-height A --last-height H --as-of ORIGINAL_UTC_TIME \
  --trusting-seconds 86400 --known-record PREVIOUS_PIN \
  --expect-plan PLAN_PIN --expect-config CONFIG_PIN \
  --expect-stage RETAINED_STAGE_PIN \
  --primary PRIMARY_KEYFILE --recovery RECOVERY_KEYFILE
```
For first window use --known-record "". Output is the same
completion receipt and pin as 51A; no unsigned message,
automatic signing, broadcast, fee payment, live activation or
stored-on-chain claim. Fresh linked reconciliation remains
mandatory before separate manual admission review.

Extend actual local age integration tests: fail after capture
and resume without recapture; lock contention; fail after seal,
resume without resealing; interrupt final receipt publication
after outbox, then complete and reverify without replacing
opening/work/ciphertext bytes; reject wrong pins, orphan
artifact, modified stage and modified ciphertext. Tests use
synthetic observation fixture, actual local cryptography and
replay. New CI required. Next 51C: durable independently
selected replica verification and explicit recovery policy,
then transaction review. F1–F6 and H1–H10 remain binding.


### Phase 51C — Independent Recovery Replicas candidate

51B 248170b repository CI 51277446739 passed. Earlier IBC
comparison fix 06102f8 full Go CI 51275847553 passed.
51B Go 51277446661 ordinary job failed again in the parallel
bilateral IBC test; subsequent committed-receipt-height fix
82027e0 is on main, acceptance pending. Preserve concurrent
native upgrade and P0 changes through 37f1eec.

**Super-Idee — Sealed Continuity Replica:** export a completed
private cycle to a new explicitly selected protected directory.
The original Genome ciphertext is copied byte-for-byte, not
re-encrypted (which would invalidate the opaque commitment).
A separate bounded native age-encrypted metadata capsule binds
the original completion receipt, outbox work and private
opening including the original nonce. No key, plaintext
learning content or original source directory is copied.
Require the independently retained original cycle pin, exact
completed stage lineage, captured pins, work and opening binding.
Reopen the copy and capsule with both distinct selected native
age identities and actually replay all five selected components
before publishing REPLICA.json. This is OR-recipient recovery,
not threshold encryption. The receipt and detached replica pin
are private metadata; keep the two detached pins and recovery
identity independently. No upload or key escrow.

Default export requires a destination parent on a different
filesystem device (st_dev) from the source. This is only an
observed filesystem distinction, NOT proof of separate physical
hardware, independent administration or offsite availability.
--allow-same-device-test explicitly relaxes this for fixtures;
the receipt records the actual device comparison. Export one
replica per explicit invocation; separate destination choices
and their physical independence remain operator responsibilities.
No automatic synchronization, rolling replica retention, polling
or verification schedule. Exclusive destination, bounded
streaming copy, file and directory fsync, ordinary failure
cleanup of only the new destination; a process crash can leave
an incomplete directory without a valid receipt. Protected local
storage and TMPDIR are required because verification uses
temporary plaintext. No secure deletion claim.

From repository root:
```bash
python3 -B chain/scripts/knowledge_cycle_replica.py create \
  --source PRIVATE_CYCLES/100 --destination PROTECTED_VOLUME/replica-100 \
  --expect-cycle CYCLE_PIN --primary PRIMARY_KEYFILE --recovery RECOVERY_KEYFILE
python3 -B chain/scripts/knowledge_cycle_replica.py verify \
  --replica PROTECTED_VOLUME/replica-100 --expect-replica REPLICA_PIN \
  --expect-cycle CYCLE_PIN --identity RECOVERY_KEYFILE
python3 -B chain/scripts/knowledge_cycle_replica.py restore \
  --replica PROTECTED_VOLUME/replica-100 --expect-replica REPLICA_PIN \
  --expect-cycle CYCLE_PIN --identity RECOVERY_KEYFILE \
  --destination PROTECTED_RESTORE_PARENT/NEW_RESTORE
```
Replica contains exactly backup.age, metadata.age, REPLICA.json.
Verification requires only replica, two detached expected pins
and one appropriate identity, not the original cycle or primary
identity. Restore produces a fresh protected directory containing
verified package/, reconstructed supported state/, original
work/opening.json, work/work.json and CYCLE.json. This is isolated
disaster recovery, not a reconstruction of every original stage
file, health report or full runtime. The original work and nonce
are unchanged. No live activation, signature, submission or
proof of on-chain admission. A fresh linked blockchain observation
and separate manual admission review are still required.

Extend actual local age tests: create completed synthetic cycle,
reject same-device default and wrong pin, explicitly create
same-device fixture, require exact copied ciphertext, exclusive
destination and private file permissions; delete only generated
source cycle and primary key, verify and restore using recovery
key and replica, compare exact original work/opening bytes and
restored database, reject wrong pins and each corrupted ciphertext.
New CI required. No claim of independent physical backup testing
or continuous availability. Next 51D: controlled admission
review with fresh proof, retained cycle and verified replica
policy; no automatic live signing. F1–F6 and H1–H10 remain binding.


### Phase 51D — Controlled unsigned admission review candidate

51C e3dcf38 repository CI 51278787127 passed, including the
local encrypted replica and source-loss restoration regression.
51B 248170b isolated AI job 158396609870 and both native
network jobs passed; its overall Go workflow had a separate
bilateral IBC failure. The 82027e0 receipt-height correction
Go workflow 51278198095 remained in progress at review.
51C Go workflow 51278787100 ordinary job failed in the
concurrent native daemon upgrade boundary test (SetInitChainer
on sealed BaseApp); targeted pre-load hook fix ae12b0c is on
main, acceptance pending. Preserve concurrent P0/IBC/upgrade
changes through ae12b0c. No migration or P0 closure.

**Super-Idee — Two-Step Recovery-Gated Admission Review:**
require original complete cycle and detached cycle/replica pins,
exact stage lineage and work/opening binding, original archive
replay with the selected primary identity, and fresh replica
metadata/decryption/component replay with a distinct recovery
identity. The original source and replica must currently report
different filesystem devices and the original export must have
reported that distinction. This does not prove physical or
administrative independence, offsite availability or continuous
durability. The internal same-device fixture mode is not exposed
by the CLI. Keep all recovery paths and metadata private.

Both review and export require two actual signed evidence inputs
with the same final signed header time, linked from the original
plan's retained block hash and height. The existing Go proof
verifiers run with the actual local UTC clock as verification
time. The candidate policy requires a strictly less than
180-second-old final header, no future timestamp, and at least
12 blocks remaining until window+100, as measured at the
observed historical successor. Check time again after expensive
archive and proof replays. These are conservative development
parameters, not measured production guarantees. A slow replay
can expire the review; use new evidence. Header age relies on
the local clock and signed consensus time and does not prove
that no newer network state exists. The on-chain keeper remains
the final authority on the actual admission window/predecessor.

The first invocation emits a review pin binding exact cycle,
replica, work and evidence pins; network, authority, original
anchor and trust period; observed block/AppHash, target window,
predecessor, opaque commitment, signed timestamp, expiry and
policy results. It does not emit the message. An explicit
second invocation with --expect-review repeats both actual
archive replays, proof verification and reconciliation, compares
the exact recomputed review pin, and reveals only the existing
unsigned SDK message body (not a transaction envelope).
A changed proof, expired review, conflicting/advanced head,
changed predecessor, corrupted backup or wrong pin stops.
No signing, sequence/account-number lookup, fee selection,
gas quote, broadcast or execution authorization. The review
hash is an integrity reference, not a signature, one-use token,
on-chain lock or permission grant. A manually copied message
cannot be revoked by this tool. Review output is private local
metadata, not public evidence. Keep protected TMPDIR for replay.

From repository root, for a completed original cycle and selected
different-device replica:
```bash
python3 -B chain/scripts/knowledge_cycle_admission.py \
  --source PRIVATE_CYCLES/100 --replica-dir PROTECTED_VOLUME/replica-100 \
  --expect-cycle CYCLE_PIN --expect-replica REPLICA_PIN \
  --primary PRIMARY_KEYFILE --recovery RECOVERY_KEYFILE \
  --evidence NEW_PEER1.json --evidence NEW_PEER2.json \
  --network CHAIN --authority ADDRESS --anchor ORIGINAL_PLAN_HEADER_HASH \
  --anchor-height A --last-height H --trusting-seconds 86400
```
Review the returned fields locally; repeat with the same evidence
and --expect-review REVIEW_PIN to reveal the exact unsigned
message if all gates still pass. No automatic transfer to a
wallet or SDK signer. If the original source is lost, isolated
replica restore remains available but this specific two-copy
admission review must stop. No unattended authorization or
production registration.

Extend actual local age fixture tests: successful two-step
review with mock signed observation boundary, original nonce
unchanged, default same-device rejection, duplicate identity,
wrong anchor, inadequate block margin, wrong review pin,
conflicting target, corrupt metadata and expired signed time.
Real encrypted source and replica replays are exercised.
The existing network test independently verifies signed SDK
admission; the new review tool is not yet integrated with that
network. New CI required. Next 51E: multi-window end-to-end
test with distinct capture states, replica/review policy and
explicit test-only signer, including gaps and interruption.
F1–F6 and H1–H10 remain binding; no live migration.


### Phase 51E — Multi-epoch recovery-gated signed knowledge drill

51D 07c640b repository CI 51280530386 passed, including the
actual local archive/replica review tests. 82027e0 full Go CI
51278198095 passed. 51C isolated AI and native network jobs
passed; its overall Go job had a separate native upgrade
boundary failure. 51D Go 51280530510 ordinary job failed in
the same upgrade rehearsal, now at comparison of map[string]uint64
and module.VersionMap despite identical values. Targeted type
conversion fix cb955f2 is on main; acceptance pending. Preserve
all concurrent P0 changes. No release gate closure.

**Super-Idee — Evolving Ledger Recovery Drill:** replace the
remaining random private opening fixtures in the existing
guarded four-validator network with actual synthetic
coordinated capture, native age encryption, five linked
orchestrator stages, exact encrypted replica export, and both
recovery-gated admission review calls. All four windows 100,
200, 400, 500 capture the same synthetic source lesson ledger
as it advances through versions 1, 2, 3, 4. Each later window
adds one actual lesson event with the previous independently
retained ledger head as expected predecessor. Other supported
components remain selected and replayed; no claim that every
component learned, that model accuracy improved, or that these
counts measure intelligence. Window 300 is deliberately skipped.

At each window obtain a signed private head observation at
window+2 linked to the preceding anchor (first window starts
from the existing verified empty namespace at 102). Generate
the original plan and config pins from the actual fixture.
Run the existing orchestrator and create the existing encrypted
replica, using explicit same-device fixture mode (not a physical
independence claim). Both admission calls replay actual encrypted
archives and invoke the existing real Go signed proof verifier
on fresh captured evidence from two peers. The original plan
header is the anchor; no mocked cryptographic verifier in this
network test. Require reviewed unsigned message byte identity
with the outbox body, no execution authorization and at least
the provisional 12-block margin at the observed header and
again at the two observed RPC tips before the test signer.
Only the existing guarded disposable network submits signed
SDK transactions with the public TEST-ONLY account. Wrong
predecessor, duplicate and unauthorized submissions remain
tested. The normal application still does not register this
candidate production service.

Change only this disposable knowledge network's configured
commit interval from 400ms to 1s to leave room for the additional
replays. This is a timing budget choice, not a throughput
measurement or a change to the chain's target block time.
The 180-second signed header age and 12-block review margin
remain unchanged. The existing network step timeout remains
32 minutes; actual timing/CI acceptance must be measured.

After verified inclusion and exact linked reconciliation, remove
only that generated original cycle directory, keeping the
encrypted replica. The generated synthetic input ledger remains
available for the next window. After all four admissions and
the existing fourth-validator restart, retain the original
historical state-proof checks for all records and check the
skipped window remains absent. Remove the generated primary
identity; recover each original archive and encrypted metadata
using the second identity and detached pins. Compare exact
original private opening/work bytes, authenticated opaque
record and predecessor, restored lesson ledger head and version,
and all five supported component files. Original reference bytes
are retained in process memory solely for comparison, not for
restoration. Require four distinct lesson heads and restored
versions 1 through 4. Extend the final selected proof height
to include the last private transaction, maintaining the
existing public archive and paired dashboard proof checks.
Report aggregate coverage only; no private nonce, keys, archive
pins or original contents in the recovery report.

New CI required. This is a single-host synthetic multi-window
integration candidate, not an unattended production daemon,
independent storage or validator governance proof, general
learning-improvement proof, or actual owner backup. Existing
51B interruption/resume regressions remain separate local
evidence. No live migration, signing permission or P0 closure.
Next 52: assess actual acceptance, measure runtime/admission
budgets, define production authority and upgrade/rollback
conditions and remaining autonomous scheduling gates before
any regular application wiring. F1–F6 and H1–H10 remain binding.

Phase 51E CI correction: the requested disposable 1s commit interval was
missing from the existing helper allowlist (job 158414375520). Add that
exact literal and test strict rejection/unchanged default. No relaxation
of admission margin or freshness, no live block-time change. CI pending.


### Phase 52A — Production readiness and release blockers

51E 7af019e repository CI 51282811462 passed. The isolated AI
network job 158414375520 in Go workflow 51282811382 failed
before validator start: node_restore.configure rejected the
new 1s disposable interval. Correct the explicit allowlist to
accept exactly 150ms, 400ms and 1s, with regression checking
all three and rejecting arbitrary intervals without modifying
the configuration. No live node configuration changed. The
51E four-cycle end-to-end acceptance remains open. Both native
network profiles and independent SDK snapshot recovery job in
that workflow passed; ordinary Go job still running at review.
Preserve concurrent IBC error-ack and native work through e56e33b.

**Super-Idee — AI Release Boundary Inventory:** add read-only
ai_production_review.py with source fingerprints, explicit
candidate profile checks, ten named open/blocked release gates
and exact integer capacity calculations. Run in repository CI.
This is source-specific diagnostic evidence, not a compiled
binary observation, a semantic static analyzer, or a release
certificate. Unexpected checked source changes require review;
unchecked changes may also affect safety. No gate may become
approved from this report, and no activation option exists.

Concrete code findings:
1. Normal app_config.go does not register x/ai. The adapter
   requires both candidate build tags. Production store wiring,
   consensus version, signed routing and independent binary/
   upgrade acceptance remain open. No regular registration now.
2. AppModule.ExportGenesis and InitGenesis use the legacy
   KnowledgeGenesis codec. The export fails closed with public
   or private checkpoint state. The separate complete nested
   private archive codec works in isolated keeper tests but is
   not the SDK AppModule export format. Require a versioned
   complete SDK export/import path, actual populated app round
   trip, original height preservation, independent export pin
   handling and coordinated upgrade rehearsal before registration.
3. Both checkpoint validators use k.checkAuthority(record.Authority)
   for historical reads, and legacy genesis validates against
   one actor. Changing the configured authority can make old
   records unreadable and block subsequent submissions. Add
   a diagnostic Go regression reproducing this without changing
   the underlying store. Prefer stable governance address with
   explicitly restricted operator delegation; assess historical
   authority intervals, proofs, record validation and archive
   compatibility before accepting direct rotation. Do not rewrite
   old record authority or hash. No authority change in this phase.
4. Both complete checkpoint archive profiles cap records at
   100,000 per namespace (public 64 MiB archive, private 128 MiB
   including public). At hypothetical six-second cadence and one
   record per 100 blocks, the row budget is reached after
   60,000,000 seconds (694 whole days); byte budgets can bind
   earlier. 95 years at 365 days/year gives 499,320,000 blocks
   and 4,993,200 windows per namespace. Current full archive
   format cannot represent that full-cadence history. Plan
   authenticated streaming/chunked export and bounded verification,
   with exact historical membership and no silent pruning or
   altered historical identities. This is a forecast, not measured
   growth, and not a mandatory write quota.
5. The public checkpoint candidate accepts historical windows
   older than 100 blocks; private admission requires inclusion
   in window+1..window+100. Do not silently harmonize the two
   policies; review public late admission/backfill separately.
   Both candidate gas charges need actual measurement. Models
   and events require separate state-growth and governance review.
6. No external runtime, training, encryption, or network access
   belongs in consensus transitions. No new BeginBlocker or
   EndBlocker dependency is permitted in the proposed design.
   Off-chain failure may create gaps, not stop consensus.
   Demonstrate this in the regular application before activation.

Next 52B measure real capture/recovery/review and Go gas budgets
and evaluate observed block cadence. 52C design stable governance
and delegated authority policy; 52D complete versioned application
archive and upgrade/migration path with forward corrections.
52E local bounded scheduler, 52F independent production-like
network/recovery acceptance. Candidate phase order may change
based on failures. F1–F6 and H1–H10 remain binding; no production
activation, live migration, authority change or gate closure.

Local source diagnostic:
```bash
python3 -B chain/scripts/ai_production_review.py
python3 -B -m unittest discover -s chain/scripts -p test_ai_production_review.py -v
python3 -B -m unittest discover -s chain/scripts -p test_disposable_interval.py -v
(cd chain && GOMAXPROCS=2 go test ./x/ai/keeper -run TestPrivateGenomeProductionAuthorityBoundary -count=1)
```
New CI required. Source checks and diagnostic regression do not
remove the identified release blockers.


### Phase 52B — Measured admission and recovery budgets

52A de9ee49 repository CI 51285330810 passed, including source
inventory and explicit disposable interval regression. Its Go
workflow 51285330802 remains in progress; native P2P follower,
native memo fixture and independent SDK snapshot recovery jobs
passed. The corrected 51E four-cycle drill is still running in
the examined workflows. No end-to-end pass inferred from local
tests. Preserve concurrent P0 changes through e52bf02.

**Super-Idee — Budget Telemetry Without Authority:** use a
fixed-stage monotonic timer in the existing disposable network
fixture. Record actual completed orchestration (capture/seal/
dual replay/outbox), replica export, fresh evidence collection,
first review, repeated review/message export, and isolated
restore durations, with integer ceiling milliseconds. Per-window
report also includes verified observation header, RPC tip
observed immediately before test signing, actual inclusion
height, remaining block margin and observation-to-inclusion
distance. Measured pre-sign stage sum excludes intermediate
work, source lesson mutation, signing and broadcasting; it is
not full elapsed wall time. It does not derive a time deadline
from the nominal block interval. Failed/incomplete stages do
not emit a successful complete timing report. The aggregate
network report contains no keys, private pins, source paths or
learning content. A local real capture/seal/replay/outbox test
also prints the measured orchestrator duration independently
of network test success.

Add tagged Go diagnostic TestKnowledgeAdmissionGasStudy: use
fresh SDK context meters for first and second valid public
and private message-handler calls, log proof bytes, explicit
candidate gas charge and consumed gas, and exercise a malformed
maximum-sized 65,536-byte witness with no head change. This is
handler/store gas, excludes ante/signature and complete
transaction overhead, and is not a worst-case valid witness
benchmark. Existing charges 50,000+10 per witness byte and
25,000 private remain unchanged. No fee decision or gas limit
increase. The test only runs under the existing candidate tag.
No clock or performance value enters consensus state.

Exact timer regressions check rounding, incomplete/failed
stages and admission height consistency. Network and Go tests
must actually run before quoting measurements. No fabricated
latency, extrapolated TPS or production deadline guarantee.
The provisional 180-second signed header age and 12-block
margin remain unchanged. Next: evaluate measured sample
results, include larger valid witness/storage workloads and
independent slower machines, then stable governance/delegation
design (52C). Complete app genesis/streaming archive and
upgrade migration remain blocked (52D). F1–F6 and H1–H10
remain binding. No production authorization or live migration.


### Phase 52C — Stable governance and restricted operator policy

52B db09f8b full repository/Go CI passed (51287533240 /
51287533553), including the corrected 51E actual four-window
signed integration, all native jobs and P2P snapshot follower.
Measured from isolated AI job 158430195790: windows 100, 200,
400, 500 admitted at heights 116, 215, 412, 512. Pre-sign
selected-stage sums 3951, 1768, 1777, 1715 ms; remaining RPC
observed blocks before signing 85, 89, 93, 92. All four source
cycles removed, recovery recipient restored lesson versions 1–4
and exact original opening/work, 16 validator record comparisons,
five restarted-validator historical proofs. Synthetic single-host
same-device fixture only. Handler gas samples: public valid
910-byte proof 90390 / 96866; private valid 46540 / 52041;
65536-byte malformed public witness 712084. No full transaction,
worst-case, independent storage or production guarantee. Existing
gas charges, 180s header age and 12-block margin unchanged.

**Super-Idee — Stable Principal / Rotating Operator:** add a
pure deterministic Go policy candidate in x/ai/authority.
Do not rotate Keeper.authority or modify any historical
checkpoint identity. Use a stable network/genesis-bound
governance principal; operator rotation changes a separate
policy revision, not the record Authority. Initial state paused,
revision 1. Only the authenticated stable principal may replace
policy at a nondecreasing consensus height with an exact expected
revision. Reject revision overflow, mismatched chain/genesis/
principal, malformed addresses, invalid height/scope/window and
out-of-window grants. Candidate addresses are canonical hex of
20/32-byte raw SDK principals, not arbitrary supplied Bech32
labels. Actual future adapter must derive principals from SDK
authentication, not trust caller strings. No cryptographic
authentication is performed by this pure package.

At most one active delegation for one exact 100-block window,
public/private/both scope and inclusive height interval confined
to window+1..window+100 (maximum 100 blocks). The operator
cannot grant, change, pause or unpause permissions, submit model
or learning registry mutations, transfer funds or sign as
governance through this model. Direct stable-principal public
historical backfill retains the existing candidate rule; direct
private admission remains window-limited. Pause denies both
public and private admission, including direct principal
admission, and clears delegation. Unpause never resurrects an
old grant unless a new explicit grant is supplied. Every
decision binds expected revision; stale work fails after any
update. No automatic keeper dispatch, signer, persistence,
fee collection, transaction routing or production registration.
A decision is not a one-use token or commitment to a specific
payload; existing keeper window/predecessor checks are still
needed. The model alone does not enforce a pause on existing
candidate SDK handlers. No generic unrestricted SDK authz grant.

Add pure policy tests for rotation, scope separation, expiry,
chain/genesis mismatch, stale revision, failed update without
mutation, governance-only pause and explicit unpause. A separate
test-only keeper composition uses the stable governance
principal selected by the policy to insert public/private
records, rotate operator for next private window, reject old
operator and paused decisions, verify original public/private
record bytes and predecessor digest unchanged. Existing keeper
continues to reject direct delegate submissions. This is a
compatibility test, not a registered authenticated SDK adapter.
The 52A direct-authority-change diagnostic stays in place.

Remaining work: explicit governance-reviewed protobuf/SDK
message shape and authenticated atomic dispatch, persisted
versioned policy and event/audit history with actual operator,
separate store prefix, complete export/import including policy,
proof-backed policy query, gas and rollback/upgrade tests,
actual signed unauthorized/expired/revoked transactions,
stable principal choice for production genesis, emergency
governance liveness and independent validators. One-window
delegations require a governance/operator workflow that can
meet the real cadence; no unattended perpetual grants.
A governance principal compromise is not solved by operator
rotation. A future transition away from the principal itself
requires a separate historical authority design. F1–F6 and
H1–H10 remain binding; no production gate closure or migration.
Next 52D: versioned complete AppModule genesis and segmented
archive design, then authenticated persisted policy integration
before any normal app wiring.


### Phase 52D.1 — Complete tagged AppModule genesis codec

52C ffce28b repository CI 51315997015 and ordinary Go/native
jobs passed. Its isolated AI job failed at the staged Pyramid
protobuf comparison. Subsequent unchanged-AI main e0d8422
full repository/Go CI passed (51316385943 / 51316385892).
Preserve concurrent range lifecycle and liquidity work through
a51297d. No regular AI wiring, migration or gate closure.

**Super-Idee — Genesis Continuity Envelope:** integrate the
existing bounded complete private/public/legacy archive into
the tagged AppModule hooks, without rewriting historical record
bytes or changing the consensus store schema. Registry-only
state retains the legacy protobuf JSON export/default and
import. If legacy export rejects populated checkpoint maps,
attempt the complete private genome export; this revalidates
all supported maps, and corruption must still fail closed.
Use explicit schema inpinity.ai.app-genesis.candidate.v1,
Archive (exact nested canonical private genesis archive object)
and ArchiveSHA256 (existing private archive domain pin).
The wrapper is bounded to 129 MiB including whitespace.
Canonical complete envelopes permit JSON pretty-print whitespace
via compaction, but reject unknown fields, duplicates, reordered
fields, alternate schema or invalid archive digest. Legacy
protobuf JSON handling remains for the registry/knowledge object.

Stateless ValidateGenesis validates the complete archive
envelope, nested public and legacy state and lineages against
the archive-declared chain and maximal allowed context height.
It cannot authenticate the actual target chain or import
height. InitGenesis checks the actual SDK context, original
authority, root and export height, empty destination, and
existing cached full re-export before committing. The embedded
pin is integrity only, NOT an independent state proof: the
operator must independently authenticate the entire proposed
chain genesis/export and its expected pin. An attacker can
recompute a new pin for an arbitrary structurally valid archive.
No height reset, chain ID change, authority rotation, live
upgrade or private plaintext included. Module consensus version
and regular app configuration unchanged.

Extend tagged AppModule router regression with real public and
private checkpoint maps and original knowledge receipt, complete
module export/validation, pretty JSON, invalid pin and unknown
field rejection, wrong chain/lower-height import rejection,
exact same-height re-export, populated destination rejection,
original query responses and next private checkpoint continuity.
These are new test expectations, not accepted CI evidence yet.
Existing isolated keeper archive tests continue to exercise
model registry histories, both lineages and rollback. This is
not a full daemon exported-genesis restart test: real SDK
initial-height/export path and independent certification remain
open. Update source-specific production review to recognize both
module codec branches while retaining AI-P0-02 as blocked until
the full daemon/height-preserving upgrade acceptance exists.
The complete bounded codec still caps each checkpoint namespace
at 100,000 rows and byte budgets; the 129 MiB wrapper limit can
bind earlier after pretty printing. No unlimited history claim.
Next 52D.2: bounded segmented archive transport with independently
retained manifest, exact ordered record identities, streaming
validation and explicit import boundary. It must not bypass SDK
state or claim unlimited genesis capacity. Persisted authenticated
operator policy from 52C also remains open. F1–F6 and H1–H10
remain binding.


### Phase 52D.2 — Segmented checkpoint archive transport

52D.1 0f3a70d repository 51320962449 and isolated AI job
158543789842 passed, including tagged genesis round-trip.
Overall Go 51320962484 failed compiling the separate native
IBC process test (ClientState.GetLatestHeight absent in v11
interface). The parallel correction uses concrete Tendermint
ClientState.LatestHeight; ordinary Go job in 51349996598
passed. Preserve all concurrent research/range/IBC work through
75e35a7. No live migration.

**Super-Idee — Selective History Recovery:** read the existing
public and private checkpoint maps directly from a stable
committed SDK read context, without first materializing the
bounded complete genesis archive. Preserve exact original
canonical record bytes, record digests, inclusion heights,
authority and both predecessor chains. Verify each stored
record, map key, ordering, network/genesis and original head
pointer before returning a successful manifest. Public heights
may repeat; private inclusion heights strictly increase. Gaps
retain their original record meanings.

Candidate transport uses new domain-separated SHA-256 segment
and manifest pins, fixed schema versions, 1..4096 records per
segment, 20 MiB per segment, at most 16384 descriptors across
both namespaces, and a 16 MiB manifest budget. Descriptors
bind namespace order implicitly through their separate lists,
count, first window, predecessor cursor and final cursor.
Every nonfinal segment in each namespace is full. A selected
segment authenticates its exact bytes and validates its local
lineage against a separately retained manifest pin and the
configured stable keeper authority, without loading other
segments. The whole-archive verifier reads segments one at a
time using a bounded caller-supplied reader. The callback
implementation is responsible for a stable view and bounded
allocation; no general protection against hostile local
writers or mutable live contexts is claimed.

At nominal 6s blocks for 95*365 days, 4,993,200 windows per
namespace require 1220 segments each at 4096 rows (2440 total).
This is a capacity forecast within the descriptor/row limits,
not a measured multi-million-record workload. Actual bytes and
filesystem limits still apply. The descriptor list is bounded
and checked in memory; no unbounded or infinite format claim.

Offline filesystem adapter: create an exclusive protected
directory (0700), write digest-named segment files (0600),
fsync files, publish MANIFEST.json last and sync directories.
An interrupted export may leave incomplete files; no overwrite
or automatic adoption. Retain the returned manifest pin
independently. Bounded reads reject symlinks at the selected
file/directory, nonregular files, public permissions and
changed file identity; trusted protected ancestors and no
concurrent hostile writers required. No keys or private
openings exported, only existing on-chain candidate records.
No network service or consensus filesystem calls.

Lookup by exact window selects at most one segment using
ordered descriptor ranges, rechecks its digest and lineage
and returns the original serialized record. A missing file
is an error; a missing window means absent only in the selected
pinned transport, not cryptographic absence from chain state.
Selected verification says nothing about other files' availability
or authenticity of the exporter. Even a rehashed internally
valid archive can be fabricated without an independent trusted
manifest pin and committed state evidence.

New tagged keeper tests use actual populated legacy/private
archive fixture, compare exact public/private map bytes,
verify deterministic export, separate namespace ordering,
missing unrelated files versus whole-archive failure, wrong
pins, wrong namespace/index, altered/rehashed predecessor,
head-pointer corruption, empty archive, partial final segment
and sink failure. Actual filesystem tests cover exclusive
destination, private permissions, symlink rejection, selected
lookup and missing windows inside/between segments. New CI
required. From chain/:
```bash
GOMAXPROCS=2 go test -mod=readonly -tags=ai_knowledge_tx ./x/ai/keeper -run '^TestCheckpointSegment' -count=1 -v
```
The transport deliberately excludes legacy registry/models/events
and policy state. It is not a complete SDK genesis or import,
not an incremental append protocol, and does not remove the
100,000-row/64–128 MiB bounded complete genesis limit. No
pruning, rehashing, live store writes, CLI daemon export command
or automatic migration. Next 52D.3: explicit offline verified
restore boundary into an empty candidate store, legacy registry
binding and upgrade/restart validation with original heights.
AI-P0-02/04 and remaining authority integration stay open.
F1–F6 and H1–H10 remain binding.

Checkpoint segment transport correction: filesystem adapter now lives
in offchain/checkpointfiles, outside consensus keeper imports. Selection
and verification remain deterministic and callback-based in the keeper;
existing fixture tests exercise the adapter including exclusive export,
missing files, symlinks and selective lookup. No change to historical
record bytes or pin domains. CI pending.


### Phase 52D.3 — Segmented Knowledge Recovery

52D.2 segment transport and selective lookup already exist on main.
The subsequent 5a51f0e full repository/Go CI passed (51396585972 /
51396585767). Preserve concurrent work through c01cc2d, whose
repository CI passed and Go workflow was still in progress at review.

**Super-Idee — Atomic History Rehydration:** bind the complete supported
legacy registry protobuf to the existing public/private segment manifest
inside a separate versioned segmented-genesis envelope. The original
segment schemas, record bytes, inclusion heights, predecessor hashes
and fixed authority remain unchanged. The new envelope uses the
inpinity.ai.segmented-genesis.candidate.v1 domain and a separately
retained expected pin. Its nested manifest and legacy state are
validated against the actual target chain ID and original export height.
Limits: 104 MiB canonical envelope, 64 MiB legacy protobuf and existing
legacy row bounds, existing 20 MiB segment and descriptor bounds.
The exported pin is an integrity reference, not a proof of authentic
committed source state. The operator must independently authenticate
the source export. No policy state exists in this keeper yet.

Offline import into an empty candidate keeper uses the existing
InitKnowledgeGenesis validation inside a child SDK cache. Fetch each
segment once, verify the pinned descriptor, exact records and lineage,
then write original serialized records and reconstructed head pointers.
Re-export the restored registry and segment manifest at the original
height and segment size; require exact envelope bytes and pin before
publishing the cache. A missing or corrupt late segment must leave the
parent store unchanged. No witness regeneration or synthetic learning
event replay. This is atomic cache-based restore, NOT constant-memory
bulk import: the SDK cache retains restored writes and re-export
requires a full scan. Multi-million-row memory and disk performance
remain unmeasured.

Separate offchain/checkpointfiles adapter exposes ExportGenesis and
RestoreGenesis using protected directory, exclusive files and bounded
readers. Publish GENESIS.json last; incomplete exports remain
unselected. No filesystem dependency in consensus handlers, no daemon
CLI or AppModule hook, no live-store import or pruning. Require trusted
protected ancestors, stable read context and independently retained
pin. The directory includes the public on-chain legacy registry data,
not private learning plaintext or commitment openings.

New tests use the existing complete populated archive fixture, verify
late missing/tampered segment rollback, wrong chain/height/pin, malformed
legacy protobuf, single fetch per segment, exact original bounded
archive equivalence, deterministic segmented re-export, populated
destination rejection and continuation of original private lineage.
Filesystem fixture checks exclusive export, missing files and symlink
rejection before successful restoration. New CI required.

From chain/:
```bash
GOMAXPROCS=2 go test -mod=readonly -tags=ai_knowledge_tx ./x/ai/keeper -run '^TestCheckpointSegmentGenesis' -count=1 -v
```

The regular AppModule still has its bounded complete genesis codec.
A full daemon restart/height-preserving upgrade, authenticated persistent
operator policy, independently certified source and large-state recovery
remain open. No F1–F6 or H1–H10 gate closure. No live migration.
Next: actual isolated daemon upgrade/export/restart path and scalable
recovery rehearsal, then authenticated persisted operator policy.


### Phase 52D.4A — Actual AI daemon export and same-store restart

52D.3 7e8bae4 full repository and Go CI passed (51403582380 /
51403582383), including the isolated AI network and segmented
recovery regressions. Preserve concurrent P0 changes through
c794866. No live migration.

**Super-Idee — Height-Preserving Daemon Continuity:** the SDK
export callback previously constructed BaseApp without its
normal start options, and the export context did not explicitly
carry a chain ID. Set the export BaseApp chain ID from the
configured local Genesis using the SDK v0.55.2 parser, then
include BaseApp.ChainID in the export context. Both latest and
explicit height export use this identity. A mismatched historical
record must still fail validation. This is not independent
authentication of a local Genesis. Reject zero-height export
when the tagged AI module is registered, even if a different
module subset is requested. Regular application remains without
AI registration. Existing normal export paths require regression
acceptance as well.

Extend the existing guarded four-validator disposable drill,
after its four public/private epochs and existing recovery
proofs, with an actual SDK CLI export from stopped validator 3.
Reject zero-height export. Export only the ai module, retain
original height and compare the two nested domain pins, network,
genesis, authority, export-height/initial-height relationship,
all eight exact serialized record bytes and heads against the
previously verified records. Check that the legacy registry
protobuf exists; this check does not independently decode it.
The Python comparison is specific to canonical ASCII fixture
records and is not a general Go JSON canonicalizer. Add unit
regressions for wrong height/network, altered pin and rehashed
record tampering. Restart the same stopped node with original
database and validator signing state; the other three validators
remain online. Recheck all eight record values at export height.
Then use only the existing guarded test signer to submit one
more synthetic opaque private commitment at a later eligible
window, linked to the preceding private record. Verify actual
inclusion and restarted-node historical state proof. This extra
test is not another encrypted learning capture. No production
wallet, user key or source knowledge involved.

The new integration must pass CI before claiming actual execution.
The selected module export is NOT a complete bootable Genesis,
not a segmented file import and not an upgrade or new-database
restart. The original signed history and same-store restart remain
distinct from a new consensus genesis. Next 52D.4B: complete
application export/import into a separate disposable database,
review original network and height continuity plus validator
signing-state safety, without treating new genesis as a continuation
of signed block proofs. Full segmented large-state restore,
persistent authenticated SDK delegation and production certification
remain open. F1–F6 and H1–H10 binding; no release gate closure.


### Phase 52D.4B — Full SDK Genesis cold successor candidate

52D.4A 8aa8862 repository CI 51409253363 passed. In Go
51409253282 both native network profiles and both independent
snapshot recovery jobs passed; ordinary Go and expanded AI
network still in progress at review. Preserve concurrent P0
changes through 7019b5c. No release gate closure.

**Super-Idee — Cold Successor Trust Boundary:** extend the
guarded disposable four-validator test after the previous
same-store restart and historical proof checks. Stop all four
source processes before accessing their signing files. Full SDK
CLI export (no module filter) from the stopped source; compare
all four original public and five private records with retained
verified bytes and nested archive pins, retain network ID and
Pyramid root in the AI archive, require essential application
modules. Do not silently drop any exported module. This is a
new consensus genesis, not a continuation of old block hashes,
even though record validation requires the same chain ID.
No production chain or operator input accepted.

Preserve all exported application state without rewriting
historical inclusion heights. Choose successor initial height
max(SDK initial height, max of all four stopped signing heights
+ 1); allow at most two explicitly reported skipped heights,
otherwise stop. This bounded gap accommodates an outstanding
proposal or vote on an uncommitted height in the disposable
fixture only. No fabricated blocks or reuse of signed heights,
and no claim of a general migration rule. Independently retain
exact source export and successor Genesis SHA-256 digests.

Create four fresh guarded homes with no copied application or
Comet database, install identical full Genesis and validate
each before moving any signing material. Move, never reset or
copy, the original generated validator key, signing state and
node identity files; require original processes stopped and
original key paths absent. No automatic fallback/restart of the
source after transfer. Use only loopback peers and the existing
temporary test binary. Recreate only the public TEST-ONLY
account key, not the original keyring. No user key or owner data.

After new block production require distinct validator identities,
earliest block equals successor initial height, exact original
checkpoint record values at new state height on each validator
(36 comparisons), absent window 300, and the imported private
head verified with real signed proof from two peers relative
to a NEW anchor. This is proof of restored membership/head,
not proof of original transaction inclusion in the new history.
Submit one additional synthetic opaque commitment in a later
eligible window using the existing disposable test signer,
verify inclusion and predecessor at the new consensus root.
Not another encrypted learning capture. No state proof lineage
across the genesis boundary. Complete app export is bounded,
not yet a segmented daemon importer; other modules' semantic
equivalence beyond actual startup remains to be certified.

Add local regression tests for height fence, explicit gap,
unchanged app_state, missing required modules and rejection
of non-disposable network or unsafe height. New full CI needed,
including acceptance of the preceding 52D.4A extension. The
existing disposable network timeout remains 32 minutes; actual
runtime not yet measured. Large-state recovery, persistent
authenticated SDK authority, true scheduled binary upgrade and
independent operator acceptance remain open. No live migration
or production authorization. F1–F6 and H1–H10 remain binding.


### Phase 52D.5A — Persistent admission policy candidate

52D.4A 8aa8862 full repository and Go CI passed (51409253363 /
51409253282), including actual selected AI daemon export and
same-store continuation. 52D.4B d6d60a9 repository CI 51411450227
passed; both native network and both independent snapshot jobs in
51411450222 passed, ordinary Go and full AI cold successor pending
at review. Preserve concurrent P0 changes through fb593b2.
No production gate closure.

**Super-Idee — Revision-Sealed Governance Ledger:** reserve AI
collections prefix 9 with uint64 revision keys and a big-endian
eight-byte head pointer at key zero. Store exact canonical JSON
AdmissionPolicyReceipt records (schema, 52C state, predecessor
digest, own domain-separated SHA-256 with own digest field
blank). The fixed network, Pyramid genesis root and configured
stable authority are derived from keeper context. Initialize only
an empty namespace, by the stable principal, at a positive height,
paused revision 1. Apply complete revision-checked policy updates
in SDK child cache and publish immutable new receipt/head together.
Retain existing policy semantics: scoped one-window grant, rotation,
revocation and pause; reject stale revision, non-principal updates
and changed identity. Historical checkpoint bytes and authority
remain unchanged. Emit revision/pin policy event.

Head reads verify canonical current record, context, predecessor
digest and exact replay of the most recent policy transition
(or exact paused initial state). This is bounded last-link
verification, NOT a full historical replay, independent state
proof, or detection of arbitrary authenticated-store rollback.
Missing head in a nonempty namespace is corruption. No delete
operation. Full-history export, validation and proof-backed query
remain necessary.

Add internal scoped public/private admission methods: evaluate
the persisted policy with exact expected revision and current
SDK height, call the original validated keeper transition with
stable authority in the same child cache, emit actual operator
hex/revision/record digest event only on success. Operator bytes
must eventually come from real authenticated SDK dispatch, not
caller claims. These methods are private, no protobuf routes,
ante authentication, new gas charges, or public signer. The
existing public/private SDK handlers fail closed whenever ANY
policy state exists, including corrupt or orphan state, preventing
legacy-route bypass of a pause. Unconfigured existing candidate
network behavior is preserved. The policy governs checkpoints
only, not model or legacy registry write permissions. No new
regular AppModule registration or automatic policy initialization.

Until complete policy archive support exists, all existing
complete genesis codecs reject a nonempty policy namespace
through exportLegacyKnowledgeGenesis. Standalone checkpoint
segment transport remains checkpoint-only, not a complete export.
This is intentional fail-closed behavior, not a production-ready
migration. Never initialize policy on a live chain in this phase.
Next 52D.5B: complete versioned policy history archive, atomic
restore and historical transition validation, then dedicated
authenticated SDK routes and signed test network checks (52D.5C).
Existing records must retain their exact bytes; no silent export
loss, pause bypass, auto-unpause or rewriting past authorizations.

Tests added in ordinary keeper and tagged SDK candidate: init,
unauthorized and stale update, scoped public/private submission,
operator rotation, wrong predecessor, pause, original bytes,
cache discard, corrupted predecessor/orphan head, direct old
handler denial and complete export denial. No claim of actual
authenticated delegated transaction until the new SDK route and
signature tests exist. New CI required. F1–F6 and H1–H10 remain
binding. No live migration or production authorization.


### Phase 52D.5B — Complete governance history recovery candidate

52D.5A 25cde99 repository CI 51415154235 passed, but ordinary
Go job 158869180014 failed because untagged admission_policy.go
referenced tagged badGenesis. Native drills subsequently failed
when compiling checkpointverify. Correct the untagged error to
wrap types.ErrInvalidGenesis directly. Tagged keeper tests passed
before the isolated network failed. 52D.4B isolated AI job
158856394420 reached the fresh successor proof and failed at the
fixture key import because a local lesson snapshot overwrote the
CLI stderr file variable. Rename the snapshot variable, retain
the log handle. No successful full cold successor claim until
the corrected integration passes. Native snapshot jobs passed.

**Super-Idee — Governance Continuity Envelope:** add a complete
bounded policy-aware archive that nests the exact prior private
genome archive, including public checkpoints and legacy registry,
with its existing pin, all original policy revision receipts and
policy head digest. Domain inpinity.ai.policy-genesis.candidate.v1.
Only this new complete export may use the internal projection
helpers that include the old maps without the policy exclusion
guard. All old complete codecs and legacy SDK checkpoint routes
continue to reject configured policy. Validate canonical bytes,
independently retained expected envelope pin, actual chain/root/
authority and original export height; validate every historical
transition from the original paused revision 1 by replaying the
deterministic policy model. Require contiguous revisions, exact
predecessor digests, valid original heights and final head pointer.
Reject forged transitions even when all digests are recomputed.
The embedded pin is integrity, not external authentication of
source state or the original signers.

Import into an empty keeper through a child SDK cache: restore
the nested complete archive using the existing validated import,
then restore exact policy receipts and head, without synthesizing
authorization events. Re-export at original height and compare
exact bytes and pin before publication. Pause and revoked operator
state survive unchanged. The tagged AppModule now recognizes
schema inpinity.ai.app-genesis.candidate.v2 for this envelope;
legacy registry and v1 remain valid. No regular app registration,
policy initialization or authenticated operator message route.
A policy-bearing segmented complete codec remains open: old
segmented genesis continues to reject policy rather than omit it.
Standalone checkpoint segments are still checkpoint-only.

Bounds: 16,384 policy revisions, 16 MiB canonical policy array,
existing 128 MiB nested private archive, combined archive cap
144 MiB + 4096 bytes; AppModule wrapper cap 146 MiB. These
are candidate limits, not indefinite history capacity or a
constant-memory importer. At one revision per 100 blocks and
six seconds/block the row limit corresponds to about 113.8 days;
more frequent revisions reach the limit sooner. A scalable
policy history transport is necessary before production.
The new import validates historical policy transitions but
does not reconstruct an independently authenticated association
of every historic commitment with its authorizing operator;
the existing record formats intentionally remain unchanged.

Add regression with populated original registry/checkpoints,
three policy revisions including pause, wrong height/network/pin,
fully rehashed invalid initial policy, empty target after failure,
exact complete re-export and unchanged original archive projection,
no revival of revoked grant after unpause, earlier corrupt revision
rejected by complete export. New CI required. Next 52D.5C:
dedicated typed SDK messages, signer binding, gas and real signed
authorization/rejection tests, after these CI corrections pass.
F1–F6 and H1–H10 remain binding; no live migration.


### Phase 52D.5C — Typed SDK scoped admission candidate

52D.5B 93972fd and subsequent f4346cd contain the complete
policy archive and earlier corrections. f4346cd repository
workflow 51418089151 passed. Both native networks and both
snapshot recovery jobs passed in 51418089366; isolated AI
cold successor still running at review. Ordinary Go failed
because an untagged test referenced tagged exportLegacyKnowledgeGenesis.
The separate fix d262122 relocates this assertion to a tagged
test and preserves the untagged policy guard test. Preserve
concurrent economy and other P0 work through b900065. Full
corrected Go and network acceptance still required.

**Super-Idee — Signer-Bound Scoped Admission:** extend only
the existing staged KnowledgeMsg protobuf service with four
typed messages: InitAdmissionPolicy, UpdateAdmissionPolicy,
SubmitScopedCheckpoint and SubmitScopedPrivateGenome. Policy
administration explicitly annotates authority as SDK signer;
scoped admission annotates signer instead and never accepts a
caller-provided historical authority. Canonical SDK address
bytes, not a worker-supplied identity assertion, are passed
into the existing persisted policy decision after normal
SDK ante/governance authentication. The handler itself is
not an independent signature verifier and must never be
exposed as direct unauthenticated RPC. Existing stable
principal, revision, window, scope, pause and cache checks
remain binding. Empty operator must have zero grant fields;
reject scope narrowing/truncation before uint8 conversion.
The public proof remains bounded at 65,536 bytes; private
messages contain only opaque commitment and predecessor.
Legacy checkpoint routes remain denied once configured.

Candidate gas charge: 40,000 per policy initialization/update
or additional scoped policy check, plus existing public proof
charge (50,000 + 10/byte) or private 25,000. These provisional
charges are not measured worst-case transaction limits or fee
policy. No regular AppModule wiring, automatic initialization,
production authority or operator key use. Generate protobuf
bindings in the existing disposable overlay, not checked-in
generated files or regular daemon.

Extend isolated test selector to include Policy, AdmissionPolicy
and PersistedAdmissionPolicy, including the full archive replay,
legacy export guard and scoped handler regressions that the
previous selector did not run. Add actual direct keeper handler
tests for both scoped namespaces, malformed scope and pause.
Extend existing signed ABCI fixture at heights 204–309 on two
identical app copies with authorized/unauthorized initialization,
grant, wrong update, too-early/wrong predecessor/wrong chain
rejections, valid delegated private admission at 303, duplicate,
expiry, pause and unpause without old grant revival; compare
AppHashes, historical Authority and predecessor, original record
bytes and bank supply. This adds signed-test expectations, not
yet executed evidence. Public scoped success is handler-level
only; full signed public/real governance proposal routing and
policy proof query remain open. No new standalone public API.
No claim of a cryptographically authenticated historical
operator association beyond transaction/event evidence.

Next: validate generated bindings and actual signed tests,
measure policy gas and expiry/rotation on independent network
fixtures, then proof-backed policy query and policy-aware
segmented recovery. The bounded policy archive still needs
long-horizon capacity work, and one-window grant governance
cadence remains a design concern. No production authorization
or live migration; F1–F6 and H1–H10 remain binding.


### Phase 52D.5D — Cryptographic authority observations

Corrected isolated AI network job in f4346cd Go workflow
51418089366 passed the actual full SDK cold successor. Source
export height 614, highest stopped signing height 614, new
initial height 615, no skipped heights, 36 exact restored
record comparisons (four public and five private across four
fresh validators), restored private head proof under new
anchor, and a subsequent opaque test admission at 703.
Same-store selected export at 550 and admission at 603 also
passed. New genesis is a new consensus trust boundary, not
continuity of the old signed block lineage. Native networks
and snapshot jobs passed; ordinary Go had the separately
corrected untagged test compile error. Repository 51418089151
passed. 52D.5C 2f51d8e full CI still queued at review. Preserve
concurrent P0/economy changes through 2f66633.

**Super-Idee — Same-Root Authority Observation:** add the
ordinary, read-only stateproof policy verifier. It uses
collections prefix 9 with the exact uint64 head/revision keys.
Verify committed head pointer and selected canonical receipt,
plus immediate predecessor at the SAME authenticated IAVL/
multistore AppHash when revision exceeds one. Independently
supplied network, genesis root and stable principal hex must
match. Check original policy digest, revision, valid state,
height, predecessor digest and deterministic replay of the
last transition, or exact initial paused policy at revision
one. Explicitly reject missing or extra predecessor. Reuse
the existing strict two-level membership proof profile with
a conservative 2048-byte receipt limit (current bounded
policy fields fit); proof-op budget remains 4 MiB each.
Verify entire policy namespace absence via the existing
adjacent nonmembership boundary logic, not missing head
alone. A valid missing bare prefix in a populated namespace
must NOT certify absence. No write-path or historical hash
changes. Does not detect an orphan newer row under a committed
but malformed head, nor replay every older policy transition.

Expose checkpointverify --policy-head ANCHOR NETWORK GENESIS
PRINCIPAL_HEX AS_OF TRUST_SECONDS LAST_HEIGHT. Read bounded
JSON entries/head/current/previous; explicit nulls for absent
rows. Use existing adjacent signed-header verifier, explicit
retained anchor and verification time; AppHash in header H
authenticates state H-1. Nonempty observation requires matching
head/current/predecessor. Empty observation requires whole
namespace absence proof. Output observation flags explicitly
deny independent anchor authentication, latest network tip,
full history and execution/production authorization. The
principal hex is independently configured raw SDK address,
not arbitrary RPC metadata. Verification time and anchor
must be trusted by the caller. No signature or broadcast
function. An observed grant is not a reservation: the SDK
checks actual revision/height again on admission.

Extend existing signed ABCI regression: retain AppHashes at
204/205/207/306 and 309, prove policy absence, initial pause,
grant, later pause and unpause; evaluate projected eligible
operator request and revoked grant without claiming future
execution. Reject wrong principal/network, root, mixed-root
predecessor, stale revision, tampered record, missing
predecessor and false namespace absence. CLI malformed-input
regressions added. Actual signed-header positive CLI capture
on a network is a follow-up; this change adds positive
committed-state proof tests and reuses the already tested
header verifier, not a new complete network admission proof.
New CI required. No independent trust or mainnet gate closure.
Next: collect signed policy observations from two disposable
network peers, integrate proof-backed review with the existing
local outbox, then scalable policy-aware segmented recovery
and autonomous scheduler. F1–F6 and H1–H10 remain binding.
No live migration.


### Phase 52D.5E — Two-peer policy observations and outbox context binding

Previously staged 52D.5D was safely integrated on main as
995cddf, preserving concurrent work through 939c11f, without
force-push. 52D.5C repository workflow 51422001540 passed.
In Go workflow 51422001526 the isolated candidate passed its
earlier stages and was running the expanded network drill;
native networks and snapshots passed. Ordinary Go failed
in the persistent native validator drill at nativegenesisbuild:
missing artifacts/genesis/manifest.json. Set the fixture
builder working directory explicitly to chain/ according to
its documented relative artifact path. No Genesis values,
validator identities or production configuration change.
New complete CI required.

**Super-Idee — Two-Peer Same-State Authority Witness:** add
bounded read-only Python capture for prefix 9, exact head
pointer and selected revision plus immediate predecessor.
For an unconfigured namespace capture the bare prefix absence
proof, not just missing pointer. All queries at H-1, all
headers in the explicit bounded adjacent range. Require both
raw peer bundles to pass the existing local Go --policy-head
verifier using one retained anchor, independently supplied
identity/time and expected terminal height; compare complete
reports and reject unexpected authority flags. The executable
adapter must be trusted by the caller. A separate same-state
comparison binds fresh policy and private head observations
by network, genesis, anchor, header, height and AppHash.
This is context binding only, not a permission decision
or approval to sign. No imported report is trusted as proof.

Extend the guarded existing cold-successor network test,
AFTER its original record recovery and continuation checks.
Use the existing public test-only signer to initialize policy,
grant the existing fixture recipient a private-only future
window, pause and unpause. For each of five states (absence,
initial pause, grant, pause, unpause), capture two signed
policy observations and two private head observations at
the same committed root. Verify expected policy revisions,
grant payload, original private head unchanged, and no
grant resurrection. Reject a predecessor proof substituted
from the older grant root. The actual network test changes
policy using signed SDK messages, but does NOT execute a
delegated network admission. The previous signed ABCI fixture
covers that path subject to CI. No operator secrets are
added, no new signing tool, no live system interaction.
The independent peer evidence remains a same-host fixture,
not an independent operator trust certificate.

Add unit regressions for exact key selection, two-report
disagreement, unexpected authority flags and mismatched state
root/height. New CI needed for the expanded actual test.
The outbox context binding helper is groundwork only:
manual review still needs explicit scoped authorization,
fresh evidence, revision and expiry binding and separate
signer review before emitting a scoped unsigned message.
No new execution privilege, no change to 180-second/12-block
review budgets. Policy-aware segmented archives, independent
validators, production governance cadence, F1–F6 and H1–H10
remain open/binding as before. No live migration.


### Phase 52D.5F — Revision-bound scoped knowledge outbox

52D.5C isolated AI job 158892705330 in Go workflow 51422001526
passed the complete policy archive roundtrip, scoped public/private
handler tests and actual signed private ABCI delegation, pause,
revocation and matching restored AppHashes. Its cold successor
also passed again: initial height 613, 36 exact restored record
comparisons, next private admission 703. Ordinary Go failed
the native builder cwd check; correction in 52D.5E retained.
52D.5E repository/Go workflows 51429098635 / 51429098414 were
still queued at review. Preserve concurrent changes through b1de525.

**Super-Idee — Revision-Bound Outbox Seal:** extend the existing
two-step manual private admission review with an explicit optional
scoped mode requiring two raw policy evidence bundles and the
delegated operator address together. Re-run the existing original
encrypted replay, distinct recipient/replica replay, immutable
work and pending predecessor checks. Verify BOTH policy proofs
through the local Go verifier against the same independently
retained anchor, chain/genesis, exact observation height and
actual UTC verification time. Bind policy and private head by
network, genesis, anchor, header, height and AppHash. Require
matching header time and recheck the existing 180-second budget
after both proof runs. No previously imported report is accepted
as proof. Canonical lowercase Inpinity Bech32 checksum and
20/32-byte address decoding binds SDK address to policy hex.

Local scope is intentionally narrower than consensus: accept only
an actual delegate, not the governance principal, with private or
both scope, exact original work window, nonpaused policy and
valid revision, and eligible grant at projected next height.
Require at least 12 observed blocks before both private window
and operator lease expiry. No guaranteed future inclusion.
Do not accept future-only grants before projected next height.
The policy review binds revision, receipt digest, operator,
lease bounds, raw evidence pin and exact unsigned message pin
under a separate versioned review domain. On a second explicit
review with retained expected pin repeat every recovery and
proof check before revealing MsgSubmitScopedPrivateGenome.
No replacement of original work/opening, no new nonce, no fee,
sequence, signature, broadcast or transaction envelope. A
failed scoped check never returns a legacy message.

The prior legacy review mode is unchanged for unconfigured
candidate compatibility; it does NOT prove policy absence and
cannot release a scoped review by omitting the new arguments.
The SDK denies legacy routes whenever any policy exists.
Future autonomous service must require scoped mode or an
explicit proved empty namespace and must not silently downgrade.
CLI options: --policy-evidence (twice) --operator (canonical
SDK address), together with existing review arguments.
No production authorization, fee decision, local automatic
signer or live migration.

Extend the actual local capture/seal/replica replay regression
with canonical fixture addresses and mocked fresh proof outputs.
Test two-step pin, exact scoped message, unchanged original
files, invalid checksum, operator/principal mismatch, missing
paired arguments, pause, scope/window, future and near-expiry
grant, mixed root and changed revision or legacy downgrade.
The local test is not a real signed policy proof; network
proof integration and delegated network admission remain
separate. New CI required. Next: finish positive two-peer
network evidence acceptance and connect real scoped review
to guarded signed integration; scalable policy-aware segments
and service scheduler remain open. F1–F6 and H1–H10 binding.


### Phase 52D.5G — Scoped outbox network admission rehearsal

52D.5E and 52D.5F repository and Go workflows remain queued at
review (51429098635 / 51429098414 and 51438071856 /
51438072026). No new CI pass claimed. Preserve concurrent
changes through 919db0a.

**Super-Idee — End-to-End Scoped Recovery Witness:** extend
the guarded disposable four-validator cold-successor drill,
after the existing five policy observations. Use a separate
synthetic lesson fixture, fresh two-recipient encrypted backup
and replica; do not reuse the four original removed cycles or
their deleted primary identity. Generalize the existing
fixture's explicit window tuple, preserving its default four
windows and recovery checks. A second public test-only scalar
in a fresh guarded home provides a distinct account, funded
with synthetic stake from the fixture principal. No production
keyring, owner data or external operator input.

Grant revision 5, private-only, one future window, through
window+88. Obtain two authenticated private-head observations
and two policy proofs at the same state root, use the actual
two-step scoped review including original and replica replay,
and retain its exact unsigned message. Check the original
work's window, opaque commitment and predecessor are unchanged.
Submit signed stale-revision and legacy-bypass attempts,
require failed delivery and absence of target state before
successful scoped submission. Require observed signing margin
of at least twelve blocks before lease expiry, actual inclusion
within the grant, stable historical Authority and predecessor,
and independently verify record membership on all four
disposable peers at the successor root. Reconcile from the
original work observation anchor. Remove only the new synthetic
cycle, delete its primary test recovery key and reconstruct the
original opening/work and lesson state from the separate replica.
This is a new independent synthetic lesson version 1, not a
fifth evolving version of the earlier four-cycle ledger.

No signing or broadcasting in the outbox itself. Only the
existing disposable harness signs. No independent operator or
physical-device recovery guarantee. No altered historical
hashes, gas/fee policy, production authorization or migration.
New CI required for actual end-to-end execution. Next: resolve
queued/failing CI, test policy-aware segmented recovery and
prepare a fail-closed read-only 100-block service scheduler
with no automatic signing. F1–F6 and H1–H10 remain binding.
