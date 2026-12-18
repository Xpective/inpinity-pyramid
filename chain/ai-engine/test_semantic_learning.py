import unittest
from curriculum.semantic import build,examine
from knowledge.sense_graph import graph

class SemanticLearningTests(unittest.TestCase):
    def setUp(self):
        self.graph=graph([{"source":"fixture","line":1,"source_sha256":"a"*64,"language":"grc","word":"λόγος","senses":[{"glosses":["word"]},{"glosses":["ratio"]}]}])
    def test_curriculum(self):
        c=build(self.graph)
        self.assertEqual(c,build(self.graph))
        self.assertEqual(len(c["tasks"]),2)
        self.assertNotEqual(c["tasks"][0]["id"],c["tasks"][1]["id"])
    def test_examination(self):
        c=build(self.graph)
        answers={t["id"]:t["answer"] for t in c["tasks"]}
        self.assertEqual(examine(c,answers)["correct"],2)
        self.assertEqual(examine(c,{})["correct"],0)
        with self.assertRaises(ValueError):
            examine(c,{"unknown":"word"})
