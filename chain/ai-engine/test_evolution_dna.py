"""Synthetic AIC-043 checkpoint and lineage tests."""
import copy
import json
from contextlib import redirect_stdout
from io import StringIO
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import ai_core
from knowledge import dream, evolution_dna as dna, learning_core, links
from pyramid_language import commitment


class EvolutionDNATests(unittest.TestCase):
    def setUp(self):
        self.core, self.graph = learning_core.Core(), links.Graph()
        self.pins = dna.repository_pins()
        self.lesson = dict(id="a", task="sense", language="de", word="Bank",
                           sentence="Die Bank am Fluss", label="Sitzplatz", source="fixture")
        self.edge = links.edge(language="de", subject="Bank", predicate="meaning",
                               target_language="de", value="Sitzplatz", source="fixture",
                               locator="example")

    def build(self, parent=None, expected=None):
        return dna.build(self.core, self.graph, self.pins, parent, expected)

    def advance(self):
        self.core.apply(self.lesson)
        self.graph.append(self.edge)

    def resign(self, parent):
        parent["report_sha256"] = commitment({k: v for k, v in parent.items()
                                               if k != "report_sha256"})
        return parent

    def test_initial_checkpoint(self):
        report = self.build()
        self.assertEqual(report["generation"], 1)
        self.assertIsNone(report["parent_sha256"])
        self.assertIsNone(report["added_events_since_parent"])
        self.assertEqual(report["checkpoint"], dna.checkpoint(self.core, self.graph))
        self.assertEqual(report["competence_attestation"], "not_performed")
        self.assertFalse(report["activated"])

    def test_pinned_genome_reference(self):
        ref = self.build()["genome_reference"]
        self.assertEqual(ref["v3_merkle"]["count"], 26)
        self.assertEqual(ref["v3_merkle"]["root"],
                         "71ac1532e06ff204882e9b7658d17109f098414ee6f9ece7633160b6fe2039e8")
        self.assertEqual(ref["v2_sha256"], self.pins["genome.v2"])
        self.assertIn("not_reverified", ref["status"])

    def test_append_only_generation(self):
        first = self.build()
        self.advance()
        second = self.build(first, first["report_sha256"])
        self.assertEqual(second["generation"], 2)
        self.assertEqual(second["added_events_since_parent"], {"lesson": 1, "link": 1})
        self.assertEqual(second["parent_sha256"], first["report_sha256"])
        self.core.apply(dict(self.lesson, id="b", label="other"))
        third = self.build(second, second["report_sha256"])
        self.assertEqual(third["generation"], 3)
        self.assertEqual(third["added_events_since_parent"], {"lesson": 1, "link": 0})

    def test_no_new_generation_without_changes(self):
        first = self.build()
        with self.assertRaisesRegex(ValueError, "no new ledger events"):
            self.build(first, first["report_sha256"])

    def test_parent_requires_external_pin(self):
        first = self.build()
        self.advance()
        for parent, expected in ((first, None), (None, first["report_sha256"]),
                                 (first, "wrong"), (first, "0"*64)):
            with self.assertRaises(ValueError):
                self.build(parent, expected)

    def test_tampered_parent(self):
        first = self.build()
        self.advance()
        first["generation"] = 2
        with self.assertRaisesRegex(ValueError, "digest mismatch"):
            self.build(first, first["report_sha256"])

    def test_truncated_ledger(self):
        self.advance()
        first = self.build()
        self.core = learning_core.Core()
        with self.assertRaisesRegex(ValueError, "truncated"):
            self.build(first, first["report_sha256"])

    def test_replaced_lesson_prefix(self):
        self.advance()
        first = self.build()
        self.core = learning_core.Core()
        self.core.apply(dict(self.lesson, label="other"))
        self.core.apply(dict(self.lesson, id="b"))
        with self.assertRaisesRegex(ValueError, "prefix mismatch"):
            self.build(first, first["report_sha256"])

    def test_replaced_link_prefix(self):
        self.advance()
        first = self.build()
        self.graph = links.Graph()
        self.graph.append(dict(self.edge, source="other"))
        self.graph.append(self.edge)
        with self.assertRaisesRegex(ValueError, "prefix mismatch"):
            self.build(first, first["report_sha256"])

    def test_incompatible_parent(self):
        first = self.build()
        self.advance()
        for changes in ({"schema": 2}, {"generation": True}, {"activated": True},
                        {"policy_sha256": "0"*64}, {"genome_reference": {}},
                        {"parent_sha256": "0"*64}):
            bad = self.resign(dict(first, **changes))
            with self.assertRaisesRegex(ValueError, "incompatible"):
                self.build(bad, bad["report_sha256"])

    def test_invalid_checkpoint_even_with_digest(self):
        first = self.build()
        self.advance()
        for key, value in (("version", True), ("version", -1), ("root", "wrong")):
            bad = copy.deepcopy(first)
            bad["checkpoint"]["lesson"][key] = value
            self.resign(bad)
            with self.assertRaises(ValueError):
                self.build(bad, bad["report_sha256"])

    def test_reflection_binding(self):
        self.advance()
        report = self.build()
        reflection = dream.build(self.core, self.graph)
        self.assertEqual(report["reflection_sha256"], reflection["report_sha256"])
        self.assertEqual(report["memory_sha256"], reflection["memory_sha256"])
        self.assertEqual(report["curiosity_sha256"], reflection["curiosity_sha256"])

    def test_stable_and_private(self):
        self.advance()
        before = self.core.state(), self.graph.query(history=True)
        report = self.build()
        self.assertEqual(report, self.build())
        self.assertEqual(before, (self.core.state(), self.graph.query(history=True)))
        self.assertNotIn("Sitzplatz", json.dumps(report))
        self.assertNotIn("fixture", json.dumps(report))
        self.assertFalse(report["promoted"])
        self.assertFalse(report["executed"])
        digest = report.pop("report_sha256")
        self.assertEqual(digest, commitment(report))

    def test_file_parent_and_read_only(self):
        with tempfile.TemporaryDirectory() as work:
            root = Path(work)
            path = root / "learning-core" / "lessons.sqlite"
            network = path.with_name("links.sqlite")
            first = dna.run(path)
            self.assertFalse(path.exists())
            parent = root / "parent.json"
            parent.write_text(json.dumps(first), encoding="utf-8")
            core, _ = learning_core.transact(path, [self.lesson])
            graph = links.load(network, self.edge)
            before = path.read_bytes(), network.read_bytes(), parent.read_bytes()
            report = dna.run(path, parent, first["report_sha256"], core.head, graph.head)
            self.assertEqual(report["generation"], 2)
            self.assertEqual(before, (path.read_bytes(), network.read_bytes(), parent.read_bytes()))
            with self.assertRaises(ValueError):
                dna.run(path, parent)
            with self.assertRaises(ValueError):
                dna.run(path, expected_links="bad")

    def test_cli_demo_isolated(self):
        with tempfile.TemporaryDirectory() as work:
            output = StringIO()
            with patch("sys.argv", ["ai_core.py", "--home", work, "evolution", "--demo"]), redirect_stdout(output):
                ai_core.main()
            report = json.loads(output.getvalue())
            self.assertEqual(report, dna.demo())
            self.assertEqual(report["generation"], 2)
            self.assertEqual(report["added_events_since_parent"], {"lesson": 1, "link": 1})
            self.assertEqual(list(Path(work).iterdir()), [])

    def test_cli_personal_empty(self):
        with tempfile.TemporaryDirectory() as work:
            output = StringIO()
            with patch("sys.argv", ["ai_core.py", "--home", work, "evolution"]), redirect_stdout(output):
                ai_core.main()
            self.assertEqual(json.loads(output.getvalue())["decision"], "initial_checkpoint")
            self.assertEqual(list(Path(work).iterdir()), [])
