import sqlite3
import unittest
from unittest.mock import patch
from knowledge import dictionary_reverse as dr
from dictionaries.registry import Registry
from pyramid_language import commitment


class ReverseTests(unittest.TestCase):
    def setUp(self):
        registry=Registry(":memory:")
        self.addCleanup(registry.close)
        self.db=registry.db
        self.db.executemany("INSERT INTO dictionary_sources VALUES(?,?,?,?)",
                            [("a","a"*64,"de","fixture"),("b","b"*64,"de","other"),
                             ("c","c"*64,"he","other language")])
        self.db.executemany("INSERT INTO dictionary_entries VALUES(?,?,?,?,?)",
                            [("a",1,"cabd","cabd","{}"),("a",2,"ä","ä","{}"),
                             ("a",3,"ab","ab","{}"),("a",4,"zzz","zzz","{}"),
                             ("b",1,"cabd","cabd","{}")])
        self.db.commit()
        self.pi,self.phi="312456789","161803398"

    def test_discovery(self):
        before=self.db.total_changes
        r=dr.build(self.db,self.pi,self.phi,"de",rows=3)
        self.assertEqual(r["scanned"],4)
        self.assertEqual(r["skipped"],2)
        hit=next(x for x in r["results"] if x["word"]=="cabd")
        self.assertEqual(hit["fields"],["digits"])
        self.assertEqual(hit["sample"]["target"],"3124")
        self.assertEqual(self.db.total_changes,before)
        self.assertFalse(r["learning_mutated"])
        self.assertEqual(r["report_sha256"],commitment({k:v for k,v in r.items() if k!="report_sha256"}))

    def test_sum_separate(self):
        r=dr.build(self.db,self.pi,self.phi,"de",digits="10",rows=3)
        self.assertEqual(r["matching_dictionary_entries"],1)
        self.assertEqual(r["results"][0]["fields"],["sum"])
        self.assertEqual(len(r["target_paths"]),30)

    def test_cursor(self):
        with patch.object(dr,"PAGE",2):
            r=dr.build(self.db,self.pi,self.phi,"de",rows=3)
            self.assertEqual(r["next_after_line"],2)
            nxt=dr.build(self.db,self.pi,self.phi,"de",source=r["source"],after_line=2,rows=3)
            self.assertEqual(nxt["scanned"],2)
            self.assertIsNone(nxt["next_after_line"])

    def test_source_scope(self):
        self.assertEqual(dr.build(self.db,self.pi,self.phi,"de",source="b",rows=3)["scanned"],1)
        for kwargs in ({"source":"c"},{"after_line":1},{"after_line":True},{"digits":"00x"},{"rows":31}):
            with self.assertRaises(ValueError):
                dr.build(self.db,self.pi,self.phi,"de",**kwargs)

    def test_absent_word_still_checks_target(self):
        r=dr.build(self.db,self.pi,self.phi,"de",digits="312",rows=3)
        self.assertEqual(r["matching_dictionary_entries"],0)
        self.assertTrue(any(p["hits"] for p in r["target_paths"]))
