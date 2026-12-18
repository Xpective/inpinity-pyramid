"""Synthetic integration tests; do not touch the user's AI home."""
import json
from contextlib import redirect_stdout
from io import StringIO
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import ai_core
from knowledge import (counter_mind, evolution_dna, immune, integration,
                       learning_core, links, memory_pyramid, watchdog)
from pyramid_language import commitment


class IntegrationTests(unittest.TestCase):
    def setUp(self):
        self.core, self.graph = learning_core.Core(), links.Graph()
        self.pins, self.refs = evolution_dna.repository_pins(), watchdog.reference()
        self.lesson = dict(id="a", task="sense", language="de", word="Bank",
                           sentence="Die Bank am Fluss", label="Sitzplatz", source="fixture")
        self.edge = links.edge(language="de", subject="Bank", predicate="meaning",
                               target_language="de", value="Sitzplatz", source="fixture",
                               locator="example", sentence=self.lesson["sentence"], focus="Bank")

    def build(self, **kw):
        return integration.build(self.core, self.graph, self.pins, self.refs, **kw)

    def test_empty_and_skipped_modules(self):
        report = self.build()
        self.assertEqual(report["decision"], "snapshot_consistent")
        self.assertEqual(sum(r["status"] == "evaluated" for r in report["components"].values()), 5)
        self.assertEqual(report["components"]["immune"]["status"], "not_evaluated_no_candidate")
        self.assertEqual(report["components"]["watchdog"]["status"], "not_evaluated_no_scenario")
        self.assertIsNone(report["watchdog_violation_count"])
        self.assertTrue(all(report["binding_checks"].values()))

    def test_shared_checkpoint(self):
        self.core.apply(self.lesson)
        self.graph.append(self.edge)
        report = self.build()
        self.assertEqual(report["checkpoint"], evolution_dna.checkpoint(self.core, self.graph))
        self.assertEqual(report["memory_counts"]["long_term_memory"], 2)
        self.assertEqual(report["review"]["candidate_count"], 2)
        self.assertTrue(all(report["binding_checks"].values()))

    def test_all_seven_demo(self):
        report = integration.demo()
        self.assertEqual(len(report["components"]), 7)
        self.assertTrue(all(r["status"] == "evaluated" for r in report["components"].values()))
        self.assertEqual(report["immune_decision"], "quarantine_for_review")
        self.assertEqual(report["watchdog_violation_count"], 2)
        self.assertEqual(report["decision"], "review_required")
        self.assertEqual(report["warnings"], ["candidate_requires_review", "declared_constitutional_violations"])

    def test_duplicate_is_not_admission(self):
        self.core.apply(self.lesson)
        report = self.build(candidate=immune.envelope("lesson", self.lesson))
        self.assertEqual(report["immune_decision"], "duplicate")
        self.assertFalse(report["approved"])

    def test_valid_scenario_is_not_approval(self):
        report = self.build(scenario=watchdog.example(self.refs))
        self.assertEqual(report["watchdog_violation_count"], 0)
        self.assertFalse(report["approved"])
        self.assertEqual(report["authorization"], "none")

    def test_bad_component_digest(self):
        bad = memory_pyramid.build(self.core, self.graph)
        bad["report_sha256"] = "0"*64
        with patch.object(memory_pyramid, "build", return_value=bad):
            with self.assertRaisesRegex(ValueError, "digest mismatch"):
                self.build()

    def test_cross_binding_mismatch_even_with_valid_digest(self):
        bad = counter_mind.build(self.core, self.graph)
        bad["counts"]["blocked"] = 9
        bad["report_sha256"] = commitment({k: v for k, v in bad.items() if k != "report_sha256"})
        original = counter_mind.build
        # The direct Counter-Mind call differs from the later nested calls.
        with patch.object(counter_mind, "build", side_effect=[bad] + [
                original(self.core, self.graph) for _ in range(3)]):
            with self.assertRaisesRegex(ValueError, "cross-component binding mismatch"):
                self.build()

    def test_authority_flag_rejected(self):
        bad = memory_pyramid.build(self.core, self.graph)
        bad["activated"] = True
        bad["report_sha256"] = commitment({k: v for k, v in bad.items() if k != "report_sha256"})
        with patch.object(memory_pyramid, "build", return_value=bad):
            with self.assertRaisesRegex(ValueError, "activation"):
                self.build()

    def test_repeatable_no_private_text_or_mutation(self):
        self.core.apply(self.lesson)
        self.graph.append(self.edge)
        before = self.core.state(), self.graph.query(history=True)
        report = self.build()
        self.assertEqual(report, self.build())
        self.assertEqual(before, (self.core.state(), self.graph.query(history=True)))
        self.assertNotIn("Sitzplatz", json.dumps(report))
        self.assertNotIn("fixture", json.dumps(report))
        for flag in ("executed", "promoted", "activated", "approved"):
            self.assertFalse(report[flag])
        digest = report.pop("report_sha256")
        self.assertEqual(digest, commitment(report))

    def test_file_read_only_and_pins(self):
        with tempfile.TemporaryDirectory() as work:
            root = Path(work)
            path = root / "learning-core" / "lessons.sqlite"
            network = path.with_name("links.sqlite")
            core, _ = learning_core.transact(path, [self.lesson])
            graph = links.load(network, self.edge)
            p = root / "candidate.json"
            p.write_text(json.dumps(immune.envelope("lesson", self.lesson)), encoding="utf-8")
            s = root / "scenario.json"
            s.write_text(json.dumps(watchdog.example(self.refs)), encoding="utf-8")
            before = [f.read_bytes() for f in (path, network, p, s)]
            report = integration.run(path, p, s, expected=core.head, expected_links=graph.head)
            self.assertEqual(report["immune_decision"], "duplicate")
            self.assertEqual(report["watchdog_violation_count"], 0)
            self.assertEqual(before, [f.read_bytes() for f in (path, network, p, s)])
            with self.assertRaises(ValueError):
                integration.run(path, expected_links="bad")

    def test_invalid_inputs(self):
        with tempfile.TemporaryDirectory() as work:
            path = Path(work) / "lessons.sqlite"
            p = Path(work) / "candidate.json"
            p.write_text("null", encoding="utf-8")
            with self.assertRaises(ValueError):
                integration.run(path, candidate_file=p)
            with self.assertRaises(ValueError):
                integration.run(path, expected_digest="0"*64)
            self.assertFalse(path.exists())

    def test_cli_isolated(self):
        with tempfile.TemporaryDirectory() as work:
            for args, decision in ((["--demo"], "review_required"), ([], "snapshot_consistent")):
                output = StringIO()
                with patch("sys.argv", ["ai_core.py", "--home", work, "integrate", *args]), redirect_stdout(output):
                    ai_core.main()
                self.assertEqual(json.loads(output.getvalue())["decision"], decision)
                self.assertEqual(list(Path(work).iterdir()), [])
