# Explorer live integration V1 (Explorer V2, milestone 1)

> [Stand 20.12.2026 · Betrieb](PROJECT_STATUS_2026-12-20.md#betrieb) — Port 8001 gehört zum Explorer. Die Chain-Prüfung liest RPC 26657 und REST 1317. Der erfolgreiche Check belegt den Zustand während der Anfrage. Ein beendeter Explorer beendet den Node nicht.

Read-only local bridge and dashboard. Existing static geometry is unchanged; no module wiring, consensus, Genesis files or node keys change. The new server intentionally exposes only known Explorer files and fixed GET endpoints, bound to loopback. No generic RPC forwarding, CORS or transaction signing. Do not expose this development server publicly.

## Run

With the existing local production-profile node running, stop the old Python static HTTP server only (not the node), then from repository root:

```sh
python3 -B -m unittest discover -s chain/explorer -v
python3 -B chain/explorer/server.py
```

Open http://127.0.0.1:8000/explorer/. Fixed node endpoints are loopback RPC 26657 and REST 1317. Use `--port 8001` for the Explorer only if port 8000 is occupied. No new dependencies. The regular static preview still works, but live data requires this bridge.

## Data contract

The API passes through JSON from `/status`, `/validators`, `/inpinity/pyramid/v1/genesis_info` and the two ten-digit sample queries. The local reference endpoint validates the complete repository artifacts against their manifest and derives SHA-256 of their actual on-chain prefix (999,999 digits each, not the full million). The reference root is the documented draft root. The browser compares reported metadata and samples; it does not verify a state proof or assert a Merkle freeze. RPC and REST may report different heights, and their shared node identity is an operator configuration assumption. An old block time or catching_up flag is not displayed as live block production. Errors clear affected values.

## Acceptance

Observe increasing height and both live digit samples; compare REST root, prefix lengths and hashes against local reference; stop only the bridge to observe its offline state; reload after restart; check mobile view and keyboard navigation. Test against the small node separately if useful: production reference mismatch is expected. No AI APIs, wallets, block-to-slot mapping, rarity, claims, or rewards in this release. Local single-validator data does not prove a public testnet or restore/multi-node acceptance.

## Slot-Prüfung und Netzwerkdiagnose · 343–350

Im lokalen Explorer einen Slot auswählen und **Verify proof** anklicken.
**Slot permalink** öffnet die Koordinate über das Fragment
`#audit/<chain-id>/<root>/<row>/<position>`. Alte Links bleiben lesbar.
Beim ersten Abruf baut die lokale Bridge einen Baum mit rund 64 MiB
Hashdaten im Speicher auf. Nach Archivwechsel den Server neu starten.

Der Browser prüft die exakten Manifestbytes und berechnet aus Position,
π, φ und 20 Geschwisterknoten den Entwurfs-Root selbst. Die Referenzwerte
sind in der ausgelieferten JS-Datei festgelegt. Wer dem Servercode nicht
vertraut, muss diese Datei und die Referenzwerte unabhängig abgleichen.
Der Beleg gilt für die Genesis-Ziffern. Er sagt nichts über Eigentum oder
aktuelle Claims aus. **Export audit JSON** enthält Manifesttext, Pfad,
Koordinaten, Ziffern und ein lokales Prüfereignis. Chain-Events fehlen
ausdrücklich. Eine neue Auswahl verwirft den bisherigen Export.

Die Bridge beantwortet `/api/v1/audit/proof/<start>/<count>` ab Slot 1
mit maximal acht Einträgen, Folgeposition oder null und höchstens 32 KiB.
Pro Server sind 30 Proof-Anfragen in 60 Sekunden und ein gleichzeitiger
Abruf erlaubt. Bei HTTP 429 später wiederholen. Die Grenzen betreffen
diesen lokalen Endpunkt. Öffentliche Infrastruktur bleibt außerhalb des Tests.

**Compare index checkpoint** liest eine lokale JSON-Datei bis 4096 Bytes.
Das Format verlangt `network` gleich `inpinity-pyramid-1`, `height` als
positive dezimale Zeichenkette und `app_hash` als 64 kleine Hexzeichen.
Der Browser vergleicht den importierten Zustand H alle 30 Sekunden mit
dem Header H+1. Fehlende oder beschnittene Historie bleibt unbestätigt.
Die Datei ist eine Momentaufnahme. Eine automatische Indexer-Anbindung,
externe Attestierungen und ein unabhängiger Light Client bleiben offen.

Die Peer-Anzeige gibt ausschließlich die Anzahl aus. Die geschätzte
Blockzeit nutzt Zeit- und Höhendifferenzen zwischen RPC-Abfragen.
Validator-Teilnahme stammt aus dem separat importierten Profil.
Manifest und gemeldeter Genesis-Root werden getrennt überwacht.
Bei Warnungen zuerst Git-Referenz, Netzwerk und Höhe prüfen.

Die CI führt `test_slot_audit.py` mit Node 22 sowie
`slot_browser_check.py` mit Chrome und Playwright aus.

## Sub-batch navigator · 345, 346 and 350

- [x] The local bridge links to `/explorer/subbatch.html`. Open **Sub-batches** and select the JSON report from the [isolated recovery drill](APP_RECOVERY_V1.md). No upload, signing or RPC write occurs.
- [x] The viewer checks the network, height window, ordered transaction indices and occupied group count. It separates inclusion from reported execution status. Choose block 2–101 and a virtual position from 0 to 8191. Groups contain at most 16 transactions. The offset is a model value.
- [x] A rejected import clears the previous view. The mobile browser test checks the group boundary with 17 synthetic transactions, an execution error, an empty position and an invalid replacement.
- [ ] The viewer labels the report as unverified. It does not authenticate the recovery signature, validate the consensus header or associate pending traffic with specific transactions. Verify the incident separately with independently retained public key and head.

## Live-Beobachtung · 259, 345, 348 und 349

Die lokale Ansicht startet bei der letzten historischen Commit-Höhe.
Weitere Abrufe verwenden `/api/v1/subbatch/after/H`. Jede Seite umfasst
bis zu neun aufeinanderfolgende Höhen. Das letzte Element ist die
angezeigte Höhe. Acht weitere Zusammenfassungen sind maximal enthalten.
Die Ansicht prüft die Blockverknüpfungen und zeigt den verbleibenden
Abstand an. Solange der Abstand positiv ist, folgt die nächste Seite
nach 2,3 Sekunden. Ein Abruf ohne Rückstand wartet sechs Sekunden.
Bei gelöschter RPC-Historie kann das Nachladen scheitern. Ein Neustart
der Beobachtung setzt den lokalen Bezugspunkt zurück.

Die Stimmenanzeige zählt gemeldete Commit-Einträge mit Flag 2 und
zeigt die Anzahl aller Einträge als Nenner. Sie ist weder gewichtet
noch eine Signaturprüfung. Der Folgeknoten der Blockhistorie H+1 muss
H als Vorgänger nennen. Aus seinem Header stammen AppHash und die
zweite Zeitmarke für das Blockintervall. Peer- und Mempool-Zahlen sind
aktuelle RPC-Werte, auch beim Nachladen historischer Höhen.

Die letzte erreichte 10.000er-Grenze ist eine Erinnerung. Die Funktion
`restore_schedule(tip, last_verified)` ermittelt aus der zuletzt extern
bestätigten Testhöhe, wie viele Termine offen sind. Sie ändert keine
Knotendaten. Eine automatische Ausführung mit unabhängiger Bestätigung
steht noch aus.


## Celestial Explorer V1

Open Celestial in the local bridge navigation. Offline model-only map, four J2000 stars, Summer Triangle, Flower grid, 360 sectors, growth presets, rotation, region-name filter and JSON study export. No node writes, external requests, authenticated extent or time-dependent positions. See [PFCS section 15](FLOWER_OF_LIFE_COORDINATE_SYSTEM_V1.md#15-celestial-explorer-v1--offline-study). CI pending.


## Celestial Explorer V2

Local Celestial view gains map zoom, selected-star camera focus, adjustable sampled Flower density and five rotatable exact-coordinate wireframes. Offline rendering only. Restart the Explorer process after Git sync to load new allowlisted routes; do not restart or reset the node. New tests pending.


## Astronomical Time Navigator

Celestial Explorer accepts local normalized ephemeris.json + ephemeris.csv and independently saved ephemeris pin, or an explicitly synthetic demonstration. Exact recorded TT samples only. No server upload, no real-time prediction. Uses current model extent and display rotation; rejects changed data and clears stale view.


## AI Celestial Laboratory view

Celestial Explorer now has a read-only three-star study with local AI bridge, six angular separations, fixed pi/phi comparisons, three alternative triples, model slots and report export. No private ledger required. Local report hash check is not independent source verification. New CI pending.


### Knowledge History Center

`/explorer/knowledge-history.html` is a read-only, browser-local view of a bounded complete research archive prefix. Select page/content JSON files and enter the independently retained tail pin. Optional index witness verification requires the separately retained manifest pin. No upload, automatic signing, live chain or semantic replay claim. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#knowledge-history-center-v1--local-evidence-inspection).


### Local InpImage access and image-memory continuity

Review of main 3347934 against historical 16cd180 confirms the
existing advanced generator has not been deleted. Actual Studio
assets live in explorer/ai.html and explorer/modules/ (not
chain/explorer/). Keep TriPixel, Vision, Perspective DNA, original
construction, InpImage styles and the existing export/import formats.
The ordinary managed start previously omitted the opt-in
--enable-visual-memory flag, disabling the Python descriptor/review
service and server-side motif lookup, but not browser-local rendering.
A different scheme, hostname, port or browser profile selects a
different localStorage origin; old examples may still exist there.
No operator browser or database was inspected, so the exact reason
for an empty local motif list remains to be verified.

Add a direct InpImage link to the Explorer and persistent shortcuts
in AI Studio. The managed local service helper now accepts the
explicit optional flag through start_explorer.sh:

```bash
bash chain/scripts/stop_explorer.sh
bash chain/scripts/start_explorer.sh --enable-visual-memory
python3 -B chain/explorer/check_image_studio.py --port 8001 --require-visual-memory
```

The previous start command without the flag remains supported.
Process identity/stop recognizes both exact managed command variants
without accepting arbitrary arguments; an already running nonvisual
instance requires an explicit stop before switching. No node restart
or migration is required for Explorer-only changes. Python visual
memory is opt-in because it stores descriptors and reviewed notes
locally in plaintext, not original image files. No forced process
termination, origin migration, deletion, or automatic training.

**Super-Idee — Image Studio Continuity Check:** the read-only local
checker compares SHA-256 and exact bytes of seven served Studio assets
to the current checkout and reports the server capability flags.
It does not read browser localStorage or claim private visual examples
were recovered. Open http://127.0.0.1:8001/explorer/ai.html#ai-generate
in the original browser/profile; if the previous origin was different,
use the existing Bildwerkstatt export/import to transfer confirmed
examples explicitly. Keep the original data. The focused mobile
Chrome test uses a synthetic local motif, exercises direct routing,
four distinct style renders, PNG export and unchanged local examples,
with private API requests simulated. The fuller existing studio
browser test remains available for local isolated integration; a new
direct-route regression and local lifecycle opt-in test are prepared.

Latest acceptance at review: 273b33f Vault and 54f95a5 private
Lesson Core repository/Go CI passed; 3347934 Memory repository and
ordinary Go/native jobs passed, extended network test still running.
New Explorer CI required. Visual-memory/dictionary/model snapshots,
encrypted private backup, multi-store consistency and native
commitment admission remain open. No P0 closure or live migration.


### Visual memory recovery and mobile layout regression

9eb7fdb focused generator test rendered four styles and exported PNG but failed 390px viewport width. Bound intrinsic grid/form/canvas layout, retain strict overflow checks and add diagnostics and geometric construction regression. See [AI Learning Epochs](AI_LEARNING_EPOCHS.md#active-visual-memory-snapshot-v1--private-dual-store-recovery) for explicit private server/browser snapshot and restore.


## Control Center V1 (local candidate)

Open the existing /explorer/ via the loopback bridge. Basic cards link
to existing workspaces; Advanced workspace exposes sub-batches, events,
symmetry, celestial lab and knowledge archive. The direct InpImage link
opens ai.html#ai-generate; no model is created or activated by navigation.
Refresh overview checks the existing RPC, offline distribution model,
local studio flags and local Genesis reference separately. The public
Wallet view accepts only a checksummed inpi account address and returns
exact base-unit balances from fixed local SDK GET routes; no signing,
delegated/locked rewards or Rarity entitlement inference. RPC heights
bracket the query, not a proof of the SDK response height or identity.
Addresses may be visible in local server logs. Static-only hosting can
show navigation but bridge-specific views report unavailable. No public
gateway or production deployment is authorized.


## Public gateway boundary (candidate only)

The loopback Explorer is not a public gateway, especially its local AI
POST routes and private learning state. Use separate non-signing RPC
and archive roles and a TLS gateway with explicit read-only allowlist,
timeouts, body limits and rate limits. Never expose raw validator RPC or
the local AI bridge. The offline testnet_readiness.py tool checks
selected role TOML settings and reports missing external verification.
It neither applies the configuration nor opens network services.
