import sqlite3
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

from dictionaries.registry import Registry
from knowledge import numeric_index as ni


class NumericIndexTests(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.home=Path(tmp.name)
        reg=Registry(self.home/"dictionaries.sqlite")
        with reg.db:
            reg.db.execute("INSERT INTO dictionary_sources VALUES(?,?,?,?)",("a","a"*64,"de","fixture"))
            reg.db.executemany("INSERT INTO dictionary_entries VALUES(?,?,?,?,?)",
                               [("a",1,"boom","boom","{}"),("a",3,"cool","cool","{}"),
                                ("a",4,"ä","ä","{}"),("a",7,"boom","boom","{}")])
        reg.close()

    def run_index(self,action,**kw):
        return ni.run(self.home,action,"de",**kw)

    def test_readonly_status_and_missing_lookup(self):
        self.assertFalse(self.run_index("status")["initialized"])
        self.assertFalse((self.home/"numeric-index").exists())
        with self.assertRaises(ValueError):
            self.run_index("lookup",digits="45")

    def test_resume_and_completion(self):
        with patch.object(ni,"PAGE",2):
            a=self.run_index("build")
            self.assertEqual((a["scanned"],a["cursor"],a["complete"]),(2,3,False))
            b=self.run_index("build")
            self.assertEqual((b["scanned"],b["indexed"],b["skipped"],b["complete"]),(4,3,1,True))
            self.assertEqual(b,self.run_index("build"))
        self.assertTrue(self.run_index("status")["complete"])
        self.assertEqual((self.home/"numeric-index"/"index.sqlite").stat().st_mode&0o777,0o600)

    def test_lookup_and_pagination(self):
        self.run_index("build")
        r=self.run_index("lookup",digits="2151513")
        self.assertEqual([x["line"] for x in r["results"]],[1,7])
        self.assertEqual(r["results"][0]["fields"],["digits"])
        with patch.object(ni,"LIMIT",1):
            r=self.run_index("lookup",digits="45")
            self.assertEqual(r["results"][0]["fields"],["sum"])
            self.assertEqual(r["next_after_line"],1)
            nxt=self.run_index("lookup",digits="45",after_line=1)
            self.assertEqual(nxt["results"][0]["word"],"cool")
        self.assertEqual(self.run_index("lookup",digits="045")["results"],[])

    def test_source_change_rejected(self):
        self.run_index("build")
        with sqlite3.connect(self.home/"dictionaries.sqlite") as db:
            db.execute("UPDATE dictionary_sources SET digest=?",("b"*64,))
        with self.assertRaisesRegex(ValueError,"changed"):
            self.run_index("build")

    def test_revalidate_lookup_word(self):
        self.run_index("build")
        with sqlite3.connect(self.home/"dictionaries.sqlite") as db:
            db.execute("UPDATE dictionary_entries SET word='other' WHERE line=1")
        with self.assertRaisesRegex(ValueError,"changed"):
            self.run_index("lookup",digits="2151513")

    def test_invalid_budget(self):
        for args in ({"pages":11},{"pages":True},{"digits":"45"}):
            with self.assertRaises(ValueError):
                self.run_index("build",**args)
