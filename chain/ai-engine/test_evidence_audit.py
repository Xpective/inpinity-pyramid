import hashlib
import json
from pathlib import Path
import sqlite3
import tempfile
import unittest

from evidence_audit_lab import run
from knowledge.evidence_audit import historical_contexts, inspect_gap, inspect_senses
from knowledge.sense_alignment import build as align
from sense_alignment_lab import run as snapshot


class AuditTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.home = Path(tmp.name)
        self.groups = json.loads((Path(__file__).parent / "datasets" / "sense_groups.json").read_text())
        self.db = sqlite3.connect(self.home / "dictionaries.sqlite")
        self.hist = sqlite3.connect(self.home / "historical.sqlite")
        self.addCleanup(self.db.close)
        self.addCleanup(self.hist.close)
        self.db.execute("CREATE TABLE dictionary_sources(id,digest,language,attribution)")
        self.db.execute("CREATE TABLE dictionary_entries(source,line,normalized,payload)")
        self.hist.execute("CREATE TABLE historical_pages(pdf,page,source,text,digest)")
        for lang in self.groups[0]:
            self.db.execute("INSERT INTO dictionary_sources VALUES(?,?,?,?)", (lang, "hash", lang, "credit"))
        for i, g in enumerate(self.groups):
            for lang, word in g.items():
                self.add(lang, i, word, [{"glosses": [g["en"]]}])
        self.page(1, "Lichtquelle Licht, LICHT und das Leben. Liebelei.")

    def page(self, i, text):
        self.hist.execute("INSERT INTO historical_pages VALUES(?,?,?,?,?)",
                          ("pdf", i, "source", text, hashlib.sha256(text.encode()).hexdigest()))

    def add(self, lang, line, word, senses, translations=None):
        data = {"word": word, "senses": senses, "translations": translations or []}
        self.db.execute("INSERT INTO dictionary_entries VALUES(?,?,?,?)",
                        (lang, line, word.casefold(), json.dumps(data)))

    def test_reasons(self):
        entries = [dict(source="s", source_sha256="hash", language="grc", word="φῶς", line=3,
                        senses=[{"glosses": ["a source of visible light"]},
                                {"glosses": ["light"], "tags": ["form-of"]},
                                {"raw_glosses": ["light"]}, {"glosses": ["daylight"]}, {},
                                {"glosses": ["light"]}])]
        rows = inspect_senses(entries, "φῶς", "grc", "light")
        self.assertEqual([r["reason"] for r in rows], ["pivot_in_longer_gloss", "form_excluded",
                         "raw_only", "pivot_absent", "no_gloss", "parser_hit"])

    def test_link_and_label(self):
        group = self.groups[3]
        self.add("he", 20, group["he"], [{"alt_of": [{"word": "חוכמה"}]}])
        self.add("he", 21, "חוכמה", [{"glosses": ["wisdom"]}])
        self.add("en", 20, "wisdom", [], [{"word": "Weisheit", "code": "de", "sense": "trait"},
                 {"word": "חוכמה", "code": "he", "sense": "trait"},
                 {"word": "other", "code": "he", "sense": "different"}])
        gap = inspect_gap(self.db, align(self.db, group), "he")
        self.assertEqual(len(gap["links"][0]["parser_hits"]), 1)
        self.assertEqual([x["index"] for x in gap["english_candidates"]], [1])
        self.assertIsNone(gap["english_candidates"][0]["match"])

    def test_boundaries_and_offsets(self):
        r = historical_contexts(self.hist, ["Licht", "Liebe"])["words"]
        self.assertEqual(r["Licht"]["occurrences"], 2)
        self.assertEqual(r["Licht"]["pages"], 1)
        self.assertEqual(r["Liebe"]["occurrences"], 0)
        e = r["Licht"]["examples"][0]
        self.assertEqual(e["context"][e["start"]:e["end"]], "Licht")

    def test_cap(self):
        for i in range(2, 9):
            self.page(i, "Licht")
        data = historical_contexts(self.hist, ["Licht"])["words"]["Licht"]
        self.assertEqual((data["pages"], len(data["examples"])), (8, 5))

    def test_unmatched_tamper(self):
        self.page(2, "other")
        self.hist.execute("UPDATE historical_pages SET digest='bad' WHERE page=2")
        with self.assertRaisesRegex(ValueError, "digest mismatch"):
            historical_contexts(self.hist, ["Licht"])

    def test_empty(self):
        self.hist.execute("DELETE FROM historical_pages")
        with self.assertRaisesRegex(ValueError, "empty historical"):
            historical_contexts(self.hist, ["Liebe"])

    def test_replay_and_snapshot_drift(self):
        self.db.execute("UPDATE dictionary_entries SET payload=? WHERE source='he' AND line=3",
                        (json.dumps({"word": "חכמה", "senses": [{"glosses": ["knowledge"]}]}),))
        self.db.commit()
        self.hist.commit()
        batch = snapshot(self.home, self.groups)["batch"]
        first = run(self.home, self.groups, batch)
        second = run(self.home, self.groups, batch)
        self.assertEqual(first["sha256"], second["sha256"])
        self.assertTrue(second["matched_existing"])
        self.assertEqual([g["word"] for g in first["gaps"]], ["חכמה"])
        self.add("de", 33, "Liebe", [])
        self.db.commit()
        with self.assertRaisesRegex(ValueError, "no longer reproduces"):
            run(self.home, self.groups, batch)
