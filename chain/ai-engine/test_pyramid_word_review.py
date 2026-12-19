import sqlite3
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch
from knowledge import pyramid_word_answers as wa, pyramid_word_preflight as pf, pyramid_word_review as rv
from test_pyramid_word_answers import fixture
from pyramid_language import commitment


class WordReviewTests(unittest.TestCase):
    def setUp(self):
        self.db=sqlite3.connect(":memory:")
        self.addCleanup(self.db.close)
        self.answers=sqlite3.connect(":memory:")
        self.addCleanup(self.answers.close)
        self.report=fixture()
        self.qid=self.report["research_questions"][0]["id"]
        self.a=wa.submit(self.answers,self.report,self.qid,self.report["report_sha256"],
                         "Land","fixture",True)
        self.pre=pf.assess(self.a,self.report)

    def save(self,decision="accepted_proposal",note="Quelle geprüft",confirm=True):
        return rv.decide(self.db,self.a,self.pre,self.pre["preflight_sha256"],decision,note,confirm)

    def test_explicit_decision_and_replay(self):
        r=self.save()
        self.assertEqual(r,self.save())
        self.assertEqual(r,rv.load(self.db,self.a))
        self.assertEqual(r["decision"],"accepted_proposal")
        for key in ("semantic_admitted","learning_mutated","reward_reserved","real_payment","source_verified","answer_verified"):
            self.assertFalse(r[key])
        self.assertEqual(r["review_sha256"],commitment({k:v for k,v in r.items() if k!="review_sha256"}))
        with self.assertRaises(ValueError):
            self.save("rejected")
        self.assertEqual(r,rv.load(self.db,self.a))

    def test_invalid_or_stale(self):
        for d,n,c in (("bad","note",True),("rejected","",True),("accepted_proposal","note",False)):
            with self.assertRaises(ValueError):
                self.save(d,n,c)
        stale=pf.assess(self.a,None)
        for pre,expected in ((stale,stale["preflight_sha256"]),(self.pre,"f"*64),
                             (dict(self.pre,answer="tampered"),self.pre["preflight_sha256"])):
            with self.assertRaises(ValueError):
                rv.decide(self.db,self.a,pre,expected,"accepted_proposal","note",True)

    def test_other_decisions(self):
        for decision in ("needs_revision","rejected"):
            with sqlite3.connect(":memory:") as db:
                r=rv.decide(db,self.a,self.pre,self.pre["preflight_sha256"],decision,"Begründung",True)
                self.assertEqual(r["decision"],decision)
                self.assertFalse(r["semantic_admitted"])
            db.close()

    def test_capacity_and_corruption(self):
        with patch.object(rv,"CAPACITY",0):
            with self.assertRaises(ValueError):
                self.save()
        self.save()
        self.db.execute("UPDATE reviews SET payload='{}'")
        with self.assertRaises(ValueError):
            rv.load(self.db,self.a)

    def test_persistence_and_fresh_preflight(self):
        with tempfile.TemporaryDirectory() as tmp:
            home=Path(tmp)
            with patch.object(wa.dna,"run",return_value=self.report):
                a=wa.run(home,"submit",qid=self.qid,report_id=self.report["report_sha256"],
                         language="de",word="Japan",answer="Land",source="fixture",confirm=True)["answer_record"]
                aid=a["answer_sha256"]
                inbox=home/"pyramid-word-answers"/"inbox.sqlite"
                before=inbox.read_bytes()
                self.assertIsNone(rv.run(home,"status",self.qid,aid)["review_record"])
                self.assertFalse((home/"pyramid-word-reviews").exists())
                pre=pf.run(home,self.qid,aid,"de","Japan")
                with self.assertRaises(ValueError):
                    rv.run(home,"decide",self.qid,aid,"f"*64,"accepted_proposal","note",True,"de","Japan")
                self.assertFalse((home/"pyramid-word-reviews").exists())
                r=rv.run(home,"decide",self.qid,aid,pre["preflight_sha256"],
                         "accepted_proposal","note",True,"de","Japan")["review_record"]
                self.assertEqual(r,rv.run(home,"status",self.qid,aid)["review_record"])
                self.assertEqual(inbox.read_bytes(),before)
