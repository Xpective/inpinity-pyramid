"""Synthetic AIC-038 tests: no external research or personal ledger writes."""
import json
from contextlib import redirect_stdout
from io import StringIO
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import ai_core
from knowledge import curiosity, learning_core, links
from pyramid_language import commitment


class CuriosityTests(unittest.TestCase):
    def setUp(self):
        self.core, self.graph = learning_core.Core(), links.Graph()
        self.lesson = dict(id="a", task="sense", language="de", word="Bank",
                           sentence="Die Bank am Fluss", label="Sitzplatz", source="fixture")
        self.edge = links.edge(language="de", subject="Bank", predicate="meaning",
                               target_language="de", value="Sitzplatz", source="fixture",
                               locator="example", sentence=self.lesson["sentence"], focus="Bank")

    def build(self, **kw):
        return curiosity.build(self.core, self.graph, **kw)

    def test_empty(self):
        report = self.build()
        self.assertEqual(report["decision"], "no_local_tasks")
        self.assertEqual(report["tasks"], [])

    def test_missing_and_source(self):
        self.graph.append(self.edge)
        report = self.build()
        self.assertEqual([r["kind"] for r in report["tasks"]], ["missing_sense", "source_check"])

    def test_conflict_priority(self):
        self.graph.append(self.edge)
        self.graph.append(dict(self.edge, source="other", stance="denies"))
        self.core.apply(self.lesson)
        self.core.apply(dict(self.lesson, id="b", label="other", source="other"))
        tasks = self.build()["tasks"]
        self.assertEqual({r["kind"] for r in tasks}, {"lesson_conflict", "link_conflict"})
        self.assertTrue(all(r["priority"] == 100 for r in tasks))

    def test_budget_prefix(self):
        report = curiosity.demo(limit=1, minutes=60)
        self.assertEqual(len(report["tasks"]), 1)
        self.assertEqual(report["tasks"][0]["kind"], "link_conflict")
        self.assertEqual(report["deferred_count"], report["candidate_count"] - 1)
        limited = curiosity.demo(minutes=9)
        self.assertEqual(limited["decision"], "budget_limited")
        self.assertEqual(limited["tasks"], [])

    def test_budget_zero_and_validation(self):
        self.graph.append(self.edge)
        self.assertEqual(self.build(minutes=0)["decision"], "budget_limited")
        for kwargs in ({"limit": 0}, {"limit": 51}, {"minutes": -1},
                       {"minutes": 241}, {"limit": True}, {"minutes": 1.5}):
            with self.assertRaises(ValueError):
                self.build(**kwargs)

    def test_explicit_lesson_closes_gap(self):
        self.graph.append(self.edge)
        self.core.apply(self.lesson)
        self.assertNotIn("missing_sense", self.build()["counts_by_kind"])

    def test_transfer_does_not_close_gap(self):
        self.graph.append(self.edge)
        self.core.apply(dict(self.lesson, sentence="Bank am Fluss"))
        self.assertIn("missing_sense", self.build()["counts_by_kind"])

    def test_invalid_context(self):
        self.graph.append(dict(self.edge, focus="absent"))
        self.assertEqual(self.build()["tasks"][0]["kind"], "invalid_context")

    def test_dna_drift(self):
        self.graph.append(dict(self.edge, dna="a"*64))
        self.graph.append(dict(self.edge, source="other", dna="b"*64))
        self.assertEqual(self.build()["tasks"][0]["kind"], "dna_drift")

    def test_withdrawn_link(self):
        self.graph.append(self.edge)
        self.graph.append(dict(self.edge, stance="withdraw"))
        self.assertEqual(self.build()["candidate_count"], 0)

    def test_blocked_inference(self):
        for subject, predicate, value, stance in (
                ("A", "instance_of", "B", "supports"),
                ("B", "subclass_of", "C", "supports"),
                ("A", "instance_of", "C", "denies")):
            self.graph.append(links.edge(language="en", subject=subject, predicate=predicate,
                                         target_language="en", value=value, source="fixture",
                                         locator="example", stance=stance))
        task = self.build()["tasks"][0]
        self.assertEqual(task["kind"], "blocked_inference")
        self.assertIn("explicit_counterevidence", task["flags"])

    def test_stable_and_private(self):
        self.graph.append(self.edge)
        before = self.core.state(), self.graph.query(history=True)
        report = self.build()
        self.assertEqual(report, self.build())
        self.assertEqual(before, (self.core.state(), self.graph.query(history=True)))
        self.assertNotIn("Sitzplatz", json.dumps(report))
        self.assertNotIn("fixture", json.dumps(report))
        self.assertFalse(report["executed"])
        self.assertFalse(report["promoted"])
        self.assertFalse(report["activated"])
        digest = report.pop("report_sha256")
        self.assertEqual(digest, commitment(report))

    def test_file_read_only_and_heads(self):
        with tempfile.TemporaryDirectory() as work:
            path = Path(work) / "learning-core" / "lessons.sqlite"
            network = path.with_name("links.sqlite")
            core, _ = learning_core.transact(path, [self.lesson])
            graph = links.load(network, self.edge)
            before = path.read_bytes(), network.read_bytes()
            curiosity.run(path, expected=core.head, expected_links=graph.head)
            self.assertEqual(before, (path.read_bytes(), network.read_bytes()))
            with self.assertRaises(ValueError):
                curiosity.run(path, expected_links="bad")

    def test_cli_demo_isolated(self):
        with tempfile.TemporaryDirectory() as work:
            output = StringIO()
            with patch("sys.argv", ["ai_core.py", "--home", work, "curiosity", "--demo",
                                    "--limit", "2", "--minutes", "20"]), redirect_stdout(output):
                ai_core.main()
            report = json.loads(output.getvalue())
            self.assertEqual([r["kind"] for r in report["tasks"]],
                             ["link_conflict", "inference_review"])
            self.assertEqual(report["budget"]["estimated_minutes_selected"], 20)
            self.assertEqual(list(Path(work).iterdir()), [])
