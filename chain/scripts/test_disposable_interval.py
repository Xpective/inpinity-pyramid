from pathlib import Path
import tempfile
import tomllib
import unittest

from node_restore import configure


class DisposableIntervalTests(unittest.TestCase):
    def test_explicit_interval_allowlist(self):
        with tempfile.TemporaryDirectory() as tmp:
            home=Path(tmp);(home/"config").mkdir()
            path=home/"config/config.toml"
            template='[consensus]\ntimeout_commit = "5s"\n[rpc]\npprof_laddr = "localhost:6060"\n[p2p]\npex = true\npersistent_peers = "peer"\nseeds = "seed"\n'
            for interval in ("150ms","400ms","1s"):
                path.write_text(template)
                configure(home,commit_interval=interval)
                data=tomllib.loads(path.read_text())
                self.assertEqual(data["consensus"]["timeout_commit"],interval)
                self.assertEqual(data["rpc"]["pprof_laddr"],"")
                self.assertFalse(data["p2p"]["pex"])
            original=path.read_bytes()
            for interval in ("0s","2s","1000ms","invalid"):
                with self.assertRaises(ValueError):configure(home,commit_interval=interval)
                self.assertEqual(path.read_bytes(),original)


if __name__=="__main__":unittest.main()
