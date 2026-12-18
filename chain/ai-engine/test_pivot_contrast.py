import json
import subprocess
import sys
import unittest
from unittest.mock import patch

from ai_core import DATA
from dictionaries.normalization import normalize
from knowledge import learning_core, pivot_contrast as pc
import test_semantic_contrast as v3_tests


class PivotTests(unittest.TestCase):
    def setUp(self):
        fixture = v3_tests.SemanticTests()
        self.addCleanup(fixture.doCleanups)
        fixture.setUp()
        self.core, self.path, self.db = fixture.core, fixture.path, fixture.db
        self.db.execute("DELETE FROM dictionary_entries WHERE normalized='adler'")
        self.db.execute("INSERT INTO dictionary_sources VALUES('en','eng','en','synthetic')")
        fixture.add("Adler", senses=[dict(glosses=["eagle"]), dict(glosses=["eagle, as used on a coat of arms"])])
        fixture.add("Vogel", senses=[dict(glosses=["a bird"])])
        self.english("bird", "A feathered animal.")

    def english(self, word, gloss, pos="noun", **extra):
        payload = dict(word=word, pos=pos, senses=[dict(glosses=[gloss], **extra)])
        self.db.execute("INSERT INTO dictionary_entries VALUES('en',?,?,?)",
                        (self.db.total_changes, normalize(word), json.dumps(payload)))
        self.db.commit()

    def ask(self, sentence="Der Adler hebt den Flügel."):
        return pc.run(self.core, self.path, "Flügel", sentence)

    def test_definition(self):
        self.english("eagle", "Any of several large birds of prey.")
        r = self.ask()
        self.assertEqual(r["v3_reason"], "no_dictionary_path")
        self.assertEqual(r["reason"], "pivot_hypothesis")
        self.assertEqual(r["suggestion"]["glosses"], ["wing"])
        self.assertEqual(r["paths"][0]["english"], ["eagle", "bird"])
        self.assertEqual(r["paths"][0]["relation"]["origin"]["language"], "en")
        self.assertEqual(len(r["paths"][0]["support"]["evidence"]), 2)
        self.assertFalse(r["activated"] or r["independent_exam"])

    def test_directed(self):
        self.english("eagle", "A symbol.", hypernyms=[dict(word="bird")])
        self.assertEqual(self.ask()["paths"][0]["relation"]["field"], "hypernyms")

    def test_reverse(self):
        self.english("eagle", "A raptor.")
        self.english("bird", "A feathered animal.", hyponyms=[dict(word="eagle")])
        self.assertEqual(self.ask()["reason"], "pivot_hypothesis")

    def test_no_guess(self):
        self.english("eagle", "A picture of a bird.", hyponyms=[dict(word="bird")],
                     hypernyms=[dict(word="bird", code="fr")])
        self.english("eagle", "A bird.", pos="name")
        self.assertIsNone(self.ask()["suggestion"])

    def test_missing(self):
        r = self.ask()
        self.assertIn("eagle", r["missing_english"])
        self.assertTrue(r["questions"])
        self.assertIsNone(r["suggestion"])

    def test_competing(self):
        self.english("eagle", "A bird of prey.")
        for other in ("Konzertsaal", "Musiksaal"):
            r = self.ask(f"Der Adler im {other} hebt den Flügel.")
            self.assertEqual(r["reason"], "competing_labels")
            self.assertIsNone(r["suggestion"])

    def test_form_preserved(self):
        self.assertEqual(self.ask("Vögel heben einen Flügel.")["reason"], "dictionary_hypothesis")

    def test_recall(self):
        self.assertEqual(self.ask("Der Vogel breitet seinen Flügel aus.")["reason"], "recall")

    def test_limits(self):
        self.english("eagle", "A bird.")
        for field in ("max_terms", "max_pairs", "max_paths"):
            with patch.dict(pc.POLICY, {field: 0}):
                self.assertIsNone(self.ask()["suggestion"])

    def test_cli_replay(self):
        self.english("eagle", "A bird.")
        home = self.path.parent
        learning_core.transact(home / "learning-core" / "lessons.sqlite", list(self.core.events.values()))
        before = self.path.read_bytes(), self.core.head
        out = subprocess.check_output([sys.executable, "-B", str(DATA.parent / "ai_core.py"),
                                       "--home", str(home), "contrast", "--pivot", "--word", "Flügel",
                                       "--sentence", "Der Adler hebt den Flügel."])
        self.assertEqual(json.loads(out), self.ask())
        self.assertEqual(before, (self.path.read_bytes(), self.core.head))
