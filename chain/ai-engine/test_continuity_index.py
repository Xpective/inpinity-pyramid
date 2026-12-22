from copy import deepcopy
from pathlib import Path
import sqlite3
import tempfile
import unittest

from knowledge import continuity as c, continuity_pages as p, continuity_index as idx
from knowledge import celestial_lab, merkle, proofs


class KnowledgeIndexTests(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root=Path(tmp.name)/"archive"
        self.path=Path(tmp.name)/"index.sqlite"
        raw=celestial_lab.CATALOG.read_bytes()
        content=c.build_content(raw,celestial_lab.catalogue_pin(raw),c.FOCUS,1000000,c.PATTERN)
        h=c.pin(c.CONTENT,content)
        self.ends=[100,200,400,500,700,800,900,1000,1200]
        self.records=[]
        previous=None
        tail=""
        for ends in (self.ends[:3],self.ends[3:7],self.ends[7:]):
            entries=[]
            for end in ends:
                previous=c.receipt("study","a"*64,str(end),h,previous)
                entries.append({"passport":previous,"content":content})
            tail=p.append(self.root,entries,tail)["tail_page_sha256"]
            self.records.extend(idx.record(x["passport"],tail) for x in entries)
        self.tail=tail
        self.manifest=idx.build(self.root,tail,self.path)
        self.pin=self.manifest["index_sha256"]

    def test_all_members_and_reference(self):
        acc=merkle.Accumulator()
        for r in self.records:
            acc.append(r)
        self.assertEqual(self.manifest["root"],acc.root())
        for i,end in enumerate(self.ends):
            b=idx.prove(self.path,self.pin,str(end))
            self.assertEqual(b["proof"],proofs.prove(self.records,i))
            report=idx.verify(b,self.pin,str(end))
            self.assertTrue(report["membership_verified"])
            self.assertFalse(report["semantic_replay_verified"])
            self.assertEqual(report["passport_sha256"],self.records[i][2])
            self.assertLessEqual(report["siblings"],4)
        with self.assertRaisesRegex(ValueError,"absence not authenticated"):
            idx.prove(self.path,self.pin,"300")
        with self.assertRaises(FileExistsError):
            idx.build(self.root,self.tail,self.path)

    def test_standalone_and_tamper(self):
        b=idx.prove(self.path,self.pin,"400")
        for key,value in (("count",8),("index",1),("root","0"*64),("siblings",[])):
            bad=deepcopy(b)
            bad["proof"][key]=value
            with self.assertRaises(ValueError):
                idx.verify(bad,self.pin,"400")
        bad=deepcopy(b);bad["proof"]["record"][3]="0"*64
        with self.assertRaises(ValueError):
            idx.verify(bad,self.pin,"400")
        with self.assertRaises(ValueError):
            idx.verify(b,self.pin,"500")
        with self.assertRaises(ValueError):
            idx.verify(b,"0"*64,"400")
        bad=deepcopy(b);bad["manifest"]["tail_page_sha256"]="0"*64
        with self.assertRaises(ValueError):
            idx.verify(bad,self.pin,"400")
        self.path.unlink()
        self.assertTrue(idx.verify(b,self.pin,"400")["membership_verified"])

    def test_corrupt_index_and_rebuild(self):
        with sqlite3.connect(self.path) as db:
            db.execute("UPDATE nodes SET digest=?",("0"*64,))
        with self.assertRaises(ValueError):
            idx.prove(self.path,self.pin,"100")
        self.path.unlink()
        self.assertEqual(idx.build(self.root,self.tail,self.path),self.manifest)
        self.assertTrue(idx.verify(idx.prove(self.path,self.pin,"1200"),self.pin,"1200")["membership_verified"])


if __name__=="__main__":
    unittest.main()
