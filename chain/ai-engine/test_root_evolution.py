import unittest
import sqlite3
import hashlib
import json
from knowledge.root_evolution import build,hypotheses

class RootEvolutionTests(unittest.TestCase):
    def setUp(self):
        self.db=sqlite3.connect(":memory:")
        self.h=sqlite3.connect(":memory:")
        self.db.execute("CREATE TABLE dictionary_sources(id,digest,language,attribution)")
        self.db.execute("CREATE TABLE dictionary_entries(source,line,normalized,payload)")
        self.db.execute("INSERT INTO dictionary_sources VALUES('s','digest','de','source')")
        self.db.execute("INSERT INTO dictionary_entries VALUES('s',1,'liebe',?)",
            (json.dumps({"word":"Liebe","etymology_text":"source origin","senses":[{"form_of":[{"word":"lieb"}]}]}),))
        self.h.execute("CREATE TABLE historical_pages(pdf,page,source,text,digest)")
        self.h.execute("INSERT INTO historical_pages VALUES('p',1,'Schade','liebe',?)",
                       (hashlib.sha256(b"liebe").hexdigest(),))
    def tearDown(self):
        self.db.close()
        self.h.close()
    def test_source_links(self):
        r=build(self.db,self.h,"Liebe","de",["liebe"])
        self.assertEqual(r["entries"][0]["form_of"][0]["target"]["word"],"lieb")
        self.assertEqual(len(r["historical_matches"]),1)
        self.assertEqual(r,build(self.db,self.h,"Liebe","de",["liebe","liebe"]))
    def test_tamper(self):
        self.h.execute("UPDATE historical_pages SET digest='bad'")
        with self.assertRaises(ValueError):
            build(self.db,self.h,"Liebe","de",["liebe"])
    def test_hypotheses(self):
        edges=[{"parent":a,"child":b,"source":"s","locator":"1"} for a,b in [("a","b"),("b","a")]]
        r=hypotheses(edges,"a")
        self.assertEqual(len(r["edges"]),1)
        self.assertEqual(r["edges"][0]["status"],"hypothesis")
