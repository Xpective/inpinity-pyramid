import unittest
import sqlite3
import json
from knowledge.word_relations import build

class RelationsTests(unittest.TestCase):
    def setUp(self):
        self.db=sqlite3.connect(":memory:")
        self.db.execute("CREATE TABLE dictionary_sources(id,digest,language,attribution)")
        self.db.execute("CREATE TABLE dictionary_entries(source,line,normalized,payload)")
        for lang,word,translations in [
            ("de","Haus",[{"code":"en","word":"house"},{"code":"en","word":"missing"}]),
            ("en","house",[{"code":"de","word":"Haus"}])]:
            self.db.execute("INSERT INTO dictionary_sources VALUES(?,?,?,?)",(lang,"digest",lang,"source"))
            self.db.execute("INSERT INTO dictionary_entries VALUES(?,?,?,?)",(lang,1,word.casefold(),json.dumps({"word":word,"translations":translations})))
    def tearDown(self):
        self.db.close()
    def test_evidence(self):
        r=build(self.db,"Haus","de",["en"])
        self.assertEqual([x["evidence_level"] for x in r["relations"]],["reciprocal_listing","source_only"])
        self.assertEqual(r,build(self.db,"Haus","de",["en","en"]))
    def test_bounds(self):
        self.assertTrue(build(self.db,"Haus","de",["en"],1)["limit_reached"])
        self.assertEqual(build(self.db,"Haus","de",["he"])["relations"],[])
        with self.assertRaises(ValueError):
            build(self.db,"Haus","de",[],1)
    def test_diagnostics(self):
        from knowledge.word_relations import diagnostics
        for i, data in enumerate([{}, {"translations": None}, {"translations": [None, {}],
                                  "senses": [{"translations": [1]}]}], 2):
            self.db.execute("INSERT INTO dictionary_entries VALUES(?,?,?,?)",
                            ("de", i, "haus", json.dumps(dict(data, word="Haus"))))
        self.assertTrue(diagnostics(self.db,"Haus","de",["en"],1)["more_entries"])
        rows = diagnostics(self.db,"Haus","de",["he"])["entries"]
        self.assertEqual(rows[0]["codes"], {"en": 2})
        self.assertEqual(rows[0]["requested"], 0)
        self.assertEqual([r["field"] for r in rows], ["list","absent","malformed","list"])
        self.assertEqual(rows[3]["invalid"], 2)
        self.assertEqual(rows[3]["senses_with_translations"], 1)
        self.assertEqual(len(build(self.db,"Haus","de",["en"])["relations"]), 2)
