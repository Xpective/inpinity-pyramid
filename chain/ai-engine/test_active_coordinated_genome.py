from contextlib import closing
import hashlib
import json
from pathlib import Path
import sqlite3
import tempfile
import unittest
from unittest.mock import patch

from dictionaries.registry import Registry
from knowledge_memory import Memory
from knowledge import coordinated_genome as g, learning_core as lc, visual_memory as vm, continuity as c
from learning_cycle import run,persist


class CoordinatedCaptureTests(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory();self.addCleanup(tmp.cleanup)
        self.root=Path(tmp.name)

    def simple(self):
        paths={}
        for k in g.DATABASES:
            p=self.root/(k+".sqlite")
            with closing(sqlite3.connect(p)) as db,db:
                if k in ("memory","visual"):db.execute("PRAGMA journal_mode=WAL")
                db.execute("CREATE TABLE t(n INTEGER)")
                db.execute("INSERT INTO t VALUES(1)")
            paths[k]=p
        return paths

    def test_all_writer_locks_and_copies(self):
        paths=self.simple();stage=self.root/"stage";stage.mkdir()
        original=g.copy_one
        observed=[]
        def checked(source,target,deadline):
            # All four locks must already be held even on the first copy.
            for path in paths.values():
                with closing(sqlite3.connect(path,timeout=0)) as writer:
                    with self.assertRaises(sqlite3.OperationalError):
                        writer.execute("BEGIN IMMEDIATE")
            observed.append(source)
            original(source,target,deadline)
        with patch.object(g,"copy_one",side_effect=checked):
            copies,report=g.freeze(paths,stage)
        self.assertEqual(len(observed),4)
        self.assertEqual(set(report["database_bytes"]),set(g.DATABASES))
        for k in g.DATABASES:
            with closing(sqlite3.connect(paths[k],timeout=0)) as db,db:
                db.execute("UPDATE t SET n=2")
            with closing(sqlite3.connect(copies[k])) as db:
                self.assertEqual(db.execute("SELECT n FROM t").fetchone(),(1,))

    def test_contention_and_failure_release(self):
        paths=self.simple();stage=self.root/"stage";stage.mkdir()
        with closing(sqlite3.connect(paths["visual"])) as writer:
            writer.execute("BEGIN IMMEDIATE")
            with self.assertRaises(sqlite3.OperationalError):g.freeze(paths,stage)
            writer.rollback()
        self.assertFalse(list(stage.iterdir()))
        with patch.object(g,"copy_one",side_effect=ValueError("injected")):
            with self.assertRaises(ValueError):g.freeze(paths,stage)
        for p in paths.values():
            with closing(sqlite3.connect(p,timeout=0)) as db:
                db.execute("BEGIN IMMEDIATE");db.rollback()
        with self.assertRaises(ValueError):g.freeze(dict(paths,visual=paths["lessons"]),stage)

    def test_actual_coordinated_recovery(self):
        root=self.root
        l=root/"lessons.sqlite"
        item={"id":"one","task":"sense","language":"de","word":"Bank","sentence":"die Bank steht am Fluss",
              "label":"seat","source":"fixture"}
        core,_=lc.transact(l,[item])
        m=root/"memory.sqlite";mem=Memory(m)
        try:
            mem.append({"kind":"fixture"},"fixture")
            head=mem.checkpoint()["sha256"]
        finally:mem.close()
        home=root/"visual-home"
        vm.process(home,{"op":"observe","id":"a"*64,"mask":("1"*16+"0"*16)*32,
                         "vector":[80,30,60,255]*16,"template":"Rechteck"})
        raw=root/"de.jsonl";raw.write_text("".join(json.dumps({"lang_code":"de","word":"wort"+str(i)})+"\n"
                                                 for i in range(150)))
        d=root/"dictionary.sqlite";registry=Registry(d)
        try:
            registry.ingest(raw,"fixture-de","de",hashlib.sha256(raw.read_bytes()).hexdigest(),"fixture")
            rp=persist(root/"reports",run(registry.db,"de",150))
        finally:registry.close()
        args=dict(databases={"lessons":l,"memory":m,"dictionary":d,"visual":home/"visual-memory/examples.sqlite"},
                  expected_lesson_head=core.head,expected_memory_checkpoint=head,recall_artifacts=root/"artifacts",
                  dictionary_sources={"fixture-de":str(raw)},model_reports=[root/"reports"/(rp+".json")])
        dest=root/"package"
        result=g.capture(**args,destination=dest)
        pin=result["capture_sha256"];mp=result["manifest_sha256"]
        self.assertFalse(result["sqlite_writer_barrier_independently_verified"])
        self.assertFalse(result["all_store_atomic_capture"])
        self.assertEqual(g.verify(dest,pin,mp),result)
        recovered=root/"recovered"
        self.assertEqual(g.verify(dest,pin,mp,recovered),result)
        self.assertTrue((recovered/"lessons/lessons.sqlite").is_file())
        self.assertFalse(any(p.name.startswith(".sqlite-cut-") for p in dest.iterdir()))
        with self.assertRaises(FileExistsError):g.capture(**args,destination=dest)
        with self.assertRaises(ValueError):g.capture(**dict(args,expected_lesson_head="0"*64),destination=root/"failed")
        self.assertFalse((root/"failed").exists())
        body=json.loads((dest/"capture-receipt.json").read_bytes());body["all_store_atomic_capture"]=True
        (dest/"capture-receipt.json").write_bytes(c.canonical(body))
        with self.assertRaises(ValueError):g.verify(dest,c.pin(g.SCHEMA,body),mp,root/"forged")
        self.assertFalse((root/"forged").exists())


if __name__=="__main__":
    unittest.main()
