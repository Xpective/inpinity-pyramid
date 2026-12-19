import unittest
from knowledge import pyramid_lab as lab, learning_core, links
from knowledge_search import search

class PyramidLabTests(unittest.TestCase):
    def setUp(self):
        self.core,self.graph=learning_core.Core(),links.Graph()
        self.pi,self.phi="314159265","161803398"
        self.core.apply(dict(id="a",task="sense",language="de",word="Maus",
                             sentence="Die Maus rennt",label="Tier",source="fixture"))
        self.graph.append(links.edge("de","Jesus","script_form","grc","Ἰησοῦς","fixture","example"))

    def test_paths_and_count(self):
        r=lab.build(self.core,self.graph,self.pi,self.phi,digits="14",rows=3)
        for p in r["results"][0]["paths"]:
            expected=list(search(self.pi,self.phi,"14",rows=3,mode=p["mode"],source=p["source"],reverse=p["reverse"]))
            self.assertEqual(p["hits"],len(expected))
        self.assertEqual(len(r["results"][0]["paths"]),30)

    def test_gematria(self):
        r=lab.build(self.core,self.graph,self.pi,self.phi,word="Ἰησοῦς",system="gr",rows=3)
        self.assertEqual(r["words"][0]["encoding"]["sum"],888)
        self.assertEqual({x["digits"] for x in r["results"]},{"888","10820070400200"})

    def test_reverse_known_vocabulary(self):
        r=lab.build(self.core,self.graph,self.pi,self.phi,digits="888",rows=3)
        self.assertIn("Ἰησοῦς",[w["word"] for w in r["words"]])

    def test_discovery_and_no_mutation(self):
        before=self.core.state(),self.graph.query()
        r=lab.build(self.core,self.graph,self.pi,self.phi,rows=3)
        self.assertIn("Maus",[w["word"] for w in r["words"]])
        self.assertFalse(r["learning_mutated"])
        self.assertEqual(before,(self.core.state(),self.graph.query()))

    def test_coordinate(self):
        self.assertEqual(lab.coordinate(2),dict(slot=2,row=2,position=1,column=-1,mirror_position=3,mirror_slot=4))

    def test_validation(self):
        for args in ({"digits":"a"},{"word":"Maus","system":"bad"},{"rows":31},{"digits":"1","word":"Maus"}):
            with self.assertRaises(ValueError):
                lab.build(self.core,self.graph,self.pi,self.phi,**args)
