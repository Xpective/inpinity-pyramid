"""CI smoke test against the local bridge and real Genesis files, without a node."""
import json
import re
import shutil
import threading
from playwright.sync_api import sync_playwright, expect
from server import Server, DRAFT_ROOT


def offline(port, path):
    raise ConnectionRefusedError()


def run():
    with Server(0, reader=offline) as server, sync_playwright() as pw:
        threading.Thread(target=server.serve_forever, daemon=True).start()
        browser = pw.chromium.launch(executable_path=shutil.which("google-chrome"))
        try:
            page = browser.new_page(viewport={"width": 390, "height": 800})
            errors = []
            page.on("pageerror", lambda e: errors.append(str(e)))
            address = f"http://127.0.0.1:{server.server_port}/explorer/"
            prefix = f"#audit/inpinity-pyramid-1/{DRAFT_ROOT}"
            page.goto(address + prefix + "/2/3")
            expect(page.locator("#selected-coordinate")).to_have_text("Row 2 · Position 3")
            expect(page.locator("#audit-link")).to_have_attribute("href", "/explorer/" + prefix + "/2/3")
            page.locator("#audit-check").click()
            expect(page.locator("#audit-export")).to_be_enabled(timeout=25000)
            with page.expect_download() as info:
                page.locator("#audit-export").click()
            data = json.loads(info.value.path().read_text())
            assert data["root"] == DRAFT_ROOT and data["items"][0]["position"] == 3
            page.goto(address + prefix + "/1/1")
            expect(page.locator("#audit-export")).to_be_disabled()
            page.route("**/audit/proof/1/1", lambda route: route.fulfill(json=data))
            page.locator("#audit-check").click()
            expect(page.locator("#audit-state")).to_contain_text("Unverified")
            expect(page.locator("#audit-export")).to_be_disabled()
            page.goto(address + "#audit/foreign")
            expect(page.locator("#audit-link-status")).to_contain_text("Link rejected")
            page.get_by_role("link", name="Sub-batches").click()
            sample = dict(network="inpinity-pyramid-1", group=16, transactions=17, failures=[0, 1],
                          remaining="0", health=dict(peers="3", signed=3, total=4,
                              next_time="2026-12-21T12:00:06Z", app_hash="ff"*32, boundary="10000"),
                          height="13200", previous="b"*64, pending="8", block="a"*64, timestamp="2026-12-21T12:00:00Z")
            api = re.compile(r"/api/v1/subbatch(?:/after/[0-9]+)?$")
            page.route(api, lambda route: route.fulfill(json=sample))
            page.locator("#watch").click()
            expect(page.locator("#included")).to_have_text("17")
            expect(page.locator("#pending")).to_have_text("8")
            page.locator("#live-group").select_option("1")
            expect(page.locator("#group-summary")).to_contain_text("1 failed")
            expect(page.locator("#votes")).to_have_text("3 / 4")
            expect(page.locator("#boundary")).to_have_text("10000")
            expect(page.locator("#interval")).to_have_text("6000 ms")
            previous = dict(sample, height="13202", block="b"*64, previous="f"*64)
            sample.update(height="13203", block="c"*64, backfill=[previous])
            expect(page.locator("#observation")).to_contain_text("1 block not sampled · 1 recovered · 17 TX · 1 failed", timeout=12000)
            sample.update(height="13204", previous="d"*64)
            expect(page.locator("#observation")).to_contain_text("Conflicting", timeout=12000)
            expect(page.locator("#pending")).to_have_text("—")
            page.locator("#watch").click()
            expect(page.locator("#observed-id")).to_have_text("—")
            page.unroute(api)
            page.locator("#watch").click()
            expect(page.locator("#observation")).to_contain_text("unavailable")
            page.locator("#watch").click()
            print("PASS local ISBP filter, separate pending count and disconnect")
            network = "inpinity-drill-123456abcdef"
            txs = [dict(height=3, index=i, code=5 if i == 16 else 0, txid=f"{i:064x}") for i in range(17)]
            report = dict(network=network, matched_blocks=100, matched_heights=[2, 101],
                          subbatch=dict(schema="inpinity.isbp.drill.v0", network=network, first=2,
                                        blocks=100, group=16, occupied=2, transactions=txs,
                                        archive_sha256="a"*64, index_sha256="b"*64,
                                        fingerprint="c"*64, roots_sha256="d"*64))

            def upload():
                page.locator("#report").set_input_files(dict(name="report.json", mimeType="application/json",
                                                             buffer=json.dumps(report).encode()))

            upload()
            expect(page.locator("#items dt")).to_have_count(16)
            page.locator("#batch").fill("1")
            expect(page.locator("#items")).to_contain_text("Failed · code 5")
            page.locator("#batch").fill("8191")
            expect(page.locator("#offset")).to_contain_text("Empty position")
            page.locator("#height").select_option("2")
            expect(page.locator("#items dt")).to_have_count(0)
            txs[-1]["index"] = 0
            upload()
            expect(page.locator("#status")).to_contain_text("rejected")
            expect(page.locator("#view")).to_be_hidden()
            expect(page.locator("#digest")).to_be_empty()
            print("PASS sub-batch navigation, execution status and stale report removal")
            page.goto(address + "celestial.html")
            expect(page.locator("#status")).to_contain_text("Local catalogue")
            expect(page.locator("#rings")).to_have_text("1000")
            expect(page.locator("#slot")).to_have_text("22")
            page.locator("#extent").select_option("5256000000")
            expect(page.locator("#rings")).to_have_text("72498")
            expect(page.locator("#slot")).to_have_text("87976")
            page.locator("#rotation").fill("180")
            expect(page.locator("#angle")).to_have_text("180°")
            expect(page.locator("#slot")).to_have_text("87976")
            page.locator("#filter").fill("Orion")
            expect(page.locator("#regions li")).to_have_count(1)
            with page.expect_download() as info:
                page.locator("#export").click()
            study = json.loads(info.value.path().read_text())
            assert study["evidence"] == "unverified-offline-study"
            assert study["view_slots"] == "5256000000"
            page.locator("#reset").click()
            expect(page.locator("#slot")).to_have_text("22")
            page.locator("#zoom").fill("8")
            expect(page.locator("#zoom-value")).to_have_text("8×")
            page.locator("#focus").check()
            page.locator("#flower-density").fill("8")
            expect(page.locator("#flower-count")).to_have_text("8")
            expect(page.locator("#slot")).to_have_text("22")
            page.locator("#reset").click()
            expect(page.locator("#zoom-value")).to_have_text("1×")
            expect(page.locator("#solid-status")).to_contain_text("Five local exact-coordinate")
            for name,counts in [("tetrahedron","4 / 6 / 4"),("cube","8 / 12 / 6"),
                                ("octahedron","6 / 12 / 8"),("dodecahedron","20 / 30 / 12"),
                                ("icosahedron","12 / 30 / 20")]:
                page.locator("#solid").select_option(name)
                expect(page.locator("#solid-counts")).to_have_text(counts)
            before = page.locator("#solid-canvas").evaluate("(c) => c.toDataURL()")
            page.locator("#solid-yaw").fill("75")
            after = page.locator("#solid-canvas").evaluate("(c) => c.toDataURL()")
            assert before != after
            expect(page.locator("#slot")).to_have_text("22")
            print("PASS offline celestial navigation, growth, rotation, zoom, solids, filter and export")
            page.locator("#temporal-demo").click()
            expect(page.locator("#temporal-status")).to_contain_text("SYNTHETIC TEST")
            expect(page.locator("#temporal-rows tr")).to_have_count(7)
            expect(page.locator("#temporal-prev")).to_be_disabled()
            first = page.locator("#temporal-rows tr").first.inner_text()
            page.locator("#temporal-next").click()
            expect(page.locator("#temporal-caption")).to_contain_text("86400")
            assert first != page.locator("#temporal-rows tr").first.inner_text()
            page.locator("#extent").select_option("5256000000")
            expect(page.locator("#temporal-caption")).to_contain_text("5256000000")
            page.locator("#temporal-pin").fill("0"*64)
            expect(page.locator("#temporal-view")).to_be_hidden()
            page.locator("#temporal-load").click()
            expect(page.locator("#temporal-status")).to_contain_text("Archive rejected")
            page.locator("#temporal-demo").click()
            expect(page.locator("#temporal-view")).to_be_visible()
            page.locator("#temporal-clear").click()
            expect(page.locator("#temporal-view")).to_be_hidden()
            # Exercise the actual local-file input path with explicitly
            # synthetic bytes. No external API or upload is used.
            fixture = page.evaluate("""async () => {
                const f = await TemporalStudy.demo(crypto.subtle);
                return {meta:Array.from(f.meta),table:Array.from(f.table),pin:f.pin};
            }""")
            page.locator("#temporal-manifest").set_input_files(dict(
                name="ephemeris.json", mimeType="application/json", buffer=bytes(fixture["meta"])))
            page.locator("#temporal-csv").set_input_files(dict(
                name="ephemeris.csv", mimeType="text/csv", buffer=bytes(fixture["table"])))
            page.locator("#temporal-pin").fill(fixture["pin"])
            page.locator("#temporal-load").click()
            expect(page.locator("#temporal-status")).to_contain_text("SYNTHETIC TEST")
            expect(page.locator("#temporal-rows tr")).to_have_count(7)
            page.locator("#temporal-csv").set_input_files(dict(
                name="ephemeris.csv", mimeType="text/csv", buffer=bytes(fixture["table"])+b" "))
            expect(page.locator("#temporal-view")).to_be_hidden()
            page.locator("#temporal-load").click()
            expect(page.locator("#temporal-status")).to_contain_text("Archive rejected")
            expect(page.locator("#temporal-view")).to_be_hidden()
            print("PASS temporal exact-time navigation, synthetic label and stale-frame clearing")
            expect(page.locator("#lab-run")).to_be_enabled()
            page.locator("#lab-run").click()
            expect(page.locator("#lab-status")).to_contain_text("Local report hash checked", timeout=25000)
            expect(page.locator("#lab-ratio")).to_have_text("1.5940594")
            expect(page.locator("#lab-controls tr")).to_have_count(3)
            expect(page.locator("#lab-pairs tr")).to_have_count(6)
            expect(page.locator("#lab-extent")).to_have_text("5256000000")
            with page.expect_download() as info:
                page.locator("#lab-export").click()
            report = json.loads(info.value.path().read_text())
            assert report["decision"] == "review_required" and not report["promoted"]
            page.locator("#extent").select_option("1000000")
            expect(page.locator("#lab-result")).to_be_hidden()
            expect(page.locator("#lab-export")).to_be_disabled()
            page.locator("#lab-b").select_option("hip:102098")
            page.locator("#lab-run").click()
            expect(page.locator("#lab-status")).to_contain_text("distinct stars")
            print("PASS read-only celestial AI bridge, report hash, controls and stale report rejection")
            assert not errors, errors
            print("PASS mobile slot link, proof, download, selection reset, wrong proof and foreign link")
        finally:
            browser.close()
            server.shutdown()


if __name__ == "__main__":
    run()
