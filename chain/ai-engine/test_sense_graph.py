import unittest
from knowledge.sense_graph import graph

class SenseGraphTests(unittest.TestCase):
    def test_distinct_senses(self):
        e={"source":"fixture","line":1,"source_sha256":"a"*64,"language":"grc","word":"λόγος","senses":[{"glosses":["word"]},{"glosses":["ratio"]}],"forms":[{"form":"λόγου"}],"sounds":[{"ipa":"logos"}]}
        g=graph([e])
        self.assertEqual(len(g["nodes"]),5)
        self.assertEqual(len(g["edges"]),4)
        self.assertEqual(len({n["id"] for n in g["nodes"]}),5)
        self.assertEqual(g,graph([e]))
    def test_homographs(self):
        e={"source":"fixture","line":1,"source_sha256":"a"*64,"language":"he","word":"שלום"}
        g=graph([e,dict(e,line=2)])
        self.assertNotEqual(g["nodes"][0]["id"],g["nodes"][1]["id"])
