import json
import subprocess
import sys
import unittest

from ai_core import DATA
from knowledge import learning_core, syntax_contrast as sc
import test_role_contrast as fixtures


class SyntaxTests(unittest.TestCase):
    def setUp(self):
        f = fixtures.RoleTests()
        self.addCleanup(f.doCleanups)
        f.setUp()
        self.core, self.path, self.db = f.core, f.f.path, f.f.db

    def parse(self, text):
        return sc.analyze(self.db, "Maus", text, {})

    def test_fronted(self):
        a = self.parse("Der Hund jagt die Maus.")
        b = self.parse("Die Maus jagt der Hund.")
        self.assertNotEqual(a["position"], b["position"])
        self.assertEqual(a["readings"], b["readings"])
        self.assertEqual(b["readings"], [dict(subject="hund", object="maus", focus_role="object")])

    def test_accusative(self):
        for text in ("Die Maus jagt den Hund.", "Einen Hund jagt die Maus."):
            self.assertEqual(self.parse(text)["readings"][0]["focus_role"], "subject")

    def test_ambiguous(self):
        r = self.parse("Die Katze jagt eine Maus.")
        self.assertEqual(r["status"], "ambiguous_case")
        self.assertEqual(len(r["readings"]), 2)

    def test_negation(self):
        for text, marker in [("Die Katze jagt keine Maus.", "keine"),
                             ("Der Hund jagt nicht die Maus.", "nicht")]:
            self.assertEqual(self.parse(text)["negation_markers"], [marker])

    def test_limits(self):
        self.assertEqual(self.parse("Der Hund jagt der Maus.")["status"], "case_mismatch")
        self.assertEqual(self.parse("Die Katze jagt eine Maus?")["status"], "unsupported_shape")
        self.assertEqual(self.parse("Die Katze jagt der kleinen Maus.")["status"], "unsupported_shape")

    def test_missing(self):
        r = self.parse("Der Maler sucht eine Maus.")
        self.assertEqual([x["term"] for x in r["issues"]], ["maler", "sucht"])
        self.assertFalse(r["readings"])

    def test_pos(self):
        r = self.parse("Der Hund Katze die Maus.")
        self.assertEqual(r["issues"][0], dict(term="katze", expected="verb", found=["noun"], reason="missing_pos"))

    def test_partner_check(self):
        self.db.execute("DELETE FROM dictionary_entries WHERE normalized='informatiker'")
        self.db.commit()
        r = sc.run(self.core, self.path, "Maus", "Der Grafiker benutzt eine Maus.")
        self.assertEqual(r["rows"][0]["syntax"]["status"], "case_hypothesis")
        self.assertTrue(any(c["issues"] for c in r["lesson_checks"]))

    def test_cli(self):
        home = self.path.parent
        learning_core.transact(home / "learning-core" / "lessons.sqlite", list(self.core.events.values()))
        before = self.core.head, self.path.read_bytes()
        out = subprocess.check_output([sys.executable, "-B", str(DATA.parent / "ai_core.py"),
                                       "--home", str(home), "contrast", "--syntax"])
        self.assertEqual(json.loads(out), sc.run(self.core, self.path, None, None))
        self.assertEqual(before, (self.core.head, self.path.read_bytes()))
