import unittest
from pathlib import Path

from scripts.export_identity import build_identity


class ExportIdentityTests(unittest.TestCase):
    def test_production_identity_is_reproducible_and_explicitly_draft(self):
        genesis = Path(__file__).resolve().parent.parent / "artifacts" / "genesis"
        first = build_identity("inpinity-test-1", "draft-merkle-v1", genesis)
        second = build_identity("inpinity-test-1", "draft-merkle-v1", genesis)
        self.assertEqual(first, second)
        self.assertEqual(first["complete_rows"], 1000)
        self.assertEqual(first["slot_count"], 1_000_000)
        self.assertEqual(first["pi_digits_length"], 999_999)
        self.assertEqual(first["phi_digits_length"], 999_999)
        self.assertEqual(first["merkle_status"], "DRAFT_NOT_FROZEN")
        self.assertEqual(first["authenticity"], "UNSIGNED; compare fingerprint with an independently trusted publication")


if __name__ == "__main__":
    unittest.main()
