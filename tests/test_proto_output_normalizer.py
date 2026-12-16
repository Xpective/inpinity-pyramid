import importlib.util
import tempfile
import unittest
from pathlib import Path

SCRIPT = Path(__file__).resolve().parents[1] / "scripts" / "normalize_proto_outputs.py"
SPEC = importlib.util.spec_from_file_location("normalize_proto_outputs", SCRIPT)
NORMALIZER = importlib.util.module_from_spec(SPEC)
assert SPEC.loader is not None
SPEC.loader.exec_module(NORMALIZER)


class NormalizeProtoOutputsTests(unittest.TestCase):
    def make_tree(self, root: Path) -> None:
        for rel in ("chain/chain/v1", "chain/chain/module/v1"):
            (root / rel).mkdir(parents=True, exist_ok=True)
        for name in ("genesis.pb.go", "params.pb.go", "query.pb.go", "tx.pb.go"):
            (root / "chain/chain/v1" / name).write_text(name, encoding="utf-8")
        (root / "chain/chain/module/v1/module.pb.go").write_text(
            "module.pb.go", encoding="utf-8"
        )
        (root / "chain/chain/v1/query.pb.gw.go").write_text(
            "query.pb.gw.go", encoding="utf-8"
        )

    def test_moves_generated_files_to_canonical_package(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self.make_tree(root)
            NORMALIZER.normalize(root)
            canonical = root / "x/chain/types"
            self.assertTrue((canonical / "genesis.pb.go").is_file())
            self.assertTrue((canonical / "module.pb.go").is_file())
            self.assertTrue((canonical / "query.pb.gw.go").is_file())
            self.assertFalse((root / "chain").exists())

    def test_conflict_preserves_source_trees(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self.make_tree(root)
            canonical = root / "x/chain/types"
            canonical.mkdir(parents=True)
            (canonical / "genesis.pb.go").write_text("different", encoding="utf-8")
            with self.assertRaises(SystemExit):
                NORMALIZER.normalize(root)
            self.assertTrue((root / "chain/chain/v1/genesis.pb.go").is_file())

    def test_unexpected_file_prevents_cleanup(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self.make_tree(root)
            (root / "chain/chain/v1/notes.txt").write_text("keep", encoding="utf-8")
            with self.assertRaises(SystemExit):
                NORMALIZER.normalize(root)
            self.assertTrue((root / "chain/chain/v1/notes.txt").is_file())


if __name__ == "__main__":
    unittest.main()
