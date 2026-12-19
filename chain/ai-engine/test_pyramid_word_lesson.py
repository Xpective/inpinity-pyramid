import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

from knowledge import pyramid_word_answers as wa, pyramid_word_review as rv
from knowledge import pyramid_word_preflight as pf, pyramid_word_lesson as wl
from knowledge import learning_core, links
from pyramid_language import commitment
from test_pyramid_word_answers import fixture


def report_fixture():
    r=fixture()
    q=r["research_questions"][0]["words"][0]
    r["profiles"]=[dict(q,sample=dict(slots=q["slots"]),
        source_records=[dict(source="fixture",line=65,source_sha256="d"*64,
                             payload_sha256="e"*64,pos="name")])]
    r.pop("report_sha256")
    r["report_sha256"]=commitment(r)
    return r


class WordLessonTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.home=Path(self.temp.name)
        self.path=self.home/"learning-core"/"lessons.sqlite"
        self.report=report_fixture()
        self.qid=self.report["research_questions"][0]["id"]
        self.sentence="Japan ist ein Land."
        self.patcher=patch.object(wa.dna,"run",return_value=self.report)
        self.patcher.start()
        self.addCleanup(self.patcher.stop)
        self.a=wa.run(self.home,"submit",qid=self.qid,report_id=self.report["report_sha256"],
            language="de",word="Japan",answer=self.sentence+" Wortart: Eigenname.",
            source="fixture:65",confirm=True)["answer_record"]
        self.aid=self.a["answer_sha256"]
        self.pre=pf.run(self.home,self.qid,self.aid,"de","Japan")
        self.r=rv.run(self.home,"decide",self.qid,self.aid,self.pre["preflight_sha256"],
            "accepted_proposal","Beispiel und Wortart geprüft",True,"de","Japan")["review_record"]
        self.rid=self.r["review_sha256"]

    def invoke(self,action="preview",sentence=None,**kwargs):
        return wl.run(self.home,action,self.qid,self.aid,self.rid,"de","Japan",
                      self.sentence if sentence is None else sentence,**kwargs)

    def test_preview_readonly(self):
        r=self.invoke()
        self.assertEqual(r,self.invoke())
        self.assertEqual(r["status"],"ready_for_explicit_operator_confirmation")
        self.assertEqual(r["candidate"]["payload"]["task"],"pos")
        self.assertEqual(r["candidate"]["payload"]["label"],"name")
        self.assertIn("source_unverified",r["immune"]["flags"])
        self.assertFalse(self.path.exists())
        self.assertFalse(r["learning_mutated"])

    def test_apply_requires_exact_pins(self):
        p=self.invoke()
        for kwargs in (dict(confirm=False,expected=p["lesson_head"],preview_id=p["preview_sha256"]),
                       dict(confirm=True,expected=p["lesson_head"],preview_id="f"*64),
                       dict(confirm=True,expected="f"*64,preview_id=p["preview_sha256"])):
            with self.assertRaises(ValueError):
                self.invoke("apply",**kwargs)
        self.assertFalse(self.path.exists())
        r=self.invoke("apply",confirm=True,expected=p["lesson_head"],preview_id=p["preview_sha256"])
        self.assertTrue(r["added"])
        self.assertTrue(r["learning_mutated"])
        self.assertFalse(r["reward_reserved"])
        core=learning_core.transact(self.path)[0]
        self.assertEqual(len(core.events),1)
        self.assertEqual(core.predict("pos","de","Japan",self.sentence)["answer"],"name")
        self.assertEqual(self.invoke()["status"],"already_recorded")
        with self.assertRaises(ValueError):
            self.invoke("apply",confirm=True,expected=p["lesson_head"],preview_id=p["preview_sha256"])
        self.assertEqual(len(learning_core.transact(self.path)[0].events),1)

    def test_existing_context_blocked(self):
        item=dict(id="existing",task="pos",language="de",word="Japan",
                  sentence=self.sentence,label="noun",source="fixture")
        learning_core.transact(self.path,[item])
        before=self.path.read_bytes()
        p=self.invoke()
        self.assertEqual(p["status"],"blocked_existing_context_or_conflict")
        self.assertIn("prospective_conflict",p["immune"]["flags"])
        with self.assertRaises(ValueError):
            self.invoke("apply",confirm=True,expected=p["lesson_head"],preview_id=p["preview_sha256"])
        self.assertEqual(self.path.read_bytes(),before)

    def test_sentence_and_review_binding(self):
        with self.assertRaises(ValueError):
            self.invoke(sentence="Japan ist eine Insel.")
        with self.assertRaises(ValueError):
            wl.run(self.home,"preview",self.qid,self.aid,"f"*64,"de","Japan",self.sentence)
        with self.assertRaises(ValueError):
            wl.proposal(self.a,dict(self.r,decision="rejected"),self.report,self.sentence)
        self.assertFalse(self.path.exists())

    def test_report_changed_or_ambiguous(self):
        changed=report_fixture()
        changed["profiles"][0]["source_records"][0]["pos"]="noun"
        changed.pop("report_sha256")
        changed["report_sha256"]=commitment(changed)
        with patch.object(wa.dna,"run",return_value=changed):
            with self.assertRaises(ValueError):
                self.invoke()
        self.assertFalse(self.path.exists())
