"""AIC-040 local synthetic tests, not independent factual evaluations."""
import json
from contextlib import redirect_stdout
from io import StringIO
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import ai_core
from knowledge import counter_mind, learning_core, links, triangulation
from pyramid_language import commitment


class TriangulationTests(unittest.TestCase):
    def setUp(self):
        self.core, self.graph = learning_core.Core(), links.Graph()
        self.a = links.edge("en", "A", "instance_of", "en", "B", "fixture", "one")
        self.b = links.edge("en", "B", "subclass_of", "en", "C", "fixture", "two")
        self.direct = links.edge("en", "A", "instance_of", "en", "C", "other", "three")
        self.graph.append(self.a)
        self.graph.append(self.b)

    def report(self, word=None):
        return triangulation.build(self.core, self.graph, word)

    def case(self):
        return self.report()["cases"][0]

    def test_empty(self):
        report = triangulation.build(learning_core.Core(), links.Graph())
        self.assertEqual(report["decision"], "no_local_hypotheses")
        self.assertEqual(sum(report["counts"].values()), 0)

    def test_rule_without_direct_support(self):
        row = self.case()
        self.assertEqual(row["pi"]["status"], "local_rule_derived")
        self.assertEqual(row["phi"]["status"], "no_direct_support")
        self.assertEqual(row["axis"]["status"], "hypothesis_only")

    def test_distinct_source_not_verified(self):
        self.graph.append(self.direct)
        row = self.case()
        self.assertEqual(row["pi"]["premise_groups"], 2)
        self.assertEqual(row["phi"]["status"], "distinct_declared_source")
        self.assertEqual(row["axis"]["status"], "external_evidence_review")
        self.assertFalse(row["phi"]["independence_verified"])
        self.assertFalse(row["phi"]["source_content_verified"])
        self.assertEqual(self.report()["verified_truth_count"], 0)

    def test_internal_review(self):
        self.graph.append(dict(self.direct, locator="reason/example"))
        row = self.case()
        self.assertEqual(row["axis"]["status"], "internal_review_only")
        self.assertEqual(row["phi"]["internal_review_records"], 1)

    def test_same_premise_source(self):
        self.graph.append(dict(self.direct, source="fixture"))
        row = self.case()
        self.assertEqual(row["axis"]["status"], "premise_source_only")
        self.assertEqual(row["phi"]["distinct_declared_nonpremise_sources"], 0)

    def test_duplicate_source_names_not_independence(self):
        self.graph.append(self.direct)
        self.graph.append(dict(self.direct, locator="another"))
        row = self.case()
        self.assertEqual(row["phi"]["direct_records"], 2)
        self.assertEqual(row["phi"]["distinct_declared_nonpremise_sources"], 1)
        self.assertFalse(row["phi"]["independence_verified"])

    def test_counter_overrides_support(self):
        self.graph.append(self.direct)
        self.graph.append(dict(self.direct, source="third", stance="denies"))
        row = self.case()
        self.assertEqual(row["pi"]["status"], "counterevidence_present")
        self.assertEqual(row["phi"]["status"], "distinct_declared_source")
        self.assertEqual(row["axis"]["status"], "blocked")

    def test_counter_premise(self):
        self.graph.append(dict(self.a, source="other", stance="denies"))
        self.assertEqual(self.case()["axis"]["status"], "blocked")

    def test_different_context(self):
        self.graph.append(dict(self.direct, sentence="Another scope"))
        self.graph.append(dict(self.direct, stance="denies", sentence="Another scope"))
        self.assertEqual(self.case()["axis"]["status"], "hypothesis_only")

    def test_withdrawn_evidence(self):
        self.graph.append(self.direct)
        self.graph.append(dict(self.direct, stance="withdraw"))
        self.assertEqual(self.case()["phi"]["direct_records"], 0)

    def test_withdrawn_counter(self):
        item = dict(self.direct, stance="denies")
        self.graph.append(item)
        self.graph.append(dict(item, stance="withdraw"))
        self.assertEqual(self.case()["axis"]["status"], "hypothesis_only")

    def test_word_filter(self):
        self.assertEqual(len(self.report("A")["cases"]), 1)
        self.assertEqual(len(self.report("unknown")["cases"]), 0)

    def test_counter_binding_rejected(self):
        bad = counter_mind.build(self.core, self.graph)
        bad["reasoning_sha256"] = "0"*64
        bad["report_sha256"] = commitment({k: v for k, v in bad.items() if k != "report_sha256"})
        with patch.object(counter_mind, "build", return_value=bad):
            with self.assertRaisesRegex(ValueError, "binding mismatch"):
                self.report()

    def test_stable_and_private(self):
        before = self.core.state(), self.graph.query(history=True)
        report = self.report()
        self.assertEqual(report, self.report())
        self.assertEqual(before, (self.core.state(), self.graph.query(history=True)))
        self.assertNotIn("fixture", json.dumps(report))
        for flag in ("executed", "activated", "promoted"):
            self.assertFalse(report[flag])
        digest = report.pop("report_sha256")
        self.assertEqual(digest, commitment(report))

    def test_read_only_and_pins(self):
        with tempfile.TemporaryDirectory() as work:
            path = Path(work) / "learning-core" / "lessons.sqlite"
            network = path.with_name("links.sqlite")
            links.load(network, self.a)
            graph = links.load(network, self.b)
            before = network.read_bytes()
            report = triangulation.run(path, expected=self.core.head, expected_links=graph.head)
            self.assertEqual(report["counts"]["hypothesis_only"], 1)
            self.assertEqual(before, network.read_bytes())
            self.assertFalse(path.exists())
            for kwargs in ({"expected": "bad"}, {"expected_links": "bad"}):
                with self.assertRaises(ValueError):
                    triangulation.run(path, **kwargs)

    def test_cli_demo_isolated(self):
        with tempfile.TemporaryDirectory() as work:
            output = StringIO()
            with patch("sys.argv", ["ai_core.py", "--home", work, "truth", "--demo"]), redirect_stdout(output):
                ai_core.main()
            report = json.loads(output.getvalue())
            self.assertEqual(report, triangulation.demo())
            self.assertEqual(report["counts"], {
                "blocked": 1, "hypothesis_only": 1, "internal_review_only": 0,
                "premise_source_only": 0, "external_evidence_review": 1})
            self.assertEqual(report["verified_truth_count"], 0)
            self.assertEqual(list(Path(work).iterdir()), [])
