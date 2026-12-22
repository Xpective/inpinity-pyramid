"""Optional Playwright smoke test against an isolated Explorer and synthetic ledger."""
from contextlib import closing
import sqlite3
import hashlib
import json
import os
from pathlib import Path
import struct
import subprocess
import sys
import tempfile
import threading
import zlib

from playwright.sync_api import sync_playwright
from server import ROOT, Server


def chunk(kind, data):
    return struct.pack(">I", len(data)) + kind + data + struct.pack(">I", zlib.crc32(kind + data))


def check(browser, port):
    # Two opaque sRGB pixels, red and green.
    image = (b"\x89PNG\r\n\x1a\n" +
             chunk(b"IHDR", struct.pack(">IIBBBBB", 2, 1, 8, 2, 0, 0, 0)) +
             chunk(b"IDAT", zlib.compress(bytes([0, 255, 0, 0, 0, 255, 0]))) +
             chunk(b"IEND", b""))
    page = browser.new_page(viewport={"width": 1270, "height": 860})
    errors = []
    page.on("pageerror", lambda error: errors.append(str(error)))
    page.goto(f"http://127.0.0.1:{port}/explorer/ai.html", wait_until="domcontentloaded")
    page.wait_for_selector("#studio-refresh:enabled")
    assert "Verbindungen geprüft" in page.inner_text("#studio-check")
    assert page.input_value("#coach-word") == ""
    page.fill("#coach-word", "Maus")
    page.click("#coach-form button[type=submit]")
    page.get_by_text("Mit Bild verbinden", exact=True).click()
    page.wait_for_selector("#ai-image")
    assert "Maus" in page.inner_text("#image-link")
    for width in (1270, 390):
        page.set_viewport_size(dict(width=width, height=820))
        for target in page.locator("#studio-nav a").evaluate_all("links=>links.map(a=>a.hash)"):
            if width == 390:
                page.click("#studio-mobile")
            page.click(f'#studio-nav a[href="{target}"]')
            page.wait_for_selector(target)
            assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"), target
    page.click("#studio-mobile")
    page.click('#studio-nav a[href="#ai-image"]')
    page.set_input_files("#image-open", dict(name="test.png", mimeType="image/png", buffer=image))
    page.wait_for_selector("#edited")
    assert "255000000" in page.inner_text("#pixel-info")
    page.select_option("#colors", "gray")
    assert "076076076" in page.inner_text("#pixel-info")
    page.click("#rotate")
    assert page.locator("#edited").get_attribute("height") == "2"
    page.click("#restore")
    with page.expect_download() as grab:
        page.click("#save-data")
    report = json.loads(grab.value.path().read_bytes())
    assert report["association"]["word"] == "Maus"
    assert report["source_sha256"] == hashlib.sha256(image).hexdigest()
    rgba = bytes([255, 0, 0, 255, 0, 255, 0, 255])
    assert report["rgba_sha256"] == hashlib.sha256(rgba).hexdigest()
    with page.expect_download() as grab:
        page.click("#save-image")
    assert grab.value.path().read_bytes()[:8] == image[:8]
    assert "6 Dreiecke" in page.inner_text("#tri-count")
    assert report["tripolygon"]["score"] == {"errors": 0, "max": 0, "channels": 8}
    page.locator("#red").fill("50")
    assert "128000000" in page.inner_text("#pixel-info")
    page.click("#restore")
    page.click('[data-size="5"]')
    page.locator("#depth").fill("0")
    page.locator('#depth-value').filter(has_text='0 %').wait_for()
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    page.once("dialog", lambda dialog: dialog.accept())
    page.click("#learn-image")
    assert "1 / 100" in page.inner_text("#image-question")
    with page.expect_download() as grab:
        page.click("#save-tri")
    packed = grab.value.path().read_bytes()
    verified = subprocess.check_output([
        sys.executable, "-B", str(ROOT / "chain/ai-engine/ai_core.py"),
        "image-check", "--file", str(grab.value.path()), "--expected-root", report["tripolygon"]["root"]
    ])
    assert json.loads(verified)["rgba_sha256"] == report["rgba_sha256"]
    assert packed[:12] == b"TRP1" + struct.pack("<II", 2, 1)
    assert packed[12:44].hex() == report["tripolygon"]["root"]
    assert packed[44:] == struct.pack("<hhhBhhhB", 255, -255, -255, 255, -255, 255, -255, 255)
    page.reload(wait_until="domcontentloaded")
    page.wait_for_selector("#studio-refresh:enabled")
    page.set_input_files("#image-open", dict(name="test.itri", mimeType="application/octet-stream",
                                            buffer=packed[:-1]+b"\0"))
    page.wait_for_selector("#image-status", state="visible")
    page.locator('#image-status').filter(has_text='ungültig').wait_for()
    assert not page.locator("#image-tools").is_visible()
    page.set_input_files("#image-open", dict(name="test.itri", mimeType="application/octet-stream", buffer=packed))
    page.wait_for_selector("#edited")
    assert "Maus" in page.inner_text("#image-question")
    page.once("dialog", lambda dialog: dialog.accept())
    page.click("#forget-images")
    assert "0 / 100" in page.inner_text("#image-question")
    page.click("#pixel-lab")
    page.wait_for_selector('#ai-pyramid-status[data-mode="ok"]')
    assert page.input_value("#ai-pyramid-input") == "255000000"
    assert "255000000" in page.inner_text("#ai-pyramid-results")
    # Shift and resize the object between training and transfer, with the same label.
    page.click("#studio-mobile")
    page.click('#studio-nav a[href="#ai-image"]')
    for cx, radius in [(44, 32), (78, 20)]:
        raw = bytearray()
        for y in range(120):
            raw.append(0)
            for x in range(120):
                raw.extend((212, 48, 39) if (x-cx)**2+(y-60)**2 <= radius**2 else (255, 255, 255))
        circle = (image[:8] + chunk(b"IHDR", struct.pack(">IIBBBBB", 120, 120, 8, 2, 0, 0, 0)) +
                  chunk(b"IDAT", zlib.compress(raw)) + chunk(b"IEND", b""))
        page.set_input_files("#image-open", dict(name="circle.png", mimeType="image/png", buffer=circle))
        page.wait_for_selector("#shape-study")
        assert "Kreis" in page.inner_text("#shape-note")
        page.locator("#shape-depth").fill("5")
        assert "100 %" in page.inner_text("#shape-score")
        page.wait_for_selector("#visual-decision")
        if cx == 44:
            assert "Kreis" in page.inner_text("#visual-answer")
            page.click('[data-vote="partial"]')
            page.locator("#visual-answer").filter(has_text="Was fehlt").wait_for()
            assert page.locator("#image-alternatives button").count() >= 2
            page.locator("#image-alternatives button").filter(has_text="Kreis").first.click()
            assert page.input_value("#shape-label") == "Kreis"
            page.fill("#shape-label", "Scheibe")
            page.fill("#shape-explanation", "Runde ausgefüllte Form")
        else:
            assert "Scheibe" in page.inner_text("#visual-answer")
            page.click('[data-vote="yes"]')
            page.locator("#visual-answer").filter(has_text="Deine Zuordnung").wait_for()
            assert "Scheibe" in page.inner_text("#image-question")
            assert "Runde ausgefüllte Form" in page.inner_text("#image-alternatives")
            page.click("#use-guess")
        page.once("dialog", lambda dialog: dialog.accept())
        page.click("#learn-image")
        page.locator("#visual-history").get_by_text("Eigene Zuordnung · Scheibe", exact=False).first.wait_for(state="attached")
    assert "2 unterschiedliche Bildraster" in page.inner_text("#image-learning-count")
    with page.expect_download() as grab:
        page.click("#export-visual-examples")
    backup = json.loads(grab.value.path().read_bytes())
    assert backup["schema"] == "inpinity-visual-examples-v1"
    assert len(backup["examples"]) == 2
    assert backup["examples"][0]["note"] == "Runde ausgefüllte Form"
    assert all(r["model"]["policy"] == "trp1-mosaic-v1" for r in backup["examples"])
    page.click("#check-vision")
    assert "2 gleiche Bezeichnungen" in page.inner_text("#vision-test")
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    page.click("#ask-confirmed")
    page.wait_for_selector("#coach-shapes")
    assert page.input_value("#coach-word") == "Scheibe"
    page.click("#coach-shapes summary")
    assert page.locator(".shape-gallery canvas").count() == 2
    first_panel = page.locator("#coach-shapes .construction-panel").filter(
        has=page.get_by_text("Aus Erinnerung nachkonstruieren", exact=True)).first
    first_panel.locator("summary").click()
    first_panel.locator("select").nth(0).select_option("blend")
    first_panel.get_by_role("button", name="Form konstruieren").click()
    assert "Zwischenform" in first_panel.inner_text()
    assert "Keine neue Lektion" in first_panel.inner_text()
    # Explicit perspective metadata is independent of the word label.
    assignment = page.locator(".perspective-assignment").first
    assignment.locator("summary").click()
    assignment.locator("input").fill("Scheibe-01")
    page.once("dialog", lambda dialog: dialog.accept())
    assignment.get_by_role("button", name="Ansicht bestätigen").click()
    group = page.locator(".perspective-group")
    assert "Scheibe-01 · 1/3 Ansichten" in group.inner_text()
    # The button is excluded from the accessibility tree while <details>
    # is collapsed. Open the group before checking the disabled action.
    group.locator("summary").click()
    build = group.get_by_role("button", name="3D-Hülle konstruieren", exact=True)
    assert build.is_visible()
    assert build.is_disabled()
    print("Perspective DNA · unvollständige Objektgruppe korrekt gesperrt")
    page.once("dialog", lambda dialog: dialog.accept())
    page.get_by_text("Beispiel entfernen", exact=True).last.click()
    assert page.locator(" .shape-gallery canvas".strip()).count() == 1
    # Reload: reconstruct solely from local stored geometry, no image input.
    page.reload(wait_until="domcontentloaded")
    page.wait_for_selector("#studio-refresh:enabled")
    page.fill("#coach-word", "Scheibe")
    page.select_option("#coach-language", "de")
    page.locator("#coach-shapes").wait_for()
    if not page.locator("#coach-shapes").evaluate("e=>e.open"):
        page.click("#coach-shapes summary")
    page.get_by_text("Aus Erinnerung nachkonstruieren", exact=True).click()
    panel = page.locator("#coach-shapes .construction-panel").filter(
        has=page.get_by_text("Aus Erinnerung nachkonstruieren", exact=True))
    assert panel.count() == 1
    panel.locator("select").nth(1).select_option("90")
    panel.locator("select").nth(2).select_option("125")
    panel.get_by_role("button", name="Form konstruieren").click()
    assert "Keine neue Lektion" in panel.inner_text()
    assert panel.locator("canvas").is_visible()
    with page.expect_download() as grab:
        panel.get_by_role("button", name="Dreiecksnetz als SVG").click()
    reconstructed = grab.value.path().read_text()
    assert reconstructed.startswith("<svg ")
    assert "<path " in reconstructed and "<image" not in reconstructed
    assert "Scheibe" not in reconstructed
    # Standalone generator, after reload, without an open original image.
    page.click("#studio-mobile")
    page.click('#studio-nav a[href="#ai-generate"]')
    # Direct entry must survive a reload at the exact same origin.
    page.goto(f"http://127.0.0.1:{port}/explorer/ai.html#ai-generate")
    page.wait_for_selector("#ai-generate", state="visible")
    assert page.get_by_role("link", name="InpImage · Bild generieren", exact=True).is_visible()
    page.fill("#generate-word", "UnbekanntesMotiv")
    page.click("#generate-form button")
    assert "Kein bestätigtes Bildmodell" in page.inner_text("#generate-status")
    assert page.locator("#generate-result canvas").count() == 0
    before = page.evaluate("localStorage.getItem('inpinity.tripixel.examples.v1')")
    page.fill("#generate-word", "Scheibe")
    page.click("#generate-form button")
    assert "1 bestätigte Vorbilder" in page.inner_text("#generate-status")
    page.wait_for_selector("#ip-canvas")
    assert page.input_value("#ip-style") == "Aquarell"
    assert page.input_value("#ip-color") == "Blau"
    screenshots = set()
    for style in ("Relief","Schraffur","Aquarell","Pointillismus"):
        page.select_option("#ip-style",style)
        screenshots.add(page.locator("#ip-canvas").evaluate("canvas => canvas.toDataURL()"))
    assert len(screenshots) == 4
    with page.expect_download() as grab:
        page.click("#ip-save")
    assert grab.value.path().read_bytes()[:24] == image[:16] + struct.pack(">II",512,512)
    generator = page.locator("#generate-result .construction-panel")
    generator.get_by_role("button", name="Bild generieren", exact=True).click()
    assert generator.locator("canvas").is_visible()
    assert "Keine neue Lektion" in generator.inner_text()
    review = generator.locator(".render-review")
    assert "Formvergleich" in review.inner_text()
    generator.get_by_role("combobox", name="Modell", exact=True).select_option("silhouette")
    generator.get_by_role("combobox", name="Spiegelung", exact=True).select_option("1")
    assert review.text_content() == ""
    assert generator.get_by_role("button", name="Konstruktion als PNG").is_disabled()
    generator.get_by_role("button", name="Bild generieren", exact=True).click()
    assert "Ähnlich zu „Scheibe“" in review.inner_text(), review.inner_text()
    with page.expect_download() as grab:
        generator.get_by_role("button", name="Konstruktion als PNG").click()
    assert grab.value.path().read_bytes().startswith(image[:8])
    assert page.evaluate("localStorage.getItem('inpinity.tripixel.examples.v1')") == before
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    print("Bildgenerator · Abruf, PNG und unverändertes Bildgedächtnis bestanden")
    # Explicit, nested text region: test the fixed bitmap alphabet, not real OCR.
    page.click("#studio-mobile")
    page.click('#studio-nav a[href="#ai-image"]')
    glyphs = [
        "10000/10000/10000/10000/10000/10000/11111",
        "11111/10000/10000/11110/10000/10000/11111",
        "10001/11011/10101/10101/10001/10001/10001",
        "01110/10001/10001/10001/10001/10001/01110",
        "10001/11001/10101/10011/10001/10001/10001",
        "01111/10000/10000/01110/00001/00001/11110",
    ]
    width, height = 160, 80
    pixels = bytearray([10, 10, 10] * width * height)
    for i, glyph in enumerate(glyphs):
        for y, line in enumerate(glyph.split("/")):
            for x, bit in enumerate(line):
                if bit == "1":
                    for dy in range(4):
                        for dx in range(4):
                            pos = 3 * ((34 + y * 4 + dy) * width + 8 + i * 24 + x * 4 + dx)
                            pixels[pos:pos+3] = bytes([250, 250, 250])
    raw = b"".join(b"\0" + pixels[y*width*3:(y+1)*width*3] for y in range(height))
    picture = (image[:8] + chunk(b"IHDR", struct.pack(">IIBBBBB", width, height, 8, 2, 0, 0, 0)) +
               chunk(b"IDAT", zlib.compress(raw)) + chunk(b"IEND", b""))
    page.set_input_files("#image-open", dict(name="glyphs.png", mimeType="image/png", buffer=picture))
    page.wait_for_selector("#layer-results")
    assert page.locator("#layer-choices button").count() > 0
    assert page.locator("#layer-polygons").is_visible()
    page.locator("#layer-choices button").first.click()
    assert "Hüllendreiecke" in page.inner_text("#layer-polygon-detail")
    assert "Raster-Netz" in page.inner_text("#layer-polygon-detail")
    page.select_option("#layer-mesh-mode", "raster")
    assert page.locator("#layer-polygons").is_visible()
    page.select_option("#layer-mesh-mode", "hull")
    page.click("#scan-text")
    assert page.locator("#text-overlay").is_visible()
    assert page.locator("#text-candidates button").filter(has_text="LEMONS").count() > 0
    for field, value in [("x", 6), ("y", 30), ("w", 148), ("h", 36)]:
        page.fill("#region-" + field, str(value))
    page.click("#region-select")
    page.click("#region-read")
    assert "LEMONS" in page.inner_text("#region-text")
    page.click("#region-text-use")
    assert page.input_value("#region-word") == "LEMONS"
    page.select_option("#region-language", "en")
    page.fill("#region-note", "Synthetic lettering")
    page.check("#region-glyph-learn")
    page.once("dialog", lambda dialog: dialog.accept())
    page.click("#region-learn")
    page.locator("#region-learning").filter(has_text="Region gespeichert").wait_for()
    with page.expect_download() as grab:
        page.click("#export-visual-examples")
    region_backup = json.loads(grab.value.path().read_bytes())
    region = next(r for r in region_backup["examples"] if r["word"] == "LEMONS")
    assert region["language"] == "en"
    assert region["region"]["x"] == 6 and region["region"]["width"] == 148
    assert len(region["region"]["parentRoot"]) == 64
    assert len(region["structure"]) == 64
    assert region["model"]["policy"] == "trp1-mosaic-v1"
    assert "".join(g["letter"] for g in region["glyphs"]) == "LEMONS"
    page.click("#region-read")
    assert "6 mit persönlicher Vergleichsform" in page.inner_text("#region-text")
    page.click("#region-coach")
    assert page.input_value("#coach-word") == "LEMONS"
    assert page.locator("#coach-shapes").is_visible()
    assert "Bestätigte Schrift: LEMONS" in page.locator("#coach-shapes").text_content()
    # Browser encoders generate real JPEG/WebP fixtures, not renamed PNGs.
    page.click("#studio-mobile")
    page.click('#studio-nav a[href="#ai-image"]')
    for mime, name, expected in [("image/jpeg","picture.jpg","JPEG"),("image/webp","picture.webp","WebP")]:
        data = bytes(page.evaluate("""async mime=>{
          const c=document.createElement('canvas');c.width=48;c.height=32;
          const ctx=c.getContext('2d');ctx.fillStyle='#336699';ctx.fillRect(0,0,48,32);
          const b=await new Promise(resolve=>c.toBlob(resolve,mime,.9));
          if(!b||b.type!==mime)throw Error('fixture encoder unavailable');
          return Array.from(new Uint8Array(await b.arrayBuffer()));
        }""", mime))
        page.set_input_files("#image-open", dict(name=name,mimeType="application/octet-stream",buffer=data))
        page.locator("#image-format").filter(has_text="Quelle: "+expected).wait_for()
        assert page.locator("#edited").get_attribute("width") == "48"
        assert page.locator("#edited").get_attribute("height") == "32"
        with page.expect_download() as grab:
            page.click("#save-data")
        imported = json.loads(grab.value.path().read_bytes())
        assert imported["source_format"] == expected
        assert imported["source_sha256"] == hashlib.sha256(data).hexdigest()
        assert imported["tripolygon"]["score"]["errors"] == 0
    # Synthetic orthographic masks imported into the isolated browser only.
    mask = "".join("1" if 8 <= x < 24 and 8 <= y < 24 else "0"
                   for y in range(32) for x in range(32))
    fixtures = {"schema": "inpinity-visual-examples-v1", "examples": [
        {"id": str(i+1)*64, "word": "Testwürfel", "language": "de",
         "vector": [0]*64, "mask": mask,
         "view": {"object": "Testwürfel-01", "direction": direction}}
        for i, direction in enumerate(("front", "side", "top"))
    ]}
    page.once("dialog", lambda dialog: dialog.accept())
    page.set_input_files("#import-visual-examples", dict(
        name="views.json", mimeType="application/json",
        buffer=json.dumps(fixtures).encode()))
    page.locator("#image-status").filter(has_text="Bildwissen zusammengeführt").wait_for()
    page.click("#studio-mobile")
    page.click('#studio-nav a[href="#word-coach"]')
    page.fill("#coach-word", "Testwürfel")
    page.select_option("#coach-language", "de")
    page.locator("#coach-shapes").wait_for()
    if not page.locator("#coach-shapes").evaluate("e=>e.open"):
        page.click("#coach-shapes summary")
    group = page.locator(".perspective-group")
    group.locator("summary").click()
    group.get_by_role("button", name="3D-Hülle konstruieren").click()
    assert "512 / 4096 Volumenzellen" in group.inner_text()
    assert "768 Dreiecke" in group.inner_text()
    assert group.locator("canvas").count() == 3
    with page.expect_download() as grab:
        group.get_by_role("button", name="OBJ-Dreiecksnetz exportieren").click()
    mesh = grab.value.path().read_text().splitlines()
    assert sum(line.startswith("v ") for line in mesh) == 386
    assert sum(line.startswith("f ") for line in mesh) == 768
    print("Perspective DNA · vollständige Objektgruppe und OBJ-Export bestanden")
    page.click("#studio-mobile")
    page.click('#studio-nav a[href="#ai-image"]')
    page.set_input_files("#image-open", dict(name="fake.png",mimeType="image/png",buffer=b"<svg/>"))
    page.locator("#image-status").filter(has_text="Unbekanntes").wait_for()
    assert not page.locator("#image-tools").is_visible()
    page.click("#studio-mobile")
    page.click('#studio-nav a[href="#word-coach"]')
    page.fill("#coach-word", "Scheibe")
    page.fill("#coach-sentence", "Die Scheibe ist rund.")
    page.select_option("#coach-language", "de")
    page.click("#coach-form button[type=submit]")
    page.locator("#word-coach").get_by_text("Runde ausgefüllte Form", exact=False).first.wait_for()
    page.fill("#coach-word", "Scheibe")
    page.click("#coach-lookup")
    page.locator("#coach-results summary").filter(has_text="Nächster Schritt").first.wait_for()
    page.evaluate("""() => {
        window.calls=[];
        window.SpeechSynthesisUtterance=class {constructor(text){ this.text=text; }};
        Object.defineProperty(window,'speechSynthesis',{configurable:true,value:{
            getVoices:()=>[{localService:false,lang:'de-DE',name:'Fern'}],
            speak:m=>calls.push([m.voice.name,m.text]),cancel:()=>calls.push('stop')
        }});
    }""")
    page.get_by_role("button", name="Antwort vorlesen").click()
    page.get_by_text("Keine lokale deutsche Stimme", exact=False).wait_for()
    assert page.evaluate("calls.length") == 0
    page.evaluate("""() => {speechSynthesis.getVoices=()=>[
        {localService:false,lang:'de-DE',name:'Fern'},
        {localService:true,lang:'de-DE',name:'Lokal'}];}""")
    page.get_by_role("button", name="Antwort vorlesen").click()
    assert page.evaluate("calls[0][0]==='Lokal' && calls[0][1].includes('Scheibe')")
    page.get_by_role("button", name="Vorlesen stoppen").click()
    assert page.evaluate("calls[1]") == "stop"
    page.click("#coach-results .reading-context summary")
    page.locator(".reading-context").get_by_text("Gegenprüfung ·", exact=False).first.wait_for()
    page.get_by_role("button", name="Im Satz prüfen", exact=True).click()
    page.locator("#coach-results h3").filter(has_text="Die blaue Scheibe im Aquarell.").first.wait_for()
    assert page.input_value("#coach-sentence") == "Die blaue Scheibe im Aquarell."
    page.locator("#coach-results summary").filter(has_text="Buchstellen ·").first.click()
    page.once("dialog", lambda dialog: dialog.accept())
    page.get_by_role("button", name="Diese Stelle als Beleg merken").first.click()
    page.locator("#coach-results").get_by_text("Deine Erfahrung · gleicher Kontext", exact=False).first.wait_for()
    page.fill("#coach-word", "Zug")
    page.click("#coach-lookup")
    page.once("dialog", lambda dialog: dialog.accept())
    page.get_by_role("button", name="Ins Wortregister aufnehmen").click()
    page.get_by_text("Im lokalen Wortregister gespeichert.", exact=True).wait_for()
    page.reload(wait_until="domcontentloaded")
    page.wait_for_selector("#studio-refresh:enabled")
    page.click("#word-coach .register-panel > summary")
    page.fill("#word-coach .word-register input", "Zug")
    page.click("#word-coach .word-register button")
    page.locator("#word-coach .register-panel details summary").first.click()
    page.get_by_role("button", name="Mit heutigen Quellen prüfen").click()
    page.get_by_text("Bereits im Wortregister", exact=True).wait_for()
    page.get_by_text("Seit Eintrag Nr. 1", exact=False).first.wait_for()
    with closing(sqlite3.connect(Path.home()/".inpinity-ai/dictionaries.sqlite")) as db, db:
        db.execute("CREATE TABLE dictionary_sources(id,digest,language,attribution)")
        db.execute("INSERT INTO dictionary_sources VALUES('src','digest','de','Test')")
        db.execute("CREATE TABLE dictionary_entries(source,line,word,normalized,payload)")
        for n, (word, child) in enumerate([("Klang","Klangbild"),("Klangbild","Klangfarbe")],1):
            entry = dict(word=word, pos="noun", senses=[dict(glosses=["Test"])], derived=[dict(word=child)])
            db.execute("INSERT INTO dictionary_entries VALUES('src',?,?,?,?)",
                       (n, word, word.lower(), json.dumps(entry)))
    page.fill("#coach-word", "Klang")
    page.click("#coach-lookup")
    page.locator("#coach-results .family-map > summary").first.click()
    page.locator("#coach-results .word-child").get_by_role("button",name="Klangfarbe",exact=True).click()
    page.get_by_role("heading",name="Klangfarbe",exact=True).wait_for()
    assert page.evaluate("document.documentElement.scrollWidth <= innerWidth")
    page.fill("#coach-word", "Goldener Schnitt")
    page.click("#coach-lookup")
    page.locator("#coach-results h3").filter(has_text="Goldener Schnitt").first.wait_for()
    page.locator("#coach-results h3").first.evaluate("""h=>{
        const r=document.createRange(); r.setStart(h.firstChild,9); r.setEnd(h.firstChild,16);
        const s=window.getSelection(); s.removeAllRanges(); s.addRange(r);
    }""")
    page.click("#selection-lookup button:first-of-type")
    page.get_by_role("heading",name="Schnitt",exact=True).wait_for()
    assert page.input_value("#coach-word") == "Schnitt"
    assert not errors, errors


