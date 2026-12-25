import base64
import gzip
import hashlib
import http.client
import json
from pathlib import Path
import tempfile
import threading
import unittest
from server import Server, reference


class BridgeTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.root = Path(self.temp.name)
        (self.root / "explorer").mkdir()
        (self.root / "explorer/index.html").write_text("Explorer")
        (self.root / "private.txt").write_text("not public")
        self.calls = []
        def reader(port, path):
            self.calls.append((port, path))
            if path == "/validators":
                raise ConnectionRefusedError()
            return {"result": {"path": path}}
        self.server = Server(0, self.root, reader)
        self.thread = threading.Thread(target=self.server.serve_forever, daemon=True)
        self.thread.start()
        self.addCleanup(self.temp.cleanup)
        self.addCleanup(self.server.server_close)
        self.addCleanup(self.thread.join)
        self.addCleanup(self.server.shutdown)

    def request(self, path, method="GET", headers=None):
        c = http.client.HTTPConnection("127.0.0.1", self.server.server_port, timeout=5)
        try:
            c.request(method, path, headers=headers or {})
            r = c.getresponse()
            return r.status, r.read(), dict(r.getheaders())
        finally:
            c.close()

    def test_module_health_reports_versions_and_disabled_flags(self):
        from module_check import CHAIN, REQUIRED
        def reader(port, path):
            self.calls.append((port, path))
            return {
                (26657, "/status"): {"result": {"node_info": {"network": CHAIN}, "sync_info": {"latest_block_height": "10", "catching_up": False}}},
                (1317, "/cosmos/base/tendermint/v1beta1/node_info"): {"default_node_info": {"network": CHAIN}},
                (1317, "/cosmos/upgrade/v1beta1/module_versions"): {"module_versions": [{"name": k, "version": "1"} for k in sorted(REQUIRED)]},
            }[port, path]
        self.server.reader = reader
        status, body, _ = self.request("/api/v1/module-health")
        self.assertEqual(status, 200)
        report = json.loads(body)
        self.assertFalse(report["production_authorized"])
        self.assertEqual(report["observed_height"], "10")
        self.assertEqual(report["sdk_module_versions"]["bank"], "1")
        self.assertFalse(report["studio_flags"]["visual"])
        self.assertEqual(len(self.calls), 3)
        self.server.reader = lambda *_: {}
        self.assertEqual(self.request("/api/v1/module-health")[0], 503)

    def test_evm_receipt_disabled_by_default(self):
        status, body, _ = self.request("/api/v1/native/evm/receipt")
        self.assertEqual(status, 503)
        self.assertIn(b"archived EVM receipt not selected", body)
        self.assertEqual(self.calls, [])

    def test_evm_receipt_uses_only_configured_reader(self):
        class Reader:
            def read(self):
                return {"historical_only": True, "production_authorized": False}
        self.server.evm_receipt = Reader()
        status, body, _ = self.request("/api/v1/native/evm/receipt")
        self.assertEqual(status, 200)
        self.assertEqual(json.loads(body), {"historical_only": True, "production_authorized": False})
        self.assertEqual(self.calls, [])

    def test_ai_scripts_are_served(self):
        self.server.root = Path(__file__).resolve().parents[2]
        for name in ("research-confirm", "research-path", "ai", "tripixel", "vision", "inpimage", "image-lab"):
            status, body, headers = self.request("/explorer/modules/"+name+".js")
            self.assertEqual(status, 200)
            self.assertIn("javascript", headers["Content-Type"])
            self.assertTrue(body)

    def test_celestial_offline_routes(self):
        self.server.root = Path(__file__).resolve().parents[2]
        for name in ("celestial.html", "celestial.js", "celestial.css", "platonic-view.js", "temporal-view.js", "celestial-lab.js", "knowledge-history.html", "knowledge-history.js", "knowledge-history.css"):
            self.assertEqual(self.request("/explorer/" + name)[0], 200)
        status, body, _ = self.request("/api/v1/celestial/catalog")
        self.assertEqual(status, 200)
        self.assertEqual(len(json.loads(body)["stars"]), 4)
        self.assertEqual(self.request("/api/v1/celestial/regions")[0], 200)
        status, body, _ = self.request("/api/v1/celestial/wireframes")
        self.assertEqual(status, 200)
        self.assertEqual(len(json.loads(body)["meshes"]), 5)
        self.assertEqual(self.request("/api/v1/celestial/wireframes", "POST")[0], 405)
        self.assertEqual(self.request("/api/v1/celestial/catalog?url=bad")[0], 400)
        self.assertEqual(self.request("/api/v1/celestial/catalog", "POST")[0], 405)
        self.assertEqual(self.calls, [])
        self.assertIn(b'./celestial.html', self.request("/explorer/")[1])
        self.assertIn(b'./knowledge-history.html', self.request("/explorer/")[1])
        self.assertEqual(self.request("/explorer/knowledge-history.html", "POST")[0], 405)

    def test_pinned_extension_route(self):
        import range_registry as registry
        import range_observation
        path=self.root/"ranges.sqlite"
        initial=registry.create(path)
        fixture=registry.fixture_segment(registry.audit(path,initial)["cursor"],1001)
        pin=registry.append(path,initial,*fixture)
        self.assertEqual(self.request("/api/v1/ranges/slot/1000002")[0],503)
        self.server.range_database=path;self.server.range_pin=pin
        status,raw,_=self.request("/api/v1/ranges/slot/1000002")
        self.assertEqual(status,200)
        doc=json.loads(raw);self.assertEqual(doc["score"],195)
        self.assertEqual(doc,range_observation.inspect_slot(path,pin,1000002))
        self.assertFalse(doc["onchain_registered"])
        self.assertFalse(doc["score_authenticated_by_path"])
        self.assertEqual(len(doc["proof"]),11)
        self.assertEqual(json.loads(self.request("/api/v1/ranges/slot/1002002")[1])["status"],"UNVERIFIED")
        self.assertEqual(self.request("/api/v1/ranges/slot/1000002","POST")[0],405)
        self.server.range_pin="0"*64
        self.assertEqual(self.request("/api/v1/ranges/slot/1000002")[0],503)
        self.assertEqual(self.request("/api/v1/ranges/canonical")[0],503)
        self.assertEqual(self.request("/api/v1/ranges/canonical","POST")[0],405)
        self.assertEqual(self.calls,[])

    def test_native_local_opt_in(self):
        from datetime import datetime, timezone
        from native_observation import ROOT
        pin="a"*64
        amounts=dict(Gross="111000000000000000000",RegularBurned="10000000000000000000",
                     ExternalBurned="0",Net="101000000000000000000",ActualSupply="101000000000000000000",
                     RarityHeld="0",RarityReserve="2000000000000000000")
        doc=dict(Schema="inpinity.local-native-observation.v1",Network="inpinity-local-"+"b"*24,
                 GenesisSHA256=pin,ObservedAt=datetime.now(timezone.utc).isoformat(),
                 LocalSingleValidator=True,ProductionAuthorized=False,PublicRPCEnabled=False,
                 CandidateRow=1,CandidatePosition=1,GeometryStatus="genesis_reference",
                 Point=dict(Height=2,GenesisRoot=ROOT,MonetaryMembershipsVerified=3,
                 **{k:"c"*64 for k in ("AppHash","BlockHash","FollowingBlockHash","ArchivePin")},
                 Settlement=dict(Height=2,Ordinal=1,**amounts)))
        def reader(port,path):
            self.calls.append((port,path))
            return doc
        self.server.reader=reader
        url="/api/v1/native/monetary"
        self.assertEqual(self.request(url)[0],503)
        self.assertEqual(self.calls,[])
        self.assertIsNone(json.loads(self.request("/api/v1/frontier")[1])["body"]["native"])
        self.assertEqual(self.calls,[])
        self.server.native_genesis_pin=pin
        status,body,_=self.request(url)
        self.assertEqual(status,200)
        self.assertFalse(json.loads(body)["independently_verified"])
        self.assertEqual(self.calls,[(27658,"/v1/monetary")])
        pair=json.loads(self.request("/api/v1/frontier")[1])
        self.assertEqual(pair["body"]["native"]["height"],2)
        self.assertIsNone(pair["body"]["canonical"])
        self.assertFalse(pair["body"]["atomic_consensus_snapshot"])
        self.assertEqual(self.request("/api/v1/frontier","POST")[0],405)
        self.assertEqual(self.request(url,"POST")[0],405)
        self.assertEqual(self.request(url+"?port=1")[0],400)
        doc["CandidatePosition"]=2
        self.assertEqual(self.request(url)[0],503)
        self.server.native_genesis_pin="d"*64
        self.assertEqual(self.request(url)[0],503)

    def test_control_center_and_wallet(self):
        self.server.root = Path(__file__).resolve().parents[2]
        for name in ("control-center.css","modules/control-center.js"):
            self.assertEqual(self.request("/explorer/"+name)[0],200)
        page=self.request("/explorer/")[1]
        self.assertIn(b'id="control-center"',page)
        self.assertIn(b'id="control-image"',page)
        self.assertIn(b'./ai.html#ai-generate',page)
        address="inpi1qqqqqqqqqqqqqqqqqqqqqqqqqqqqqqqq79lxj5"
        def reader(port,path):
            self.calls.append((port,path))
            if port==26657:
                return {"result":{"node_info":{"id":"a"*40,"network":"inpinity-pyramid-1"},
                    "sync_info":{"latest_block_height":"12","catching_up":False}}}
            self.assertEqual(path,"/cosmos/bank/v1beta1/balances/"+address+"?pagination.limit=100")
            return {"balances":[{"denom":"stake","amount":"9007199254740993"}],"pagination":{"next_key":None}}
        self.server.reader=reader
        self.assertEqual(self.request("/api/v1/wallet/"+address[:-1]+"x")[0],400)
        self.assertEqual(self.request("/api/v1/wallet/"+address+"?url=bad")[0],400)
        self.assertEqual(self.request("/api/v1/wallet/"+address,"POST")[0],405)
        self.assertEqual(self.calls,[])
        status,raw,_=self.request("/api/v1/wallet/"+address)
        self.assertEqual(status,200)
        doc=json.loads(raw)
        self.assertEqual(doc["balances"][0]["amount"],"9007199254740993")
        self.assertFalse(doc["proof_verified"])
        self.assertFalse(doc["sdk_height_pinned"])
        self.assertEqual(len(self.calls),3)
        def partial(port,path):
            if port==26657:return reader(port,path)
            return {"balances":[],"pagination":{"next_key":"more"}}
        self.server.reader=partial
        self.assertEqual(self.request("/api/v1/wallet/"+address)[0],503)

    def test_transaction_lookup_read_only(self):
        self.server.root = Path(__file__).resolve().parents[2]
        self.assertEqual(self.request("/explorer/modules/transaction-view.js")[0],200)
        self.assertIn(b'id="control-tx-form"',self.request("/explorer/")[1])
        raw=b"fixture transaction"
        txid=hashlib.sha256(raw).hexdigest()
        result={"hash":txid.upper(),"tx":base64.b64encode(raw).decode(),
                "height":"11","index":0,"tx_result":{"code":0}}
        def reader(port,path):
            self.calls.append((port,path))
            if path=="/status":
                return {"result":{"node_info":{"id":"a"*40,"network":"inpinity-pyramid-1"},
                    "sync_info":{"latest_block_height":"12","catching_up":False}}}
            self.assertEqual((port,path),(26657,"/tx?hash=0x"+txid+"&prove=false"))
            return {"result":result}
        self.server.reader=reader
        url="/api/v1/transaction/"+txid
        self.assertEqual(self.request(url[:-1]+"x")[0],400)
        self.assertEqual(self.request(url+"?port=1")[0],400)
        self.assertEqual(self.request(url,"POST")[0],405)
        self.assertEqual(self.calls,[])
        for code in (0,7):
            result["tx_result"]["code"]=code
            status,body,_=self.request(url)
            self.assertEqual(status,200)
            report=json.loads(body)
            self.assertEqual(report["code"],code)
            self.assertTrue(report["bytes_hash_verified"])
            self.assertFalse(report["chain_finality_proven"])
            self.assertFalse(report["broadcast_enabled"])
            self.assertNotIn("tx",report)
        result["hash"]="b"*64
        self.assertEqual(self.request(url)[0],503)

    def test_allowed_routes(self):
        self.assertEqual(self.request("/api/v1/status")[0], 200)
        self.assertEqual(self.request("/api/v1/genesis")[0], 200)
        self.assertEqual(self.request("/api/v1/digits/pi")[0], 200)
        self.assertEqual(self.request("/api/v1/digits/phi")[0], 200)
        self.assertEqual(self.calls, [(26657, "/status"), (1317, "/inpinity/pyramid/v1/genesis_info"), (1317, "/inpinity/pyramid/v1/digits/pi/0/10"), (1317, "/inpinity/pyramid/v1/digits/phi/0/10")])

    def test_tokenomics_offline_route(self):
        status, body, _ = self.request("/api/v1/tokenomics")
        self.assertEqual(status, 200)
        doc = json.loads(body)
        self.assertEqual(doc["status"], "DRAFT_OFFLINE_ONLY")
        self.assertIsNone(doc["live_supply"])
        self.assertEqual(len(doc["scenarios"]), 16)
        self.assertEqual(doc["scenarios"][2]["cap_units"], str(10**29))
        self.assertEqual(self.calls, [])
        code, raw, _ = self.request("/api/v1/tokenomics/distribution")
        self.assertEqual(code, 200)
        policy = json.loads(raw)
        self.assertEqual(policy["status"], "SYNTHETIC_OFFLINE_ONLY")
        self.assertEqual(policy["shares"]["token_creator"], "13")
        self.assertEqual(policy["shares"]["rarity"], "2")
        self.assertEqual(policy["schema"], "inpinity.distribution-study.v2")
        self.assertEqual(policy["humanity_settlement_burn_percent"], "10")
        self.assertEqual(policy["balances"]["genesis_locked"], str(100000000*10**18))
        self.assertEqual(self.calls, [])
        self.assertEqual(self.request("/api/v1/tokenomics?mint=1")[0], 400)
        self.assertEqual(self.request("/api/v1/tokenomics", "POST")[0], 405)
        self.server.root = Path(__file__).resolve().parents[2]
        self.assertEqual(self.request("/explorer/tokenomics.html")[0], 200)
        self.assertEqual(self.request("/explorer/tokenomics.js")[0], 200)

    def test_growth_economy_offline_route(self):
        status,raw,_=self.request("/api/v1/tokenomics/growth")
        self.assertEqual(status,200)
        from block_evidence import digest
        v=json.loads(raw);b=v["body"]
        self.assertEqual(v["report_sha256"],digest(b))
        self.assertFalse(b["production_authorized"])
        self.assertEqual(b["reviewed_last_slot_assumption"],"1004004")
        self.assertEqual(self.calls,[])
        self.assertEqual(self.request("/api/v1/tokenomics/growth?ordinal=1")[0],400)
        self.assertEqual(self.request("/api/v1/tokenomics/growth","POST")[0],405)
        self.server.root=Path(__file__).resolve().parents[2]
        self.assertEqual(self.request("/explorer/growth-economy.js")[0],200)

    def test_creator_security_fixture(self):
        self.server.root = Path(__file__).resolve().parents[2]
        status, body, _ = self.request("/api/v1/creator/security/demo")
        self.assertEqual(status, 200)
        doc = json.loads(body)
        self.assertEqual(doc["status"], "SYNTHETIC_OFFLINE_ONLY")
        self.assertIsNone(doc["passport_score"])
        self.assertFalse(doc["automatic_sanction"])
        self.assertTrue(doc["checks"]["creator_over_90pct"])
        self.assertEqual(self.calls, [])
        self.assertEqual(self.request("/api/v1/creator/security/demo?project=real")[0], 400)
        self.assertEqual(self.request("/api/v1/creator/security/demo", "POST")[0], 405)
        self.assertEqual(self.request("/explorer/creator-security.html")[0], 200)
        self.assertEqual(self.request("/explorer/creator-security.js")[0], 200)

    def test_governance_demo(self):
        status,raw,_=self.request("/api/v1/governance/demo")
        self.assertEqual(status,200)
        doc=json.loads(raw)
        self.assertFalse(doc["governance"]["execution_enabled"])
        self.assertFalse(doc["lending"]["oracle_authenticated"])
        self.assertEqual(doc["governance"]["paid"]["worker"],"100")
        self.assertEqual(self.calls,[])
        self.assertEqual(self.request("/api/v1/governance/demo","POST")[0],405)

    def test_advanced_economy(self):
        status,raw,_=self.request("/api/v1/tokenomics/advanced")
        self.assertEqual(status,200)
        doc=json.loads(raw)
        self.assertEqual(doc["status"],"SYNTHETIC_OFFLINE_ONLY")
        self.assertEqual(doc["shares"]["token_creator"],"13")
        self.assertEqual(doc["humanity_burn_percent"],"10")
        self.assertFalse(doc["live_execution"])
        self.assertEqual(self.calls,[])
        self.assertEqual(self.request("/api/v1/tokenomics/advanced","POST")[0],405)

    def test_event_index_route(self):
        import event_index as e
        import subbatch_archive as a
        path=self.root/"events.sqlite"
        self.server.event_database=path
        self.assertEqual(self.request("/api/v1/events")[0],503)
        self.assertFalse(path.exists())
        p=e.profile("test","a"*64,"rpc-observation")
        entry={"height":2,"block":"b"*64,"prior_app":"c"*64,"data_hash":a.data_hash([]).hex(),"txs":[],"codes":[]}
        e.append(path,p,[e.row(entry,"a"*64,"d"*64,{"height":2,"txs_results":[]})])
        status,body,_=self.request("/api/v1/events")
        self.assertEqual(status,200)
        doc=json.loads(body)
        self.assertEqual(doc["last_height"],"2")
        self.assertFalse(doc["reward_reserved"])
        self.assertEqual(self.calls,[])
        self.assertEqual(self.request("/api/v1/events?file=other")[0],400)
        self.assertEqual(self.request("/api/v1/events","POST")[0],405)
        self.server.root=Path(__file__).resolve().parents[2]
        self.assertEqual(self.request("/explorer/events.html")[0],200)
        self.assertEqual(self.request("/explorer/events.js")[0],200)

    def test_mathematical_knowledge_static(self):
        self.server.root=Path(__file__).resolve().parents[2]
        self.assertEqual(self.request("/explorer/mathematical-knowledge.html")[0],200)
        self.assertEqual(self.request("/explorer/mathematical-knowledge.js")[0],200)
        self.assertEqual(self.calls,[])

    def test_local_validator_monitor_read_only(self):
        self.server.root=Path(__file__).resolve().parents[2]
        status,raw,_=self.request("/api/v1/local-validator-monitor")
        self.assertEqual(status,200)
        value=json.loads(raw)
        self.assertEqual(len(value["nodes"]),4)
        self.assertFalse(value["production_authorized"])
        self.assertEqual(self.request("/api/v1/local-validator-monitor?home=/tmp")[0],400)
        self.assertEqual(self.request("/api/v1/local-validator-monitor","POST")[0],405)
        self.assertEqual(self.request("/explorer/validator-monitor.html")[0],200)
        self.assertEqual(self.request("/explorer/validator-monitor.js")[0],200)
        self.assertEqual(self.calls,[])

    def test_mainnet_readiness_local_only(self):
        self.assertEqual(self.request("/api/v1/mainnet-readiness")[0],503)
        self.server.root=Path(__file__).resolve().parents[2]
        status,raw,_=self.request("/api/v1/mainnet-readiness")
        self.assertEqual(status,200)
        b=json.loads(raw)["body"]
        self.assertEqual(b["gate_count"],94)
        self.assertFalse(b["mainnet_authorized"])
        self.assertEqual(b["reported_successful_workflows"],0)
        self.assertEqual(self.request("/explorer/mainnet-readiness.html")[0],200)
        self.assertEqual(self.request("/explorer/mainnet-readiness.js")[0],200)
        self.assertEqual(self.request("/api/v1/mainnet-readiness?ci=success")[0],400)
        self.assertEqual(self.request("/api/v1/mainnet-readiness","POST")[0],405)
        self.assertEqual(self.calls,[])

    def test_research_center_static(self):
        self.server.root=Path(__file__).resolve().parents[2]
        self.assertEqual(self.request("/explorer/research-center.html")[0],200)
        self.assertEqual(self.request("/explorer/research-center.js")[0],200)
        self.assertEqual(self.calls,[])

    def test_range_history_static(self):
        self.server.root=Path(__file__).resolve().parents[2]
        self.assertEqual(self.request("/explorer/range-history.html")[0],200)
        self.assertEqual(self.request("/explorer/range-history.js")[0],200)
        self.assertEqual(self.calls,[])

    def test_rarity_routes(self):
        self.assertEqual(self.request("/api/v1/rarity/slot/0")[0], 200)
        self.assertEqual(self.request("/api/v1/rarity/search/rare/PI_MIRROR/50/225/0")[0], 200)
        self.assertEqual(self.request("/api/v1/rarity/census")[0], 200)
        self.assertEqual(self.request("/api/v1/rarity/search/all/all/100/50/0")[0], 400)
        self.assertEqual(self.request("/api/v1/rarity/search/rare/PI_MIRROR/50/225/0?url=bad")[0], 400)
        self.assertEqual(self.calls, [(1317, "/inpinity/pyramid/v1/rarity?index=0"),
                                      (1317, "/inpinity/pyramid/v1/rarity/search?tier=rare&feature=PI_MIRROR&min=50&max=225&start=0"),
                                      (1317, "/inpinity/pyramid/v1/rarity/census")])

    def test_symmetry_routes(self):
        self.assertEqual(self.request("/api/v1/symmetry/row/2")[0], 200)
        self.assertEqual(self.request("/api/v1/symmetry/census")[0], 200)
        self.assertEqual(self.request("/api/v1/symmetry/row/1001")[0], 400)
        self.assertEqual(self.request("/api/v1/symmetry/row/2?extra=1")[0], 400)
        self.assertEqual(self.calls, [(1317, "/inpinity/pyramid/v1/symmetry?row=2"),
                                      (1317, "/inpinity/pyramid/v1/symmetry/census")])

    def test_offline_is_not_success(self):
        self.assertEqual(self.request("/api/v1/validators")[0], 502)

    def test_no_arbitrary_rpc_or_private_files(self):
        for path in ("/api/v1/broadcast_tx_commit", "/private.txt", "/.git/config", "/explorer/../private.txt", "/explorer/%2e%2e/private.txt"):
            self.assertEqual(self.request(path)[0], 404)
        self.assertEqual(self.request("/api/v1/status?url=http://evil.test")[0], 400)
        self.assertEqual(self.request("/api/v1/status", "POST")[0], 405)
        self.assertEqual(self.calls, [])

    def test_host_and_static(self):
        self.assertEqual(self.request("/explorer/", headers={"Host": "evil.test"})[0], 403)
        status, data, headers = self.request("/explorer/")
        self.assertEqual((status, data), (200, b"Explorer"))
        self.assertNotIn("Access-Control-Allow-Origin", headers)
        self.assertEqual(headers["X-Content-Type-Options"], "nosniff")

    def test_reference_prefix(self):
        base = self.root / "artifacts/genesis"
        base.mkdir(parents=True)
        m = {"schema_version": 1, "N": 1000000, "genesis_complete_rows": 1000, "genesis_slot_count": 1000000}
        for seq, raw in (("pi", b"1" * 1000000), ("phi", b"2" * 1000000)):
            (base / f"{seq}_dec.bin.gz").write_bytes(gzip.compress(raw))
            m[f"{seq}_dec_sha256"] = hashlib.sha256(raw).hexdigest()
            m[f"{seq}_dec_first_10"] = raw[:10].decode()
        (base / "manifest.json").write_text(json.dumps(m))
        r = reference(self.root)
        self.assertEqual(r["pi_stored_sha256"], hashlib.sha256(b"1" * 999999).hexdigest())
        self.assertNotEqual(r["pi_stored_sha256"], m["pi_dec_sha256"])
        self.assertEqual(self.request("/api/v1/reference")[0], 200)
        m["pi_dec_sha256"] = "bad"
        (base / "manifest.json").write_text(json.dumps(m))
        self.assertEqual(self.request("/api/v1/reference")[0], 503)


if __name__ == "__main__":
    unittest.main()
