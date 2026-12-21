import unittest
from pathlib import Path
from tempfile import TemporaryDirectory
from copy import deepcopy
from unittest.mock import patch
import chain_evolution as e
import rarity_lab as r
import multichain_witness as m

def census():
    # 999999 normal slots plus one synthetic matching slot; not real census.
    return {"schema":"inpinity.pyramid.rarity.v1","genesis_root":r.ROOT,"policy":"v1.0-axis-neutral",
        "classification":"descriptive_only","economic_rights":False,"genesis_slots":1000000,
        "result":{"slots":1000000,"combination_counts":{"0":999999,"8":1},"score_counts":{"0":999999,"100":1},
        "tiers":{"normal":999999,"notable":0,"rare":0,"ultra-rare":1},
        "feature_counts":{f:int(f=="PI_PHI_MATCH") for f in r.FEATURES}}}

class EvolutionTest(unittest.TestCase):
    def test_rarity_guard(self):
        c=census();w=list(r.BASE);w[3]=9500
        out=r.compare(c,w)
        self.assertEqual(out["changed_tiers"],1)
        self.assertEqual(out["candidate_tiers"]["rare"],1)
        self.assertFalse(out["policy_activated"])
        w[3]=9499
        with self.assertRaises(ValueError):r.compare(c,w)
        w=list(r.BASE);w[0]=1
        with self.assertRaises(ValueError):r.compare(c,w)
        bad=deepcopy(c);bad["result"]["score_counts"]["100"]=2
        with self.assertRaises(ValueError):r.compare(bad,r.BASE)
    def test_report_and_lineage(self):
        path=Path(__file__).parent/"testdata/contributions_v1.json"
        window={"profile":{"network":e.b.NETWORK},"observed_blocks":100,"complete":False}
        with patch.object(e,"window",return_value=window):
            doc=e.build(Path("unused"),1000,"a"*64,census(),e.load(path),r.BASE)
            b=e.verify(doc,doc["report_sha256"])
            self.assertIn("complete_missing_block_window",b["recommendations"])
            self.assertIsNone(b["contribution"]["poc_multiplier"])
            self.assertFalse(b["policy_activated"])
            nxt=e.build(Path("unused"),2000,"a"*64,census(),e.load(path),r.BASE,doc,doc["report_sha256"])
            self.assertEqual(nxt["body"]["previous_report"],doc["report_sha256"])
            with self.assertRaises(ValueError):e.build(Path("unused"),3000,"a"*64,census(),e.load(path),r.BASE,doc,doc["report_sha256"])
        bad=deepcopy(doc);bad["body"]["height"]=2000
        with self.assertRaises(ValueError):e.verify(bad,doc["report_sha256"])
        with TemporaryDirectory() as tmp:
            out=Path(tmp)/"report.json";e.publish(out,doc)
            self.assertEqual(e.load(out),doc)
            with self.assertRaises(ValueError):e.publish(out,doc)
    def test_witness_claims_not_proofs(self):
        target={"network":"test","genesis_root":r.ROOT,"height":1000,"checkpoint_sha256":"a"*64}
        d=m.descriptor(target,"osmosis","osmosis-unconfigured")
        self.assertFalse(d["external_finality_verified"])
        obs={"chain":"osmosis","external_chain_id":"test","checkpoint_sha256":"b"*64,"reference":"c"*64}
        out=m.compare(target,[obs])
        self.assertTrue(out["divergence_detected"]);self.assertEqual(out["authenticated_external_anchors"],0)
        with self.assertRaises(ValueError):m.compare(target,[obs,obs])

    def test_real_sqlite_windows(self):
        import event_index as idx
        import subbatch_archive as archive
        def row(h):
            entry={"height":h,"block":f"{h:064x}","prior_app":f"{10000+h:064x}",
                   "data_hash":archive.data_hash([]).hex(),"txs":[],"codes":[]}
            return idx.row(entry,f"{h-1:064x}",f"{10001+h:064x}",
                           {"height":h,"txs_results":[],"finalize_block_events":[{"type":"mint","attributes":[]}]})
        with TemporaryDirectory() as tmp:
            path=Path(tmp)/"events.sqlite"
            profile=idx.profile(e.b.NETWORK,"a"*64,"rpc-observation")
            a=idx.append(path,profile,[row(h) for h in range(900,1001)])
            first=e.window(path,1000,a["head"])
            self.assertEqual(first["observed_blocks"],101)
            self.assertEqual(first["missing_blocks"],899)
            self.assertEqual(first["event_types"]["mint"],101)
            b=idx.append(path,profile,[row(h) for h in range(1001,2001)])
            second=e.window(path,2000,b["head"],first)
            self.assertTrue(second["complete"])
            self.assertEqual(second["event_types"]["mint"],1000)
            with self.assertRaises(ValueError):e.window(path,2000,b["head"],dict(first,window_end_head="0"*64))
            with self.assertRaises(ValueError):e.window(path,2000,a["head"])
    def test_export_reconstruction(self):
        import base64
        import recovery_witness as w
        raw=w.encode({"chain_id":"old","initial_height":"105","app_state":{"pyramid":{
            "genesis_slot_root":base64.b64encode(bytes.fromhex(w.ROOT)).decode(),
            "genesis_slot_count":"1000000"}}})
        with TemporaryDirectory() as tmp:
            a,b=Path(tmp)/"a",Path(tmp)/"b"
            pin=w.archive(raw,a)
            self.assertEqual(w.archive(raw,b),pin)
            (a/"0000.part").unlink()
            out=m.recover_exports([a,b],pin)
            self.assertEqual(out["available_copies"],[False,True])
            self.assertTrue(out["export_bytes_reconstructed"])
            self.assertFalse(out["state_recovered"])
            (b/"0000.part").unlink()
            with self.assertRaises(ValueError):m.recover_exports([a,b],pin)