if __name__ == "__main__":
    # Start the Playwright driver/browser before isolating the AI home.
    # Otherwise macOS resolves its installed Chromium cache under the
    # temporary HOME rather than the actual user's Library/Caches.
    with sync_playwright() as pw:
        chromium = pw.chromium.launch(executable_path=os.getenv("STUDIO_CHROMIUM"))
        previous_home = os.environ.get("HOME")
        try:
            with tempfile.TemporaryDirectory() as home:
                os.environ["HOME"] = home
                subprocess.run([sys.executable, "-B", str(ROOT / "chain/ai-engine/ai_core.py"),
                                "--home", str(Path(home) / ".inpinity-ai"), "learn", "--word", "Maus",
                                "--language", "de", "--sentence", "Die Maus frisst Käse.",
                                "--label", "Tier", "--source", "fixture", "--id", "fixture-a"],
                               check=True, stdout=subprocess.DEVNULL)
                reading = Path(home)/"kunst.txt"
                reading.write_text("Die blaue Scheibe im Aquarell.", encoding="utf-8")
                subprocess.run([sys.executable, "-B", str(ROOT / "chain/ai-engine/ai_core.py"),
                                "coach-index", "--file", str(reading), "--source", "Kunst"],
                               check=True, stdout=subprocess.DEVNULL)
                with Server(0, visual_memory_enabled=True, word_coach_enabled=True, research_review_enabled=True) as server:
                    worker = threading.Thread(target=server.serve_forever, daemon=True)
                    worker.start()
                    try:
                        check(chromium, server.server_port)
                    finally:
                        server.shutdown()
                        worker.join()
        finally:
            if previous_home is None:
                os.environ.pop("HOME", None)
            else:
                os.environ["HOME"] = previous_home
            chromium.close()
    print("KI-Studio · Browsertest bestanden")
