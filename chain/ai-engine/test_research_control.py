import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch
from knowledge import research_control as rc, learning_core
from knowledge import pyramid_word_answers as wa, pyramid_word_preflight as pf
from knowledge import pyramid_word_review as rv, pyramid_word_lesson as wl
from knowledge import pyramid_word_reward as rw
from test_pyramid_word_lesson import report_fixture


class ResearchControlTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.home=Path(self.temp.name)
        self.report=report_fixture()
        self.qid=self.report["research_questions"][0]["id"]
        self.sentence="Japan ist ein Land."
        p=patch.object(wa.dna,"run",return_value=self.report)
        p.start()
        self.addCleanup(p.stop)

    def answer(self):
        return wa.run(self.home,"submit",qid=self.qid,report_id=self.report["report_sha256"],
            language="de",word="Japan",answer=self.sentence,source="fixture",confirm=True)["answer_record"]

    def review(self,a,decision="accepted_proposal"):
        aid=a["answer_sha256"]
        pre=pf.run(self.home,self.qid,aid,"de","Japan")
        return rv.run(self.home,"decide",self.qid,aid,pre["preflight_sha256"],
            decision,"fixture",True,"de","Japan")["review_record"]

    def test_empty_read_does_not_create(self):
        r=rc.run(self.home)
        self.assertEqual(r["total"],0)
        self.assertEqual(r["vault"]["available"],100)
        self.assertEqual(list(self.home.iterdir()),[])
        self.assertFalse(r["current_sources_rechecked"])

    def test_pending_then_rejected(self):
        a=self.answer()
        self.assertEqual(rc.run(self.home)["counts"]["review_pending"],1)
        self.review(a,"rejected")
        self.assertEqual(rc.run(self.home)["counts"]["rejected"],1)

    def test_complete_cycle_is_readonly(self):
        a=self.answer()
        r=self.review(a)
        args=(self.qid,a["answer_sha256"],r["review_sha256"],"de","Japan",self.sentence)
        self.assertEqual(rc.run(self.home)["counts"]["lesson_pending"],1)
        p=wl.run(self.home,"preview",*args)
        wl.run(self.home,"apply",*args,expected=p["lesson_head"],preview_id=p["preview_sha256"],confirm=True)
        self.assertEqual(rc.run(self.home)["counts"]["simulation_pending"],1)
        p=rw.run(self.home,"preview",*args)
        rw.run(self.home,"record",*args,preview_id=p["preview_sha256"],confirm=True)
        before={p:p.read_bytes() for p in self.home.rglob("*.sqlite")}
        with patch.object(wa.dna,"run",side_effect=AssertionError("must not scan")):
            result=rc.run(self.home)
            self.assertEqual(result,rc.run(self.home))
        self.assertEqual(result["counts"]["completed"],1)
        self.assertEqual(result["vault"]["credited"],1)
        self.assertTrue(result["items"][0]["receipt_matches_lesson"])
        self.assertEqual(before,{p:p.read_bytes() for p in before})
        self.assertFalse(result["real_payment"])

    def test_conflict_after_receipt(self):
        a=self.answer()
        r=self.review(a)
        args=(self.qid,a["answer_sha256"],r["review_sha256"],"de","Japan",self.sentence)
        p=wl.run(self.home,"preview",*args)
        wl.run(self.home,"apply",*args,expected=p["lesson_head"],preview_id=p["preview_sha256"],confirm=True)
        p=rw.run(self.home,"preview",*args)
        rw.run(self.home,"record",*args,preview_id=p["preview_sha256"],confirm=True)
        learning_core.transact(self.home/"learning-core"/"lessons.sqlite",[
            dict(id="conflict",source="fixture",task="pos",language="de",word="Japan",
                 sentence=self.sentence,label="noun")])
        result=rc.run(self.home)
        self.assertEqual(result["counts"]["inconsistent"],1)
        self.assertEqual(result["vault"]["credited"],1)
        self.assertFalse(result["items"][0]["active_uncontested_lesson"])

    def test_orphaned_review_fails_closed(self):
        a=self.answer()
        self.review(a)
        (self.home/"pyramid-word-answers"/"inbox.sqlite").unlink()
        with self.assertRaises(ValueError):
            rc.run(self.home)
