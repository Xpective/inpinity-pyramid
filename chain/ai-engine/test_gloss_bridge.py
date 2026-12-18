import json
from pathlib import Path
import sqlite3
import subprocess
import sys
import tempfile
import unittest

from gloss_bridge_lab import run
from knowledge import word_dna, gloss_bridge
from pyramid_language import commitment


class GlossBridgeTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.home = Path(tmp.name)
        self.db = sqlite3.connect(self.home / "dictionaries.sqlite")
        self.addCleanup(self.db.close)
        self.db.execute("CREATE TABLE dictionary_sources(id,digest,language,attribution)")
        self.db.execute("CREATE TABLE dictionary_entries(source,line,normalized,payload)")
        for lang in ("de", "en"):
            self.db.execute("INSERT INTO dictionary_sources VALUES(?,?,?,?)", (lang, "hash", lang, "credit"))
        self.add("de", 1, "Bank", senses=[{"glosses": ["bench, seat"]}, {"glosses": ["seat"]}])
        self.add("en", 2, "seat", translations=[
            {"word": "Bank", "code": "de", "sense": "furniture"},
            {"word": "banc", "code": "fr", "sense": "furniture"},
            {"word": "siège", "code": "fr", "sense": "office"},
            {"word": "sedia", "code": "it"}])
        self.add("en", 3, "seat", translations=[{"word": "lieu", "code": "fr"}])
        self.probe = dict(word="Bank", language="de", targets=["en", "fr", "it"])

    def add(self, lang, line, word, **payload):
        self.db.execute("INSERT INTO dictionary_entries VALUES(?,?,?,?)",
                        (lang, line, word.casefold(), json.dumps(dict(payload, word=word))))

    def dna(self):
        return word_dna.build(self.db, **self.probe)

    def test_sense_provenance(self):
        dna = self.dna()
        digest = commitment(dna)
        report = gloss_bridge.build(self.db, dna)
        self.assertEqual(digest, commitment(dna))
        self.assertEqual(dna["layers"]["relations"]["relations"], [])
        seat = report["pivots"][1]
        self.assertEqual({s["sense"] for s in seat["from"]}, set(dna["layers"]["inventory"]["sense_ids"]))
        self.assertEqual(seat["entries"][0]["origin"]["line"], 2)
        self.assertEqual(seat["entries"][0]["back"][0]["index"], 0)
        self.assertEqual(seat["entries"][1]["back_count"], 0)

    def test_no_cross_sense_promotion(self):
        r = gloss_bridge.build(self.db, self.dna())
        hits = gloss_bridge.summary(r)["back_listings"]
        self.assertEqual(len(hits), 1)
        self.assertEqual(hits[0]["same_label_proposals"]["fr"], ["banc"])
        self.assertFalse(hits[0]["same_label_proposals"]["it"])

    def test_bounds_and_replay(self):
        for i in range(12):
            self.add("en", 10+i, "bench")
        dna = self.dna()
        r = gloss_bridge.build(self.db, dna, 1)
        self.assertTrue(r["more_terms"])
        self.assertTrue(r["pivots"][0]["more_entries"])
        self.assertEqual(len(r["pivots"][0]["entries"]), 10)
        self.assertEqual(r, gloss_bridge.build(self.db, dna, 1))
        with self.assertRaises(ValueError):
            gloss_bridge.build(self.db, dna, 41)

    def test_no_definition_mining(self):
        self.add("de", 2, "Bank", senses=[{"glosses": ["a place where one sits", None, "x?", ""]}])
        self.assertEqual([p["term"] for p in gloss_bridge.build(self.db, self.dna())["pivots"]],
                         ["bench", "seat"])

    def test_tamper(self):
        with self.assertRaises(ValueError):
            run(self.db, None, self.home, dict(self.probe, expected="wrong"))
        r = run(self.db, None, self.home, self.probe)
        path = self.home / "word-dna" / (r["dna"] + ".json")
        path.write_text("{}")
        with self.assertRaises(ValueError):
            run(self.db, None, self.home, self.probe)
        self.assertEqual(path.read_text(), "{}")

    def test_batch(self):
        self.db.commit()
        path = self.home / "queries.json"
        path.write_text(json.dumps([dict(self.probe, expected=commitment(self.dna()))]))
        cli = [sys.executable, "-B", str(Path(__file__).with_name("gloss_bridge_lab.py")),
               "--home", str(self.home), "--probes", str(path)]
        before = (self.home / "dictionaries.sqlite").read_bytes()
        first, second = [json.loads(subprocess.check_output(cli)) for _ in range(2)]
        self.assertFalse(first["matched_existing"])
        self.assertTrue(second["matched_existing"])
        self.assertEqual(first["bridge"], second["bridge"])
        self.assertEqual(before, (self.home / "dictionaries.sqlite").read_bytes())

    def test_late_label(self):
        items = [{"word": "x", "code": "fr"}] * 8
        items += [{"word": "banc", "code": "fr", "sense": "furniture"},
                  {"word": "Bank", "code": "de", "sense": "furniture"}]
        self.add("en", 4, "bench", translations=items)
        r = gloss_bridge.build(self.db, self.dna())
        summary = gloss_bridge.summary(r)
        self.assertEqual(summary["english_entries_with_translations"], 3)
        self.assertEqual(summary["back_listings"][0]["same_label_proposals"]["fr"], ["banc"])
        self.assertEqual(len(r["pivots"][0]["entries"][0]["proposals"]["fr"]), 5)
