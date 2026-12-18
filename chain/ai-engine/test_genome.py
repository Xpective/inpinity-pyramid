import unittest
from knowledge.proofs import prove,verify
from knowledge.merkle import Accumulator
from knowledge_genome import model_inventory
from learning_cycle import persist
from pyramid_language import commitment
import tempfile

class GenomeTests(unittest.TestCase):
    def test_proofs(self):
        for n in range(1,18):
            records=list(range(n))
            acc=Accumulator()
            for r in records:
                acc.append(r)
            for i in range(n):
                proof=prove(iter(records),i)
                self.assertTrue(verify(proof,acc.root()))
                proof["record"]=-1
                self.assertFalse(verify(proof,acc.root()))
    def test_inventory(self):
        with tempfile.TemporaryDirectory() as d:
            artifact={"schema":1}
            report={"language":"he","artifact":artifact,"model_sha256":commitment(artifact),"words_sha256":"fixture"}
            persist(d,report)
            self.assertEqual(len(model_inventory([d])),1)
            persist(d,dict(report,parent_report="missing"))
            with self.assertRaises(ValueError):
                model_inventory([d])
