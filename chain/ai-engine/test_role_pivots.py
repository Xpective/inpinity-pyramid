import json
import sqlite3
import subprocess
import sys
import unittest

import test_role_relations as fixtures
from ai_core import DATA
from knowledge import role_gaps, role_pivots as rp
from pyramid_language import commitment


class PivotTests(unittest.TestCase):
    def setUp(self):
        self.f = fixtures.RelationsTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()
        self.exam = self.f.f.f.f
        self.db = sqlite3.connect(":memory:")
        self.addCleanup(self.db.close)
        self.db.execute("CREATE TABLE dictionary_sources(id,digest,language,attribution)")
        self.db.execute("CREATE TABLE dictionary_entries(source,line,normalized,payload)")
        self.db.execute("INSERT INTO dictionary_sources VALUES('s','digest','en','credit')")

    def add(self, line=1, **opts):
        data = dict(word="mouse", pos="noun", translations=[dict(code="de", word="Maus")],
                    senses=[dict(hypernyms=[dict(word="rodent")]),
                            dict(hypernyms=[dict(word="input device")])])
        data.update(opts)
        self.db.execute("INSERT INTO dictionary_entries VALUES('s',?,'mouse',?)", (line,json.dumps(data)))

    def stage(self):
        return self.exam.f.stage("pivots", pin=self.exam.pin)

    def test_cli(self):
        cmd = [sys.executable, "-B", str(DATA.parent / "ai_core.py"), "--home",
               str(self.f.home), "role-exam", "pivots", "--exam-id", "new",
               "--prediction-sha256", self.exam.pin]
        self.assertEqual(json.loads(subprocess.check_output(cmd)), self.stage())

    def test_binding(self):
        r = self.stage()
        self.assertEqual(r["gaps_sha256"], role_gaps.build(self.f.report())["report_sha256"])
        self.assertEqual(r.pop("report_sha256"), commitment(r))
        self.assertFalse(r["automatic_learning"] or r["alignment_verified"])

    def test_modified(self):
        review = self.f.report()
        review["rows"].pop()
        with self.assertRaises(ValueError):
            rp.build(self.db, review)

    def test_packet(self):
        self.f.f.f.out.write_text("{}")
        with self.assertRaises(ValueError):
            self.stage()

    def test_separate(self):
        self.add()
        review = self.f.report()
        review["vocabulary"]["maus"]["senses"] = [
            dict(sense_id=str(i), glosses=[g]) for i,g in enumerate(["mouse (animal)", "mouse (input device)"])]
        review.pop("report_sha256")
        review["report_sha256"] = commitment(review)
        self.db.execute("PRAGMA query_only=ON")
        result = rp.build(self.db, review)
        rows = [r for r in result["source_gaps"] if r["word"] == "maus"]
        self.assertEqual([r["terms"] for r in rows], [["mouse"], ["mouse"]])
        self.assertNotEqual(rows[0]["sense_id"], rows[1]["sense_id"])
        self.assertEqual(result["noun_hits"], 1)
        self.assertEqual(result["terms_with_links"], 1)
        entry = next(p for p in result["pivots"] if p["term"] == "mouse")["entries"][0]
        self.assertEqual(entry["entry_back_listings"], ["maus"])
        self.assertEqual([s["hypernyms"] for s in entry["linked_senses"]], [["rodent"], ["input device"]])

    def test_empty(self):
        self.assertEqual(rp.probe(self.db, "mouse", {"maus"})["entries"], [])

    def test_pos(self):
        self.add(pos="verb")
        self.add(2, senses=[dict(form_of=["x"], synonyms=[dict(word="test")])],
                 synonyms=[dict(word="ignored")])
        entries = rp.probe(self.db, "mouse", {"maus"})["entries"]
        self.assertEqual(len(entries), 1)
        self.assertEqual(entries[0]["linked_senses"], [])

    def test_filter(self):
        s = dict(synonyms=[dict(word="mouse"), dict(word="Maus", lang_code="de"),
                           dict(word="souris", code="fr"), dict(word="field mouse"), None])
        self.assertEqual(rp.targets(s,"synonyms","mouse"), ["field mouse"])

    def test_terms(self):
        self.assertEqual(list(rp.terms(dict(glosses=["agent noun of forschen: researcher",
                                                    "x"*140, "plural of dog"]))), ["researcher"])

    def test_limits(self):
        for i in range(11):
            self.add(i)
        result = rp.probe(self.db,"mouse", {"maus"})
        self.assertTrue(result["truncated"])
        self.assertEqual(len(result["entries"]), 10)
