"""CI smoke test against the local bridge and real Genesis files, without a node."""
import json
import re
import shutil
import threading
import subprocess
import sys
import tempfile
from pathlib import Path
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
            page.goto(address + "knowledge-history.html")
            expect(page.locator("#kh-status")).to_have_text("No archive loaded.")
            with tempfile.TemporaryDirectory() as d:
                fixture = Path(d)
                generator = Path(__file__).resolve().parents[1] / "ai-engine/knowledge_study_vectors.py"
                subprocess.run([sys.executable, "-B", str(generator), "--output", d], check=True, timeout=60)
                expected = json.loads((fixture / "expected.json").read_bytes())
                member = json.loads((fixture / "index_expected.json").read_bytes())
                paths = sorted((fixture / "archive/pages").glob("*.json")) + sorted((fixture / "archive/content").glob("*.json"))
                page.locator("#kh-files").set_input_files([str(f) for f in paths])
                page.locator("#kh-tail").fill(expected["tail_page_sha256"])
                page.locator("#kh-load").click()
                expect(page.locator("#kh-status")).to_contain_text("Archive integrity checked")
                expect(page.locator("#kh-count")).to_have_text("4")
                expect(page.locator("#kh-pages")).to_have_text("3")
                expect(page.locator("#kh-unique")).to_have_text("2")
                expect(page.locator("#kh-gaps")).to_have_text("1")
                expect(page.locator("#kh-changed")).to_have_text("2")
                expect(page.locator("#kh-unchanged")).to_have_text("1")
                expect(page.locator("#kh-window")).to_have_text("500")
                page.locator("#kh-search").fill("300")
                page.locator("#kh-find").click()
                expect(page.locator("#kh-search-status")).to_contain_text("not a chain absence proof")
                page.locator("#kh-search").fill("400")
                page.locator("#kh-find").click()
                expect(page.locator("#kh-window")).to_have_text("400")
                expect(page.locator("#kh-content")).to_have_text(member["content_sha256"])
                page.locator("#kh-witness").set_input_files(str(fixture / "index_proof.json"))
                page.locator("#kh-index").fill(member["index_sha256"])
                page.locator("#kh-verify-proof").click()
                expect(page.locator("#kh-proof-status")).to_contain_text("Membership verified")
                with page.expect_download() as info:
                    page.locator("#kh-export").click()
                review = json.loads(info.value.path().read_text())
                assert review["membership"]["membership_verified"] and not review["semantic_replay_verified"]
                assert not review["stored_on_chain"] and review["passport"]["window_end"] == "400"
                page.locator("#kh-search").fill("500")
                page.locator("#kh-find").click()
                expect(page.locator("#kh-proof-status")).to_have_text("No membership witness verified.")
                page.locator("#kh-verify-proof").click()
                expect(page.locator("#kh-proof-status")).to_contain_text("Witness rejected")
                page.locator("#kh-tail").fill("0"*64)
                expect(page.locator("#kh-view")).to_be_hidden()
                page.locator("#kh-load").click()
                expect(page.locator("#kh-status")).to_contain_text("Archive rejected")
                page.locator("#kh-tail").fill(expected["tail_page_sha256"])
                # Corrupt one object without changing its content-addressed filename.
                items = [dict(name=f.name,mimeType="application/json",buffer=f.read_bytes()+(b" " if i==0 else b"")) for i,f in enumerate(paths)]
                page.locator("#kh-files").set_input_files(items)
                page.locator("#kh-load").click()
                expect(page.locator("#kh-status")).to_contain_text("Archive rejected")
                expect(page.locator("#kh-view")).to_be_hidden()
                page.locator("#kh-files").set_input_files([str(f) for f in paths[:-1]])
                page.locator("#kh-load").click()
                expect(page.locator("#kh-status")).to_contain_text("Archive rejected")
            print("PASS Knowledge History local Python archive import, membership, review export and tamper rejection")
            # Synthetic display fixture, not a signed network proof. The
            # browser validates its report hash/profile, not the producer.
            import hashlib
            schema="inpinity.knowledge-evolution.dashboard.v1"
            record={"window":"100","included":"114","previous_window":"0","missing_before":"0",
                    "record":"a"*64,"previous_record":"","content":"b"*64}
            body={"schema":schema,"network":"fixture","genesis":"c"*64,"authority":"inpi1fixture",
                  "anchor":"d"*64,"anchor_height":"101",
                  "rows":[{"header":"102","state_height":"101","block":"e"*64,"app_hash":"f"*64,
                           "public":None,"private":None},
                          {"header":"115","state_height":"114","block":"1"*64,"app_hash":"2"*64,
                           "public":record,"private":dict(record,record="3"*64)}],
                  "signed_observations_replayed_locally":True}
            for flag in ("complete_history","independent_anchor_authenticated","latest_network_tip_verified",
                         "private_opening_verified","backup_availability_verified","semantic_replay_verified",
                         "active_knowledge","execution_authorized"):
                body[flag]=False
            raw=json.dumps(body,sort_keys=True,separators=(",",":")).encode()
            pin=hashlib.sha256(schema.encode()+b"\x00"+raw).hexdigest()
            page.locator("#ke-file").set_input_files(dict(name="evolution.json",mimeType="application/json",buffer=raw))
            page.locator("#ke-pin").fill(pin)
            page.locator("#ke-load").click()
            expect(page.locator("#ke-status")).to_contain_text("Browser did NOT replay signed proofs")
            expect(page.locator("#ke-public")).to_have_text("1")
            expect(page.locator("#ke-private")).to_have_text("1")
            expect(page.locator("#ke-height")).to_have_text("114")
            expect(page.locator("#ke-rows tr")).to_have_count(2)
            page.locator("#ke-pin").fill("0"*64)
            expect(page.locator("#ke-view")).to_be_hidden()
            page.locator("#ke-load").click()
            expect(page.locator("#ke-status")).to_contain_text("Report rejected")
            page.locator("#ke-pin").fill(pin)
            page.locator("#ke-file").set_input_files(dict(name="tampered.json",mimeType="application/json",buffer=raw+b" "))
            page.locator("#ke-load").click()
            expect(page.locator("#ke-status")).to_contain_text("Report rejected")
            expect(page.locator("#ke-view")).to_be_hidden()
            print("PASS Knowledge Evolution report import, same-root view and tamper rejection")
            # Extended synthetic observation timeline: 200 is a referenced
            # public predecessor but a declared private gap. 400 is unknown
            # in the private namespace, not a proven missing checkpoint.
            private_first=dict(record,record="3"*64)
            private_next=dict(record,window="300",included="314",previous_window="100",
                              previous_record="3"*64,missing_before="1",record="4"*64)
            public_next=dict(record,window="400",included="414",previous_window="200",
                             previous_record="5"*64,missing_before="1",record="6"*64)
            body["rows"] += [
                dict(header="243",state_height="242",block="7"*64,app_hash="8"*64,public=record,private=private_first),
                dict(header="371",state_height="370",block="9"*64,app_hash="a"*64,public=record,private=private_next),
                dict(header="415",state_height="414",block="b"*64,app_hash="c"*64,public=public_next,private=private_next)]
            raw=json.dumps(body,sort_keys=True,separators=(",",":")).encode()
            pin=hashlib.sha256(schema.encode()+b"\x00"+raw).hexdigest()
            page.locator("#ke-file").set_input_files(dict(name="timeline.json",mimeType="application/json",buffer=raw))
            page.locator("#ke-pin").fill(pin)
            page.locator("#ke-load").click()
            expect(page.locator("#ke-view")).to_be_visible()
            expect(page.locator("#ke-timeline tr")).to_have_count(4)
            expect(page.locator("#ke-chart .ke-chart-row")).to_have_count(5)
            expect(page.locator("#ke-public")).to_have_text("2")
            expect(page.locator("#ke-private")).to_have_text("2")
            page.get_by_role("button",name="public window 200: Referenced predecessor",exact=True).click()
            expect(page.locator("#ke-detail")).to_contain_text("5"*64)
            page.get_by_role("button",name="private window 200: Declared gap",exact=True).click()
            expect(page.locator("#ke-detail")).to_contain_text("Declared gap")
            page.get_by_role("button",name="private window 400: Not observed",exact=True).click()
            expect(page.locator("#ke-detail")).to_contain_text("Not observed")
            page.locator("#ke-window-input").fill("101")
            page.locator("#ke-jump").click()
            expect(page.locator("#ke-jump-status")).to_contain_text("select a closed")
            page.locator("#ke-window-input").fill("100")
            page.locator("#ke-jump").click()
            expect(page.locator("#ke-detail")).to_contain_text("Record SHA-256")
            expect(page.locator("#ke-jump-status")).to_have_text("")
            page.locator("#ke-pin").fill("0"*64)
            expect(page.locator("#ke-view")).to_be_hidden()
            expect(page.locator("#ke-detail")).to_be_empty()
            expect(page.locator("#ke-chart")).to_be_empty()
            print("PASS mobile knowledge timeline, detail selection, cumulative bars and stale data removal")
            # Synthetic display report, not a local backup replay.
            hs="inpinity.private-knowledge-health.v1"
            health={"schema":hs,"classification":"private-local-aggregate","source_mode":"encrypted",
                    "reviewed_at":"2026-01-01T00:00:00+00:00","selected_components_replayed":True,
                    "encrypted_archive_authenticated":True,
                    "components":{"dictionary":{"sources":"1","accepted":"150","rejected":"0"},
                                  "lessons":{"version":"1","conflicts":"0"},
                                  "memory":{"records":"2","recall_artifacts":"1","unresolved_other_records":"0"},
                                  "models":{"reports":"2","baselines":"1","evolved":"1"},
                                  "visual":{"server_included":True,"browser_examples":None}}}
            for flag in ("full_ai_state","live_state_verified","learning_improvement_verified",
                         "historical_capture_time_independently_verified","chain_binding_verified",
                         "continuous_backup_availability_verified","live_activation","stored_on_chain"):
                health[flag]=False
            raw=json.dumps(health,sort_keys=True,separators=(",",":")).encode()
            pin=hashlib.sha256(hs.encode()+b"\x00"+raw).hexdigest()
            page.locator("#health-file").set_input_files(dict(name="health.json",mimeType="application/json",buffer=raw))
            page.locator("#health-pin").fill(pin)
            page.locator("#health-load").click()
            expect(page.locator("#health-status")).to_contain_text("Browser did NOT decrypt")
            expect(page.locator("#health-components section")).to_have_count(5)
            expect(page.locator('[data-metric="dictionary.accepted"]')).to_have_text("150")
            expect(page.locator('[data-metric="visual.browser_examples"]')).to_have_text("Not selected")
            page.locator("#health-pin").fill("0"*64)
            expect(page.locator("#health-view")).to_be_hidden()
            expect(page.locator("#health-components")).to_be_empty()
            page.locator("#health-load").click()
            expect(page.locator("#health-status")).to_contain_text("Health report rejected")
            health["live_state_verified"]=True
            raw=json.dumps(health,sort_keys=True,separators=(",",":")).encode()
            pin=hashlib.sha256(hs.encode()+b"\x00"+raw).hexdigest()
            page.locator("#health-file").set_input_files(dict(name="forged-health.json",mimeType="application/json",buffer=raw))
            page.locator("#health-pin").fill(pin)
            page.locator("#health-load").click()
            expect(page.locator("#health-status")).to_contain_text("Health report rejected")
            expect(page.locator("#health-view")).to_be_hidden()
            print("PASS mobile private aggregate health report and false live-state claim rejection")



            assert not errors, errors
            print("PASS mobile slot link, proof, download, selection reset, wrong proof and foreign link")
        finally:
            browser.close()
            server.shutdown()


if __name__ == "__main__":
    run()
