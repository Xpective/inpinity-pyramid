import unittest
from knowledge.sense_graph import graph
from knowledge.phonetic_graph import build, lookup

def fixture():
    return {"source":"fixture","line":1,"source_sha256":"a"*64,
            "language":"grc","word":"λόγος","pos":"noun",
            "sounds":[{"ipa":"/lo.gos/","tags":["Attic"]},
                      {"ipa":"/lo.gos/","tags":["Koine"]},
                      {"ipa":"[lo.gos]"},{"audio":"sample.ogg"}]}

class PhoneticGraphTests(unittest.TestCase):
    def test_variants(self):
        g = graph([fixture()])
        r = build(g)
        self.assertEqual(len(r["pronunciations"]),3)
        self.assertEqual(len(r["other_sounds"]),1)
        self.assertEqual(len(r["index"]),2)
        self.assertEqual(len(lookup(r,"/lo.gos/","grc")),2)
        self.assertEqual(lookup(r,"/lo.gos/","he"),[])
        self.assertEqual(r,build(g))
    def test_provenance(self):
        g = graph([fixture()])
        next(n for n in g["nodes"] if n["kind"]=="pronunciation")["origin"]["line"]=99
        with self.assertRaises(ValueError):
            build(g)
    def test_empty(self):
        g = graph([dict(fixture(),sounds=[])])
        self.assertEqual(build(g)["pronunciations"],[])
