import json
import subprocess
import sys
import unittest

import test_role_deepen
from ai_core import DATA
from knowledge import role_phrases as rp, role_deepen, role_gain, role_priority, learning_core, links
from pyramid_language import commitment


class PhraseTests(unittest.TestCase):
    def setUp(self):
        self.f = test_role_deepen.DeepTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()
        self.add = self.f.f.f.add
        self.cues = [dict(source="s", line=1, sense=i, exclusive=[w])
                     for i,w in enumerate(["sea","serpent"])]

    def test_order(self):
        result = rp.windows("The sea serpent.", self.cues)
        self.assertEqual(result[0]["phrase"], "sea serpent")
        self.assertTrue(result[0]["cross_reading"])
        self.assertEqual((result[0]["start"],result[0]["end"]), (4,15))

    def test_boundaries(self):
        for text in ("sea, serpent","sea. Serpent","sea-serpent","oversea serpent","sea serpent's"):
            self.assertNotIn("sea serpent", [w["phrase"] for w in rp.windows(text,self.cues)])

    def test_same_sense(self):
        self.cues[1]["sense"] = 0
        self.assertFalse(rp.windows("sea serpent", self.cues)[0]["cross_reading"])

    def test_missing(self):
        r = rp.inspect(self.f.db,"sea serpent",self.cues,{})
        self.assertEqual(r["findings"][0]["noun_entries"],[])

    def test_exact(self):
        self.add("sea serpent","verb")
        self.add("Sea Serpent")
        self.add("sea serpent")
        r = rp.inspect(self.f.db,"Sea  serpent",self.cues,{})
        self.assertEqual(r["findings"][0]["noun_entries"], [dict(source="s",line=23)])

    def test_examples(self):
        for phrase in ("input device","computer mouse","northern goshawk","sea serpent","bird of prey"):
            self.add(phrase)
            r = rp.inspect(self.f.db,"A "+phrase+".",[],{})
            self.assertEqual(r["findings"][0]["phrase"],phrase)

    def test_limit(self):
        text = " ".join("abcdefghijklmnopqrst") + " sea serpent"
        r = rp.inspect(self.f.db,text,self.cues,{})
        self.assertEqual(r["checked"],12)
        self.assertGreater(r["skipped"],0)
        self.assertEqual(r["findings"][0]["phrase"],"sea serpent")

    def test_cache(self):
        for i in range(9):
            self.add("sea serpent")
        cache = {}
        r = rp.inspect(self.f.db,"sea serpent. Sea serpent.",self.cues,cache)
        self.assertEqual((len(cache), r["checked"]), (1,1))
        self.assertTrue(r["findings"][0]["truncated"])

    def inputs(self, minutes=60):
        self.add("coin particle")
        data = self.f.inputs("A lepton, "+"small "*30+"coin particle.", "An elementary particle.")
        contexts = {}
        deep = role_deepen.build(self.f.db,*data,1,5,contexts=contexts)
        gain = role_gain.build(data[2],deep)
        core,graph = learning_core.Core(),links.Graph()
        core.head,graph.head = gain["lesson_head"],gain["link_head"]
        queue = role_priority.build(core, graph, gain, 12, minutes)
        return queue,deep,gain,contexts

    def test_replay(self):
        data = self.inputs()
        r = rp.build(self.f.db,*data)
        self.assertEqual(r["cross_reading_matches"],1)
        self.assertEqual(r,rp.build(self.f.db,*data))
        self.assertFalse(r["alignment_verified"] or r["automatic_learning"])

    def test_zero(self):
        r = rp.build(self.f.db,*self.inputs(0))
        self.assertEqual((r["rows"],r["lookups"]),([],0))

    def test_binding(self):
        data = self.inputs()
        data[0]["tasks"].clear()
        with self.assertRaises(ValueError):
            rp.build(self.f.db,*data)

    def test_cli(self):
        exam = self.f.f.f.f.f.f.exam
        cmd = [sys.executable,"-B",str(DATA.parent/"ai_core.py"),"--home",
               str(exam.f.engine.home),"role-exam"]
        args = ["--exam-id","new","--prediction-sha256",exam.pin,"--queue-minutes","10"]
        def run(stage):
            return json.loads(subprocess.check_output(cmd+[stage]+args))
        r = run("phrases")
        self.assertEqual(r["priority_sha256"],run("prioritize")["report_sha256"])
        self.assertEqual(r.pop("report_sha256"),commitment(r))
