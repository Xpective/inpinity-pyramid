from pathlib import Path
import tempfile
import tomllib
import unittest
from state_sync_drill import update

class StateSyncConfigTest(unittest.TestCase):
    def test_scoped_config(self):
        with tempfile.TemporaryDirectory() as tmp:
            p=Path(tmp)/"config.toml"
            p.write_text('[api]\nenable = false\n[statesync]\nenable = false\ntrust_height = 0\n[other]\nenable = false\n')
            update(p,"statesync",{"enable":"true","trust_height":"20"})
            d=tomllib.loads(p.read_text())
            self.assertTrue(d["statesync"]["enable"])
            self.assertEqual(d["statesync"]["trust_height"],20)
            self.assertFalse(d["api"]["enable"])
            self.assertFalse(d["other"]["enable"])
            original=p.read_text()
            with self.assertRaises(ValueError):update(p,"statesync",{"missing":"true"})
            self.assertEqual(p.read_text(),original)
