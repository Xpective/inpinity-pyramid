import json
import unittest
from copy import deepcopy
from unittest.mock import patch
import recovery_checkpoint as c
import subbatch_archive as a

class CheckpointTest(unittest.TestCase):
    def fixture(self):
        h="a"*64;app="b"*64;fingerprint="c"*64
        row=dict(height=1000,block=h,prior_app=app,data_hash=a.data_hash([]).hex())
        raw=a.serialize(dict(schema="inpinity.isbp.archive.v0",network="test",fingerprint=fingerprint,
                             blocks=[dict(row,txs=[],codes=[])]))
        proof=dict(network="test")
        v=dict(network="test",height=1000,following_height=1001,block=h,app_hash_after_h="d"*64,
               following_block="e"*64,block_time="2026-01-01T00:00:00Z",block_version=11,app_version=0,
               validator_set_hash=h,following_validator_set_hash=h,commit_signatures_hash=h,
               following_commit_signatures_hash=h,commit_round=0,signed_power=100,total_power=100,last_results_hash=h,
               rows=[dict(row,codes=[])])
        return proof,raw,fingerprint,v
    def test_binding_and_tamper(self):
        e,raw,f,v=self.fixture()
        with patch.object(c,"verify_headers",return_value=v):
            bundle=c.bind(e,raw,f,scheduled=True)
            self.assertEqual(bundle["body"]["checkpoint"]["app_hash"],"d"*64)
            self.assertFalse(bundle["body"]["stored_on_chain"])
            self.assertTrue(bundle["body"]["execution_results_authenticated_relative_to_headers"])
            bad=json.loads(raw);bad["blocks"][0]["codes"]=[5]
            with self.assertRaises(ValueError):c.verify(bundle,e,a.serialize(bad),bundle["checkpoint_sha256"])
            self.assertEqual(c.verify(bundle,e,raw,bundle["checkpoint_sha256"]),bundle)
            bad=json.loads(raw);bad["blocks"][0]["prior_app"]="f"*64
            with self.assertRaises(ValueError):c.verify(bundle,e,a.serialize(bad),bundle["checkpoint_sha256"])
            with self.assertRaises(ValueError):c.verify(bundle,e,raw,"0"*64)
            changed=deepcopy(bundle);changed["body"]["checkpoint"]["app_hash"]="f"*64
            with self.assertRaises(ValueError):c.verify(changed,e,raw,bundle["checkpoint_sha256"])
    def test_order_and_boundary(self):
        e,raw,f,v=self.fixture()
        with patch.object(c,"verify_headers",return_value=v):
            with self.assertRaises(ValueError):c.bind(e,raw,"f"*64,scheduled=True)
            v["height"]=999;v["following_height"]=1000
            with self.assertRaises(ValueError):c.bind(e,raw,f,scheduled=True)
