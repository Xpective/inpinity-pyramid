import copy
import unittest

import block_evidence as blocks
import state_compare as compare
import test_restart_evidence as fixtures


class CompareTest(unittest.TestCase):
    def node(self, identity, tip):
        node = fixtures.RestartTest()
        node.setUp()
        self.addCleanup(node.doCleanups)
        node.node = identity * 40
        node.latest = tip
        return node

    def setUp(self):
        self.a = self.node("a", 160)
        self.b = self.node("b", 150)

    def test_slower_peer_and_prior_state(self):
        result = compare.observe(self.a.rpc, self.b.rpc, self.a.path, peer=True)
        self.assertEqual(result["mode"], "distinct_rpc_node_ids")
        self.assertEqual(result["header_heights"], [50, 149])
        self.assertEqual(result["state_heights"], [49, 148])

    def test_repeat_is_not_peer(self):
        result = compare.observe(self.a.rpc, self.a.rpc, self.a.path)
        self.assertEqual(result["mode"], "single_node_repeat")
        with self.assertRaisesRegex(ValueError, "identities"):
            compare.observe(self.a.rpc, self.a.rpc, self.a.path, peer=True)

    def test_node_change(self):
        def unstable(method, **params):
            if method == "block":
                self.b.node = "c" * 40
            return self.b.rpc(method, **params)
        with self.assertRaisesRegex(ValueError, "Node changed"):
            compare.observe(self.a.rpc, unstable, self.a.path, peer=True)

    def test_first_state_difference(self):
        left = blocks.capture(self.a.rpc, self.a.path)
        body = copy.deepcopy(blocks.verify(left))
        body["records"][3]["prior_app_hash"] = "0" * 64
        body["records"][4]["app_version"] = 1
        with self.assertRaisesRegex(ValueError, "header 63, state height 62: .*prior_app_hash"):
            compare.compare(left, blocks.seal(body))

    def test_genesis_and_range_must_match(self):
        left = blocks.capture(self.a.rpc, self.a.path)
        right = blocks.capture(self.b.rpc, self.b.path)
        with self.assertRaisesRegex(ValueError, "windows"):
            compare.compare(left, right)
        body = copy.deepcopy(blocks.verify(left))
        body["genesis"]["local_file_sha256"] = "1" * 64
        self.assertEqual(compare.compare(left, blocks.seal(body))["count"], 100)
        body["genesis"]["rpc_genesis_sha256"] = "2" * 64
        with self.assertRaisesRegex(ValueError, "rpc_genesis_sha256"):
            compare.compare(left, blocks.seal(body))

    def test_invalid_or_unsynced(self):
        self.b.fault = "sync"
        with self.assertRaisesRegex(ValueError, "catching up"):
            compare.observe(self.a.rpc, self.b.rpc, self.a.path, peer=True)
        bundle = blocks.capture(self.a.rpc, self.a.path)
        broken = copy.deepcopy(bundle)
        broken["evidence"]["records"][4]["app_version"] = 7
        with self.assertRaisesRegex(ValueError, "digest mismatch"):
            compare.compare(bundle, broken)

    def test_externally_pinned_historical_comparison(self):
        left=blocks.capture(self.a.rpc,self.a.path,start=50)
        right=blocks.capture(self.b.rpc,self.b.path,start=50)
        pins=(left["evidence_sha256"],right["evidence_sha256"],
              left["evidence"]["genesis"]["rpc_genesis_sha256"])
        result=compare.compare_pinned(left,right,*pins)
        self.assertEqual(result["count"],100)
        self.assertTrue(result["external_pins_checked"])
        self.assertFalse(result["independent_execution_verified"])
        self.assertFalse(result["light_client_verified"])
        self.assertFalse(result["production_authorized"])
        for i in range(3):
            bad=list(pins);bad[i]="0"*64
            with self.assertRaisesRegex(ValueError,"pin mismatch"):
                compare.compare_pinned(left,right,*bad)
        # Re-sealing a modified but structurally valid observation must not
        # bypass separately supplied expected evidence digests.
        body=copy.deepcopy(right["evidence"])
        body["records"][3]["prior_app_hash"]="0"*64
        changed=blocks.seal(body)
        with self.assertRaisesRegex(ValueError,"External evidence pin mismatch"):
            compare.compare_pinned(left,changed,*pins)
        with self.assertRaisesRegex(ValueError,"First divergence"):
            compare.compare_pinned(left,changed,pins[0],changed["evidence_sha256"],pins[2])
