import copy
import unittest
from pathlib import Path

from scripts.build_provenance import build_trail, verify_trail


class ProvenanceTests(unittest.TestCase):
    def setUp(self):
        self.genesis = Path(__file__).resolve().parent.parent / "artifacts" / "genesis"
        self.original = build_trail(self.genesis)

    def test_committed_genesis_trail_is_valid_and_deterministic(self):
        first = build_trail(self.genesis)
        second = build_trail(self.genesis)
        self.assertEqual(first, second)
        self.assertTrue(verify_trail(first))
        self.assertFalse(first["pic_fingerprint_included"])
        self.assertEqual(first["status"], "OFFCHAIN_UNSIGNED")

    def test_tampering_and_link_reordering_are_detected(self):
        changed = copy.deepcopy(self.original)
        changed["steps"][1]["payload"]["bytes"] += 1
        self.assertFalse(verify_trail(changed))

        reordered = copy.deepcopy(self.original)
        reordered["steps"][0], reordered["steps"][1] = reordered["steps"][1], reordered["steps"][0]
        self.assertFalse(verify_trail(reordered))

    def test_outer_genesis_root_must_match_terminal_root_step(self):
        changed = copy.deepcopy(self.original)
        changed["genesis_slot_root"] = "0" * 64
        self.assertFalse(verify_trail(changed))

    def test_unsigned_and_pic_exclusion_metadata_are_enforced(self):
        signed_claim = copy.deepcopy(self.original)
        signed_claim["status"] = "SIGNED"
        self.assertFalse(verify_trail(signed_claim))

        circular_claim = copy.deepcopy(self.original)
        circular_claim["pic_fingerprint_included"] = True
        self.assertFalse(verify_trail(circular_claim))

    def test_fixed_step_sequence_and_exact_envelope_are_enforced(self):
        extra_step = copy.deepcopy(self.original)
        extra_step["steps"].append(copy.deepcopy(extra_step["steps"][-1]))
        self.assertFalse(verify_trail(extra_step))

        extra_field = copy.deepcopy(self.original)
        extra_field["unexpected"] = "not part of v1"
        self.assertFalse(verify_trail(extra_field))

    def test_malformed_structures_fail_closed(self):
        self.assertFalse(verify_trail(None))
        self.assertFalse(verify_trail([]))

        malformed_step = copy.deepcopy(self.original)
        malformed_step["steps"][2] = None
        self.assertFalse(verify_trail(malformed_step))

        malformed_payload = copy.deepcopy(self.original)
        malformed_payload["steps"][0]["payload"]["bytes"] = True
        self.assertFalse(verify_trail(malformed_payload))


if __name__ == "__main__":
    unittest.main()
