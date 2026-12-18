import json
from pathlib import Path
import sqlite3
import subprocess
import sys
import tempfile
import unittest

import ai_core
from knowledge import links, study
from knowledge.learning_core import transact


class StudyTests(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.home = Path(folder.name)
        self.path = self.home / "learning-core" / "lessons.sqlite"
        self.net = self.path.with_name("links.sqlite")
        self.sentence = "Jesus Christus ist der Sohn Gottes."
        self.a = links.edge("de", "Jesus", "script_form", "grc", "Ἰησοῦς", "test", "dialog/script_form",
                            sentence=self.sentence, focus="Jesus", dna="a"*64)
        self.b = links.edge("de", "Jesus Christus", "ist", "de", "der Sohn Gottes.", "test", "Johannes 3,16",
                            sentence=self.sentence, focus="Jesus", dna="a"*64)
        self.lesson = dict(task="sense", language="de", word="Jesus", sentence=self.sentence,
                           id="example", source="test", label="name")

    def plan(self):
        return study.plan(transact(self.path)[0], links.load(self.net))

    def lookup(self, *args):
        return dict(candidates=[dict(sense="name", pos="name", origin={"line": 1}, glosses=["Jesus"])],
                    dna_sha256="a"*64, raw_example_suggestion=None, example_suggestion=None)

    def choose(self, *answers, lookup=None, review=False):
        it = iter(answers)
        return study.study(self.path, lookup or self.lookup, "test", review=review,
                           read=lambda _: next(it), write=lambda _: None)

    def test_group_and_replay(self):
        links.load(self.net, self.a)
        links.load(self.net, self.b)
        p = self.plan()
        self.assertEqual(p["missing"][0]["versions"], [1, 2])
        self.assertEqual(len(p["missing"]), 1)
        self.assertEqual(len(p["source_checks"]), 2)
        self.assertEqual(self.plan(), p)
        self.assertFalse(self.path.exists())

    def test_skip(self):
        links.load(self.net, self.a)
        before = self.plan()
        self.choose("1 - Erklärung", "ja", "888", "")
        self.choose("1", "nein")
        self.assertEqual(before, self.plan())

    def test_learn_and_review(self):
        head = links.load(self.net, self.a).head
        result = self.choose("1", "ja")
        self.assertEqual(result["remaining_missing"], 0)
        self.assertEqual(self.choose()["status"], "no_missing_sense")
        self.assertEqual(self.choose("1", "ja", review=True)["lesson_version"], 2)
        self.assertEqual(self.plan()["reviews"], [])
        self.assertEqual(links.load(self.net).head, head)

    def test_no_transfer_promotion(self):
        links.load(self.net, self.a)
        m, _ = transact(self.path, [dict(self.lesson, sentence="Jesus Christus")])
        self.assertEqual(m.predict("sense", "de", "Jesus", self.sentence)["reason"], "context")
        self.assertEqual(len(self.plan()["missing"]), 1)

    def test_conflicts(self):
        links.load(self.net, self.a)
        links.load(self.net, dict(self.a, source="other", stance="denies"))
        transact(self.path, [self.lesson, dict(self.lesson, source="other", id="b", label="different")])
        p = self.plan()
        self.assertEqual(len(p["conflicts"]), 2)
        self.assertFalse(p["missing"] or p["reviews"] or p["source_checks"])

    def test_withdraw(self):
        links.load(self.net, self.a)
        links.load(self.net, dict(self.a, stance="withdraw"))
        self.assertEqual(self.plan()["missing"], [])

    def test_invalid_focus(self):
        links.load(self.net, dict(self.a, focus="absent"))
        self.assertEqual(self.plan()["invalid_context_versions"], [1])

    def test_dna_drift(self):
        links.load(self.net, dict(self.a, dna="b"*64))
        with self.assertRaises(ValueError):
            self.choose("1", "ja")
        self.assertFalse(self.path.exists())

    def test_network_change(self):
        links.load(self.net, self.a)
        def changed(*args):
            links.load(self.net, self.b)
            return self.lookup()
        with self.assertRaises(ValueError):
            self.choose("1", "ja", lookup=changed)
        self.assertFalse(self.path.exists())

    def test_cli(self):
        db = sqlite3.connect(self.home / "dictionaries.sqlite")
        with db:
            db.execute("CREATE TABLE dictionary_sources(id,digest,language,attribution)")
            db.execute("CREATE TABLE dictionary_entries(source,line,normalized,payload)")
            db.execute("INSERT INTO dictionary_sources VALUES('s','digest','de','credit')")
            data = dict(word="Jesus", pos="name", senses=[dict(glosses=["Jesus"])])
            db.execute("INSERT INTO dictionary_entries VALUES('s',1,'jesus',?)", (json.dumps(data),))
        db.close()
        dna = ai_core.dictionary(self.home / "dictionaries.sqlite", "de", "Jesus", self.sentence)["dna_sha256"]
        links.load(self.net, dict(self.a, dna=dna))
        links.load(self.net, dict(self.b, dna=dna))
        base = [sys.executable, "-B", ai_core.__file__, "--home", str(self.home)]
        out = subprocess.check_output(base + ["study", "--source", "test"], input="1\nja\n", text=True)
        self.assertIn('"lesson_version": 1', out)
        self.assertIn('"network_version": 2', out)
        self.assertEqual(json.loads(subprocess.check_output(base + ["plan"]))["missing"], [])
