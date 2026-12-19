import json
import subprocess
import sys
import unittest
from types import SimpleNamespace

import test_syntax_review as fixtures
from ai_core import DATA
from knowledge import learning_core, role_meaning

NORMAL = "Der Grafiker benutzt die Maus."
FRONT = "Die Maus benutzt der Grafiker."


class MeaningTests(unittest.TestCase):
    def setUp(self):
        self.f = fixtures.ReviewTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()
        self.engine = self.f.f

    def save(self):
        self.f.review(["1", "1", "fixture", "ja"])

    def ask(self, sentence=NORMAL):
        args = SimpleNamespace(word="Maus", sentence=sentence, expected=None)
        return role_meaning.run(self.engine.path, self.f.db, args)

    def test_missing(self):
        self.assertEqual(self.ask()["reason"], "check_dictionary")

    def test_transfer(self):
        self.save()
        paths = self.f.db, self.engine.path, self.f.store
        before = [p.read_bytes() for p in paths]
        first, second = self.ask(), self.ask(FRONT)
        self.assertEqual(first["suggestion"]["glosses"], ["device"])
        self.assertEqual(first["suggestion"], second["suggestion"])
        self.assertEqual(second["unambiguous_partners"], 1)
        self.assertEqual(second["distinct_partners"], 2)
        self.assertFalse(second["activated"])
        self.assertTrue(second["requires_human_review"])
        self.assertEqual(first, self.ask())
        self.assertEqual(before, [p.read_bytes() for p in paths])

    def test_negated(self):
        self.save()
        self.assertEqual(self.ask("Der Grafiker benutzt keine Maus.")["reason"], "negation_scope")

    def test_reverse(self):
        self.save()
        self.assertIsNone(self.ask("Die Maus benutzt den Grafiker.")["suggestion"])

    def test_ambiguous(self):
        self.assertEqual(self.ask("Die Katze jagt die Maus.")["reason"], "ambiguous_case")

    def test_animal(self):
        r = self.ask("Die Maus jagt der Hund.")
        self.assertEqual(r["suggestion"]["glosses"], ["animal"])

    def test_known(self):
        self.assertEqual(self.ask("Der Fuchs jagt die Maus.")["reason"], "known_context")

    def test_stale(self):
        self.save()
        self.engine.db.execute("UPDATE dictionary_sources SET digest='other'")
        self.engine.db.commit()
        self.assertIsNone(self.ask()["suggestion"])

    def test_conflict(self):
        events = self.engine.core.events
        item = dict(events["1"], id="extra", source="other", label=events["3"]["label"])
        learning_core.transact(self.engine.path, [item])
        self.assertEqual(self.ask("Der Hund jagt die Maus.")["reason"], "review_conflicts")

    def test_correction(self):
        events = self.engine.core.events
        item = dict(events["1"], id="changed", label=events["3"]["label"])
        learning_core.transact(self.engine.path, [item])
        self.assertEqual(self.ask("Der Hund jagt die Maus.")["reason"], "competing_labels")

    def test_no_anchor(self):
        event = self.engine.core.events["0"]
        items = [dict(event, id=str(i+10), sentence="Die "+name+" sieht die Maus.")
                 for i, name in enumerate(["Eule", "Katze"])]
        db = self.engine.db
        db.execute("INSERT INTO dictionary_entries VALUES('s',9999,'sieht',?)",
                   (json.dumps(dict(word="sieht", pos="verb")),))
        db.commit()
        learning_core.transact(self.engine.path, items)
        self.assertEqual(self.ask("Der Hund sieht die Maus.")["reason"], "need_unambiguous_role")

    def test_cli(self):
        self.save()
        cmd = [sys.executable, "-B", str(DATA.parent / "ai_core.py"), "--home",
               str(self.engine.home), "contrast", "--role-meaning"]
        self.assertNotEqual(subprocess.run(cmd, capture_output=True).returncode, 0)
        out = subprocess.check_output(cmd + ["--word", "Maus", "--sentence", FRONT])
        self.assertEqual(json.loads(out), self.ask(FRONT))
