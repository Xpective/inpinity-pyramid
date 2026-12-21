import base64
import gzip
import hashlib
from copy import deepcopy
import unittest
from unittest.mock import patch
import master_integration as m
from test_production_readiness import fixture

class MasterTest(unittest.TestCase):
    def test_matrix_no_false_activation(self):
        r=m.matrix(fixture())
        self.assertTrue(r["pyramid"]["registered_in_compiled_app"])
        self.assertFalse(r["creator"]["registered_in_compiled_app"])
        self.assertFalse(r["pyramid"]["live_activation_verified"])
        d=fixture();d["profile"]["registered_modules"].append("guardian")
        with self.assertRaises(ValueError):m.matrix(d)

    def test_economy_and_coverage(self):
        r=m.economy_advanced.demo();m.verify_economy(r)
        bad=deepcopy(r);bad["shares"]["rarity"]="3"
        with self.assertRaises(ValueError):m.verify_economy(bad)
        bad=deepcopy(r);bad["net_units"]="1"
        with self.assertRaises(ValueError):m.verify_economy(bad)
        r=m.crosschain_coverage.demo();m.verify_coverage(r)
        r["vouchers"]["route-a"]="71"
        with self.assertRaises(ValueError):m.verify_coverage(r)

    def test_pyramid_export_and_genesis(self):
        a=m.guard.reference.load_genesis_artifacts(m.guard.reference.DEFAULT_GENESIS_DIR)
        p={"schema_version":1,"genesis_complete_rows":1000,"genesis_slot_count":1000000,
           "genesis_slot_root":base64.b64encode(bytes.fromhex(m.ROOT)).decode()}
        doc={"app_state":{"pyramid":p}}
        for size in (999999,1000000):
            for prefix,integer,digits in (("pi","3",a.pi_digits),("phi","1",a.phi_digits)):
                raw=digits[:size]
                p[prefix+"_integer_part"]=integer
                p[prefix+"_digits_uncompressed_length"]=size
                p[prefix+"_digits_gzip"]=base64.b64encode(gzip.compress(raw,mtime=0)).decode()
                p[prefix+"_digits_sha256"]=base64.b64encode(hashlib.sha256(raw).digest()).decode()
            self.assertEqual(m.verify_pyramid(doc,a)["slot_count"],1000000)
        p["pi_digits_sha256"]=base64.b64encode(bytes(32)).decode()
        with self.assertRaises(ValueError):m.verify_pyramid(doc,a)

    def test_gate_and_report_pin(self):
        b={"schema":m.SCHEMA,"genesis_root":m.ROOT,"release_gates":{k:{"status":"BLOCKED"} for k in m.BLOCKERS},
           **dict.fromkeys(("production_authorized","public_testnet_authorized","native_upgrade_authorized","consensus_changed","state_written"),False)}
        r={"body":b,"report_sha256":m.digest(b)}
        self.assertEqual(m.verify(r,r["report_sha256"]),b)
        with self.assertRaises(ValueError):m.verify(r,"0"*64)
        b["release_gates"]["mainnet"]["status"]="READY";r["report_sha256"]=m.digest(b)
        with self.assertRaises(ValueError):m.verify(r,r["report_sha256"])

    def test_local_fingerprint_matches_journal(self):
        state={"chain_id":m.NETWORK,"initial_height":"1","app_state":{"pyramid":{
            "genesis_complete_rows":"1000","genesis_slot_count":"1000000",
            "genesis_slot_root":base64.b64encode(bytes.fromhex(m.ROOT)).decode()}}}
        remote=dict(state,genesis_time="2026-12-17T00:00:00Z")
        def rpc(method):
            if method=="status":return {"node_info":{"network":m.NETWORK},"sync_info":{"catching_up":False,"latest_block_height":"18000"}}
            return {"genesis":remote}
        pin=m.digest({**m.genesis_identity(state),"rpc_genesis_sha256":m.digest(remote)})
        self.assertEqual(m.local_fingerprint(state,rpc),pin)
        self.assertNotEqual(pin,m.digest(m.genesis_identity(state)))
        j={"profile":{"network":m.NETWORK,"genesis_root":m.ROOT,"fingerprint":pin}}
        target={"network":m.NETWORK,"genesis_root":m.ROOT,"fingerprint":pin}
        with patch.object(m,"rpc_client",return_value=rpc),patch.object(m.event_portable,"export_sqlite"),patch.object(m.event_portable,"validate",return_value=j),patch.object(m,"verified_target",return_value=target),patch.object(m.guard,"live_check",return_value=18000):
            self.assertEqual(m.bind_local(state,{},None,None,None,None)["journal"],j)
            target["fingerprint"]="0"*64
            with self.assertRaises(ValueError):m.bind_local(state,{},None,None,None,None)
        remote["app_state"]={}
        with self.assertRaises((ValueError,KeyError)):m.local_fingerprint(state,rpc)
