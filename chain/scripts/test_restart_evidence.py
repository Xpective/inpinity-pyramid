import copy
from pathlib import Path
import tempfile
import unittest
import json

import block_evidence as blocks
import restart_evidence as restart
import test_block_evidence as fixtures
from test_block_evidence import genesis, h


# Reuse the existing synthetic RPC implementation, not its TestCase suite.
class RestartTest(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.path = Path(temp.name) / "genesis.json"
        self.path.write_text(json.dumps(genesis()))
        self.latest = 150
        self.fault = None
        self.node = "a" * 40
        self.process = h(1)

    def rpc(self, method, **params):
        result = fixtures.EvidenceTest.rpc(self, method, **params)
        if method == "status":
            result["node_info"]["id"] = self.node
        return result

    def observe(self, phase, start=None):
        return restart.observe(self.rpc, self.path, lambda: self.process, phase, start)

    def pair(self):
        before = self.observe("before")
        self.latest = 152
        self.process = h(2)
        after = self.observe("after", 50)
        return before, after

    def test_restart_round_trip(self):
        before, after = self.pair()
        report = restart.compare(before, after)
        self.assertEqual(restart.verify_report(report)["before"], before)

    def test_same_process_rejected(self):
        before = self.observe("before")
        self.latest = 152
        with self.assertRaisesRegex(ValueError, "did not change"):
            restart.compare(before, self.observe("after", 50))

    def test_wrong_node_rejected(self):
        before = self.observe("before")
        self.latest = 152
        self.process = h(2)
        self.node = "b" * 40
        with self.assertRaisesRegex(ValueError, "node identity"):
            restart.compare(before, self.observe("after", 50))

    def test_genesis_bytes_must_match(self):
        before = self.observe("before")
        self.latest = 152
        self.process = h(2)
        self.path.write_text(json.dumps(genesis(), indent=2))
        with self.assertRaisesRegex(ValueError, "Genesis evidence differs"):
            restart.compare(before, self.observe("after", 50))

    def test_history_change_rejected_even_with_new_digest(self):
        before, after = self.pair()
        changed = copy.deepcopy(after["body"])
        evidence = changed["evidence"]["evidence"]
        evidence["records"][0]["prior_app_hash"] = h(999)
        changed["evidence"] = blocks.seal(evidence)
        with self.assertRaisesRegex(ValueError, "Historical block records changed"):
            restart.compare(before, restart.sealed(changed))

    def test_no_extension_or_wrong_range(self):
        before = self.observe("before")
        self.process = h(2)
        with self.assertRaises(ValueError):
            self.observe("after", 50)
        self.latest = 153
        with self.assertRaisesRegex(ValueError, "Historical block records changed"):
            restart.compare(before, self.observe("after", 51))

    def test_process_change_during_capture(self):
        fingerprints = iter((h(1), h(2)))
        with self.assertRaisesRegex(ValueError, "changed during"):
            restart.observe(self.rpc, self.path, lambda: next(fingerprints), "before")

    def test_tampered_report_rejected(self):
        before, after = self.pair()
        report = restart.compare(before, after)
        report["sha256"] = h(999)
        with self.assertRaisesRegex(ValueError, "digest mismatch"):
            restart.verify_report(report)


if __name__ == "__main__":
    unittest.main()
