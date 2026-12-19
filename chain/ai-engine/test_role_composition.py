import json
import subprocess
import sys
import unittest

import test_role_phrases
from ai_core import DATA
from knowledge import role_composition as comp, role_phrases
from pyramid_language import commitment


class CompositionTests(unittest.TestCase):
    def setUp(self):
        self.row = dict(term="worm", middle="dragon", group=2, task_id="x",
                        flags=["competing_cues"], limits=[])
        self.finding = dict(phrase="sea serpent", start=0, end=11, cross_reading=True)
        self.text = "Sea serpent, a mythical dragon with scales and fins."
        self.words = {"sea serpent":"A mythical dragon with scales.",
                      "sea":"Water.", "serpent":"A creature with scales and fins."}

    def lookup(self, word):
        return [dict(word=word, pos="noun", source="s", line=1,
                     senses=[dict(glosses=[self.words[word]])])] if word in self.words else []

    def result(self):
        return comp.compare(self.row, self.finding, self.text, self.lookup)

    def test_partition(self):
        r = self.result()
        self.assertEqual(r["visible_phrase_only"], ["mythical"])
        self.assertEqual(r["shared"], ["scales"])
        self.assertEqual(r["visible_parts_only"], ["fins"])
        self.assertEqual(r["status"], "review_phrase_cues")

    def test_anchors(self):
        self.text = "Sea serpent, a dragon or sea serpent."
        r = self.result()
        self.assertEqual(r["status"], "no_overlap")
        self.assertEqual(r["whole"]["examples"][0]["anchors"], ["dragon"])

    def test_missing_part(self):
        del self.words["sea"]
        self.assertEqual(self.result()["status"], "incomplete")

    def test_missing_gloss(self):
        self.words["sea serpent"] = ""
        self.assertEqual(self.result()["status"], "incomplete")

    def test_negative(self):
        self.words["sea"] = "Not a lake."
        self.assertEqual(self.result()["status"], "check_negation")
        self.words["sea"] = "Water."
        self.row["flags"].append("marker_other_reading")
        self.assertEqual(self.result()["status"], "check_negation")

    def test_parts(self):
        self.words["sea serpent"] = "A monster."
        self.assertEqual(self.result()["status"], "parts_only")

    def test_shared(self):
        self.words["sea serpent"] = "An animal with scales."
        self.assertEqual(self.result()["status"], "shared_only")

    def test_limit(self):
        self.words["sea"] = "water "*700
        self.assertEqual(self.result()["status"], "incomplete")

    def test_span(self):
        self.finding["start"] += 1
        with self.assertRaises(ValueError):
            self.result()

    def inputs(self, minutes=60):
        f = test_role_phrases.PhraseTests()
        self.addCleanup(f.doCleanups)
        f.setUp()
        args = f.inputs(minutes)
        cache = {}
        db = f.f.db
        phrases = role_phrases.build(db,*args,cache=cache)
        return db, phrases, args[-1], cache

    def test_replay(self):
        args = self.inputs()
        r = comp.build(*args)
        self.assertEqual(r["compared"], 1)
        self.assertEqual(r, comp.build(*args))
        self.assertFalse(r["automatic_learning"] or r["activated"])

    def test_binding(self):
        db,phrases,contexts,cache = self.inputs()
        with self.assertRaises(ValueError):
            comp.build(db,phrases,contexts,{})
        with self.assertRaises(ValueError):
            comp.build(db,phrases,{},cache)
        phrases["rows"].clear()
        with self.assertRaises(ValueError):
            comp.build(db,phrases,contexts,cache)

    def test_empty(self):
        r = comp.build(*self.inputs(0))
        self.assertEqual((r["extra_lookups"],r["rows"]), (0,[]))

    def test_cli(self):
        f = test_role_phrases.PhraseTests()
        self.addCleanup(f.doCleanups)
        f.setUp()
        exam = f.f.f.f.f.f.f.exam
        cmd = [sys.executable,"-B",str(DATA.parent/"ai_core.py"),"--home",
               str(exam.f.engine.home),"role-exam"]
        args = ["--exam-id","new","--prediction-sha256",exam.pin,"--queue-minutes","10"]
        def run(stage):
            return json.loads(subprocess.check_output(cmd+[stage]+args))
        r = run("composition")
        self.assertEqual(r["phrases_sha256"],run("phrases")["report_sha256"])
        self.assertEqual(r.pop("report_sha256"),commitment(r))
