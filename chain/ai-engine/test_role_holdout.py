import json
import subprocess
import sys
import unittest
from types import SimpleNamespace

import test_role_review as fixtures
from ai_core import DATA
from knowledge import role_holdout as rh
from pyramid_language import commitment


class HoldoutTests(unittest.TestCase):
    def setUp(self):
        self.f = fixtures.AnswerTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()
        self.engine = self.f.engine
        self.db = self.f.f.f.db
        self.packet = dict(schema=1, kind="holdout-questions", author="fixture", exam_id="test",
                           questions=[dict(id="a", task="sense", language="de", word="Maus",
                                           sentence="Der Hund benutzt eine Maus.")])
        self.args = SimpleNamespace(questions=self.engine.home / "questions.json",
                                    expected=self.engine.core.head, predictions=None,
                                    prediction_sha256=None, answers=None, demo=False)
        self.pin()

    def pin(self):
        self.args.questions.write_text(json.dumps(self.packet))
        self.args.question_sha256 = commitment(self.packet)
        self.key = dict(schema=1, kind="holdout-answer-key", nonce="1"*64,
                        question_sha256=self.args.question_sha256,
                        answers={"a": self.engine.core.events["3"]["label"]})
        self.args.answer_sha256 = commitment(self.key)

    def report(self):
        return rh.run(self.engine.path, self.db, self.args)

    def freeze(self):
        result = self.report()
        self.args.predictions = self.engine.home / "predictions.json"
        self.args.predictions.write_text(json.dumps(result))
        self.args.prediction_sha256 = result["report_sha256"]
        self.args.answers = self.engine.home / "answers.json"
        self.args.answers.write_text(json.dumps(self.key))

    def test_paired(self):
        before = self.engine.path.read_bytes()
        self.freeze()
        grade = self.report()
        self.assertEqual(grade["counts"]["v12"]["correct_answer"], 1)
        self.assertEqual(grade["counts"]["v13"]["missed_answer"], 1)
        self.assertEqual(grade["correct_withheld"], 1)
        self.assertFalse(grade["independent_exam"])
        self.assertEqual(before, self.engine.path.read_bytes())

    def test_abstention(self):
        self.key["answers"]["a"] = None
        self.args.answer_sha256 = commitment(self.key)
        self.freeze()
        grade = self.report()
        self.assertEqual(grade["counts"]["v13"]["correct_abstention"], 1)
        self.assertEqual(grade["errors_avoided"], 1)

    def test_review(self):
        self.f.ask(["2", "fixture", "ja"], text=self.packet["questions"][0]["sentence"])
        with self.assertRaisesRegex(ValueError, "local review"):
            self.report()

    def test_overlap(self):
        for text in ["Der Fuchs jagt die Maus!", "Die Katze jagt eine Maus.", rh.DEMO[0]]:
            self.packet["questions"][0]["sentence"] = text
            self.pin()
            with self.assertRaisesRegex(ValueError, "overlaps"):
                self.report()

    def test_language(self):
        self.packet["questions"][0]["language"] = "en"
        self.pin()
        with self.assertRaises(ValueError):
            self.report()

    def test_modified_predictions(self):
        self.freeze()
        self.args.predictions.write_text("{}")
        with self.assertRaisesRegex(ValueError, "differ"):
            self.report()

    def test_changed_review(self):
        self.freeze()
        self.f.ask(["2", "fixture", "ja"])
        with self.assertRaisesRegex(ValueError, "replayed prediction"):
            self.report()

    def test_key(self):
        self.freeze()
        self.args.answers.write_text("{}")
        with self.assertRaisesRegex(ValueError, "answer key"):
            self.report()

    def test_nonce(self):
        del self.key["nonce"]
        self.args.answer_sha256 = commitment(self.key)
        self.freeze()
        with self.assertRaisesRegex(ValueError, "nonce"):
            self.report()

    def test_partial(self):
        self.args.answers = self.engine.home / "not-read"
        with self.assertRaisesRegex(ValueError, "grading requires"):
            self.report()

    def test_no_pin(self):
        self.args.expected = None
        with self.assertRaises(ValueError):
            self.report()

    def test_demo(self):
        cmd = [sys.executable, "-B", str(DATA.parent / "ai_core.py"), "--home",
               str(self.engine.home), "role-holdout", "--demo"]
        result = json.loads(subprocess.check_output(cmd))
        self.assertEqual(result["mode"], "development_demo")
        self.assertEqual(len(result["rows"]), 8)
        self.assertNotIn("counts", result)
        self.args.demo = True
        with self.assertRaises(ValueError):
            self.report()
