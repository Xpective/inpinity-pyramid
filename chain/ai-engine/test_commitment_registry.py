import json
import tempfile
import unittest
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from unittest.mock import patch

import knowledge_genome_v3 as cli
import knowledge_registry as tool
from knowledge import commitment_registry as reg
from knowledge import genome_v3 as v3
from learning_cycle import persist
from test_genome_v3 import fixture


class RegistryTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.home = Path(tmp.name)
        self.directory = self.home / "knowledge-registry"
        self.path = self.directory / "00000001.json"
        self.first = reg.receipt(v3.manifest(json.loads(cli.SNAPSHOT.read_text())))
        data = fixture()
        self.pins = {k: persist(self.home / v3.DIRS[k], obj) for k, obj in data.items()}
        self.report = cli.run(self.home, self.pins)
        self.second = reg.check_snapshot(self.home, self.pins)

    def test_reference(self):
        report = reg.publish(self.directory, [self.first], register=True)
        self.assertFalse(report["matched_existing"])
        self.assertEqual(report["receipt_sha256"],
                         "03abff8ff54bda9d3e83c7499055d87f50577f9aa27830c719de77d43c00e6ad")
        vector = Path(__file__).resolve().parents[1] / "cmd/knowledgeverify/testdata/00000001.json"
        self.assertEqual(vector.read_bytes(), self.path.read_bytes())

    def test_read_only(self):
        with self.assertRaises(ValueError):
            reg.publish(self.directory, [self.first])
        self.assertFalse(self.directory.exists())

    def test_concurrent_replay(self):
        with ThreadPoolExecutor(4) as pool:
            reports = list(pool.map(lambda _: reg.publish(self.directory, [self.first], register=True), range(4)))
        self.assertEqual(sum(r["matched_existing"] for r in reports), 3)
        self.assertTrue(reg.publish(self.directory, [self.first])["matched_existing"])

    def test_link_and_rollback(self):
        both = [self.first, self.second]
        with self.assertRaises(ValueError):
            reg.publish(self.directory, both, register=True)
        first = reg.publish(self.directory, both[:1], register=True)
        reg.publish(self.directory, both, register=True)
        row = json.loads((self.directory / "00000002.json").read_text())
        self.assertEqual(row["previous_sha256"], first["receipt_sha256"])
        with self.assertRaises(ValueError):
            reg.publish(self.directory, both[:1])
        self.path.write_bytes(b"tamper")
        with self.assertRaises(ValueError):
            reg.publish(self.directory, both, register=True)
        self.assertEqual(self.path.read_bytes(), b"tamper")

    def test_duplicate(self):
        with self.assertRaises(ValueError):
            reg.publish(self.directory, [self.first, self.first], register=True)

    def test_saved_proof_drift(self):
        path = self.home / "genomes-v3/proofs" / (self.report["proofs_sha256"] + ".json")
        path.write_text("{}")
        with self.assertRaises(ValueError):
            reg.check_snapshot(self.home, self.pins)

    def test_cli_and_trust(self):
        config = self.home / "pins.json"
        config.write_text(json.dumps(self.pins))
        with patch.object(tool, "SNAPSHOT", config):
            with self.assertRaises(ValueError):
                tool.run(self.home, True)
            self.assertFalse(self.path.exists())
            with patch.object(tool, "TRUSTED_GENOME", self.second["genome_sha256"]):
                self.assertFalse(tool.run(self.home, True)["matched_existing"])
                self.assertTrue(tool.run(self.home)["matched_existing"])
                (self.home / "historical-revisions" / (self.pins["graph"]+".json")).write_text("{}")
                with self.assertRaises(ValueError):
                    tool.run(self.home)
