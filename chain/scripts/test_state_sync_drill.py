from pathlib import Path
import tempfile
import tomllib
import unittest
from state_sync_drill import update,snapshot_heights,wait_common_snapshot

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

    def test_common_retained_snapshot_readiness(self):
        with tempfile.TemporaryDirectory() as tmp:
            homes=[Path(tmp)/name for name in ("provider","witness")]
            def chunk(home,height,data=b"chunk"):
                path=home/"data/snapshots"/str(height)/"1"/"0"
                path.parent.mkdir(parents=True,exist_ok=True)
                path.write_bytes(data)
            chunk(homes[0],10);chunk(homes[0],20);chunk(homes[0],30)
            chunk(homes[1],20);chunk(homes[1],30,b"")
            chunk(homes[1],40)
            self.assertEqual(snapshot_heights(homes[0],42),{20,30})
            self.assertEqual(snapshot_heights(homes[1],42),{20})
            def rpc(_):
                return {"sync_info":{"latest_block_height":"42"}}
            self.assertEqual(wait_common_snapshot([(home,rpc) for home in homes]),20)
            (homes[1]/"data/snapshots/20/1/0").unlink()
            with self.assertRaisesRegex(ValueError,"No common retained"):
                wait_common_snapshot([(home,rpc) for home in homes],timeout=.01)
