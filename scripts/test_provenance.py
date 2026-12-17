import copy
import unittest
from pathlib import Path

from scripts.build_provenance import build_trail, verify_trail


class ProvenanceTests(unittest.TestCase):
    def test_committed_genesis_trail_is_valid_and_deterministic(self):
        genesis = Path(__file__).resolve().parent.parent / "artifacts" / "genesis"
        first = build_trail(genesis)
        second = build_trail(genesis)
        self.assertEqual(first, second)
        self.assertTrue(verify_trail(first))
        self.assertFalse(first["pic_fingerprint_included"])

    def test_tampering_and_link_reordering_are_detected(self):
        genesis = Path(__file__).resolve().parent.parent / "artifacts" / "genesis"
        original = build_trail(genesis)

        changed = copy.deepcopy(original)
        changed["steps"][1]["payload"]["bytes"] += 1
        self.assertFalse(verify_trail(changed))

        reordered = copy.deepcopy(original)
        reordered["steps"][0], reordered["steps"][1] = reordered["steps"][1], reordered["steps"][0]
        self.assertFalse(verify_trail(reordered))


if __name__ == "__main__":
    unittest.main()
