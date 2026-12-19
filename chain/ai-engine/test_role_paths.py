import json
import subprocess
import sys
import unittest
from unittest.mock import patch

import test_role_definitions as fixtures
from ai_core import DATA
from knowledge import role_paths as paths
from pyramid_language import commitment


class PathTests(unittest.TestCase):
    def setUp(self):
        self.f = fixtures.DefinitionTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()
        self.db = self.f.db
        self.lex = paths.Lexicon(self.db)
        self.line = 20

    def add(self, word, pos="noun", senses=None):
        self.line += 1
        data = dict(word=word, pos=pos, senses=senses or [])
        self.db.execute("INSERT INTO dictionary_entries VALUES('s',?,?,?)",
                        (self.line, word.lower(), json.dumps(data)))

    def test_comma(self):
        for w in ("soft", "legless", "short", "thick"):
            self.add(w, "adj")
        for w in ("soft", "larva", "short", "man"):
            self.add(w)
        self.assertEqual(paths.head(self.lex, "soft", "A soft, legless larva of a fly."), "larva")
        self.assertEqual(paths.head(self.lex, "short", "A short, thick man."), "man")

    def test_fragment(self):
        self.add("curves")
        self.assertIsNone(paths.head(self.lex, "of several plane curves", "Any of several plane curves."))

    def test_multiword(self):
        for w in ("input device", "device", "insect"):
            self.add(w)
        self.assertEqual(paths.head(self.lex, "input device", "An input device."), "input device")
        self.assertEqual(paths.head(self.lex, "flying insect", "A flying insect."), "insect")

    def test_chain(self):
        self.f.add(senses=[dict(glosses=["A mammal."])])
        self.add("mammal", senses=[dict(glosses=["An animal with hair."])]*3)
        self.add("animal")
        result = paths.build(self.db, self.f.result())
        row = next(r for r in result["rows"] if r["term"] == "mouse")
        self.assertEqual(row["middle"], "mammal")
        self.assertEqual([x["end"] for x in row["extensions"]], ["animal"])
        self.assertFalse(result["alignment_verified"] or result["activated"])

    def test_cycle(self):
        self.add("mouse")
        self.add("mammal", senses=[dict(hypernyms=[dict(word="mouse"),dict(word="mammal")])])
        self.assertEqual(list(paths.extensions(self.lex,"mouse","mammal")), [])

    def test_explicit(self):
        self.add("animal")
        self.add("mammal", senses=[dict(hypernyms=[dict(word="animal")])])
        self.assertEqual(next(paths.extensions(self.lex,"mouse","mammal"))["via"], "hypernym")

    def test_pos(self):
        self.add("fly", "verb")
        self.add("FLY")
        self.assertIsNone(paths.head(self.lex, "fly", "A fly."))

    def test_budget(self):
        with patch.dict(paths.POLICY, max_terms=1):
            self.lex.get("mouse")
            self.lex.get("animal")
            self.assertEqual(self.lex.deferred, {"animal"})

    def test_tamper(self):
        report = self.f.result()
        report["rows"].pop()
        with self.assertRaises(ValueError):
            paths.build(self.db, report)

    def test_cli(self):
        exam = self.f.f.f.exam
        cmd = [sys.executable, "-B", str(DATA.parent / "ai_core.py"), "--home",
               str(self.f.f.f.f.home), "role-exam", "paths", "--exam-id", "new",
               "--prediction-sha256", exam.pin]
        report = json.loads(subprocess.check_output(cmd))
        self.assertEqual(report["definitions_sha256"], exam.f.stage("definitions", pin=exam.pin)["report_sha256"])
        self.assertEqual(report.pop("report_sha256"), commitment(report))
