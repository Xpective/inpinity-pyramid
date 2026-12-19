import tempfile
import unittest
from pathlib import Path
from dictionaries.registry import Registry
from knowledge import numeric_index as ni, pyramid_word_context as wc

class WordContextTests(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.home=Path(tmp.name)
        reg=Registry(self.home/"dictionaries.sqlite")
        with reg.db:
            reg.db.executemany("INSERT INTO dictionary_sources VALUES(?,?,?,?)",
                               [("a","a"*64,"de","fixture"),("b","b"*64,"he","fixture"),("c","c"*64,"grc","fixture")])
            reg.db.executemany("INSERT INTO dictionary_entries VALUES(?,?,?,?,?)",
                               [("a",1,"boom","boom","{}"),("a",2,"boom","boom","{}"),
                                ("a",3,"cool","cool","{}"),("b",1,"אדם","אדם","{}"),
                                ("c",1,"Ἰησοῦς","ἰησοῦς","{}")])
        reg.close()
        for lang in wc.LANGUAGES:
            ni.run(self.home,"build",lang)

    def test_sum_and_provenance(self):
        r=wc.run(self.home,"45")
        self.assertEqual(len(r["groups"]),3)
        w=r["groups"][0]["displayed_words"][0]
        self.assertEqual(w["entry_lines"],[1,2])
        self.assertEqual(w["fields"],["sum"])
        self.assertEqual(w["letters"],[dict(letter=c,value=v) for c,v in zip("boom",[2,15,15,13])])
        self.assertEqual(r["groups"][2]["displayed_words"][0]["word"],"אדם")

    def test_full_code_and_greek(self):
        r=wc.run(self.home,"2151513")
        self.assertEqual(r["groups"][0]["displayed_words"][0]["fields"],["digits"])
        w=wc.run(self.home,"888")["groups"][1]["displayed_words"][0]
        self.assertEqual([x["value"] for x in w["letters"]],[10,8,200,70,400,200])
        self.assertEqual(w["code"],"10820070400200")

    def test_readonly_and_invalid(self):
        paths=[self.home/"dictionaries.sqlite",self.home/"numeric-index"/"index.sqlite"]
        before=[p.read_bytes() for p in paths]
        r=wc.run(self.home,"45")
        self.assertFalse(r["semantic_evidence"])
        self.assertFalse(r["learning_mutated"])
        self.assertEqual(before,[p.read_bytes() for p in paths])
        with self.assertRaises(ValueError):
            wc.run(self.home,"x")
