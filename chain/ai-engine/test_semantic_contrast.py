import json
from pathlib import Path
import sqlite3
import subprocess
import sys
import tempfile
import unittest

from ai_core import DATA
from dictionaries.normalization import normalize
from knowledge import learning_core, semantic_contrast as sc, sense_graph
from knowledge.semantic_bridge import lookup


class SemanticTests(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.home = Path(temp.name)
        self.path = self.home / "dictionaries.sqlite"
        self.db = sqlite3.connect(self.path)
        self.addCleanup(self.db.close)
        self.db.execute("CREATE TABLE dictionary_sources(id,digest,language,attribution)")
        self.db.execute("CREATE TABLE dictionary_entries(source,line,normalized,payload)")
        self.db.execute("INSERT INTO dictionary_sources VALUES('s','digest','de','synthetic')")
        self.add("Flügel", senses=[dict(glosses=["wing"]), dict(glosses=["grand piano"])])
        self.add("Vogel", forms=[dict(form="Vögel", tags=["plural"]),
                                 dict(form="Dummy", tags=["class"])],
                 hyponyms=[dict(word="Amsel")], hypernyms=[dict(word="Tier")])
        self.add("Konzertsaal", synonyms=[dict(word="Musiksaal")])
        self.add("Adler", senses=[dict(hypernyms=[dict(word="Vogel")])])
        labels = [n["id"] for n in sense_graph.query(self.db, "Flügel", "de")["nodes"]
                  if n["kind"] == "sense"]
        self.core = learning_core.Core()
        self.sentences = ["Der Vogel breitet seinen Flügel aus.", "Ein Vogel schont den Flügel.",
                          "Ein Flügel im Konzertsaal.", "Im Konzertsaal steht der Flügel."]
        for i, sentence in enumerate(self.sentences):
            self.core.apply(dict(id=str(i), task="sense", language="de", word="Flügel",
                                 sentence=sentence, source="fixture", label=labels[i // 2]))

    def add(self, word, **extra):
        payload = json.dumps(dict(word=word, pos="noun", **extra))
        self.db.execute("INSERT INTO dictionary_entries VALUES('s',?,?,?)",
                        (self.db.total_changes, normalize(word), payload))
        self.db.commit()

    def ask(self, sentence="Der Adler hebt den Flügel."):
        return sc.run(self.core, self.path, "Flügel", sentence)

    def test_trace(self):
        r = self.ask()
        self.assertEqual(r["reason"], "dictionary_hypothesis")
        self.assertEqual(r["suggestion"]["glosses"], ["wing"])
        path = r["paths"][0]
        self.assertEqual(path["link"]["origin"]["word"], "Adler")
        self.assertEqual(path["cue"], "vogel")
        self.assertEqual(len(path["support"]["evidence"]), 2)
        self.assertFalse(r["activated"] or r["independent_exam"])

    def test_reverse(self):
        self.assertEqual(self.ask("Die Amsel hebt den Flügel.")["suggestion"]["glosses"], ["wing"])
        self.assertEqual(self.ask("Ein Flügel im Musiksaal.")["suggestion"]["glosses"], ["grand piano"])
        self.assertNotIn("hyponyms", lookup(self.db, "Vogel", "de")[0])

    def test_form(self):
        self.assertEqual(self.ask("Vögel heben einen Flügel.")["paths"][0]["link"]["field"], "forms")
        self.assertIsNone(self.ask("Dummy Flügel.")["suggestion"])

    def test_direction(self):
        self.add("Spatz", hyponyms=[dict(word="Vogel")])
        self.assertEqual(self.ask("Tier Spatz Flügel.")["reason"], "no_dictionary_path")

    def test_one_hop(self):
        self.add("Steinadler", hypernyms=[dict(word="Adler")])
        self.assertIsNone(self.ask("Steinadler Flügel.")["suggestion"])

    def test_language(self):
        self.add("Test", synonyms=[dict(word="Vogel", code="en")])
        self.assertIsNone(self.ask("Test Flügel.")["suggestion"])

    def test_competing(self):
        for other in ("Konzertsaal", "Musiksaal"):
            r = self.ask(f"Der Adler im {other} hebt den Flügel.")
            self.assertEqual(r["reason"], "competing_labels")
            self.assertIsNone(r["suggestion"])

    def test_drift(self):
        self.db.execute("UPDATE dictionary_sources SET digest='other'")
        self.db.commit()
        self.assertEqual(self.ask()["reason"], "review_dictionary_drift")

    def test_recall(self):
        self.assertEqual(self.ask(self.sentences[0])["reason"], "recall")

    def test_empty(self):
        self.core = learning_core.Core()
        self.assertEqual(self.ask()["reason"], "need_contrast")

    def test_limit(self):
        for _ in range(sc.POLICY["max_entries"]):
            self.add("Adler")
        self.assertEqual(self.ask()["reason"], "entry_limit")

    def test_replay(self):
        before = self.path.read_bytes(), self.core.head
        self.assertEqual(self.ask(), self.ask())
        self.assertEqual(before, (self.path.read_bytes(), self.core.head))

    def test_cli(self):
        learning_core.transact(self.home / "learning-core" / "lessons.sqlite",
                               list(self.core.events.values()))
        output = subprocess.check_output([sys.executable, "-B", str(DATA.parent / "ai_core.py"),
                                          "--home", str(self.home), "contrast", "--semantic",
                                          "--word", "Flügel", "--sentence", "Der Adler hebt den Flügel."])
        self.assertEqual(json.loads(output), self.ask())
