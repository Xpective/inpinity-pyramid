import sqlite3
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

from knowledge import pyramid_word_reward as rw
from knowledge import pyramid_word_answers as wa, pyramid_word_review as rv
from knowledge import pyramid_word_preflight as pf, pyramid_word_lesson as wl
from knowledge import learning_core
from pyramid_language import commitment
from test_pyramid_word_lesson import report_fixture


DAY="2026-01-01"


def refs(n):
    return {k:commitment([k,n]) for k in (*rw.REFS,"lesson_head")}


class RewardSimulationTests(unittest.TestCase):
    def setUp(self):
        self.db=sqlite3.connect(":memory:")
        self.addCleanup(self.db.close)
        rw.initialize(self.db)
        self.db.commit()

    def record(self,n,day=DAY):
        ref=refs(n)
        pre=rw.preview(rw.replay(self.db),ref,day)
        return rw.record(self.db,ref,day,pre["preview_sha256"],True)

    def test_receipt_conservation_and_duplicate(self):
        r=self.record(1)
        state=rw.replay(self.db)
        self.assertEqual(state,r["state"])
        self.assertEqual((state["available"],state["credited"],state["reserved"]),(99,1,0))
        self.assertFalse(r["real_payment"])
        self.assertFalse(r["redeemable"])
        self.assertFalse(r["independent_review_verified"])
        self.assertEqual(rw.preview(state,refs(1),DAY)["status"],"already_recorded")
        dup=dict(refs(2),contribution_sha256=refs(1)["contribution_sha256"])
        self.assertEqual(rw.preview(state,dup,DAY)["status"],"blocked_duplicate_contribution")
        with self.assertRaises(ValueError):
            self.record(1)
        self.assertEqual(rw.replay(self.db),state)

    def test_limits_and_clock(self):
        for i in range(10):
            self.record(i)
        s=rw.replay(self.db)
        self.assertEqual(rw.preview(s,refs(10),DAY)["status"],"blocked_daily_limit")
        self.assertEqual(rw.preview(s,refs(10),"2025-12-31")["status"],"blocked_clock")
        for i in range(10,100):
            self.record(i,"2026-01-"+str(i//10+1).zfill(2))
        s=rw.replay(self.db)
        self.assertEqual(s["available"],0)
        self.assertEqual(rw.preview(s,refs(100),"2026-01-11")["status"],"blocked_budget")

    def test_stale_confirmation_and_corruption(self):
        p=rw.preview(rw.replay(self.db),refs(2),DAY)
        with self.assertRaises(ValueError):
            rw.record(self.db,refs(2),DAY,p["preview_sha256"],False)
        self.record(1)
        with self.assertRaises(ValueError):
            rw.record(self.db,refs(2),DAY,p["preview_sha256"],True)
        self.assertEqual(rw.replay(self.db)["credited"],1)
        self.db.execute("UPDATE receipts SET payload='{}'")
        with self.assertRaises(ValueError):
            rw.replay(self.db)

    def test_no_read_creation(self):
        with tempfile.TemporaryDirectory() as tmp:
            home=Path(tmp)
            self.assertEqual(rw.run(home,"status")["available"],100)
            self.assertFalse((home/"pyramid-word-rewards").exists())

    def test_requires_applied_lesson_and_restart(self):
        with tempfile.TemporaryDirectory() as tmp, patch.object(rw,"utc_day",return_value=DAY):
            home=Path(tmp)
            report=report_fixture()
            qid=report["research_questions"][0]["id"]
            sentence="Japan ist ein Land."
            with patch.object(wa.dna,"run",return_value=report):
                a=wa.run(home,"submit",qid=qid,report_id=report["report_sha256"],
                    language="de",word="Japan",answer=sentence,source="fixture",confirm=True)["answer_record"]
                aid=a["answer_sha256"]
                p=pf.run(home,qid,aid,"de","Japan")
                review=rv.run(home,"decide",qid,aid,p["preflight_sha256"],
                    "accepted_proposal","fixture",True,"de","Japan")["review_record"]
                args=(qid,aid,review["review_sha256"],"de","Japan",sentence)
                with self.assertRaises(ValueError):
                    rw.run(home,"preview",*args)
                self.assertFalse((home/"pyramid-word-rewards").exists())
                p=wl.run(home,"preview",*args)
                wl.run(home,"apply",*args,expected=p["lesson_head"],preview_id=p["preview_sha256"],confirm=True)
                path=home/"learning-core"/"lessons.sqlite"
                before=path.read_bytes()
                pre=rw.run(home,"preview",*args)
                self.assertEqual(pre["status"],"ready_for_explicit_simulation_confirmation")
                self.assertFalse((home/"pyramid-word-rewards").exists())
                with self.assertRaises(ValueError):
                    rw.run(home,"record",*args,preview_id="f"*64,confirm=True)
                self.assertFalse((home/"pyramid-word-rewards").exists())
                r=rw.run(home,"record",*args,preview_id=pre["preview_sha256"],confirm=True)
                self.assertEqual(rw.run(home,"status"),r["state"])
                self.assertEqual(rw.run(home,"preview",*args)["status"],"already_recorded")
                with self.assertRaises(ValueError):
                    rw.run(home,"record",*args,preview_id=pre["preview_sha256"],confirm=True)
                self.assertEqual(path.read_bytes(),before)
                self.assertEqual(len(learning_core.transact(path)[0].events),1)

    def test_rejected_review_not_eligible(self):
        with tempfile.TemporaryDirectory() as tmp:
            home=Path(tmp)
            report=report_fixture()
            qid=report["research_questions"][0]["id"]
            with patch.object(wa.dna,"run",return_value=report):
                a=wa.run(home,"submit",qid=qid,report_id=report["report_sha256"],
                    language="de",word="Japan",answer="Japan ist ein Land.",source="fixture",confirm=True)["answer_record"]
                aid=a["answer_sha256"]
                p=pf.run(home,qid,aid,"de","Japan")
                r=rv.run(home,"decide",qid,aid,p["preflight_sha256"],
                    "rejected","fixture",True,"de","Japan")["review_record"]
                with self.assertRaises(ValueError):
                    rw.run(home,"preview",qid,aid,r["review_sha256"],"de","Japan","Japan ist ein Land.")
                self.assertFalse((home/"pyramid-word-rewards").exists())
