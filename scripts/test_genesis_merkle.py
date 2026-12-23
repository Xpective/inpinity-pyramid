import unittest
import json
from copy import deepcopy
from pathlib import Path

from scripts.genesis_merkle import (compute_genesis_root, load_genesis_artifacts,
                                    decode_manifest, GenesisValidationError)


class GenesisMerkleReferenceTests(unittest.TestCase):
    def test_manifest_canonical_types_and_duplicate_keys(self):
        path = Path(__file__).resolve().parent.parent / "artifacts/genesis/manifest.json"
        raw = path.read_bytes()
        manifest = decode_manifest(raw)
        self.assertEqual(manifest, json.loads(raw))
        for key, value in (("schema_version", True), ("N", 1000000.0),
                           ("genesis_complete_rows", 1000.0), ("genesis_slot_count", 1000000.0),
                           ("pi_dec_size_gz", False)):
            changed = dict(manifest, **{key: value})
            with self.subTest(key=key), self.assertRaises(GenesisValidationError):
                decode_manifest(json.dumps(changed).encode())
        for field in ("genesis_slot", "row2"):
            changed = deepcopy(manifest)
            if field == "genesis_slot":
                changed[field]["n"] = True
            else:
                changed[field]["pi"][0] = True
            with self.subTest(field=field), self.assertRaises(GenesisValidationError):
                decode_manifest(json.dumps(changed).encode())
        for bad in (b'{"schema_version":1,"schema_version":1}', b'{"a":{"b":1,"b":1}}',
                    b'{"x":NaN}', b" "*65537):
            with self.assertRaises(GenesisValidationError):
                decode_manifest(bad)

    def test_python_production_root_matches_independent_go_regression_vector(self):
        genesis = Path(__file__).resolve().parent.parent / "artifacts" / "genesis"
        artifacts = load_genesis_artifacts(genesis)
        root = compute_genesis_root(artifacts).hex()

        self.assertEqual(
            root,
            "ffc2240bf069cfccb2304abdce61b30cce1a432f08771d5f19aba6667eb9d356",
        )


if __name__ == "__main__":
    unittest.main()
