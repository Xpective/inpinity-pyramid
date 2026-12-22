from copy import deepcopy
import hashlib
import json
from pathlib import Path
import tempfile
import unittest

from dictionaries.registry import Registry
import learning_cycle
import evolution_engine
from knowledge_genome import model_inventory
from knowledge import active_snapshot as local, dictionary_snapshot as d, model_snapshot as m, continuity as c
from pyramid_language import commitment


class ModelSnapshotTests(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root=Path(tmp.name)
        self.db=self.root/"dictionary.sqlite"
        self.raw=self.root/"de.jsonl"
        words=["wort"+str(i) for i in range(150)]
        self.raw.write_text("".join(json.dumps({"lang_code":"de","word":w})+"\n" for w in words),encoding="utf-8")
        registry=Registry(self.db)
        try:
            registry.ingest(self.raw,"fixture-de","de",hashlib.sha256(self.raw.read_bytes()).hexdigest(),"synthetic")
            self.base=learning_cycle.run(registry.db,"de",150)
            self.base_pin=learning_cycle.persist(self.root/"baseline",self.base)
            selected=sorted(words)
            self.evolved=[evolution_engine.evolve(selected,self.base,n) for n in (2,3,4)]
            self.paths=[self.root/"baseline"/(self.base_pin+".json")]
            for r in self.evolved:
                pin=learning_cycle.persist(self.root/"evolved",r)
                self.paths.append(self.root/"evolved"/(pin+".json"))
        finally:
            registry.close()
        self.package=self.root/"dictionary-package"
        self.dp=d.capture(self.db,{"fixture-de":str(self.raw)},self.package)["manifest_sha256"]
        self.snapshot=m.capture(self.package,self.dp,self.paths)
        self.pin=self.snapshot["snapshot_sha256"]

    def test_roundtrip(self):
        path=self.root/"models.json";local.write_new(path,self.snapshot)
        self.assertEqual(m.verify(local.read(path),self.pin,self.package,self.dp),self.snapshot)
        dest=self.root/"restored"
        review=m.restore(self.snapshot,self.pin,self.package,self.dp,dest)
        self.assertEqual(review["model_count"],4)
        self.assertEqual(review["evolved_count"],3)
        self.assertFalse(review["model_promoted"])
        self.assertFalse(review["independent_benchmark_verified"])
        self.assertEqual(model_inventory([dest/"models",dest/"evolved-models"]),self.snapshot["inventory"])
        # Exact re-capture retains all original model and report pins.
        paths=sorted((dest/"models").glob("*.json"))+sorted((dest/"evolved-models").glob("*.json"))
        self.assertEqual(m.capture(self.package,self.dp,paths),self.snapshot)
        with self.assertRaises(FileExistsError):m.restore(self.snapshot,self.pin,self.package,self.dp,dest)

    def test_dependencies_and_rehashed_report(self):
        with self.assertRaises(ValueError):m.capture(self.package,self.dp,self.paths[1:])
        with self.assertRaises(ValueError):m.capture(self.package,self.dp,[self.paths[0],self.paths[0]])
        with self.assertRaises(ValueError):m.verify(self.snapshot,self.pin,self.package,"0"*64)
        with self.assertRaises(ValueError):m.verify(self.snapshot,"0"*64,self.package,self.dp)
        changed=deepcopy(self.evolved[0])
        changed["evaluation"]["perplexity"]+=1
        forged=self.root/"forged"
        forged_pin=learning_cycle.persist(forged,changed)
        # A newly correct content hash cannot authenticate false scores.
        with self.assertRaises(ValueError):m.capture(self.package,self.dp,[self.paths[0],forged/(forged_pin+".json")])
        bad=deepcopy(self.snapshot);bad["inventory"]=[]
        body={k:v for k,v in bad.items() if k!="snapshot_sha256"}
        bad["snapshot_sha256"]=c.pin(m.SCHEMA,body)
        with self.assertRaises(ValueError):m.restore(bad,bad["snapshot_sha256"],self.package,self.dp,self.root/"failed")
        self.assertFalse((self.root/"failed").exists())
        bad=deepcopy(self.snapshot);bad["runtime"]={}
        with self.assertRaises(ValueError):m.verify(bad,self.pin,self.package,self.dp)

    def test_dictionary_objects_required(self):
        obj=next((self.package/"sources").iterdir())
        obj.unlink()
        with self.assertRaises(ValueError):m.verify(self.snapshot,self.pin,self.package,self.dp)


if __name__=="__main__":
    unittest.main()
