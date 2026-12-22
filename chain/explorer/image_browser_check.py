"""Focused generator check using a fresh browser and synthetic local examples."""
import json
import shutil
import threading
from playwright.sync_api import sync_playwright, expect
from server import Server
from check_image_studio import check, fetch


def run():
    with Server(0, reader=lambda *args: (_ for _ in ()).throw(ConnectionRefusedError())) as server, sync_playwright() as pw:
        worker=threading.Thread(target=server.serve_forever,daemon=True)
        worker.start()
        browser=pw.chromium.launch(executable_path=shutil.which("google-chrome"))
        try:
            origin=f"http://127.0.0.1:{server.server_port}"
            assert check(lambda path:fetch(server.server_port,path))["all_files_match"]
            page=browser.new_page(viewport={"width":390,"height":820})
            # No real AI home or private API calls. Only studio capability
            # discovery is simulated; all static files/rendering are real.
            page.route("**/api/v1/ai/**",lambda route:route.fulfill(
                json={"coach":False,"visual":False,"research":False,"inbox":False})
                if route.request.url.endswith("/studio") else route.fulfill(status=503,json={"error":"fixture offline"}))
            mask="".join("1" if (x-16)**2+(y-16)**2<100 else "0" for y in range(32) for x in range(32))
            rows=[{"id":"a"*64,"word":"Testscheibe","language":"de","mask":mask,
                   "vector":[40,100,200,255]*16,"note":"Blaues Aquarell"}]
            before=json.dumps(rows,separators=(",",":"))
            page.add_init_script("if(location.origin==="+json.dumps(origin)+
                ")localStorage.setItem('inpinity.tripixel.examples.v1',"+json.dumps(before)+");")
            page.goto(origin+"/explorer/",wait_until="domcontentloaded")
            expect(page.locator("#control-center")).to_be_visible()
            expect(page.locator("#control-network")).to_contain_text("RPC unavailable")
            expect(page.locator("#control-economy")).to_contain_text("Draft 2%")
            expect(page.locator("#control-ai")).to_contain_text("disabled")
            page.locator("#control-advanced summary").click()
            expect(page.get_by_role("link",name="Knowledge archive",exact=True)).to_be_visible()
            page.locator("#control-image").click()
            expect(page).to_have_url(origin+"/explorer/ai.html#ai-generate")
            expect(page.locator("#ai-generate")).to_be_visible()
            expect(page.get_by_role("link",name="InpImage · Bild generieren",exact=True)).to_be_visible()
            page.locator("#generate-language").select_option("de")
            expect(page.locator("#generate-inventory")).to_contain_text("1 konstruierbare Motive")
            page.locator("#generate-word").fill("Testscheibe")
            page.locator("#generate-form button").click()
            expect(page.locator("#generate-status")).to_contain_text("1 bestätigte Vorbilder")
            expect(page.locator("#ip-canvas")).to_be_visible()
            expect(page.locator("#ip-style")).to_have_value("Aquarell")
            expect(page.locator("#ip-color")).to_have_value("Blau")
            images=set()
            for style in ("Relief","Schraffur","Aquarell","Pointillismus"):
                page.locator("#ip-style").select_option(style)
                images.add(page.locator("#ip-canvas").evaluate("c=>c.toDataURL()"))
            assert len(images)==4
            with page.expect_download() as grab:
                page.locator("#ip-save").click()
            assert grab.value.path().read_bytes()[:8]==b"\x89PNG\r\n\x1a\n"
            def assert_layout():
                assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"), page.evaluate("""() =>
                  [...document.querySelectorAll('body *')].filter(e=>{
                    const r=e.getBoundingClientRect();return r.width>0&&r.right>innerWidth+1;
                  }).slice(0,30).map(e=>[e.tagName,e.id,e.className,e.getBoundingClientRect().right])""")
            assert_layout()
            page.locator("#generate-result").get_by_role("button",name="Bild generieren",exact=True).click()
            expect(page.locator("#generate-result canvas")).to_be_visible()
            assert_layout()
            page.set_viewport_size({"width":1270,"height":860})
            expect(page.locator("#ip-canvas")).to_be_visible()
            page.locator("#generate-word").fill("UnbekanntesMotiv")
            page.locator("#generate-form button").click()
            expect(page.locator("#generate-status")).to_contain_text("Kein bestätigtes Bildmodell")
            expect(page.locator("#ip-tools")).to_be_hidden()
            assert page.evaluate("localStorage.getItem('inpinity.tripixel.examples.v1')")==before
            print("PASS InpImage direct mobile route, four styles, PNG export and unchanged local examples")
        finally:
            browser.close()
            server.shutdown()
            worker.join()


if __name__=="__main__":
    run()
