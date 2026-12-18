"""AIC-037 synthetic regression tests."""
import json
from contextlib import redirect_stdout
from io import StringIO
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import ai_core
from knowledge import dream, learning_core, links, memory_pyramid, curiosity
from pyramid_language import commitment


class DreamTests(unittest.TestCase):
    def setUp(self):
        self.core, self.graph = learning_core.Core(), links.Graph()
        self.lesson = dict(id="a", task="sense", language="de", word="Bank",
                           sentence="Die Bank am Fluss", label="Sitzplatz", source="fixture")
        self.edge = links.edge(language="de", subject="Bank", predicate="meaning",
                               target_language="de", value="Sitzplatz", source="fixture",
                               locator="example", sentence=self.lesson["sentence"], focus="Bank")

    def build(self, **kw):
        return dream.build(self.core, self.graph, **kw)

    def test_empty(self):
        report = self.build()
        self.assertEqual(report["decision"], "no_local_reflection")
        self.assertEqual(report["history"]["transition_counts"], {})

    def test_label_revision(self):
        self.core.apply(self.lesson)
        self.core.apply(dict(self.lesson, id="b", label="other"))
        history = self.build()["history"]
        self.assertEqual(history["transition_counts"], {"lesson_label_revision": 1})
        row = history["lesson_findings"][0]
        self.assertEqual((row["before_version"], row["after_version"]), (1, 2))
        self.assertTrue(row["after_active"])
        self.assertTrue(row["requires_human_review"])

    def test_reaffirmation(self):
        self.core.apply(self.lesson)
        self.core.apply(dict(self.lesson, id="b"))
        row = self.build()["history"]["lesson_findings"][0]
        self.assertEqual(row["kind"], "lesson_reaffirmation")
        self.assertFalse(row["requires_human_review"])

    def test_different_sources_not_revision(self):
        self.core.apply(self.lesson)
        self.core.apply(dict(self.lesson, id="b", source="other", label="other"))
        report = self.build()
        self.assertEqual(report["history"]["lesson_transition_count"], 0)
        self.assertEqual(report["review"]["tasks"][0]["kind"], "lesson_conflict")

    def test_different_context_not_revision(self):
        self.core.apply(self.lesson)
        self.core.apply(dict(self.lesson, id="b", sentence="Die Bank vergibt Kredit", label="other"))
        self.assertEqual(self.build()["history"]["lesson_transition_count"], 0)

    def test_link_reversal_and_withdrawal(self):
        self.graph.append(self.edge)
        self.graph.append(dict(self.edge, stance="denies"))
        self.graph.append(dict(self.edge, stance="withdraw"))
        report = self.build()
        rows = report["history"]["link_findings"]
        self.assertEqual([r["kind"] for r in rows], ["link_stance_revision", "link_withdrawal"])
        self.assertTrue(all(not r["after_active"] for r in rows))
        self.assertEqual(report["memory_counts"]["long_term_memory"], 0)
        self.assertEqual(report["review"]["candidate_count"], 0)

    def test_link_reinstatement(self):
        self.graph.append(self.edge)
        self.graph.append(dict(self.edge, stance="withdraw"))
        self.graph.append(self.edge)
        row = self.build()["history"]["link_findings"][-1]
        self.assertEqual(row["kind"], "link_reinstatement")
        self.assertTrue(row["after_active"])

    def test_metadata_revision(self):
        self.graph.append(self.edge)
        self.graph.append(dict(self.edge, dna="a"*64))
        self.assertEqual(self.build()["history"]["link_findings"][0]["kind"], "link_metadata_revision")

    def test_distinct_locator_not_revision(self):
        self.graph.append(self.edge)
        self.graph.append(dict(self.edge, locator="other"))
        self.assertEqual(self.build()["history"]["link_transition_count"], 0)

    def test_bounded_history_and_review(self):
        self.core.apply(self.lesson)
        for i in range(3):
            self.core.apply(dict(self.lesson, id=str(i), label=str(i)))
        report = self.build(limit=1, minutes=0)
        h = report["history"]
        self.assertEqual(h["lesson_transition_count"], 3)
        self.assertEqual(h["omitted_lesson_findings"], 2)
        self.assertEqual(h["lesson_findings"][0]["after_version"], 4)
        self.assertEqual(report["review"]["tasks"], [])

    def test_existing_reports_bound(self):
        self.graph.append(self.edge)
        report = self.build()
        self.assertEqual(report["memory_sha256"], memory_pyramid.build(self.core, self.graph)["report_sha256"])
        queue = curiosity.build(self.core, self.graph)
        self.assertEqual(report["curiosity_sha256"], queue["report_sha256"])
        self.assertEqual(report["review"]["tasks"], queue["tasks"])

    def test_stable_and_private(self):
        self.core.apply(self.lesson)
        self.graph.append(self.edge)
        before = self.core.state(), self.graph.query(history=True)
        report = self.build()
        self.assertEqual(report, self.build())
        self.assertEqual(before, (self.core.state(), self.graph.query(history=True)))
        self.assertNotIn("Sitzplatz", json.dumps(report))
        self.assertNotIn("fixture", json.dumps(report))
        self.assertFalse(report["activated"])
        self.assertFalse(report["executed"])
        self.assertFalse(report["promoted"])
        digest = report.pop("report_sha256")
        self.assertEqual(digest, commitment(report))

    def test_read_only_and_pins(self):
        with tempfile.TemporaryDirectory() as work:
            path = Path(work) / "learning-core" / "lessons.sqlite"
            network = path.with_name("links.sqlite")
            core, _ = learning_core.transact(path, [self.lesson])
            graph = links.load(network, self.edge)
            before = path.read_bytes(), network.read_bytes()
            dream.run(path, expected=core.head, expected_links=graph.head)
            self.assertEqual(before, (path.read_bytes(), network.read_bytes()))
            for kwargs in ({"expected": "bad"}, {"expected_links": "bad"}, {"limit": 0}):
                with self.assertRaises(ValueError):
                    dream.run(path, **kwargs)

    def test_cli_demo_isolated(self):
        with tempfile.TemporaryDirectory() as work:
            output = StringIO()
            with patch("sys.argv", ["ai_core.py", "--home", work, "dream", "--demo"]), redirect_stdout(output):
                ai_core.main()
            report = json.loads(output.getvalue())
            self.assertEqual(report["history"]["transition_counts"], {
                "lesson_label_revision": 1, "link_stance_revision": 1, "link_withdrawal": 1})
            self.assertEqual(report, dream.demo())
            self.assertEqual(list(Path(work).iterdir()), [])
