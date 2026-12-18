from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

from knowledge import links, research
from pyramid_language import commitment


class ResearchTests(unittest.TestCase):
    def setUp(self):
        self.item = links.edge("de", "Jesus", "script_form", "grc", "Ἰησοῦς", "example", "one")
        self.graph = links.Graph()
        self.graph.append(self.item)

    def test_palindrome_and_leading_zero(self):
        origins, excluded = research.prepare(self.graph)
        self.assertEqual(set(origins), {"888", "10820070400200", "00200407002801"})
        self.assertEqual([x["reverse"] for x in origins["888"]], [False, True])
        self.assertEqual(excluded, [])

    def test_conflict_and_withdraw(self):
        other = dict(self.item, source="other", stance="denies")
        self.graph.append(other)
        self.assertEqual(research.prepare(self.graph), ({}, [1, 2]))
        self.graph.append(dict(other, stance="withdraw"))
        self.assertIn("888", research.prepare(self.graph)[0])

    def test_no_targets(self):
        self.graph.append(dict(self.item, stance="withdraw"))
        with self.assertRaises(ValueError):
            research.build(self.graph)

    def test_shared_term(self):
        self.graph.append(dict(self.item, source="second"))
        self.assertEqual(len(research.prepare(self.graph, "Ἰησοῦς")[0]["888"]), 4)
        self.assertFalse(research.prepare(self.graph, "other")[0])

    def test_counts_and_controls(self):
        report = research.build(self.graph, trials=29)
        summary = research.summary(report)
        self.assertEqual(summary["tests"], 36)
        self.assertEqual(summary["zero_hits"], 27)
        self.assertEqual(summary["hits"]["888"]["left"], {"pi": 1, "phi": 3, "hybrid": 10})
        for row in report["results"]:
            self.assertEqual(row["adjusted_numerator"], min(30, 36*(1+row["controls_at_least_observed"])))
            if row["hits"] == 0:
                self.assertEqual(row["controls_at_least_observed"], 29)
        self.assertEqual(commitment(report), commitment(research.build(self.graph, trials=29)))

    def test_too_long(self):
        graph = links.Graph()
        graph.append(links.edge("grc", "term", "script_form", "grc", "Ω"*21, "me", "example"))
        report = research.build(graph, trials=1)
        self.assertEqual(research.summary(report)["no_window"], 24)

    def test_drift(self):
        with patch.object(research, "load_genesis", return_value=("1"*900, "2"*900)):
            with self.assertRaises(ValueError):
                research.build(self.graph, trials=1)

    def test_replay_and_tamper(self):
        with tempfile.TemporaryDirectory() as work:
            path = Path(work) / "links.sqlite"
            links.load(path, self.item)
            saved = path.read_bytes()
            report = research.build(self.graph, trials=1)
            with patch.object(research, "build", return_value=report):
                self.assertFalse(research.run(path, None, self.graph.head)["matched_existing"])
                self.assertTrue(research.run(path, None, self.graph.head)["matched_existing"])
                artifact = next((path.parent / "research-v5").glob("*.json"))
                artifact.write_text("{}", encoding="utf-8")
                with self.assertRaises(ValueError):
                    research.run(path, None, self.graph.head)
            self.assertEqual(path.read_bytes(), saved)
