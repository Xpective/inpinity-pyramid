import unittest
from knowledge.sense_graph import graph
from knowledge.morphology_graph import build, analyses

def fixture():
    return {"source":"fixture","line":1,"source_sha256":"a"*64,
            "language":"grc","word":"λόγος","pos":"noun",
            "forms":[{"form":"λόγου","tags":["genitive","singular"]},
                     {"form":"λόγου","tags":["dialectal"]},
                     {"form":"noun","tags":["table-tags"]},
                     {"form":"—","tags":[]}]}

class MorphologyGraphTests(unittest.TestCase):
    def test_filter_and_ambiguity(self):
        g = graph([fixture()])
        r = build(g)
        self.assertEqual(len(r["forms"]), 2)
        self.assertEqual(len(r["excluded"]), 2)
        self.assertEqual(len(r["index"]), 1)
        self.assertEqual(len(analyses(r, "λόγου", "grc")), 2)
        self.assertEqual(analyses(r, "λόγου", "he"), [])
        self.assertEqual(r, build(g))
    def test_homographs(self):
        a = fixture()
        b = dict(a, line=2)
        r = build(graph([a,b]))
        self.assertEqual(len({f["lemma"] for f in r["forms"]}), 2)
        self.assertEqual(len(analyses(r,"λόγου","grc")),4)
    def test_provenance(self):
        g = graph([fixture()])
        next(n for n in g["nodes"] if n["kind"]=="form")["origin"]["line"]=99
        with self.assertRaises(ValueError):
            build(g)
