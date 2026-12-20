import copy
from pathlib import Path
import tempfile
import unittest

import node_restore as drill
import test_block_evidence as fixtures


class RestoreTest(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.image = Path(temp.name) / "image"
        self.target = Path(temp.name) / "target"
        self.image.mkdir()
        (self.image / "config.json").write_bytes(b"{}")
        (self.image / "data").mkdir()
        self.state = self.image / "data/state"
        self.state.write_bytes(b"fixture")
        self.expected = drill.inventory(self.image)

    def test_roundtrip_and_existing_destination(self):
        drill.restore(self.image, self.target, self.expected)
        self.assertEqual(self.expected, drill.inventory(self.target))
        with self.assertRaises(FileExistsError):
            drill.restore(self.image, self.target, self.expected)

    def test_changed_missing_extra(self):
        for value in (b"drift", None, b"fixture"):
            if value is None:
                self.state.unlink()
            else:
                self.state.write_bytes(value)
            if value == b"fixture":
                (self.image / "extra").touch()
            with self.assertRaisesRegex(ValueError, "image differs"):
                drill.restore(self.image, self.target, self.expected)
            self.assertFalse(self.target.exists())

    def test_symlink(self):
        (self.image / "alias").symlink_to(self.state)
        with self.assertRaisesRegex(ValueError, "symlink"):
            drill.inventory(self.image)

    def test_isolated_config(self):
        (self.image / "config").mkdir()
        path = self.image / "config/config.toml"
        path.write_text('pex = true\npersistent_peers = "peer"\nseeds = "seed"\ntimeout_commit = "5s"\n')
        drill.configure(self.image)
        self.assertEqual(path.read_text(),
                         'pex = false\npersistent_peers = ""\nseeds = ""\ntimeout_commit = "150ms"\n')
        path.write_text(path.read_text() + 'pex = true\n')
        with self.assertRaisesRegex(ValueError, "ambiguous"):
            drill.configure(self.image)

    def test_history(self):
        node = fixtures.EvidenceTest()
        node.setUp()
        self.addCleanup(node.doCleanups)
        with self.assertRaisesRegex(ValueError, "Chain/height"):
            drill.history(node.rpc, "other", 101)
        before = drill.history(node.rpc, fixtures.e.NETWORK, 101)
        after = drill.history(node.rpc, fixtures.e.NETWORK, 111)
        drill.compare(before, after)
        with self.assertRaisesRegex(ValueError, "Insufficient"):
            drill.compare(before, after[:-1])
        for idx, key in ((0, "block_hash"), (99, "prior_app_hash"), (100, "previous_block_hash")):
            changed = copy.deepcopy(after)
            changed[idx][key] = "a" * 64
            with self.assertRaises(ValueError):
                drill.compare(before, changed)
