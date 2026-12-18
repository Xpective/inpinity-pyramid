"""Cross-check the Go reference fixture against the frozen Python snapshot."""
import json
import unittest
from pathlib import Path

from knowledge_genome_v3 import SNAPSHOT, commitment, v3

FIXTURE = Path(__file__).resolve().parents[1] / "x/ai/commitment/testdata/genome_v3.json"


class CommitmentBridgeTests(unittest.TestCase):
    def setUp(self):
        self.genome = v3.manifest(json.loads(SNAPSHOT.read_text(encoding="utf-8")))
        self.bundle = json.loads(FIXTURE.read_text(encoding="utf-8"))

    def test_persist_format(self):
        data = json.dumps(v3.bundle(self.genome), sort_keys=True, ensure_ascii=False,
                          indent=2, allow_nan=False) + "\n"
        self.assertEqual(FIXTURE.read_bytes(), data.encode("utf-8"))
        self.assertEqual(commitment(self.bundle),
                         "cd659ee1ca3bf574264f5cea32498131d0d35fcb371c2f717baffa9f452388fd")

    def test_reference_proofs(self):
        self.assertEqual(self.bundle["genome"], commitment(self.genome))
        self.assertEqual(self.genome["merkle"], {
            "count": 26, "root": "71ac1532e06ff204882e9b7658d17109f098414ee6f9ece7633160b6fe2039e8"})
        self.assertEqual(set(self.bundle["proofs"]), set(v3.DIRS))
        for key, proof in self.bundle["proofs"].items():
            with self.subTest(key=key):
                self.assertTrue(v3.verify(proof, self.genome, key))
