import tempfile
import unittest
from contextlib import closing
from pathlib import Path
from unittest.mock import patch

from dictionaries.registry import Registry
from knowledge import numeric_index as ni, pyramid_discovery as pd, pyramid_register as pr


class RegisterTests(unittest.TestCase):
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
        self.path=self.home/"pyramid-discoveries"/"register.sqlite"

    def advance(self,**kwargs):
        with closing(ni.readonly(self.home/"dictionaries.sqlite")) as d, \
             closing(ni.readonly(self.home/"numeric-index"/"index.sqlite")) as i, \
             closing(ni.writable(self.path)) as db:
            return pr.advance(db,d,i,ni.source_info(d,"de"),"312456789","312456789",3,**kwargs)

    def test_resume_and_completion(self):
        with patch.object(pd,"PAGE",1):
            a=self.advance()
            self.assertEqual(a["progress"]["next_after_code"],"262626")
            self.assertEqual(a["progress"]["matched_codes"],0)
            b=self.advance()
            self.assertEqual(b["report"]["results"][0]["code"],"3124")
            self.assertEqual(b["progress"]["next_after_code"],"3124")
            c=self.advance()
            self.assertTrue(c["progress"]["complete"])
            self.assertEqual(c["progress"]["scanned_codes"],3)
            self.assertEqual(c["progress"]["matched_codes"],1)
            with patch.object(pd,"build",side_effect=AssertionError("unexpected recompute")):
                end=self.advance()
            self.assertFalse(end["stored"])
            self.assertEqual(end["progress"],c["progress"])
            self.assertIsNone(end["report"])

    def test_show_and_integrity(self):
        r=self.advance()
        before=self.path.read_bytes()
        with closing(ni.readonly(self.path)) as db:
            loaded=pr.load(db,r["index_snapshot"],"","de","a")
            self.assertEqual(loaded,r["report"])
            self.assertEqual(pr.summary(db,r["index_snapshot"]),r["progress"])
            with self.assertRaises(ValueError):
                pr.load(db,r["index_snapshot"],"","he","a")
        self.assertEqual(before,self.path.read_bytes())
        with closing(ni.writable(self.path)) as db,db:
            db.execute("UPDATE pages SET payload='{}'")
        with closing(ni.readonly(self.path)) as db:
            with self.assertRaises(ValueError):
                pr.load(db,r["index_snapshot"],"","de","a")

    def test_new_snapshot_preserves_old(self):
        a=self.advance()
        with closing(ni.writable(self.home/"numeric-index"/"index.sqlite")) as db,db:
            db.execute("UPDATE state SET complete=0")
        b=self.advance()
        self.assertNotEqual(a["index_snapshot"],b["index_snapshot"])
        self.assertEqual(b["progress"]["pages"],1)
        with closing(ni.readonly(self.path)) as db:
            self.assertEqual(pr.load(db,a["index_snapshot"],"","de","a"),a["report"])

    def test_capacity_and_failed_page_rollback(self):
        with patch.object(pd,"build",side_effect=ValueError("test failure")):
            with self.assertRaisesRegex(ValueError,"test failure"):
                self.advance()
        with patch.object(pr,"MAX_BYTES",1):
            with self.assertRaisesRegex(ValueError,"capacity"):
                self.advance()
        self.assertTrue(self.advance()["stored"])
        with closing(ni.readonly(self.path)) as db:
            self.assertEqual(db.execute("SELECT count(*) FROM pages").fetchone()[0],1)

    def test_expected_cursor_and_catalog(self):
        with patch.object(pd,"PAGE",1):
            a=self.advance()
            binding=a["index_snapshot"]
            with self.assertRaisesRegex(ValueError,"reload status"):
                self.advance(expected_snapshot=binding,expected_cursor="")
            b=self.advance(expected_snapshot=binding,expected_cursor="262626")
            with closing(ni.readonly(self.path)) as db:
                self.assertEqual(pr.catalog(db,binding,"de","a"),
                    [dict(page=1,after_code="",scanned_codes=1,matched_codes=0),
                     dict(page=2,after_code="262626",scanned_codes=1,matched_codes=1)])
                self.assertEqual(pr.summary(db,binding),b["progress"])
                with self.assertRaises(ValueError):
                    pr.catalog(db,binding,"he","a")

    def test_source_data_unchanged(self):
        files=[self.home/"dictionaries.sqlite",self.home/"numeric-index"/"index.sqlite"]
        before=[p.read_bytes() for p in files]
        r=self.advance()
        self.assertEqual(before,[p.read_bytes() for p in files])
        self.assertFalse(r["report"]["learning_mutated"])
        self.assertFalse(r["report"]["reward_reserved"])
