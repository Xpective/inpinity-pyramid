import tempfile
import unittest
from contextlib import closing
from pathlib import Path
from unittest.mock import patch

from dictionaries.registry import Registry
from knowledge import numeric_index as ni, indexed_pyramid as ip
from pyramid_language import commitment


class IndexedPyramidTests(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.home=Path(tmp.name)
        reg=Registry(self.home/"dictionaries.sqlite")
        with reg.db:
            reg.db.execute("INSERT INTO dictionary_sources VALUES(?,?,?,?)",("a","a"*64,"de","fixture"))
            reg.db.executemany("INSERT INTO dictionary_entries VALUES(?,?,?,?,?)",
                               [("a",1,"cabd","cabd","{}"),("a",2,"cabd","cabd","{}"),
                                ("a",3,"dcab","dcab","{}"),("a",4,"zzz","zzz","{}")])
        reg.close()
        ni.run(self.home,"build","de")
        self.pi=self.phi="312456789"

    def report(self,**kw):
        with closing(ni.readonly(self.home/"dictionaries.sqlite")) as d, \
             closing(ni.readonly(self.home/"numeric-index"/"index.sqlite")) as i:
            return ip.build(d,i,ni.source_info(d,"de"),self.pi,self.phi,rows=3,**kw)

    def test_exact_discovery(self):
        r=self.report()
        self.assertEqual(r["scanned_codes"],3)
        self.assertEqual(r["matched_codes"],1)
        self.assertEqual(r["matched_index_entries"],2)
        hit=r["results"][0]
        self.assertEqual(hit["code"],"3124")
        self.assertEqual(hit["words"][0]["entry_lines"],[1,2])
        self.assertEqual(hit["sample"]["slots"],[1,2,3,4])
        self.assertEqual(hit["geometry"]["unique_physical_paths"],1)
        self.assertEqual(r["report_sha256"],commitment({k:v for k,v in r.items() if k!="report_sha256"}))

    def test_pattern_join(self):
        from knowledge import pyramid_patterns as pp
        with closing(ni.readonly(self.home/"dictionaries.sqlite")) as d, \
             closing(ni.readonly(self.home/"numeric-index"/"index.sqlite")) as i:
            r=pp.build(d,i,ni.source_info(d,"de"),self.pi,self.phi,"10",rows=3)
        self.assertEqual(r["query_count"],18)
        self.assertEqual(len(r["dictionary_matches"]["results"]),3)
        self.assertFalse(r["learning_mutated"])
        self.assertFalse(r["reward_reserved"])
        self.assertEqual(r["report_sha256"],commitment({k:v for k,v in r.items() if k!="report_sha256"}))

    def test_arithmetic_join(self):
        from knowledge import pyramid_relations as pr
        with closing(ni.readonly(self.home/"dictionaries.sqlite")) as d, \
             closing(ni.readonly(self.home/"numeric-index"/"index.sqlite")) as i:
            r=pr.build(d,i,ni.source_info(d,"de"),self.pi,self.phi,"10",rows=3)
        self.assertEqual(r["query_count"],62)
        self.assertEqual(len(r["dictionary_matches"]["results"]),3)
        self.assertFalse(r["learning_mutated"])
        self.assertFalse(r["reward_reserved"])
        self.assertEqual(r["report_sha256"],commitment({k:v for k,v in r.items() if k!="report_sha256"}))

    def test_target_sum_separate(self):
        r=self.report(digits="10")
        self.assertEqual(len(r["dictionary_matches"]["results"]),3)
        self.assertTrue(all(x["fields"]==["sum"] for x in r["dictionary_matches"]["results"]))
        self.assertEqual(len(r["paths"]),30)

    def test_pagination_bound_to_progress(self):
        full=self.report()
        with patch.object(ip,"PAGE",1):
            # Codes are TEXT and discovery includes misses, not only matches.
            r=self.report()
            self.assertEqual(r["next_after_code"],"262626")
            self.assertEqual(r["scanned_codes"],1)
            self.assertEqual(r["matched_codes"],0)
            with self.assertRaises(ValueError):
                self.report(after_code=r["next_after_code"])
            with self.assertRaises(ValueError):
                self.report(after_code=r["next_after_code"],snapshot="invalid")
            nxt=self.report(after_code=r["next_after_code"],snapshot=r["index_snapshot"])
            self.assertEqual(nxt["next_after_code"],"3124")
            self.assertEqual(nxt["scanned_codes"],1)
            self.assertEqual(nxt["results"][0]["code"],"3124")
            last=self.report(after_code=nxt["next_after_code"],snapshot=nxt["index_snapshot"])
            self.assertEqual(last["scanned_codes"],1)
            self.assertIsNone(last["next_after_code"])
            self.assertEqual(last["matched_codes"],0)
            pages=[r,nxt,last]
            self.assertEqual(sum(p["scanned_codes"] for p in pages),full["scanned_codes"])
            self.assertEqual(sum(p["matched_codes"] for p in pages),full["matched_codes"])
            self.assertEqual(sum(p["matched_index_entries"] for p in pages),full["matched_index_entries"])
            self.assertTrue(all(p["index_snapshot"]==r["index_snapshot"] for p in pages))

    def test_continuation_rejects_changed_progress(self):
        with patch.object(ip,"PAGE",1):
            r=self.report()
            with closing(ni.writable(self.home/"numeric-index"/"index.sqlite")) as db, db:
                db.execute("UPDATE state SET complete=0")
            with self.assertRaisesRegex(ValueError,"progress or source changed"):
                self.report(after_code=r["next_after_code"],snapshot=r["index_snapshot"])

    def test_partial_index(self):
        with closing(ni.writable(self.home/"numeric-index"/"index.sqlite")) as db, db:
            db.execute("UPDATE state SET complete=0")
        r=self.report()
        self.assertFalse(r["index_progress"]["complete"])

    def test_readonly_and_validation(self):
        paths=[self.home/"dictionaries.sqlite",self.home/"numeric-index"/"index.sqlite"]
        before=[p.read_bytes() for p in paths]
        r=self.report()
        self.assertFalse(r["learning_mutated"])
        self.assertEqual(before,[p.read_bytes() for p in paths])
        for kw in ({"digits":"x"},{"after_code":"x"},{"digits":"45","after_code":"1234"}):
            with self.assertRaises(ValueError):
                self.report(**kw)
