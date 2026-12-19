# TRP1 interior layers and experimental glyph reading V1

> [Stand 20.12.2026 · Bildwerkstatt](PROJECT_STATUS_2026-12-20.md#bildwerkstatt) — Die Browserprüfung auf dem Mac ist für den gemeinsamen Stand V11 bestanden. Frühere offene Browservermerke beziehen sich auf die damaligen Zwischenstände. Unabhängige Fotos und freie Textgenerierung bleiben offen.

Base: 11075c2 passed 999 AI and 69 Explorer tests on Mac, 36 synthetic
shape cases, TRP1 and backup checks. Playwright installed but launch
looked under temporary HOME; launch driver/browser before isolating HOME.

## Existing idea IDs
A08 script detection (only explicit Latin uppercase pilot, not automatic
script identification); A16/A18 decoded TRP1 retains exact raster;
A17/A19 partial geometry and digital edge evidence; C03/C05 reviewed
word-region examples; A14/A15 and C04 synthetic positive/negative controls.
AIC-038–042 remain separate review/uncertainty functions. No automatic
knowledge admission, reward, change to consensus, or adaptive loop.

## Layer workflow
Open an image. The browser samples decoded RGBA at up to 256 on each
axis. Eight fixed RGB/alpha groups, four-connected components and
adjacent RGB/alpha maximum differences >=40 expose internal regions and
edges. Up to 24 nontransparent components, at most four per class,
with area cutoff and deterministic order. These are colour hypotheses,
not object masks, semantic layers or physical depth. A bounding box
may include other objects/background. A component click selects a
padded rectangle; manual zero-based coordinates may select any exact
rectangle in the edited full-resolution raster. Cropping does not
modify the parent image or its TRP1 root. Edits invalidate the selection.

A region can be compared with existing examples and manually confirmed
using its own cropped TRP1 root, colour features, optional silhouette
and description in the existing browser-local collection (100 roots).
A crop is a separate raster, not an assertion about the entire picture.
The optional region metadata retains the parent TRP1 root, original
rectangle and parent dimensions; validation checks bounds and rejects
whole-image regions (use ordinary confirmation instead). Identical
raster roots retain one current association, including current provenance;
this is not a full revision or multi-parent history. The word can be sent
to the existing Word Coach for a separately confirmed sentence lesson.
A separate region-language selector avoids changing the whole-image
language. No pixels or crop data are sent to the server.

## Text pilot
Choose a tight, single horizontal line with separated capital Latin
letters. Choose light or dark foreground. The reader samples at up to
1024x256, thresholds intensity at the midpoint of the observed range,
splits by occupied columns, maps each glyph to 5x7 and compares fixed
A-Z bit templates. Maximum five differing bits and margin at least two
bits; otherwise ?. Only a complete candidate can fill the region word
input, and it remains unconfirmed. Not general OCR; fails on touching,
decorative, rotated, mixed-case, multilingual or noisy writing.
Synthetic LEMONS in the known bitmap alphabet and inverted polarity
are regression cases, not evidence that the submitted decorative
LEMONS artwork is readable by this algorithm. No user artwork committed.
Native offline OCR and independent text benchmarks are subsequent work.

## Acceptance
node chain/explorer/test_vision.js
node chain/explorer/test_tripixel.js
python3 -B chain/explorer/studio_browser_check.py
Local acceptance pending. Tests include nested colour regions, exact
crop bounds, synthetic text, inverted polarity, blank rejection and
region provenance. Browser check additionally confirms a synthetic text
region, exports its metadata and transfers the label to the Word Coach.

## V2 – internal TRP1 structure and text proposals

Read the reconstructed colour raster (z = 2c - 255). At up to 256x256
measure absolute adjacent RGB-height differences divided by two and
averaged across channels, for horizontal, vertical and both diagonal
directions. A 4x4 spatial grid yields a 64-value integer descriptor.
Transparent pairs are skipped; zero may mean no valid pair. This is a
sampled appearance descriptor, not exact contour triangulation or depth.
Confirmed region examples keep the optional descriptor and compare
mean absolute differences with up to three distinct prior labels.
Old examples remain readable; no existing classifier is overwritten.
Distance is neither a probability nor proof of an object identity.

Explicit scan: sample at up to 768x768, use fixed light/dark thresholds,
find eight-connected components (diagonal glyph strokes) and group similarly sized horizontally aligned
components. Bound proposals, reject giant/edge-touching regions, rank
by the fixed reader's result. Highlight up to 12 regions on a local
preview. Select a region to read and confirm it using the existing
workflow. False positives, missing letters and touching characters
remain possible; no automatic recognition of full real-world images.
No external OCR, network, automatic lessons or chain changes.
Tests use synthetic positive/inverse and blank controls. Browser and
local acceptance pending; adad36d base live height 8205 PASS.

## V3 – Glyph memory and touching-character pilot

A diagnostic of the supplied decorative lettering crop at 345x59 found
five occupied column runs; the M/O run was merged. No user image was
committed. A wide run may now split at a narrow low-ink valley, without
forcing a word length. Bounded recursive splitting and uncertainty remain.
Explicit checkbox + confirmation accepts A–Z labels only when each
segmented character has a valid 35-bit sample and lengths agree. This
is manually labelled template memory, not learned language inference.
Keep samples inside the existing reviewed region row; correction replaces
that row and backup retains glyph samples. The reader compares the fixed
and reviewed samples per letter, retaining the existing distance/margin
abstention. Conflicting equal scores stay unknown. No text is learned
without explicit user confirmation. Synthetic connected-glyph and recall
regressions; real decorative-font acceptance still open.

## V4 – lokale Bild-Wort-Beziehungen

Auch bestätigte Regionen ohne brauchbare Silhouette erscheinen jetzt im
Word Coach, mit Beschreibung und gegebenenfalls bestätigter Schrift.
Aus gespeicherten Parent-Roots wird eine beschränkte Ansicht der
zugehörigen Gesamtbilder und Ausschnitte abgeleitet. Zwei Regionen mit
identischem Parent-Root und passenden Elternmaßen sind räumlich verbunden,
nicht notwendigerweise semantisch verwandt. Keine neue Wissensdatenbank,
keine Duplikation der bestehenden Beispiele. Korrektur/Löschung ändert
die abgeleiteten Beziehungen unmittelbar; Sicherungen bleiben kompatibel.
Bis zu acht Nachbarbeziehungen pro Beispiel sind direkt anklickbar.
Das ist der lokale Teil von C03/C05, noch keine überprüfte semantische
Relation und keine Übernahme in die Chain. Ohne Bildbytes ist der
Parent-Root in einer importierten Sicherung nur eine Herkunftsangabe.
Mehrformat-Import siehe AI_TRIPIXEL_V1.md. Vollständige Browser-Abnahme offen.

## V5 – Polygon-DNA der Farbkomponenten

Aus dem vorhandenen 256x256 (maximal) Analyseraster werden je zusammenhängender
Farbkomponente die tatsächliche Zellenzahl, Randkanten und der Schwerpunkt
berechnet. Die Randpunkte bilden eine monotone konvexe Hülle. Eine
Dreiecksfächer-Zerlegung der Hülle liefert Eckwinkel und Hüllenfläche.
Der Quotient aus Zellenfläche und Hüllenfläche zeigt, wie viel der Hülle
gefüllt ist. Konkave Regionen und Löcher können in der Hülle überbrückt
werden. Das Netz ist deshalb keine exakte Facettenrekonstruktion und
kein 3D-Modell. Bis zu 24 Komponenten werden nummeriert und im vorhandenen
Regionen-Dialog auswählbar dargestellt. Keine neuen Speicherformate,
keine unbestätigten Labels, keine Änderung an TRP1 oder Konsens.
Rechteck und konkave Kontrollform testen Flächen und Hüllen getrennt.
Basis c3b7b27: Mac-Browser- und JavaScript-Abnahme bestanden.
Neue vollständige Browser-Abnahme offen. A17/A19/C05: erste messbare
Polygonhüllen als Vorbereitung auf echte innere Konturen und Facetten.

## V6 – flächentreues Raster-Dreiecksnetz

Je Komponente werden zusammenhängende horizontale Zellenläufe gebildet.
Identische Läufe in direkt aufeinanderfolgenden Zeilen werden zu
Rechtecken zusammengefasst. Jedes Rechteck entspricht zwei Dreiecken.
Die Flächensumme muss exakt der Zellenanzahl entsprechen; die Zerlegung
überdeckt weder Löcher noch konkave Lücken. Das gilt für das abgetastete
Analyseraster (bis 256x256), nicht für alle Originalpixel. Das Drahtgitter
wird bei ausgewählter Region bis 2048 Rechtecken dargestellt, darüber
nur die Farbkarte und Zahlen. Hülle und Raster-Netz bleiben getrennte
Messungen. Rechteck, L-Form und Lochkontrolle sind Testfälle. Es handelt
sich nicht um die ursprünglichen künstlerischen Facetten und nicht um
physische Tiefe. Keine Änderung des Lernspeichers oder der Chain.

## V7 – reconstruction from reviewed local memory

On explicit image or region confirmation, optionally retain a canonical
trp1-mosaic-v1 model in the existing example row. Nearest-neighbour
sampling preserves the aspect ratio within 32x32; each cell stores
four quantized RGBA nibbles (maximum 4096 characters). Old backups and
silhouettes still work. Transparent cells are omitted during construction.
The model is a deliberately small, lossy visual approximation, including
background for full images. The word coach offers a lazy construction
panel per confirmed example, without reopening its original file.
Select colour or silhouette, quarter-turn rotation, horizontal stretch
and output scale. Generate two triangles per occupied cell, export SVG
with only internally generated numeric paths, or raster PNG. No learned
3D surface, no synthesis of unseen details or independent shape knowledge.
Transformations are explicitly requested and never written back as lessons.
Deletion/correction uses existing example semantics; no extra storage or
network call. Existing 100-example and 2 MiB backup limits stay in place.
Tests include alpha, rectangular aspect, rotation, scaling, backup,
invalid model, legacy silhouette, and browser recall after reload.
Baseline 15e5869: Mac JS/browser PASS; live height 8692, 36 lessons.
New full Mac browser acceptance pending.

## V8 – explicit geometric interpolation

Two operator-selected, confirmed same-word/same-language silhouettes can
be interpolated at 25/50/75 percent. Quarter-turn alignment maximizes
mask intersection-over-union. Below 0.5 IoU refuse interpolation. Compute
signed Euclidean distances to opposite cells (including the outer
background), mix the fields, and threshold at zero. Report alignment,
IoU against both inputs and hole count. A shape may change topology;
no guarantee of object identity, semantic equivalence, real 3D or unseen
perspective. Same-word examples may refer to different senses: the
operator selects the source explicitly. Exports are generated geometry,
not extra lessons. Old examples remain usable; no new DB or authority.
Synthetic nested rectangle, identity and disjoint controls; browser
regression added. Full local acceptance pending.

## V9 – Perspective DNA and bounded visual hull

Each reviewed silhouette may be explicitly assigned an object key and
front/side/top direction in its existing row. Same word alone is not
object identity. The key is scoped to the exact word and language.
Duplicate directions are rejected on assignment; conflicting imported
groups are displayed as ambiguous and cannot be constructed. A changed
label or mask drops the previous association on ordinary re-confirmation.
Removal and backup use the existing reviewed example store. With exactly
three views, assume orthogonal cameras, common alignment and a shared
normalized cube. Front maps (x,y), side (z,y), top (x,z). Downsample to
16x16 and intersect the three silhouette extrusions; reject empty volumes
or projections with less than 80% sampled coverage. Display all three
projected masks, export exposed voxel faces as triangulated OBJ, with
normalized coordinates and no external assets. This is a visual hull,
not calibrated photogrammetry: independently normalized silhouettes can
have incompatible scales, hidden concavities cannot be recovered, and
no color or physical depth is inferred. No automatic learning or chain
changes. Synthetic cube and assignment tests; browser partial-group
check; full real-world photographic evaluation remains open.

## V10 – standalone local image generator

The new Studio route #ai-generate retrieves explicitly reviewed visual
examples by exact NFC word and language. The word inventory includes only
rows with a reconstructible colour model or silhouette. Choose a source,
then use the existing construction controls, including interpolation of
compatible selected same-word examples and PNG/SVG exports. Unknown words
are reported as lacking visual evidence; dictionary text is not a visual
model. No new store, external model, image upload or automatic lesson.
The browser check now scopes its reconstruction panel selectors so that
perspective assignment and generation controls cannot collide. Tests
cover unknown words, retrieval after reload, PNG and unchanged memory.
The isolated Chromium check passed with the V11 regression fixes below.

## V11 – mirrored variants and rendered image recognition

Open `/explorer/ai.html#ai-generate` on the same origin and browser profile
used to confirm an example. Select its language, enter its exact name,
choose **Bildwissen abrufen**, then **Bild generieren**. The **Spiegelung**
control flips the rendered result horizontally after rotation. Canvas,
PNG and SVG share the transformed cell coordinates. Parameter changes
clear the previous comparison and disable exports until regeneration.

The generator compares the output pixels with all confirmed contours in
the selected language, including the source if available. Colour outputs
use foreground segmentation. For silhouettes and blends, the alpha
channel is sampled in the existing normalized frame to preserve gaps
and stretching. Re-cropping can change even a symmetric ring.
The matcher checks quarter turns, requires at least 90% intersection
over union and reports competing labels less than 6 percentage points
apart as ambiguous. A missing contour and a weak match are distinct.
Overlap measures shape agreement, not semantic confidence. This check
uses the same memory that generated the image and cannot prove that the
model recognizes unseen photographs. No examples are written.

Regression at a0d786d: the test queried English with a German/Hebrew
allowlist. The cross-language miss now uses Hebrew and a separate test
expects rejection of an unsupported code. Production validation is unchanged.

Run from the repository root with Node and Playwright Chromium installed.

```sh
node chain/explorer/test_vision.js
python3 -B chain/explorer/studio_browser_check.py
```
