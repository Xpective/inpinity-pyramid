import sqlite3
import json
import unittest
from dictionaries.registry import Registry
from knowledge.semantic_bridge import lookup,bridge
from knowledge.statistical_control import count_matches,experiment

class SemanticControlTests(unittest.TestCase):
    def test_bridge(self):
        registry=Registry(":memory:")
        try:
            db=registry.db
            for lang,word,translations in [("de","Haus",[{"code":"en","word":"house"}]),("en","house",[])]:
                db.execute("INSERT INTO dictionary_sources VALUES(?,?,?,?)",(lang,"a"*64,lang,"fixture"))
                db.execute("INSERT INTO dictionary_entries VALUES(?,?,?,?,?)",(lang,1,word,word.casefold(),json.dumps({"word":word,"translations":translations})))
            self.assertEqual(lookup(db,"HAUS","de")[0]["word"],"Haus")
            self.assertEqual(bridge(db,"Haus","de","en")[0]["target_entries"][0]["word"],"house")
        finally:
            registry.close()
    def test_controls(self):
        self.assertEqual(count_matches("1111","2222","11",2,"row","pi"),2)
        a=experiment("1111","2222","12",rows=2,trials=9)
        self.assertEqual(a["observed"],2)
        self.assertEqual(a["p_upper"],1)
        self.assertEqual(a,experiment("1111","2222","12",rows=2,trials=9))
