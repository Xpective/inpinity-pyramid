"""Synthetic examiner protocol regressions."""
import json
from contextlib import redirect_stdout
from io import StringIO
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import ai_core
from knowledge import examiner, holdout, learning_core
from pyramid_language import commitment


class ExaminerTests(unittest.TestCase):
    def setUp(self):
        self.core, self.packet, self.key, self.rubric = examiner.fixtures()

    def prepare(self):
        return examiner.prepare(self.packet, self.key, self.rubric, self.core.head)

    def test_preflight_pins_and_counts(self):
        r = self.prepare()
        self.assertEqual(r["question_sha256"], commitment(self.packet))
        self.assertEqual(r["answer_key_sha256"], commitment(self.key))
        self.assertEqual(r["rubric_sha256"], commitment(self.rubric))
        self.assertEqual(r["lesson_head"], self.core.head)
        self.assertEqual(r["question_count"], 4)
        self.assertEqual(r["by_scope"], [{"language": "de", "task": "sense", "count": 2},
                                        {"language": "en", "task": "sense", "count": 2}])
        self.assertEqual(r["decision"], "prepared_for_human_review")

    def test_salted_key_roundtrip(self):
        demo = examiner.demo()
        self.assertEqual(demo["grade"]["counts"], {"correct_answer": 1, "wrong_answer": 0,
                                                  "missed_answer": 2, "correct_abstention": 1})
        self.assertEqual(demo["preflight"]["answer_key_sha256"], demo["grade"]["answer_key_sha256"])

    def test_nonce_required_and_valid(self):
        for value in (None, "", "0"*64, "ab"*31, "XY"*32, 123):
            self.key["nonce"] = value
            with self.assertRaisesRegex(ValueError, "nonce"):
                self.prepare()
        del self.key["nonce"]
        with self.assertRaisesRegex(ValueError, "nonce"):
            self.prepare()

    def test_nonce_tampering(self):
        r = self.prepare()
        p = holdout.predict(self.core, self.packet, r["question_sha256"], r["answer_key_sha256"],
                            self.core.head)
        self.key["nonce"] = "cd"*32
        self.assertNotEqual(self.prepare()["answer_key_sha256"], r["answer_key_sha256"])
        with self.assertRaisesRegex(ValueError, "answer key digest mismatch"):
            holdout.grade(self.packet, r["question_sha256"], p, p["report_sha256"], self.key,
                          r["answer_key_sha256"], self.core.head)

    def test_bad_head(self):
        with self.assertRaisesRegex(ValueError, "lesson head"):
            examiner.prepare(self.packet, self.key, self.rubric, None)

    def test_question_and_key_validation_reused(self):
        self.packet["questions"][0]["label"] = "leak"
        with self.assertRaisesRegex(ValueError, "answers must be separate"):
            self.prepare()
        del self.packet["questions"][0]["label"]
        del self.key["answers"]["q1"]
        with self.assertRaisesRegex(ValueError, "cover exactly"):
            self.prepare()

    def test_rubric_coverage(self):
        self.rubric["items"].reverse()
        with self.assertRaisesRegex(ValueError, "coverage or order"):
            self.prepare()
        self.rubric["items"].pop()
        with self.assertRaisesRegex(ValueError, "cover every"):
            self.prepare()

    def test_rubric_rights_and_rationale(self):
        self.rubric["items"][0]["rights"] = "unknown"
        with self.assertRaisesRegex(ValueError, "source rights"):
            self.prepare()
        self.rubric["items"][0]["rights"] = "licensed"
        self.rubric["items"][0]["rights_reference"] = ""
        with self.assertRaises(ValueError):
            self.prepare()

    def test_author_binding(self):
        self.rubric["examiner"] = "different"
        with self.assertRaisesRegex(ValueError, "match declared"):
            self.prepare()

    def test_no_claims_or_private_content(self):
        self.rubric["items"][0]["rationale"] = "private rationale"
        r = self.prepare()
        self.assertEqual(r, self.prepare())
        serialized = json.dumps(r)
        for value in ("private rationale", "Sitzplatz", "ab"*32, "synthetic author"):
            self.assertNotIn(value, serialized)
        for flag in ("examiner_independence_verified", "source_rights_verified",
                     "nonce_randomness_verified", "activated", "promoted"):
            self.assertFalse(r[flag])
        self.assertEqual(r["competence_attestation"], "not_performed")
        self.assertEqual(r["authorization"], "none")
        digest = r.pop("report_sha256")
        self.assertEqual(digest, commitment(r))

    def test_read_only_file_and_no_learner(self):
        with tempfile.TemporaryDirectory() as work:
            root = Path(work)
            paths = [root / n for n in ("q.json", "a.json", "r.json")]
            for p, obj in zip(paths, (self.packet, self.key, self.rubric)):
                p.write_text(json.dumps(obj), encoding="utf-8")
            before = [p.read_bytes() for p in paths]
            with patch.object(learning_core, "transact", side_effect=AssertionError("ledger access")):
                self.assertEqual(examiner.run(*paths, self.core.head), self.prepare())
            self.assertEqual(before, [p.read_bytes() for p in paths])
            self.assertEqual(set(root.iterdir()), set(paths))

    def test_cli_demo_isolated(self):
        with tempfile.TemporaryDirectory() as work:
            out = StringIO()
            with patch("sys.argv", ["ai_core.py", "--home", work, "examiner", "--demo"]), redirect_stdout(out):
                ai_core.main()
            self.assertEqual(json.loads(out.getvalue()), examiner.demo())
            self.assertEqual(list(Path(work).iterdir()), [])
