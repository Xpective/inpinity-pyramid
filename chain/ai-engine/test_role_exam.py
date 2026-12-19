import json
import subprocess
import sys
import unittest
from types import SimpleNamespace

import test_role_review as fixtures
from ai_core import DATA
from knowledge import role_exam

TEXT = "Der Hund benutzt eine Maus."
INPUT = ["Deutsch", "Rollentausch", TEXT, "2", "privat", "", "ja"]


class ExamTests(unittest.TestCase):
    def setUp(self):
        self.f = fixtures.AnswerTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()
        self.engine = self.f.engine
        self.folder = self.engine.home / "role-exams" / "new"

    def stage(self, stage="prepare", inputs=INPUT, pin=None, **extra):
        args = dict(home=self.engine.home, stage=stage, exam_id="new", expected=None,
                    word="Maus" if stage == "prepare" else None,
                    source="tester" if stage == "prepare" else None, prediction_sha256=pin)
        args.update(extra)
        stream = iter(inputs)
        return role_exam.run(self.engine.path, SimpleNamespace(**args), lambda _: next(stream), lambda _: None)

    def test_roundtrip(self):
        before = self.engine.path.read_bytes()
        manifest = self.stage()
        self.assertEqual(manifest["question_count"], 1)
        result = self.stage("predict")
        grade = self.stage("grade", pin=result["report_sha256"])
        self.assertEqual(grade["counts"]["v12"]["correct_answer"], 1)
        self.assertEqual(grade["counts"]["v13"]["missed_answer"], 1)
        self.assertFalse(grade["independent_exam"])
        self.assertEqual(before, self.engine.path.read_bytes())
        self.assertFalse(self.f.store.exists())
        self.assertEqual(self.folder.stat().st_mode & 0o077, 0)
        self.assertNotIn("privat", (self.folder / "questions.json").read_text())

    def test_separation(self):
        self.stage()
        for name in ("answers", "rubric"):
            (self.folder / (name+".json")).rename(self.folder / name)
        self.assertEqual(self.stage("predict")["mode"], "prediction_only")

    def test_cancel(self):
        for inputs in [INPUT[:2]+[""], INPUT[:-1]+["N"]]:
            self.assertEqual(self.stage(inputs=inputs)["decision"], "cancelled")
            self.assertFalse(self.folder.exists())

    def test_exclusions(self):
        inputs = INPUT[:2]+["Der Lehrer benutzt eine Maus.", "Die Eule jagt eine Maus.",
                            TEXT, "1 mit Text", "0", "unsicher", TEXT, "", "ja"]
        self.assertEqual(self.stage(inputs=inputs)["question_count"], 1)
        self.assertIsNone(json.loads((self.folder / "answers.json").read_text())["answers"]["new-1"])

    def test_no_overwrite(self):
        self.stage()
        with self.assertRaises(ValueError):
            self.stage()
        self.stage("predict")
        with self.assertRaises(FileExistsError):
            self.stage("predict")

    def test_invalid_id(self):
        with self.assertRaises(ValueError):
            self.stage(exam_id="../bad")

    def test_grade_pin(self):
        self.stage()
        self.stage("predict")
        for pin in (None, "0"*64):
            with self.assertRaises(ValueError):
                self.stage("grade", pin=pin)

    def test_modified_rubric(self):
        self.stage()
        pin = self.stage("predict")["report_sha256"]
        path = self.folder / "rubric.json"
        path.write_text(path.read_text().replace("privat", "changed"))
        with self.assertRaises(ValueError):
            self.stage("grade", pin=pin)

    def test_changed_lessons(self):
        self.stage()
        self.f.f.add("1", "Die Maus schläft.")
        with self.assertRaises(ValueError):
            self.stage("predict")

    def test_cli(self):
        cmd = [sys.executable, "-B", str(DATA.parent / "ai_core.py"), "--home",
               str(self.engine.home), "role-exam", "--exam-id", "new"]
        def call(*args):
            proc = subprocess.run(cmd+list(args), text=True, input="\n".join(INPUT)+"\n",
                                  capture_output=True)
            self.assertEqual(proc.returncode, 0, proc.stderr)
            return json.loads(proc.stdout)
        self.assertEqual(call("prepare", "--word", "Maus", "--source", "tester")["question_count"], 1)
        pin = call("predict")["report_sha256"]
        self.assertEqual(call("grade", "--prediction-sha256", pin)["mode"], "graded")
