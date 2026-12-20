import copy
import unittest
from unittest.mock import patch

import block_evidence as blocks
import block_slot_replay as replay
import block_slot_study as study
import restart_evidence as restart
import test_restart_evidence as fixtures


class ReplayTest(unittest.TestCase):
    def setUp(self):
        fixture = fixtures.RestartTest()
        fixture.setUp()
        self.addCleanup(fixture.doCleanups)
        self.before, self.after = fixture.pair()
        self.bundle = self.before["body"]["evidence"]

    def test_row_boundaries(self):
        for row in range(1, 1001):
            for slot in ((row - 1)**2 + 1, row**2 - row + 1, row**2):
                self.assertEqual(replay.candidate(slot + 99, 100),
                                 study.reference_range(slot + 99, 100, 100, 1))
        self.assertEqual(replay.candidate(99, 100)["status"], "before_chain")
        self.assertEqual(replay.candidate(100, 100)["first"]["slot_index"], 1)
        self.assertEqual(replay.candidate(study.MAX_HEIGHT, study.MAX_HEIGHT)["first"]["row"], 1)
        with self.assertRaises(ValueError):
            replay.candidate(0, 1)

    def test_deterministic_restart(self):
        report = restart.compare(self.before, self.after)
        original = copy.deepcopy(report)
        result = replay.replay(report)
        self.assertEqual(result["restart_overlap"], 100)
        self.assertEqual(result["references"], 102)
        self.assertEqual(result["rows"][:100], replay.replay(self.bundle)["rows"])
        self.assertEqual(result["rows"][-1]["slot"]["slot_index"], 151)
        self.assertEqual(result, replay.replay(original))
        self.assertEqual(report, original)

    def test_exhaustion_near_uint64_max(self):
        body = self.bundle["evidence"]
        start = study.MAX_HEIGHT - 99
        body["genesis"]["initial_height"] = start - 999_998
        for i, record in enumerate(body["records"]):
            record["height"] = start + i
        result = replay.replay(blocks.seal(body))
        self.assertEqual(result["references"], 2)
        self.assertEqual(result["rows"][1]["slot"]["position"], 1999)
        for row in result["rows"][2:]:
            self.assertEqual(row["status"], "capacity_exhausted")
            self.assertIsNone(row["slot"])

    def test_reject_broken_link_even_if_rehashed(self):
        body = self.bundle["evidence"]
        body["records"][1]["previous_block_hash"] = "0" * 64
        self.bundle["evidence_sha256"] = blocks.digest(body)
        with self.assertRaisesRegex(ValueError, "Broken block link"):
            replay.replay(self.bundle)

    def test_reject_tampered_restart(self):
        report = restart.compare(self.before, self.after)
        report["body"]["before"]["body"]["node_id"] = "0" * 40
        with self.assertRaisesRegex(ValueError, "digest mismatch"):
            replay.replay(report)

    def test_reject_disagreement(self):
        with patch.object(study, "reference_range", return_value={}):
            with self.assertRaisesRegex(ValueError, "disagreement"):
                replay.replay(self.bundle)
