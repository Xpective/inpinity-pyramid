import json
import subprocess
import sys
import unittest
from types import SimpleNamespace

import test_role_review as fixtures
from ai_core import DATA
from knowledge import role_compare

A = "Der Grafiker benutzt eine Maus."
B = "Der Hund benutzt eine Maus."
C = "Die Maus benutzt der Grafiker."
D = "Der Hund jagt die Maus."


class CompareTests(unittest.TestCase):
    def setUp(self):
        self.f = fixtures.AnswerTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()
        self.engine = self.f.engine

    def save(self, text, choice="2", source="private-name"):
        return self.f.ask([choice, "private-note", "ja"], text, source)

    def compare(self, *texts):
        args = SimpleNamespace(word="Maus", sentence=texts, expected=None)
        return role_compare.run(self.engine.path, self.f.f.f.db, args)

    def test_open(self):
        result = self.compare(A, B)
        self.assertEqual(result["groups"][0]["decision"], "no_support")
        self.assertFalse(self.f.store.exists())

    def test_shared(self):
        self.save(A)
        self.save(B)
        paths = self.engine.path, self.f.store, self.f.f.f.db, self.f.f.f.store
        before = [p.read_bytes() for p in paths]
        report = self.compare(A, B)
        group = report["groups"][0]
        self.assertEqual(group["decision"], "repeated_support")
        self.assertEqual(group["distinct_source_names"], 1)
        self.assertEqual(group["distinct_cue_contexts"], 2)
        self.assertEqual(group["reused_cue_contexts"], 2)
        self.assertEqual(group["distinct_role_lesson_ids"], 2)
        self.assertFalse(report["source_independence_verified"])
        self.assertFalse(report["automatic_learning"])
        self.assertNotIn("private-", json.dumps(report))
        self.assertEqual(report["rows"][0]["v15_sha256"], self.f.ask(text=A)["report_sha256"])
        self.assertEqual(before, [p.read_bytes() for p in paths])

    def test_same_partner(self):
        self.save(A)
        self.save(C)
        group = self.compare(A, C)["groups"][0]
        self.assertEqual(group["supporting_partners"], ["grafiker"])
        self.assertEqual(group["decision"], "need_distinct_partners")

    def test_opposition(self):
        self.save(A)
        self.save(B, "1")
        self.assertEqual(self.compare(A, B)["groups"][0]["decision"], "counterevidence")

    def test_disagreement(self):
        self.save(A)
        self.save(B)
        self.save(C)
        self.save(C, "1", "second")
        self.assertEqual(self.compare(A, B, C)["groups"][0]["decision"], "review_required")

    def test_revision(self):
        self.save(A)
        self.save(A, "5")
        self.assertEqual(self.compare(A, B)["groups"][0]["supporting_queries"], 0)

    def test_separate(self):
        self.save(A)
        self.save(D, "1")
        groups = self.compare(A, D)["groups"]
        self.assertEqual([g["verb"] for g in groups], ["benutzt", "jagt"])
        self.assertEqual([g["supporting_queries"] for g in groups], [1, 1])

    def test_notes(self):
        text = "Die Maus jagt den Hund."
        self.save(text, "Die Maus jagt den Käfer.")
        report = self.compare(text, "Der Grafiker benutzt keine Maus.")
        self.assertEqual(report["groups"], [])
        self.assertEqual(report["rows"][0]["reason"], "note_only")

    def test_stale(self):
        self.save(A)
        self.f.f.add("1", "Die Maus schläft.")
        report = self.compare(A, B)
        self.assertEqual(report["rows"][0]["status"], "recheck")
        self.assertEqual(report["groups"][0]["decision"], "review_required")

    def test_limits(self):
        for texts in [(A,), (A, A), tuple(map(str, range(13)))]:
            with self.assertRaises(ValueError):
                self.compare(*texts)

    def test_cli(self):
        self.save(A)
        cmd = [sys.executable, "-B", str(DATA.parent / "ai_core.py"), "--home",
               str(self.engine.home), "role-compare", "--word", "Maus", "--sentence", A, "--sentence", B]
        self.assertEqual(json.loads(subprocess.check_output(cmd)), self.compare(A, B))
