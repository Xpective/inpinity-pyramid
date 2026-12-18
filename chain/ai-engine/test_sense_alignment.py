import json
from pathlib import Path
import sqlite3
import subprocess
import sys
import tempfile
import unittest

from knowledge.sense_alignment import build, summary, match_kind
from sense_alignment_lab import run


class AlignmentTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.home = Path(tmp.name)
        self.path = self.home / "dictionaries.sqlite"
        self.db = sqlite3.connect(self.path)
        self.addCleanup(self.db.close)
        self.db.execute("CREATE TABLE dictionary_sources(id,digest,language,attribution)")
        self.db.execute("CREATE TABLE dictionary_entries(source,line,normalized,payload)")
        self.group = dict(en="peace", de="Frieden", grc="εἰρήνη", he="שלום")
        for lang in self.group:
            self.db.execute("INSERT INTO dictionary_sources VALUES(?,?,?,?)", (lang, "hash", lang, "credit"))

    def add(self, line, items, word="peace"):
        self.db.execute("INSERT INTO dictionary_entries VALUES(?,?,?,?)",
                        ("en", line, word.casefold(), json.dumps(dict(word=word, translations=items))))

    def item(self, lang, label="absence of war", word=None):
        return dict(code=lang, word=word or self.group[lang], sense=label)

    def test_exact_with_duplicates(self):
        self.add(1, [self.item(k) for k in ("de", "de", "he", "grc")])
        r = build(self.db, self.group)
        self.assertEqual(summary(r)["all_three_exact"], 1)
        self.assertEqual(len(r["english"][0]["labels"][0]["links"]), 4)
        self.assertEqual(summary(r)["missing"], ["de", "grc", "he"])

    def test_no_pooling(self):
        self.add(1, [self.item("he"), self.item("de", "greeting"), self.item("grc", "")])
        self.add(2, [self.item("grc")])
        self.add(3, [self.item("grc"), self.item("he")], "Peace")
        r = summary(build(self.db, self.group))
        self.assertEqual(r["shared_labels"], 0)
        self.assertEqual(r["unlabelled_languages"], ["grc"])

    def test_marks(self):
        self.add(1, [self.item("he", word="שָׁלוֹם"), self.item("grc"), self.item("de")])
        r = summary(build(self.db, self.group))
        self.assertEqual(r["all_three_exact"], 0)
        self.assertEqual(r["shared_sample"][0]["variants"], ["he"])
        self.assertEqual(match_kind("de", "liebe", "Liebe"), "casefold_only")
        self.assertIsNone(match_kind("he", "שָׁלוֹם?", "שלום"))

    def test_gloss_and_form(self):
        payload = dict(word="שלום", senses=[{"glosses": ["peace", "peace (quiet)"]},
                                           {"glosses": ["peace"], "form_of": [{"word": "x"}]}])
        self.db.execute("INSERT INTO dictionary_entries VALUES('he',1,'שלום',?)", (json.dumps(payload),))
        r = build(self.db, self.group)
        self.assertEqual(summary(r)["local_gloss_senses"]["he"], 1)
        self.assertEqual(len(r["local"]["he"]["gloss_hits"]), 2)
        self.assertEqual(summary(r)["shared_labels"], 0)

    def test_bounds(self):
        for i in range(21):
            self.add(i, [])
        self.assertEqual(summary(build(self.db, self.group))["truncated"], ["en"])
        with self.assertRaises(ValueError):
            build(self.db, dict(self.group, he=" "))

    def test_default_batch(self):
        self.add(1, [self.item("he"), self.item("de")])
        self.db.commit()
        before = self.path.read_bytes()
        cmd = [sys.executable, "-B", str(Path(__file__).with_name("sense_alignment_lab.py")),
               "--home", str(self.home)]
        first, replay = [json.loads(subprocess.check_output(cmd)) for _ in range(2)]
        self.assertEqual(first["matched_existing"], 0)
        self.assertEqual(replay["matched_existing"], 7)
        self.assertEqual(first["batch"], replay["batch"])
        self.assertEqual(first["groups"][2]["shared_labels"], 1)
        self.assertEqual(self.path.read_bytes(), before)

    def test_tamper(self):
        result = run(self.home, [self.group])
        path = self.home / "sense-alignments" / (result["groups"][0]["sha256"] + ".json")
        path.write_text("{}")
        with self.assertRaises(ValueError):
            run(self.home, [self.group])
        self.assertEqual(path.read_text(), "{}")
