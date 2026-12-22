import base64
import unittest

import genesis_guard as guard


class GenesisGuardTest(unittest.TestCase):
    def setUp(self):
        self.artifacts = guard.reference.GenesisArtifacts(
            {"genesis_slot_count": 3, "genesis_complete_rows": 2}, b"141", b"618")
        self.root = "3b0de0e9d4329457a107a9d7a53dfc6bf4898961604a9fc9a6aaf1e2b46755b1"

    def test_padding_and_path(self):
        result = guard.vectors(self.artifacts, [(1, 1), (2, 2)], self.root)
        self.assertEqual(result[0]["pi"], 3)
        self.assertEqual(result[1]["phi"], 1)
        self.assertEqual(result[1]["siblings"][0], guard.reference.PADDING_HASH.hex())
        self.assertEqual(len(result[0]["siblings"]), 2)

    def test_wrong_root_and_coordinate(self):
        for coords, root in (([(1, 1)], "0" * 64), ([(2, 3)], self.root),
                             ([(1, 1), (1, 1)], self.root), ([], self.root)):
            with self.subTest(coords=coords), self.assertRaises(ValueError):
                guard.vectors(self.artifacts, coords, root)

    def test_live_metadata(self):
        expected = guard.expected_identity(self.artifacts, self.root)
        response = {k: str(v) if type(v) is int else base64.b64encode(
            bytes.fromhex(v)).decode() for k, v in expected.items()}
        guard.compare_live(expected, response)
        for key in expected:
            changed = dict(response)
            changed[key] = "0" if type(expected[key]) is int else "AAAA"
            with self.subTest(key=key), self.assertRaises(ValueError):
                guard.compare_live(expected, changed)


    def test_freeze_candidate_corpus(self):
        import copy
        import json
        import merkle_freeze_candidate as freeze
        raw = freeze.CORPUS.read_bytes()
        self.assertFalse(freeze.validate_corpus(raw, freeze.PIN)["format_frozen"])
        doc = json.loads(raw)
        for field, value in (("count", True), ("count", 999999), ("capacity", 1000000),
                             ("leaf_encoding_version", 2), ("status", "FROZEN"), ("root", "0"*64)):
            changed = copy.deepcopy(doc)
            changed["descriptor"][field] = value
            with self.assertRaises(ValueError):
                freeze.validate_corpus(json.dumps(changed).encode(), freeze.PIN)
        for field in ("leaves", "internal"):
            changed = copy.deepcopy(doc)
            changed[field][0]["preimage"] = "00"
            with self.assertRaises(ValueError):
                freeze.validate_corpus(json.dumps(changed).encode(), freeze.PIN)
        with self.assertRaises(ValueError):
            freeze.validate_corpus(raw, "0"*64)
        with self.assertRaises(ValueError):
            guard.reference.slot_leaf_hash(2**63+1, 1, 0, 0)


if __name__ == "__main__":
    unittest.main()
