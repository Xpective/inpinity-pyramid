from pathlib import Path
import tempfile
import unittest

import knowledge_health as health
from knowledge import coordinated_genome as coordinated, continuity as c
from test_active_coordinated_genome import fixture_args


class KnowledgeHealthTests(unittest.TestCase):
    def test_real_coordinated_replay_and_privacy(self):
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp);package=root/"package"
            result=coordinated.capture(**fixture_args(root),destination=package)
            cp,mp=result["capture_sha256"],result["manifest_sha256"]
            body=health.inspect_coordinated(package,cp,mp)
            self.assertEqual(body["source_mode"],"coordinated")
            self.assertFalse(body["encrypted_archive_authenticated"])
            self.assertTrue(body["selected_components_replayed"])
            self.assertTrue(all(body[k] is False for k in health.FLAGS))
            self.assertEqual(body["components"]["dictionary"]["accepted"],"150")
            self.assertEqual(body["components"]["lessons"]["version"],"1")
            self.assertEqual(body["components"]["models"]["reports"],"1")
            self.assertIsNone(body["components"]["visual"]["browser_examples"])
            raw=c.canonical(body)
            for secret in (cp,mp,str(root),"fixture-de","die Bank steht am Fluss"):
                self.assertNotIn(secret.encode(),raw)
            output=root/"health.json"
            receipt=health.publish(output,body)
            self.assertEqual(output.read_bytes(),raw)
            self.assertEqual(receipt["health_sha256"],c.pin(health.SCHEMA,body))
            self.assertEqual(output.stat().st_mode&0o077,0)
            with self.assertRaises(FileExistsError):health.publish(output,body)
            with self.assertRaises(ValueError):health.inspect_coordinated(package,"0"*64,mp)

    def test_count_profile(self):
        for invalid in (-1,True,"1",2**63):
            with self.assertRaises(ValueError):health.count(invalid)
        self.assertEqual(health.count(2**63-1),str(2**63-1))
        with self.assertRaises(ValueError):health.project({},"encrypted")


if __name__=="__main__":unittest.main()
