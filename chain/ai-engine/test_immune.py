import json
from pathlib import Path
import tempfile
import unittest
from contextlib import redirect_stdout
from io import StringIO
from unittest.mock import patch

import ai_core
from knowledge import immune, learning_core, links
from pyramid_language import commitment


class ImmuneTests(unittest.TestCase):
    def setUp(self):
        self.core, self.graph = learning_core.Core(), links.Graph()
        self.lesson = dict(id="a", task="sense", language="de", word="Bank",
                           sentence="Die Bank am Fluss", label="Sitzplatz", source="fixture")
        self.edge = links.edge("de", "Bank", "meaning", "de", "Sitzplatz",
                               "fixture", "page/1")

    def check(self, kind, payload, expected=None):
        return immune.assess(self.core, self.graph, immune.envelope(kind, payload), expected)

    def test_unverified_new_lesson(self):
        report = self.check("lesson", self.lesson)
        self.assertEqual(report["decision"], "quarantine_for_review")
        self.assertIn("source_unverified", report["flags"])
        self.assertIn("no_external_digest_pin", report["flags"])
        self.assertFalse(report["admitted"])

    def test_pin_not_authentication(self):
        candidate = immune.envelope("lesson", self.lesson)
        report = immune.assess(self.core, self.graph, candidate, candidate["sha256"])
        self.assertEqual(report["flags"], ["source_unverified"])
        self.assertFalse(report["activated"])
        self.assertEqual(self.check("lesson", self.lesson, "0"*64)["decision"], "reject")

    def test_tampering(self):
        candidate = immune.envelope("lesson", self.lesson)
        candidate["payload"] = dict(self.lesson, label="other")
        self.assertEqual(immune.assess(self.core, self.graph, candidate)["flags"], ["digest_mismatch"])

    def test_invalid_payload(self):
        for item in (dict(self.lesson, task="unknown"), dict(self.lesson, label="x"*129),
                     dict(self.lesson, extra=True), dict(self.lesson, word="missing")):
            self.assertEqual(self.check("lesson", item)["decision"], "reject")
        self.assertEqual(immune.assess(self.core, self.graph, {})["flags"], ["invalid_envelope"])

    def test_lesson_replay_and_collision(self):
        self.core.apply(self.lesson)
        self.assertEqual(self.check("lesson", self.lesson)["decision"], "duplicate")
        self.assertIn("lesson_id_collision", self.check("lesson", dict(self.lesson, label="other"))["flags"])

    def test_lesson_conflict_and_revision(self):
        self.core.apply(self.lesson)
        different = dict(self.lesson, id="b", label="other")
        self.assertIn("same_source_revision", self.check("lesson", different)["flags"])
        report = self.check("lesson", dict(different, source="other"))
        self.assertIn("prospective_conflict", report["flags"])
        self.assertEqual(report["related_count"], 1)

    def test_link_conflict(self):
        self.graph.append(self.edge)
        report = self.check("link", dict(self.edge, source="other", stance="denies"))
        self.assertIn("prospective_conflict", report["flags"])
        self.assertEqual(report["decision"], "quarantine_for_review")

    def test_link_replay_revision(self):
        self.graph.append(self.edge)
        self.assertEqual(self.check("link", self.edge)["decision"], "duplicate")
        report = self.check("link", dict(self.edge, stance="denies"))
        self.assertIn("same_source_revision", report["flags"])
        self.assertNotIn("prospective_conflict", report["flags"])

    def test_withdrawal(self):
        withdrawal = dict(self.edge, stance="withdraw")
        self.assertEqual(self.check("link", withdrawal)["decision"], "reject")
        self.graph.append(self.edge)
        self.assertIn("withdrawal_review", self.check("link", withdrawal)["flags"])

    def test_forged_numeric_value(self):
        edge = links.edge("de", "Wort", "script_form", "he", "אב", "fixture", "page/2")
        edge["calculation"]["total"] += 1
        self.assertEqual(self.check("link", edge)["flags"], ["invalid_payload"])

    def test_read_only_and_digest(self):
        self.core.apply(self.lesson)
        self.graph.append(self.edge)
        before = self.core.state(), self.graph.query(history=True)
        report = self.check("link", dict(self.edge, source="new"))
        self.assertEqual(report, self.check("link", dict(self.edge, source="new")))
        self.assertEqual(before, (self.core.state(), self.graph.query(history=True)))
        self.assertNotIn("Sitzplatz", json.dumps(report))
        self.assertNotIn("fixture", json.dumps(report))
        value = report.pop("report_sha256")
        self.assertEqual(value, commitment(report))

    def test_bounded_input(self):
        with tempfile.TemporaryDirectory() as work:
            path = Path(work) / "candidate.json"
            for raw in (b'{"kind":1,"kind":2}', b'{"a":NaN}', b'x'*(immune.MAX_BYTES+1)):
                path.write_bytes(raw)
                with self.assertRaises(ValueError):
                    immune.read_candidate(path)

    def test_file_read_only_and_heads(self):
        with tempfile.TemporaryDirectory() as work:
            root = Path(work)
            path = root / "learning-core" / "lessons.sqlite"
            network = path.with_name("links.sqlite")
            core, _ = learning_core.transact(path, [self.lesson])
            graph = links.load(network, self.edge)
            candidate = root / "candidate.json"
            candidate.write_text(json.dumps(immune.envelope("lesson", self.lesson)), encoding="utf-8")
            before = path.read_bytes(), network.read_bytes()
            self.assertEqual(immune.run(path, candidate, core.head, graph.head)["decision"], "duplicate")
            self.assertEqual(before, (path.read_bytes(), network.read_bytes()))
            with self.assertRaises(ValueError):
                immune.run(path, candidate, expected_links="bad")

    def test_cli_demo_isolated(self):
        with tempfile.TemporaryDirectory() as work:
            output = StringIO()
            with patch("sys.argv", ["ai_core.py", "--home", work, "immune", "--demo"]), redirect_stdout(output):
                ai_core.main()
            report = json.loads(output.getvalue())
            self.assertIn("prospective_conflict", report["flags"])
            self.assertFalse(report["admitted"])
            self.assertEqual(list(Path(work).iterdir()), [])
