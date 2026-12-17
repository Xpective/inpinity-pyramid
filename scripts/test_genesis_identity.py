import hashlib
import unittest

from scripts.genesis_identity import IdentityError, canonical_bytes, fingerprint


def vector():
    return {
        "identity_version": 1,
        "genesis_schema_version": 1,
        "chain_id": "inpinity-1",
        "merkle_spec_id": "draft-merkle-v1",
        "genesis_slot_root": bytes(range(32)).hex(),
        "complete_rows": 1000,
        "slot_count": 1_000_000,
        "pi_digits_length": 999_999,
        "pi_digits_sha256": hashlib.sha256(b"pi-test-digits").hexdigest(),
        "phi_digits_length": 999_999,
        "phi_digits_sha256": hashlib.sha256(b"phi-test-digits").hexdigest(),
        "manifest_sha256": hashlib.sha256(b'{"schema_version":1}\n').hexdigest(),
    }


class GenesisIdentityTests(unittest.TestCase):
    def test_v1_cross_language_vector(self):
        encoded = canonical_bytes(vector())
        self.assertEqual(len(encoded), 228)
        self.assertEqual(
            fingerprint(vector()),
            "47f9eb74b7f882eaab401ab9a91e02f5f1316479768dab5e4afdadc3e3a43592",
        )

    def test_every_identity_input_is_bound(self):
        original = vector()
        expected = fingerprint(original)
        fields = (
            ("chain_id", "inpinity-test-1"),
            ("merkle_spec_id", "draft-merkle-v2"),
            ("genesis_slot_root", (bytes([1]) + bytes(range(1, 32))).hex()),
            ("pi_digits_sha256", hashlib.sha256(b"other-pi").hexdigest()),
            ("phi_digits_sha256", hashlib.sha256(b"other-phi").hexdigest()),
            ("manifest_sha256", hashlib.sha256(b"other-manifest").hexdigest()),
        )
        for field, value in fields:
            changed = dict(original)
            changed[field] = value
            self.assertNotEqual(expected, fingerprint(changed), field)

    def test_rejects_invalid_geometry_and_lengths(self):
        for field, value in (("slot_count", 999_999), ("pi_digits_length", 999_998)):
            changed = dict(vector())
            changed[field] = value
            with self.subTest(field=field):
                with self.assertRaises(IdentityError):
                    canonical_bytes(changed)

    def test_rejects_noncanonical_digest(self):
        changed = dict(vector())
        changed["manifest_sha256"] = "AB" * 32
        with self.assertRaises(IdentityError):
            canonical_bytes(changed)

    def test_rejects_boolean_integer_fields(self):
        for field in ("identity_version", "genesis_schema_version", "complete_rows",
                      "slot_count", "pi_digits_length", "phi_digits_length"):
            changed = dict(vector())
            changed[field] = True
            with self.subTest(field=field):
                with self.assertRaises(IdentityError):
                    canonical_bytes(changed)


if __name__ == "__main__":
    unittest.main()
