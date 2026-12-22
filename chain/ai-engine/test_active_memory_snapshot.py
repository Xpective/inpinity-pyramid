from copy import deepcopy
from pathlib import Path
import tempfile
import unittest

from adaptive_learning import history
from curriculum import adaptive, semantic, sessions
from knowledge import memory_snapshot as s, active_snapshot as local
from knowledge_memory import Memory
from learning_cycle import persist


class MemorySnapshotTests(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root=Path(tmp.name)
        self.db=self.root/"memory.sqlite";self.artifacts=self.root/"artifacts"
        self.curriculum={"schema":1,"tasks":[{"id":"a","answer":"word"},{"id":"b","answer":"ratio"}]}
        self.cur=persist(self.artifacts,self.curriculum)
        self.report=semantic.examine(self.curriculum,{"a":"word"})
        self.ev=persist(self.artifacts,self.report)
        memory=Memory(self.db)
        try:
            claim={"kind":"fixture","text":"reviewable hypothesis"}
            first=memory.append(claim,"fixture")
            memory.append(claim,"reviewer","supported",first)
            memory.append(claim,"second-reviewer","rejected",first)
            memory.append({"kind":"source_recall_attempt","evaluation_sha256":self.ev},"semantic_learning/v1")
            sessions.record_session(memory,"session-1",self.report)
            sessions.record_session(memory,"session-2",self.report)
            self.head=memory.checkpoint()["sha256"]
            self.plan=adaptive.plan(self.curriculum,history(memory,self.artifacts,self.curriculum))
        finally:
            memory.close()
        self.snapshot=s.capture(self.db,self.artifacts,self.head)
        self.pin=self.snapshot["snapshot_sha256"]

    def test_roundtrip(self):
        self.assertEqual(self.snapshot["checkpoint"]["count"],6)
        self.assertEqual(self.snapshot["unresolved_other_records"],3)
        self.assertEqual(self.snapshot["adaptive_plans"][self.cur],self.plan)
        self.assertEqual(len(self.snapshot["artifacts"]),2)
        path=self.root/"snapshot.json"
        local.write_new(path,self.snapshot)
        dest=self.root/"recovered"
        report=s.restore(local.read(path),self.pin,self.head,dest)
        self.assertFalse(report["source_truth_verified"])
        self.assertFalse(report["all_referenced_artifacts_covered"])
        self.assertEqual(s.capture(dest/"memory.sqlite",dest/"recall-artifacts",self.head),self.snapshot)
        original=Memory(self.db);recovered=Memory(dest/"memory.sqlite")
        try:
            newer=semantic.examine(self.curriculum,{"b":"wrong"})
            self.assertEqual(sessions.record_session(original,"session-3",newer),
                             sessions.record_session(recovered,"session-3",newer))
            self.assertEqual(original.checkpoint(),recovered.checkpoint())
        finally:
            original.close();recovered.close()
        with self.assertRaises(FileExistsError):
            s.restore(self.snapshot,self.pin,self.head,dest)

    def test_missing_and_modified(self):
        for field in ("runtime","checkpoint","adaptive_plans"):
            bad=deepcopy(self.snapshot);bad[field]={}
            with self.assertRaises(ValueError):
                s.verify(bad,self.pin,self.head)
        bad=deepcopy(self.snapshot);bad["rows"][1]["record"]["claim"]={"wrong":True}
        with self.assertRaises(ValueError):
            s.verify(bad,self.pin,self.head)
        bad=deepcopy(self.snapshot);del bad["artifacts"][self.cur]
        with self.assertRaises(ValueError):
            s.restore(bad,self.pin,self.head,self.root/"failed")
        self.assertFalse((self.root/"failed").exists())
        with self.assertRaises(ValueError):
            s.capture(self.db,self.artifacts,"0"*64)
        (self.artifacts/(self.ev+".json")).unlink()
        with self.assertRaises(ValueError):
            s.capture(self.db,self.artifacts,self.head)

    def test_empty_existing_only(self):
        db=self.root/"empty.sqlite"
        m=Memory(db);head=m.checkpoint()["sha256"];m.close()
        snap=s.capture(db,self.artifacts,head)
        self.assertEqual(snap["checkpoint"]["count"],0)
        s.restore(snap,snap["snapshot_sha256"],head,self.root/"empty")
        with self.assertRaises(ValueError):
            s.capture(self.root/"missing",self.artifacts,head)


if __name__=="__main__":
    unittest.main()
