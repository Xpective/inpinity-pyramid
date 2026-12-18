"""Synthetic protocol regressions; no independent skill claims."""
import copy
import json
from contextlib import redirect_stdout
from io import StringIO
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import ai_core
from knowledge import holdout, learning_core
from pyramid_language import commitment


class HoldoutTests(unittest.TestCase):
    def setUp(self):
        self.core, self.packet, self.key = holdout.fixtures()

    def predict(self):
        return holdout.predict(self.core, self.packet, commitment(self.packet),
                               commitment(self.key), self.core.head)

    def grade(self, p=None):
        p = self.predict() if p is None else p
        return holdout.grade(self.packet, commitment(self.packet), p, p["report_sha256"],
                             self.key, commitment(self.key), self.core.head)

    def test_synthetic_counts(self):
        report = self.grade()
        self.assertEqual(report["counts"], {"correct_answer": 1, "wrong_answer": 0,
                                            "missed_answer": 2, "correct_abstention": 1})
        self.assertEqual(report["total"], 4)
        self.assertFalse(report["examiner_independence_verified"])

    def test_wrong_answer_and_expected_abstention(self):
        self.key["answers"]["q1"] = None
        self.assertEqual(self.grade()["counts"]["wrong_answer"], 1)
        self.key["answers"]["q1"] = "Geldinstitut"
        self.assertEqual(self.grade()["counts"]["wrong_answer"], 1)

    def test_question_labels_not_allowed(self):
        self.packet["questions"][0]["label"] = "Sitzplatz"
        with self.assertRaisesRegex(ValueError, "answers must be separate"):
            self.predict()

    def test_question_pin(self):
        with self.assertRaisesRegex(ValueError, "questions digest mismatch"):
            holdout.predict(self.core, self.packet, "0"*64, commitment(self.key), self.core.head)

    def test_answer_pin_required(self):
        with self.assertRaisesRegex(ValueError, "answer-key digest required"):
            holdout.predict(self.core, self.packet, commitment(self.packet), None, self.core.head)

    def test_head_pin_required(self):
        for head in (None, "0"*64):
            with self.assertRaisesRegex(ValueError, "pinned lesson head"):
                holdout.predict(self.core, self.packet, commitment(self.packet), commitment(self.key), head)

    def test_training_overlap(self):
        self.packet["questions"][0]["sentence"] = "Auf der Bank sitzen wir."
        with self.assertRaisesRegex(ValueError, "overlaps lesson history"):
            self.predict()

    def test_historical_overlap(self):
        lesson = next(iter(self.core.events.values()))
        self.core.apply(dict(lesson, id="replacement", label="other"))
        self.packet["questions"][0]["id"] = lesson["id"]
        with self.assertRaisesRegex(ValueError, "overlaps lesson history"):
            self.predict()

    def test_duplicate_normalized_sentence(self):
        self.packet["questions"][1] = dict(self.packet["questions"][0], id="q2", task="pos")
        with self.assertRaisesRegex(ValueError, "duplicate question"):
            self.predict()

    def test_key_tampering(self):
        p = self.predict()
        self.key["answers"]["q1"] = "changed"
        with self.assertRaisesRegex(ValueError, "answer key digest mismatch"):
            holdout.grade(self.packet, commitment(self.packet), p, p["report_sha256"],
                          self.key, p["answer_key_sha256"], self.core.head)
        with self.assertRaisesRegex(ValueError, "incompatible prediction"):
            self.grade(p)

    def test_prediction_tampering(self):
        p = self.predict()
        p["answers"][0]["answer"] = "changed"
        with self.assertRaisesRegex(ValueError, "prediction digest mismatch"):
            self.grade(p)

    def test_key_coverage(self):
        del self.key["answers"]["q4"]
        with self.assertRaisesRegex(ValueError, "cover exactly"):
            self.grade()

    def test_prediction_coverage_even_with_new_pin(self):
        p = self.predict()
        p["answers"].reverse()
        p["report_sha256"] = commitment({k: v for k, v in p.items() if k != "report_sha256"})
        with self.assertRaisesRegex(ValueError, "coverage or order"):
            self.grade(p)

    def test_no_answer_key_access_during_prediction(self):
        with tempfile.TemporaryDirectory() as work:
            root = Path(work)
            q = root / "questions.json"
            q.write_text(json.dumps(self.packet), encoding="utf-8")
            path = root / "lessons.sqlite"
            model, _ = learning_core.transact(path, list(self.core.events.values()))
            before = path.read_bytes()
            p = holdout.run(path, q, commitment(self.packet), commitment(self.key), model.head)
            self.assertEqual(p, self.predict())
            self.assertEqual(path.read_bytes(), before)
            self.assertEqual({f.name for f in root.iterdir()}, {"lessons.sqlite", "questions.json"})

    def test_grade_does_not_read_ledger(self):
        with tempfile.TemporaryDirectory() as work:
            root = Path(work)
            q, a, pfile = [root / n for n in ("q.json", "a.json", "p.json")]
            p = self.predict()
            for f, data in ((q, self.packet), (a, self.key), (pfile, p)):
                f.write_text(json.dumps(data), encoding="utf-8")
            with patch.object(learning_core, "transact", side_effect=AssertionError("ledger accessed")):
                report = holdout.run(root / "absent.sqlite", q, commitment(self.packet),
                                     commitment(self.key), self.core.head, pfile, p["report_sha256"], a)
            self.assertEqual(report, self.grade(p))
            self.assertEqual(len(list(root.iterdir())), 3)

    def test_repeatable_no_promotion(self):
        before = self.core.state()
        report = self.grade()
        self.assertEqual(report, self.grade())
        self.assertEqual(before, self.core.state())
        self.assertFalse(report["activated"])
        self.assertFalse(report["promoted"])
        self.assertEqual(report["competence_attestation"], "not_performed")
        self.assertNotIn("Sitzplatz", json.dumps(report))
        self.assertEqual(report["authorization"], "none")
        digest = report.pop("report_sha256")
        self.assertEqual(digest, commitment(report))

    def test_cli_demo_and_readiness(self):
        with tempfile.TemporaryDirectory() as work:
            for args in (["--demo"], []):
                output = StringIO()
                with patch("sys.argv", ["ai_core.py", "--home", work, "holdout", *args]), redirect_stdout(output):
                    ai_core.main()
                report = json.loads(output.getvalue())
                if args:
                    self.assertEqual(report, holdout.demo())
                else:
                    self.assertEqual(report["decision"], "awaiting_external_exam")
                self.assertEqual(list(Path(work).iterdir()), [])
