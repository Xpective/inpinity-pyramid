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

    def test_duplicate_entries_grouped_with_provenance(self):
        self.db.execute("INSERT INTO dictionary_entries VALUES(?,?,?,?,?)",
                        ("a",5,"cabd","cabd","{}"))
        self.db.commit()
        r=dr.build(self.db,self.pi,self.phi,"de",rows=3)
        hits=[x for x in r["results"] if x["word"]=="cabd"]
        self.assertEqual(len(hits),1)
        self.assertEqual(hits[0]["entry_lines"],[1,5])
        self.assertEqual(r["matched_entries"],2)
        self.assertEqual(r["unique_matched_words"],1)
        self.assertEqual(r["distinct_matched_codes"],1)

    def test_case_preserved(self):
        rows=[dict(line=1,word="Haus",code="812119",fields=["digits"]),
              dict(line=2,word="haus",code="812119",fields=["digits"])]
        self.assertEqual(len(dr.group_entries(rows)),2)

    def test_geometry_deduplicates_row_stream_and_reverse(self):
        g=dr.geometry("123456789","123456789",3,"23")
        self.assertEqual(set(g),{(2,3)})
        self.assertEqual(dr.geometry_summary(g),
                         dict(unique_physical_paths=1,pi_possible=1,phi_possible=1,hybrid_only=0))
        reverse=dr.geometry("123456789","123456789",3,"32")
        self.assertEqual(g,reverse)
        self.assertEqual(dr.shared_geometry({"23":g,"32":reverse}),
                         [dict(codes=["23","32"],shared_physical_paths=1,
                               example_slots=[2,3],reverse_code=True)])

    def test_hybrid_only_and_palindrome(self):
        g=dr.geometry("123456789","132456789",3,"22")
        self.assertEqual(dr.geometry_summary(g),
                         dict(unique_physical_paths=1,pi_possible=0,phi_possible=0,hybrid_only=1))

    def test_absent_word_still_checks_target(self):
        r=dr.build(self.db,self.pi,self.phi,"de",digits="312",rows=3)
        self.assertEqual(r["matching_dictionary_entries"],0)
        self.assertTrue(any(p["hits"] for p in r["target_paths"]))
