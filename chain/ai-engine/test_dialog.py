import json
from pathlib import Path
import sqlite3
import subprocess
import sys
import tempfile
import unittest

import ai_core
from knowledge import dialog
from knowledge.learning_core import Core, transact


def candidate(sid, *overlap):
    return dict(sense=sid, overlap=list(overlap), pos="noun", origin={"line": 181}, glosses=[sid])


def lookup(*args):
    return dict(candidates=[candidate("word"), candidate("theological", "ὁ")],
                raw_example_suggestion="theological", example_suggestion=None, dna_sha256="hash")


class DialogTests(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.home = Path(folder.name)
        self.path = self.home / "learning-core" / "lessons.sqlite"
        self.lines = []
        self.lesson = dict(task="sense", language="grc", word="λόγος", sentence="ὁ λόγος",
                           source="one", label="word", id="a")

    def choose(self, *answers, source="one", fetch=lookup):
        it = iter(answers)
        dialog.turn(self.path, fetch, source, "grc", "λόγος", "ὁ λόγος",
                    lambda _: next(it), self.lines.append)

    def test_article_only(self):
        self.assertIsNone(dialog.suggestion("grc", lookup()["candidates"]))
        m = Core()
        m.apply(self.lesson)
        self.assertEqual(m.predict("sense", "grc", "λόγος", "ὁ λόγος")["answer"], "word")
        self.assertIsNone(m.predict("sense", "grc", "λόγος", "ὁ λόγος ἦν")["answer"])
        self.assertEqual(m.predict("sense", "grc", "λόγος", "ὁ λόγος ἦν", legacy=True)["answer"], "word")

    def test_recompute_tie_and_content(self):
        a = candidate("a", "ὁ", "κόσμος")
        b = candidate("b", "κόσμος")
        self.assertIsNone(dialog.suggestion("grc", [a, b]))
        self.assertEqual(dialog.suggestion("grc", [a, candidate("b", "ὁ")]), "a")
        self.assertIsNone(dialog.suggestion("de", [candidate("a", "der", "die")]))

    def test_skip(self):
        self.choose("")
        self.choose("0", "99", "1", "")
        self.choose("2", "nein")
        self.assertFalse(self.path.exists())

    def test_correction(self):
        self.choose("1", "ja")
        self.choose("2", "JA")
        core, _ = transact(self.path)
        self.assertEqual(core.predict("sense", "grc", "λόγος", "ὁ λόγος")["answer"], "theological")
        self.assertEqual(len(core.events), 2)
        self.assertTrue(any("Ersetzt" in x for x in self.lines))

    def test_conflict(self):
        self.choose("1", "ja")
        self.choose("2", "ja", source="two")
        self.assertEqual(transact(self.path)[0].state()["conflicts"], 1)
        self.assertIn("offen", self.lines[-1])

    def test_stale_menu(self):
        reports = iter([lookup(), dict(lookup(), dna_sha256="different")])
        with self.assertRaises(ValueError):
            self.choose("1", "ja", fetch=lambda *_: next(reports))
        self.assertFalse(self.path.exists())

    def test_concurrent_lesson(self):
        def other(*args):
            transact(self.path, [self.lesson])
            return lookup()
        with self.assertRaisesRegex(ValueError, "unexpected ledger"):
            self.choose("2", "ja", fetch=other)
        self.assertEqual(len(transact(self.path)[0].events), 1)

    def test_eof(self):
        answers = iter(["grc", "λόγος", "ὁ λόγος", "1"])
        def read(prompt):
            try:
                return next(answers)
            except StopIteration:
                raise EOFError
        self.assertEqual(dialog.session(self.path, lookup, "one", read, self.lines.append)["version"], 0)
        self.assertFalse(self.path.exists())

    def test_cli_sandbox(self):
        path = self.home / "dictionaries.sqlite"
        db = sqlite3.connect(path)
        with db:
            db.execute("CREATE TABLE dictionary_sources(id,digest,language,attribution)")
            db.execute("CREATE TABLE dictionary_entries(source,line,normalized,payload)")
            db.execute("INSERT INTO dictionary_sources VALUES('s','digest','grc','credit')")
            data = dict(word="λόγος", pos="noun", senses=[dict(glosses=["word"]),
                        dict(glosses=["special"], examples=[dict(text="ὁ λόγος ἦν")])])
            db.execute("INSERT INTO dictionary_entries VALUES('s',181,?,?)", ('λόγος'.casefold(), json.dumps(data)))
        db.close()
        raw = path.read_bytes()
        report = ai_core.dictionary(path, "grc", "λόγος", "ὁ λόγος")
        self.assertTrue(report["raw_example_suggestion"])
        self.assertIsNone(report["example_suggestion"])
        output = subprocess.check_output([sys.executable, "-B", ai_core.__file__, "--home", str(self.home),
                                          "dialog", "--source", "me", "--sandbox"], text=True,
                                         input="grc\nλόγος\nὁ λόγος\n1\nja\ngrc\nλόγος\nὁ λόγος\n\n\n")
        self.assertIn("[gelernt]", output)
        self.assertIn('"version": 1', output)
        self.assertFalse(self.path.exists())
        self.assertEqual(path.read_bytes(), raw)
