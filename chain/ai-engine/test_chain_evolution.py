import unittest
import hashlib
import json
from knowledge import chain_evolution as e

class ChainEvolutionTest(unittest.TestCase):
    def test_pinned_observation(self):
        body={"schema":"inpinity.chain-evolution.study.v1","genesis_root":e.ROOT,"height":1000,
              "consensus_changed":False,"genesis_changed":False,"reward_reserved":False,"policy_activated":False,
              "window":{"observed_blocks":100,"complete":False},
              "rarity_lab":{"policy_activated":False,"changed_tiers":1},
              "economy":{"source":"synthetic_offline_only"},"contribution":{"identity_authenticated":False},
              "recommendations":["complete_missing_block_window"]}
        def seal():
            pin=hashlib.sha256(json.dumps(body,sort_keys=True,separators=(",",":"),ensure_ascii=True,allow_nan=False).encode()).hexdigest()
            return {"body":body,"report_sha256":pin},pin
        doc,pin=seal()
        self.assertFalse(e.observe(doc,pin)["complete_window"])
        self.assertTrue(e.observe(doc,pin)["human_review_required"])
        self.assertFalse(e.observe(doc,pin)["learning_mutated"])
        with self.assertRaises(ValueError):e.observe(doc,"0"*64)
        body["consensus_changed"]=True
        doc,pin=seal()
        with self.assertRaises(ValueError):e.observe(doc,pin)
