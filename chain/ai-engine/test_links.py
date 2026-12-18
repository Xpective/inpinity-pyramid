import json
from pathlib import Path
import sqlite3
import subprocess
import sys
import tempfile
import unittest

import ai_core
from knowledge import dialog, links, proofs
from knowledge.learning_core import transact


def lookup(*args):
    return {"candidates": [dict(sense="name", pos="name", origin={"line": 1087}, glosses=["Jesus"])],
            "raw_example_suggestion": None, "example_suggestion": None, "dna_sha256": "a"*64}


class LinkTests(unittest.TestCase):
    def setUp(self):
        d = tempfile.TemporaryDirectory()
        self.addCleanup(d.cleanup)
        self.home = Path(d.name)
        self.path = self.home / "learning-core" / "links.sqlite"
        self.lessons = self.path.with_name("lessons.sqlite")
        self.item = links.edge("de", "Jesus", "script_form", "grc", "Ἰησοῦς", "me", "example")

    def cli(self, *args):
        return json.loads(subprocess.check_output([sys.executable, "-B", ai_core.__file__,
                                                   "--home", str(self.home), *args]))

    def turn(self, *answers, fetch=lookup):
        inputs = iter(answers)
        dialog.turn(self.lessons, fetch, "sergej", "de", "Jesus", "Jesus Christus ist der Sohn Gottes",
                    lambda _: next(inputs), lambda line: None)

    def test_numeric(self):
        self.assertEqual(self.item["calculation"]["total"], 888)
        self.assertEqual([x[1] for x in self.item["calculation"]["letters"]], [10, 8, 200, 70, 400, 200])
        self.assertEqual(links.number("he", "שָׁלוֹם")["total"], 376)
        self.assertEqual(links.number("grc", "λόγος")["total"], 373)
        self.assertEqual({x["total"] for x in links.proposals("de", "Liebe")}, {93, 13})

    def test_invalid_script(self):
        for lang, word in (("de", "Jesus"), ("he", "שלוםX"), ("grc", "ΙH"), ("grc", "888")):
            with self.assertRaises(ValueError):
                links.number(lang, word)

    def test_dialog_full(self):
        self.turn("888", "ja", "satz", "Johannes 3,16", "ja", "1", "ja")
        state = self.cli("audit")
        self.assertEqual((state["version"], state["network"]["version"]), (1, 2))
        result = self.cli("ask", "--word", "Jesus", "--sentence", "Jesus Christus ist der Sohn Gottes")
        self.assertEqual(result["answer"], "name")
        self.assertEqual(len(result["links"]), 2)
        self.assertEqual(result["links"][1]["subject"], "Jesus Christus")
        self.assertEqual(result["links"][1]["value"], "der Sohn Gottes")
        self.assertEqual(result["links"][1]["locator"], "Johannes 3,16")

    def test_skip(self):
        self.turn("887", "888", "nein", "satz", "", "")
        self.assertFalse(self.path.exists())
        self.assertFalse(self.lessons.exists())

    def test_separate(self):
        self.turn("zahl 888", "ja", "")
        self.assertEqual(transact(self.lessons)[0].state()["version"], 0)
        self.assertEqual(len(self.cli("links", "--word", "Ἰησοῦς")["links"]), 1)
        self.assertEqual(self.cli("links", "--total", "887")["links"], [])

    def test_stale(self):
        reports = iter([lookup(), dict(lookup(), dna_sha256="b"*64)])
        with self.assertRaises(ValueError):
            self.turn("888", "ja", fetch=lambda *_: next(reports))
        self.assertFalse(self.path.exists())

    def test_dedup_and_proof(self):
        g = links.load(self.path, self.item)
        again = links.load(self.path, self.item, g.head)
        self.assertEqual(g.head, again.head)
        proof = self.cli("links", "--proof", "1")
        self.assertTrue(proofs.verify(proof, g.tree.root()))
        with self.assertRaises(ValueError):
            links.load(self.path, self.item, links.START)

    def test_conflict_and_withdraw(self):
        links.load(self.path, self.item)
        other = dict(self.item, source="other", stance="denies")
        self.assertEqual(links.load(self.path, other).query()["conflicts"], 1)
        g = links.load(self.path, dict(other, stance="withdraw"))
        self.assertEqual(g.query()["conflicts"], 0)
        self.assertEqual(len(g.query(history=True)["links"]), 3)
        self.assertEqual(len(g.query()["links"]), 1)

    def test_tamper(self):
        links.load(self.path, self.item)
        db = sqlite3.connect(self.path)
        with db:
            db.execute("UPDATE links SET payload=replace(payload,'888','889')")
        db.close()
        with self.assertRaises(ValueError):
            links.load(self.path)

    def test_no_equivalence(self):
        links.load(self.path, self.item)
        g = links.load(self.path, links.edge("grc", "ΩΠΗ", "script_form", "grc", "ΩΠΗ", "me", "test"))
        self.assertEqual(len(g.query(total=888)["links"]), 2)
        self.assertEqual(len(g.query("Jesus")["links"]), 1)
        self.assertEqual(g.query("ΩΠΗ")["links"][0]["subject"], "ΩΠΗ")

    def test_statement_cli(self):
        args = ["link", "--subject", "Jesus Christus", "--predicate", "ist", "--value",
                "der Sohn Gottes", "--source", "me", "--locator", "Johannes 3,16"]
        self.cli(*args)
        self.assertEqual(self.cli(*args)["version"], 1)
        self.assertEqual(self.cli("links", "--word", "der Sohn Gottes")["links"][0]["source"], "me")

    def test_sandbox_cli(self):
        db = sqlite3.connect(self.home / "dictionaries.sqlite")
        with db:
            db.execute("CREATE TABLE dictionary_sources(id,digest,language,attribution)")
            db.execute("CREATE TABLE dictionary_entries(source,line,normalized,payload)")
            db.execute("INSERT INTO dictionary_sources VALUES('s','digest','de','credit')")
            data = dict(word="Jesus", pos="name", senses=[dict(glosses=["Jesus"])])
            db.execute("INSERT INTO dictionary_entries VALUES('s',1087,'jesus',?)", (json.dumps(data),))
        db.close()
        output = subprocess.check_output([sys.executable, "-B", ai_core.__file__, "--home", str(self.home),
                                          "dialog", "--source", "me", "--sandbox"], text=True,
                                         input="python -B ai_core.py audit\nde\nJesus\nJesus Christus ist der Sohn Gottes\n"
                                               "888\nja\nsatz\nJohannes 3,16\nja\n1\nja\n\n")
        self.assertIn("10 + 8 + 200 + 70 + 400 + 200 = 888", output)
        self.assertIn('"link_version": 2', output)
        self.assertIn('"version": 1', output)
        self.assertFalse(self.path.exists())
        self.assertFalse(self.lessons.exists())
