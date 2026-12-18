"""Synthetic AIC-039 regression tests; never read the real AI home."""
import json
from pathlib import Path
import sqlite3
import tempfile
import unittest

import ai_core
from knowledge import learning_core, links, memory_pyramid
from pyramid_language import commitment


class MemoryPyramidTests(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.home = Path(folder.name)
        self.path = self.home / "learning-core" / "lessons.sqlite"
        self.network = self.path.with_name("links.sqlite")
        self.lesson = dict(id="a", task="sense", language="de", word="Bank",
                           sentence="Die Bank am Fluss", label="Sitzplatz", source="fixture")
        self.edge = links.edge("de", "Bank", "meaning", "de", "Sitzplatz",
                               "fixture", "page/1")

    def test_empty_is_read_only(self):
        report = memory_pyramid.run(self.path)
        self.assertEqual(list(self.home.iterdir()), [])
        self.assertEqual(set(report["layers"]), {
            "raw_sources", "experiences", "long_term_memory", "insights", "dna"})
        self.assertTrue(all(x["count"] == 0 for x in report["layers"].values()))

    def test_explicit_lesson_is_not_truth(self):
        learning_core.transact(self.path, [self.lesson])
        report = memory_pyramid.run(self.path)
        self.assertEqual(report["layers"]["long_term_memory"]["lesson_status"]["explicit_uncontested"], 1)
        self.assertEqual(report["layers"]["insights"]["count"], 0)
        self.assertEqual(report["layers"]["dna"]["count"], 0)
        self.assertFalse(report["activated"])

    def test_supersession_preserves_history(self):
        learning_core.transact(self.path, [self.lesson, dict(self.lesson, id="b", label="new")])
        layers = memory_pyramid.run(self.path)["layers"]
        self.assertEqual(layers["experiences"]["count"], 2)
        self.assertEqual(layers["long_term_memory"]["count"], 1)
        self.assertEqual(layers["long_term_memory"]["lesson_status"]["superseded"], 1)

    def test_conflicting_lessons_not_promoted(self):
        learning_core.transact(self.path, [self.lesson, dict(self.lesson, id="b", source="other", label="new")])
        layers = memory_pyramid.run(self.path)["layers"]
        self.assertEqual(layers["long_term_memory"]["lesson_status"]["contested"], 2)
        self.assertEqual(layers["long_term_memory"]["lesson_context_conflicts"], 1)
        self.assertEqual(layers["insights"]["count"], 0)

    def test_link_conflict_and_withdrawal(self):
        links.load(self.network, self.edge)
        negative = dict(self.edge, source="other", stance="denies")
        links.load(self.network, negative)
        before = memory_pyramid.run(self.path)["layers"]["long_term_memory"]
        self.assertEqual(before["link_status"]["contested"], 2)
        self.assertEqual(before["link_claim_conflicts"], 1)
        links.load(self.network, dict(negative, stance="withdraw"))
        after = memory_pyramid.run(self.path)["layers"]["long_term_memory"]
        self.assertEqual(after["link_status"]["assertion"], 1)
        self.assertEqual(after["link_status"]["withdrawal"], 1)
        self.assertEqual(after["link_status"]["superseded"], 1)
        self.assertEqual(after["count"], 1)

    def test_counterevidence_is_not_support(self):
        links.load(self.network, dict(self.edge, stance="denies"))
        layer = memory_pyramid.run(self.path)["layers"]["long_term_memory"]
        self.assertEqual(layer["link_status"]["counterevidence"], 1)
        self.assertEqual(layer["link_status"]["assertion"], 0)

    def test_stable_report_no_private_text_or_writes(self):
        learning_core.transact(self.path, [self.lesson])
        links.load(self.network, self.edge)
        before = (self.path.read_bytes(), self.network.read_bytes())
        report = memory_pyramid.run(self.path)
        self.assertEqual(report, memory_pyramid.run(self.path))
        self.assertEqual(before, (self.path.read_bytes(), self.network.read_bytes()))
        digest = report.pop("report_sha256")
        self.assertEqual(digest, commitment(report))
        encoded = json.dumps(report)
        for text in ("Sitzplatz", "fixture", "page/1", "Die Bank"):
            self.assertNotIn(text, encoded)

    def test_expected_heads(self):
        core, _ = learning_core.transact(self.path, [self.lesson])
        graph = links.load(self.network, self.edge)
        self.assertEqual(memory_pyramid.run(self.path, core.head, graph.head)["link_head"], graph.head)
        for expected, expected_links in (("bad", graph.head), (core.head, "bad")):
            with self.assertRaises(ValueError):
                memory_pyramid.run(self.path, expected, expected_links)

    def test_corrupted_ledger_rejected(self):
        learning_core.transact(self.path, [self.lesson])
        with sqlite3.connect(self.path) as db:
            db.execute("UPDATE lessons SET head = 'invalid'")
        with self.assertRaises(ValueError):
            memory_pyramid.run(self.path)

    def test_cli(self):
        from contextlib import redirect_stdout
        from io import StringIO
        from unittest.mock import patch
        output = StringIO()
        with patch("sys.argv", ["ai_core.py", "--home", str(self.home), "memory"]), redirect_stdout(output):
            ai_core.main()
        self.assertEqual(json.loads(output.getvalue())["kind"], "inpinity-memory-pyramid")
        self.assertEqual(list(self.home.iterdir()), [])
