import json
import subprocess
import sys
import unittest

from ai_core import DATA
from knowledge import expanded_contrast as ec, learning_core
import test_pivot_contrast as fixtures


class ExpandedTests(unittest.TestCase):
    def setUp(self):
        f = fixtures.PivotTests()
        self.addCleanup(f.doCleanups)
        f.setUp()
        self.f = f
        self.core = learning_core.Core()
        self.add("Bank", ["bench", "financial institution"])
        self.add("Kredit", ["loan or anything afforded to someone in the expectation of return"])
        self.add("Darlehen", ["loan"])
        self.add("Park", ["park"])
        from knowledge import sense_graph
        labels = [n["id"] for n in sense_graph.query(f.db, "Bank", "de")["nodes"] if n["kind"] == "sense"]
        for i, sentence in enumerate(["Die Bank im Park.", "Eine Bank steht im Park.",
                                      "Die Bank vergibt Kredit.", "Die Bank prüft den Kredit."]):
            self.core.apply(dict(id=str(i), task="sense", word="Bank", language="de",
                                 source="fixture", sentence=sentence, label=labels[i // 2]))

    def add(self, word, glosses):
        payload = dict(word=word, pos="noun", senses=[dict(glosses=[g]) for g in glosses])
        self.f.db.execute("INSERT INTO dictionary_entries VALUES('s',?,?,?)",
                          (self.f.db.total_changes, word.casefold(), json.dumps(payload)))
        self.f.db.commit()

    def ask(self, sentence="Die Bank gewährt ein Darlehen."):
        return ec.run(self.core, self.f.path, DATA, "Bank", sentence)

    def test_loan(self):
        self.f.english("loan", "Money lent.")
        r = self.ask()
        self.assertEqual(r["v4"]["reason"], "no_dictionary_path")
        self.assertEqual(r["v5"]["suggestion"]["glosses"], ["financial institution"])
        self.assertEqual(r["v5"]["paths"][0]["relation"]["field"], "shared_gloss")

    def test_no_english_noun(self):
        self.f.english("loan", "To lend.", pos="verb")
        r = self.ask()["v5"]
        self.assertIn("loan", r["missing_english"])
        self.assertIsNone(r["suggestion"])

    def test_conflict(self):
        self.f.english("loan", "Money lent.")
        r = self.ask("Die Bank im Park gewährt Darlehen.")["v5"]
        self.assertEqual(r["reason"], "competing_labels")
        self.assertIsNone(r["suggestion"])

    def test_two_expansions(self):
        self.f.english("loan", "Money lent.")
        self.add("Test", ["loan, advance"])
        self.assertIsNone(self.ask("Bank Test.")["v5"]["suggestion"])

    def test_short_list(self):
        self.add("Taube", ["dove, pigeon"])
        self.f.english("dove", "A bird.")
        r = ec.run(self.f.core, self.f.path, DATA, "Flügel", "Die Taube bewegt ihren Flügel.")
        self.assertIsNone(r["v4"]["suggestion"])
        self.assertEqual(r["v5"]["suggestion"]["glosses"], ["wing"])

    def test_exclusions(self):
        for text in ["a picture of a bird", "eagle, as used on a coat of arms",
                     "loan or anything", "not a loan", "a, b, c, d", None]:
            self.assertEqual(list(ec.alternatives(text)), [])

    def test_summary(self):
        self.f.english("loan", "Money lent.")
        before = self.core.head, self.f.path.read_bytes()
        result = ec.run(self.core, self.f.path, DATA, None, None)
        self.assertEqual(len(result["rows"]), 12)
        self.assertEqual(result["suggestion_counts"]["added"], 1)
        self.assertFalse(result["independent_exam"] or result["activated"])
        self.assertEqual(result, ec.run(self.core, self.f.path, DATA, None, None))
        self.assertEqual(before, (self.core.head, self.f.path.read_bytes()))

    def test_cli(self):
        home = self.f.path.parent
        learning_core.transact(home / "learning-core" / "lessons.sqlite", list(self.core.events.values()))
        out = subprocess.check_output([sys.executable, "-B", str(DATA.parent / "ai_core.py"),
                                       "--home", str(home), "contrast", "--expanded"])
        self.assertEqual(json.loads(out), ec.run(self.core, self.f.path, DATA, None, None))
