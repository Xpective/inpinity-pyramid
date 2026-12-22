from copy import deepcopy
from pathlib import Path
import tempfile
import unittest

from knowledge import active_snapshot as s, learning_core as lc


def lesson(i,label,source="review-a",sentence="die Bank steht am Fluss"):
    return {"id":i,"task":"sense","language":"de","word":"Bank","sentence":sentence,
            "label":label,"source":source}


class ActiveSnapshotTests(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root=Path(tmp.name)
        self.db=self.root/"lessons.sqlite"
        self.core,_=lc.transact(self.db,[lesson("1","seat"),lesson("2","finance","review-b"),
                                       lesson("3","seat","review-b"),
                                       lesson("4","finance",sentence="die Bank verwaltet Geld")])
        self.snapshot=s.capture(self.db,self.core.head)
        self.pin=self.snapshot["snapshot_sha256"]

    def test_roundtrip_and_continued_learning(self):
        self.assertEqual(self.snapshot["state"]["version"],4)
        self.assertEqual(self.snapshot["state"]["conflicts"],0)
        path=self.root/"snapshot.json"
        s.write_new(path,self.snapshot)
        self.assertEqual(s.read(path),self.snapshot)
        dest=self.root/"restored"
        report=s.restore(s.read(path),self.pin,self.core.head,dest)
        self.assertFalse(report["live_activation"])
        recovered,_=lc.transact(dest/"lessons.sqlite",expected=self.core.head)
        self.assertEqual(recovered.state(),self.core.state())
        self.assertEqual(recovered.due(),self.core.due())
        self.assertEqual(recovered.predict("sense","de","Bank","die Bank verwaltet Geld"),
                         self.core.predict("sense","de","Bank","die Bank verwaltet Geld"))
        self.assertEqual(recovered.proof("2"),self.core.proof("2"))
        self.assertEqual(recovered.history("2"),self.core.history("2"))
        # Explicit test lesson on the isolated copy; no implicit training.
        next_lesson=lesson("5","seat","review-c")
        a,_=lc.transact(self.db,[next_lesson],expected=self.core.head)
        b,_=lc.transact(dest/"lessons.sqlite",[next_lesson],expected=self.core.head)
        self.assertEqual(a.state(),b.state())
        self.assertEqual(s.capture(self.db,a.head),s.capture(dest/"lessons.sqlite",b.head))
        with self.assertRaises(FileExistsError):
            s.restore(self.snapshot,self.pin,self.core.head,dest)

    def test_tampering_and_missing_database(self):
        for field in ("state","derived","runtime"):
            bad=deepcopy(self.snapshot);bad[field]={}
            with self.assertRaises(ValueError):
                s.verify(bad,self.pin,self.core.head)
        bad=deepcopy(self.snapshot);bad["rows"][0]["lesson"]["label"]="other"
        with self.assertRaises(ValueError):
            s.restore(bad,self.pin,self.core.head,self.root/"failed")
        self.assertFalse((self.root/"failed").exists())
        with self.assertRaises(ValueError):
            s.capture(self.db,"0"*64)
        with self.assertRaises(ValueError):
            s.capture(self.root/"missing.sqlite",lc.Core().head)
        self.assertFalse((self.root/"missing.sqlite").exists())
        path=self.root/"snapshot.json"
        s.write_new(path,self.snapshot)
        with self.assertRaises(FileExistsError):
            s.write_new(path,self.snapshot)

    def test_empty_and_conflicted(self):
        core=lc.Core()
        snapshot=s.build([],core.head)
        s.restore(snapshot,snapshot["snapshot_sha256"],core.head,self.root/"empty")
        db=self.root/"conflict.sqlite"
        core,_=lc.transact(db,[lesson("a","seat"),lesson("b","finance","review-b")])
        snapshot=s.capture(db,core.head)
        self.assertEqual(snapshot["state"]["conflicts"],1)
        dest=self.root/"conflict-copy"
        s.restore(snapshot,snapshot["snapshot_sha256"],core.head,dest)
        copy,_=lc.transact(dest/"lessons.sqlite",expected=core.head)
        self.assertIsNone(copy.predict("sense","de","Bank","die Bank steht am Fluss")["answer"])


if __name__=="__main__":
    unittest.main()
