from copy import deepcopy
from pathlib import Path
import tempfile
import unittest

from knowledge import genome_recovery as r, genome_v3 as v3, continuity as c, celestial_lab
from knowledge import commitment_registry as reg
from learning_cycle import persist
from pyramid_language import commitment
from test_genome_v3 import fixture


class GenomeRecoveryTests(unittest.TestCase):
    def setUp(self):
        self.data=fixture()
        self.pins={k:commitment(v) for k,v in self.data.items()}
        self.genome=commitment(v3.manifest(self.pins))
        self.archive=r.build(self.pins,self.data,self.genome)
        self.pin=self.archive["recovery_sha256"]

    def test_roundtrip(self):
        with tempfile.TemporaryDirectory() as d:
            root=Path(d)
            home=root/"original"
            for k,obj in self.data.items():
                persist(home/v3.DIRS[k],obj)
            (home/"genomes"/(self.pins["genome.v1"]+".json")).unlink()
            self.assertEqual(r.capture(home,self.pins,self.genome),self.archive)
            dest=root/"restored"
            result=r.restore(self.archive,self.pin,self.genome,dest)
            self.assertEqual(result["restored_artifacts"],26)
            self.assertEqual(result["verified_proofs"],26)
            self.assertFalse(result["active_knowledge"])
            self.assertEqual(reg.check_snapshot(dest,self.pins),self.archive["receipt"])
            self.assertEqual(r.capture(dest,self.pins,self.genome),self.archive)
            self.assertTrue((dest/"RECOVERY_VERIFIED.json").is_file())
            with self.assertRaises(FileExistsError):
                r.restore(self.archive,self.pin,self.genome,dest)
            self.assertFalse((home/"RECOVERY_VERIFIED.json").exists())

    def test_tampering(self):
        for key in ("genome","proofs","receipt"):
            a=deepcopy(self.archive)
            a[key]={}
            with self.assertRaises(ValueError):
                r.verify(a,self.pin,self.genome)
        a=deepcopy(self.archive)
        a["artifacts"]["graph"]["edges"].append(["bad","bad","bad"])
        a["recovery_sha256"]=c.pin(r.SCHEMA,{k:v for k,v in a.items() if k!="recovery_sha256"})
        with self.assertRaises(ValueError):
            r.verify(a,a["recovery_sha256"],self.genome)
        for expected in ("0"*64,"bad"):
            with self.assertRaises(ValueError):
                r.verify(self.archive,self.pin,expected)
        with self.assertRaises(ValueError):
            r.verify(self.archive,"0"*64,self.genome)
        with tempfile.TemporaryDirectory() as d:
            dest=Path(d)/"new"
            with self.assertRaises(ValueError):
                r.restore(a,a["recovery_sha256"],self.genome,dest)
            self.assertFalse(dest.exists())

    def test_study_binding(self):
        raw=celestial_lab.CATALOG.read_bytes()
        history=c.append([],"",chain_id="study",genesis_root="a"*64,window_end="100",
                         raw=raw,catalogue_pin=celestial_lab.catalogue_pin(raw),
                         focus=c.FOCUS,slots=1000000,pattern=c.PATTERN)
        tip=history[-1]["passport"]["passport_sha256"]
        before=deepcopy(history)
        link=r.bind_study(history,tip,self.archive,self.pin,self.genome)
        self.assertEqual(link["window_end"],"100")
        self.assertEqual(link["study_passport_sha256"],tip)
        self.assertEqual(link["genome_merkle_root"],self.archive["genome"]["merkle"]["root"])
        self.assertFalse(link["chain_anchor_verified"])
        self.assertEqual(history,before)
        self.assertEqual(link,r.bind_study(history,tip,self.archive,self.pin,self.genome))
        with self.assertRaises(ValueError):
            r.bind_study(history,"0"*64,self.archive,self.pin,self.genome)


if __name__=="__main__":
    unittest.main()
