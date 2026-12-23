import unittest
from canonical_work_benchmark import run
from block_evidence import digest
class BenchmarkTest(unittest.TestCase):
    def test_small_resumed_benchmark(self):
        out=run(2000,17,2);b=out["body"]
        self.assertEqual(out["report_sha256"],digest(b))
        self.assertGreater(b["resume_passes"],0)
        self.assertTrue(b["arithmetic"]["body"]["all_parts_recomputed"])
        self.assertGreater(b["storage_bytes"],0)
        self.assertGreaterEqual(b["wall_seconds"]["total"],0)
        self.assertFalse(b["speedup_established"])
        self.assertFalse(b["production_authorized"])
