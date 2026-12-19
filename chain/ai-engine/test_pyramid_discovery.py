import tempfile
import unittest
from contextlib import closing
from pathlib import Path
from unittest.mock import patch

from dictionaries.registry import Registry
from knowledge import numeric_index as ni, pyramid_discovery as pd, pyramid_scan as ps
from knowledge.alignment_paths import allowed
from pyramid_language import commitment


class DiscoveryTests(unittest.TestCase):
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

    def report(self,**kw):
        with closing(ni.readonly(self.home/"dictionaries.sqlite")) as d, \
             closing(ni.readonly(self.home/"numeric-index"/"index.sqlite")) as i:
            return pd.build(d,i,ni.source_info(d,"de"),"312456789","312456789",rows=3,**kw)

    def test_start_masks(self):
        spans=[(0,3),(3,12),(15,1),(16,19),(35,2)]
        for width in range(1,25):
            self.assertEqual(pd.start_mask(spans,width,37),allowed(spans,width))

    def test_batch_against_scan(self):
        pi,phi="3141592653589793","1618033988749894"
        codes=["3141","10820070400200","8398","9999","0000"]
        r=pd.batch(pi,phi,codes,4)
        for code in codes:
            expected=ps.scan(pi,phi,code,4)
            self.assertEqual(len(r[code]),42)
            for a,b in zip(r[code],expected):
                self.assertEqual({k:v for k,v in a.items() if k!="sample"},
                                 {k:v for k,v in b.items() if k!="sample"})
                self.assertEqual(bool(a["sample"]),bool(b["sample"]))
                for m in a["sample"]:
                    for slot,source,digit in zip(m["slots"],m["sources"],code):
                        self.assertTrue(source=="phi" or pi[slot-1]==digit)
                        self.assertTrue(source=="pi" or phi[slot-1]==digit)

    def test_page_and_provenance(self):
        r=self.report()
        self.assertEqual(r["scanned_codes"],3)
        self.assertEqual(r["path_queries"],126)
        self.assertEqual(r["matched_codes"],1)
        w=r["results"][0]["words"][0]
        self.assertEqual(w["entry_lines"],[1,2])
        self.assertEqual(w["fields"],["digits"])
        self.assertEqual([x["value"] for x in w["letters"]],[3,1,2,4])
        self.assertEqual(r["report_sha256"],commitment({k:v for k,v in r.items() if k!="report_sha256"}))
        with patch.object(pd,"PAGE",1):
            p=self.report()
            self.assertEqual(p["next_after_code"],"262626")
            self.assertEqual(p["matched_codes"],0)
            q=self.report(after_code=p["next_after_code"],snapshot=p["index_snapshot"])
            self.assertEqual(q["results"][0]["code"],"3124")
            self.assertEqual(q["next_after_code"],"3124")
            z=self.report(after_code=q["next_after_code"],snapshot=q["index_snapshot"])
            self.assertIsNone(z["next_after_code"])
            self.assertEqual(sum(v["matched_codes"] for v in (p,q,z)),r["matched_codes"])

    def test_snapshot_and_readonly(self):
        paths=[self.home/"dictionaries.sqlite",self.home/"numeric-index"/"index.sqlite"]
        before=[p.read_bytes() for p in paths]
        with patch.object(pd,"PAGE",1):
            r=self.report()
            self.assertEqual(before,[p.read_bytes() for p in paths])
            self.assertFalse(r["learning_mutated"])
            self.assertFalse(r["reward_reserved"])
            self.assertFalse(r["semantic_evidence"])
            with self.assertRaises(ValueError):
                self.report(after_code=r["next_after_code"])
            with closing(ni.writable(paths[1])) as db,db:
                db.execute("UPDATE state SET complete=0")
            with self.assertRaisesRegex(ValueError,"progress or source changed"):
                self.report(after_code=r["next_after_code"],snapshot=r["index_snapshot"])

    def test_validation(self):
        for codes in (["x"],["123"],["1234","1234"],["1"*129]):
            with self.assertRaises(ValueError):
                pd.batch("1234","1234",codes,2)
        with self.assertRaises(ValueError):
            pd.batch("1234","1234",["1234"],1001)
        self.assertEqual(pd.batch("1","1",[],1),{})
