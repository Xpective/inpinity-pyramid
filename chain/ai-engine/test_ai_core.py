import json
from pathlib import Path
import sqlite3
import subprocess
import sys
import tempfile
import unittest

import ai_core
from knowledge import proofs
from knowledge.learning_core import Core, transact


class CoreTests(unittest.TestCase):
    def setUp(self):
        d = tempfile.TemporaryDirectory()
        self.addCleanup(d.cleanup)
        self.home = Path(d.name)
        self.path = self.home / "learning-core" / "lessons.sqlite"
        self.a = ai_core.read_cases(ai_core.DATA / "core_lessons.json")[0]
        self.fixed = dict(self.a, id="fixed", label="Geldinstitut")

    def cli(self, *args):
        return json.loads(subprocess.check_output(
            [sys.executable, "-B", ai_core.__file__, "--home", str(self.home), *args]))

    def test_isolated_demo(self):
        d = self.cli("demo")
        self.assertEqual([d[k]["correct"] for k in ("initial", "trained", "corrected")], [0, 4, 5])
        self.assertEqual(d["corrected"]["abstained"], 1)
        self.assertTrue(d["matched_existing"])
        self.assertFalse(self.path.exists())

    def test_transfer_and_restart(self):
        m, _ = transact(self.path, [self.a])
        q = ("sense", "de", "Bank", "Die Bank vergibt Kredit")
        self.assertEqual(m.predict(*q)["answer"], "Sitzplatz")
        m, changes = transact(self.path, [self.fixed], m.head)
        self.assertEqual(changes[0]["supersedes"], "a")
        saved, _ = transact(self.path, expected=m.head)
        self.assertEqual(saved.predict(*q)["answer"], "Geldinstitut")
        self.assertEqual(saved.predict(*q)["support"][0]["ids"], ["fixed"])

    def test_conflict_and_recovery(self):
        m = Core()
        m.apply(self.a)
        m.apply(dict(self.fixed, source="other"))
        self.assertEqual(m.predict("sense", "de", "Bank", "Kredit bei der Bank!")["reason"], "conflict")
        self.assertIsNone(m.predict("sense", "de", "Bank", "Bank Kredit")["answer"])
        self.assertTrue(m.due()[0]["conflict"])
        m.apply(dict(self.fixed, id="latest"))
        self.assertEqual(m.state()["conflicts"], 0)
        self.assertEqual(m.predict("sense", "de", "Bank", "Bank Kredit")["votes"], {"Geldinstitut": 1})

    def test_tie(self):
        m = Core()
        m.apply(self.a)
        m.apply(dict(self.fixed, sentence="Geld bei der Bank"))
        self.assertEqual(m.predict("sense", "de", "Bank", "Kredit Geld für Bank")["reason"], "tie")

    def test_isolation(self):
        m = Core()
        m.apply(self.a)
        for q in (("pos", "de", "Bank"), ("sense", "en", "Bank"), ("sense", "de", "Kredit")):
            self.assertIsNone(m.predict(*q, self.a["sentence"])["answer"])
        with self.assertRaises(ValueError):
            m.apply(dict(self.fixed, sentence="Bank Bank"))

    def test_repeated_id_and_rollback(self):
        m, changes = transact(self.path, [self.a, self.a])
        self.assertTrue(changes[-1]["replayed"])
        with self.assertRaises(ValueError):
            transact(self.path, [self.fixed, dict(self.a, label="conflict")])
        self.assertEqual(transact(self.path)[0].state(), m.state())

    def test_anchor(self):
        transact(self.path, [self.a])
        with self.assertRaises(ValueError):
            transact(self.path, [self.fixed], Core().head)
        self.assertEqual(transact(self.path)[0].state()["version"], 1)

    def test_tamper(self):
        transact(self.path, [self.a])
        db = sqlite3.connect(self.path)
        self.addCleanup(db.close)
        with db:
            db.execute("UPDATE lessons SET payload=?", (json.dumps(self.fixed),))
        with self.assertRaises(ValueError):
            transact(self.path)

    def test_proof(self):
        m, _ = transact(self.path, [self.a, self.fixed])
        p = m.proof("a")
        self.assertTrue(proofs.verify(p, m.state()["root"]))
        p["record"][1] = "fixed"
        self.assertFalse(proofs.verify(p, m.state()["root"]))

    def test_leakage(self):
        m = Core()
        m.apply(self.a)
        with self.assertRaises(ValueError):
            m.exam([dict(self.fixed, sentence="KREDIT bei der Bank!", task="pos")])
        with self.assertRaises(ValueError):
            Core().exam([self.a, self.fixed])

    def test_review(self):
        m = Core()
        m.apply(self.a)
        self.assertEqual(len(m.due()), 1)
        m.apply(dict(self.a, id="again"))
        self.assertEqual(m.due(), [])
        m.apply(self.fixed)
        self.assertEqual(m.due()[0]["reviews"], 3)

    def test_completion(self):
        m = Core()
        m.apply(self.a)
        m.apply(dict(self.fixed, word="Kasse", sentence="Geld bei der Kasse"))
        self.assertIsNone(m.complete("de", "bei der")["next"])
        self.assertEqual(m.complete("de", "Kredit")["next"], "bei")
        self.assertIsNone(m.complete("en", "Kredit")["next"])

    def test_dictionary_feedback(self):
        path = self.home / "dictionaries.sqlite"
        db = sqlite3.connect(path)
        with db:
            db.execute("CREATE TABLE dictionary_sources(id,digest,language,attribution)")
            db.execute("CREATE TABLE dictionary_entries(source,line,normalized,payload)")
            db.execute("INSERT INTO dictionary_sources VALUES('s','digest','de','credit')")
            entry = {"word": "Bank", "pos": "noun", "senses": [{"glosses": ["bench"]}]}
            db.execute("INSERT INTO dictionary_entries VALUES('s',1,'bank',?)", (json.dumps(entry),))
        db.close()
        original = path.read_bytes()
        args = ["--word", "Bank", "--sentence", "Bank im Park"]
        result = self.cli("ask", "--dictionary", *args)
        self.assertIsNone(result["answer"])
        sense = result["dictionary"]["candidates"][0]["sense"]
        self.cli("learn", *args, "--sense-id", sense, "--id", "lesson", "--source", "me")
        new = self.cli("ask", "--dictionary", "--word", "Bank", "--sentence", "Eine Bank im Park")
        self.assertEqual(new["learned_candidate"]["glosses"], ["bench"])
        self.assertEqual(path.read_bytes(), original)

    def test_history(self):
        m, _ = transact(self.path, [self.a, self.fixed, dict(self.a, id="third", source="other")])
        self.assertEqual([x["active"] for x in m.history("a")], [False, True, True])
        self.assertEqual(self.cli("history", "--id", "fixed"), m.history("a"))

    def test_exam_read_only(self):
        m, _ = transact(self.path, [self.a])
        result = self.cli("exam", "--file", str(ai_core.DATA / "core_exam.json"))
        self.assertEqual(result["head"], m.head)
        self.assertEqual(self.cli("audit"), m.state())
