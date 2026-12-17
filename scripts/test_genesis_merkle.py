import unittest
from pathlib import Path

from scripts.genesis_merkle import compute_genesis_root, load_genesis_artifacts


class GenesisMerkleReferenceTests(unittest.TestCase):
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
