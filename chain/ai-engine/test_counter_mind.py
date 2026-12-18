import json
from contextlib import redirect_stdout
from io import StringIO
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import ai_core
from knowledge import counter_mind, learning_core, links
from pyramid_language import commitment


class CounterMindTests(unittest.TestCase):
    def setUp(self):
        self.core, self.graph = learning_core.Core(), links.Graph()
        self.a = links.edge("en", "A", "instance_of", "en", "B", "fixture", "one")
        self.b = links.edge("en", "B", "subclass_of", "en", "C", "fixture", "two")
        self.direct = links.edge("en", "A", "instance_of", "en", "C", "other", "three")
        self.graph.append(self.a)
        self.graph.append(self.b)

    def report(self):
        return counter_mind.build(self.core, self.graph)

    def case(self):
        return self.report()["cases"][0]

    def test_empty(self):
        report = counter_mind.build(learning_core.Core(), links.Graph())
        self.assertEqual(report["decision"], "no_local_hypotheses")
        self.assertEqual(report["counts"], {"blocked": 0, "needs_review": 0})

    def test_unconfirmed(self):
        row = self.case()
        self.assertEqual(row["decision"], "needs_review")
        self.assertIn("no_direct_support", row["flags"])
        self.assertIn("single_declared_source_dependency", row["flags"])
        self.assertIn("unscoped_class_context", row["flags"])
        self.assertEqual(row["critical_declared_source_count"], 1)

    def test_direct_is_not_truth(self):
        self.graph.append(self.direct)
        row = self.case()
        self.assertEqual(row["original_status"], "recorded")
        self.assertEqual(row["premise_groups"], 2)
        self.assertEqual(row["critical_declared_source_count"], 1)
        self.assertIn("single_declared_direct_source", row["flags"])
        self.assertFalse(self.report()["promoted"])

    def test_counter_conclusion(self):
        self.graph.append(dict(self.direct, stance="denies"))
        self.assertEqual(self.case()["decision"], "blocked")
        self.assertEqual(self.case()["counter_count"], 1)

    def test_counter_premise(self):
        self.graph.append(dict(self.a, source="other", stance="denies"))
        self.assertEqual(self.case()["decision"], "blocked")

    def test_withdrawn_counter(self):
        item = dict(self.direct, stance="denies")
        self.graph.append(item)
        self.graph.append(dict(item, stance="withdraw"))
        self.assertEqual(self.case()["decision"], "needs_review")
        self.assertEqual(self.case()["counter_count"], 0)

    def test_other_scope_not_counter(self):
        self.graph.append(dict(self.direct, stance="denies", sentence="Other context"))
        self.assertEqual(self.case()["decision"], "needs_review")

    def test_multiple_declared_sources(self):
        self.graph.append(dict(self.a, source="other"))
        self.graph.append(dict(self.b, source="other"))
        row = self.case()
        self.assertEqual(row["critical_declared_source_count"], 0)
        self.assertIn("source_independence_unverified", row["flags"])

    def test_internal_review(self):
        self.graph.append(dict(self.direct, locator="reason/example"))
        self.assertIn("internal_review_not_external_evidence", self.case()["flags"])

    def test_focus_lesson_and_dna(self):
        sentence = "Anna Meier ist Autorin."
        self.core.apply(dict(id="a", source="lesson-source", task="sense", language="de",
                             word="Anna", sentence=sentence, label="name"))
        graph = links.Graph()
        graph.append(links.edge("de", "Anna Meier", "ist", "de", "Autorin.", "fixture",
                                "example", sentence=sentence, focus="Anna", dna="a"*64))
        row = counter_mind.build(self.core, graph)["cases"][0]
        self.assertIn("word_dna_not_reverified", row["flags"])
        self.assertEqual(row["critical_declared_source_count"], 2)

    def test_reproducibility_and_privacy(self):
        before = self.core.state(), self.graph.query(history=True)
        report = self.report()
        self.assertEqual(report, self.report())
        self.assertEqual(before, (self.core.state(), self.graph.query(history=True)))
        self.assertNotIn("fixture", json.dumps(report))
        self.assertFalse(report["activated"])
        digest = report.pop("report_sha256")
        self.assertEqual(digest, commitment(report))

    def test_cli_and_read_only(self):
        with tempfile.TemporaryDirectory() as work:
            path = Path(work) / "learning-core" / "lessons.sqlite"
            network = path.with_name("links.sqlite")
            links.load(network, self.a)
            graph = links.load(network, self.b)
            before = network.read_bytes()
            report = counter_mind.run(path, expected_links=graph.head)
            self.assertEqual(report["counts"]["needs_review"], 1)
            self.assertEqual(before, network.read_bytes())
            self.assertFalse(path.exists())
            with self.assertRaises(ValueError):
                counter_mind.run(path, expected_links="bad")
            output = StringIO()
            with patch("sys.argv", ["ai_core.py", "--home", work, "counter", "--demo"]), redirect_stdout(output):
                ai_core.main()
            demo = json.loads(output.getvalue())
            self.assertEqual(demo["counts"], {"blocked": 1, "needs_review": 0})
            self.assertEqual(len(demo["cases"]), 1)
            self.assertEqual(demo["cases"][0]["counter_count"], 1)
            self.assertIn("explicit_counterevidence", demo["cases"][0]["flags"])
            self.assertFalse(demo["activated"])
            self.assertFalse(demo["promoted"])
            self.assertEqual(demo, counter_mind.demo())
            self.assertEqual(before, network.read_bytes())
