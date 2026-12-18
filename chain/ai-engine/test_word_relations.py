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
