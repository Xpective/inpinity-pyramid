import unittest
from knowledge_memory import Memory
from curriculum.semantic import build
from knowledge_genome_v2 import assemble

class GenomeV2Tests(unittest.TestCase):
    def test_determinism(self):
        base={"schema":1,"kind":"offchain-knowledge-genome"}
        graph={"nodes":[{"kind":"sense","id":"s","index":0,
            "origin":{"word":"logos","language":"grc","source":"fixture","line":1},
            "sense":{"glosses":["word"]}}]}
        c=build(graph)
        memory=Memory(":memory:")
        try:
            a=assemble(base,[graph],[c],memory,".")
            self.assertEqual(a,assemble(base,[graph,graph],[c,c],memory,"."))
            self.assertEqual(a["learning_merkle"]["count"],2)
            memory.append({"test":1},"fixture")
            self.assertNotEqual(a,assemble(base,[graph],[c],memory,"."))
        finally:
            memory.close()
    def test_wrong_graph(self):
        memory=Memory(":memory:")
        try:
            with self.assertRaises(ValueError):
                assemble({"schema":1,"kind":"offchain-knowledge-genome"},
                         [{"nodes":[]}],[{"graph_sha256":"missing"}],memory,".")
        finally:
            memory.close()
