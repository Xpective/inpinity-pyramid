import json
from pathlib import Path
import tempfile
import unittest

import ai_core
from knowledge import improvement as lab, links, study
from knowledge.learning_core import Core, transact, validate


class ImprovementTests(unittest.TestCase):
    def setUp(self):
        self.data = ai_core.DATA
        self.split = json.loads(
            (self.data / "improvement_v7.json").read_text(encoding="utf-8"))
        self.lessons = self.split.pop("lessons")
        self.core = Core()
        for item in self.lessons:
            self.core.apply(item)

    def report(self):
        return lab.build(self.core, self.split, "synthetic")

    def test_no_test_gain(self):
        before = self.core.state()
        report = self.report()
        self.assertEqual(report["blockers"], ["no_test_gain"])
        self.assertEqual(report["decision"], "reject_candidate")
        self.assertEqual(report["review_ids"], ["d1"])
        self.assertEqual(self.report(), report)
        self.assertEqual(self.core.state(), before)

    def test_positive_without_promotion(self):
        self.split["test"][0]["sentence"] = "The river bank near town"
        report = self.report()
        self.assertEqual(report["decision"], "propose_for_review")
        self.assertFalse(report["activated"])

    def test_lost_correct(self):
        self.split["test"][0]["sentence"] = "The river bank near town"
        intent = self.lessons[4]
        self.core.apply(dict(intent, id="g", sentence="Schnell alle Zeilen in diesem Text markieren", label="markieren"))
        self.core.apply(dict(intent, id="h", sentence="Speichern", label="speichern"))
        self.split["retention"].append(dict(intent, id="r4", sentence="Schnell markieren speichern", label="markieren"))
        report = self.report()
        self.assertEqual(report["checks"]["retention"]["lost"], ["r4"])
        self.assertEqual(report["blockers"], ["retention_regression"])
        self.assertEqual(report["decision"], "reject_candidate")
        diff = lab.compare({"a": "correct", "b": "wrong", "c": "wrong"},
                           {"a": "abstained", "b": "correct", "c": "correct"})
        self.assertFalse(diff["safe"])
        self.assertEqual(diff["lost"], ["a"])

    def test_new_errors(self):
        self.assertEqual(lab.compare({"a": "abstained"}, {"a": "wrong"})["new_errors"], ["a"])

    def test_no_leakage(self):
        self.split["test"][0]["sentence"] = "THE RIVER BANK COLLAPSED!"
        with self.assertRaises(ValueError):
            self.report()

    def test_duplicate_split(self):
        self.split["retention"].append(dict(self.split["development"][0], id="extra"))
        with self.assertRaises(ValueError):
            self.report()

    def test_test_does_not_select(self):
        old = self.report()["selected"]
        self.split["test"][0]["label"] = "changed"
        self.assertEqual(self.report()["selected"], old)

    def test_conflicts(self):
        self.core.apply(dict(self.lessons[0], id="new", source="other", label="other"))
        for policy in lab.ALTERNATIVES:
            self.assertIsNone(lab.predict(self.core, validate(self.lessons[0]), policy))

    def test_empty(self):
        self.assertEqual(lab.build(Core(), self.split, "personal")["decision"], "keep_baseline")

    def test_single(self):
        m = Core()
        m.apply(self.lessons[0])
        self.assertEqual(lab.diagnose(m)["single_example_scopes"], 1)

    def test_persistence(self):
        with tempfile.TemporaryDirectory() as work:
            path = Path(work) / "lessons.sqlite"
            file = Path(work) / "split.json"
            file.write_text(json.dumps(self.split), encoding="utf-8")
            args = (path, self.data, False, file, self.core.head)
            transact(path, self.lessons)
            raw = path.read_bytes()
            self.assertFalse(lab.run(*args)["matched_existing"])
            self.assertTrue(lab.run(*args)["matched_existing"])
            self.assertEqual(raw, path.read_bytes())
            with self.assertRaises(ValueError):
                lab.run(path, self.data, False, file, "bad")

    def test_demo_isolated(self):
        with tempfile.TemporaryDirectory() as work:
            lab.run(Path(work) / "lessons.sqlite", self.data, True, None, None)
            self.assertEqual(list(Path(work).iterdir()), [])

    def test_internal_locator(self):
        graph = links.Graph()
        graph.append(links.edge("de", "Anna", "refers_to", "de", "Anna Meier", "test", "reason/abc"))
        question = study.plan(self.core, graph)["source_checks"][0]["question"]
        self.assertNotIn("reason/", question)
