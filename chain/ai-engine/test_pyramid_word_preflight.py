import sqlite3
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

from knowledge import pyramid_word_answers as wa, pyramid_word_preflight as pf
from test_pyramid_word_answers import fixture
from pyramid_language import commitment


class WordPreflightTests(unittest.TestCase):
    def setUp(self):
        self.db=sqlite3.connect(":memory:")
        self.addCleanup(self.db.close)
        self.report=fixture()
        self.qid=self.report["research_questions"][0]["id"]
        self.record=wa.submit(self.db,self.report,self.qid,self.report["report_sha256"],
                             "Ungeprüfte Behauptung","Ungeprüfte Quelle",True)

    def test_current_is_not_truth(self):
        r=pf.assess(self.record,self.report)
        self.assertEqual(r["decision"],"human_review_required")
        self.assertEqual([x["status"] for x in r["checks"][:3]],["pass"]*3)
        self.assertFalse(r["answer_verified"])
        self.assertFalse(r["source_verified"])
        self.assertFalse(r["semantic_admitted"])
        self.assertFalse(r["reward_reserved"])
        self.assertEqual(r["preflight_sha256"],commitment({k:v for k,v in r.items() if k!="preflight_sha256"}))
        self.assertEqual(r,pf.assess(self.record,self.report))

    def test_stale_and_missing_report(self):
        newer={k:v for k,v in self.report.items() if k!="report_sha256"}
        newer["scope"]="changed"
        newer["report_sha256"]=commitment(newer)
        for report in (newer,None):
            r=pf.assess(self.record,report)
            self.assertEqual(r["decision"],"blocked_stale_report")
            self.assertEqual(r["checks"][2]["status"],"not_confirmed")
            self.assertFalse(r["answer_verified"])

    def test_tampering(self):
        with self.assertRaises(ValueError):
            pf.assess(dict(self.record,answer="changed"),self.report)
        with self.assertRaises(ValueError):
            pf.assess(self.record,dict(self.report,source_verified=True))

    def test_readonly_and_missing_answer(self):
        with tempfile.TemporaryDirectory() as tmp:
            home=Path(tmp)
            with self.assertRaises(ValueError):
                pf.run(home,self.qid,self.record["answer_sha256"],"de","Japan")
            self.assertFalse((home/"pyramid-word-answers").exists())
            with patch.object(wa.dna,"run",return_value=self.report):
                result=wa.run(home,"submit",qid=self.qid,report_id=self.report["report_sha256"],
                    language="de",word="Japan",answer="Land",source="fixture",confirm=True)
                aid=result["answer_record"]["answer_sha256"]
                path=home/"pyramid-word-answers"/"inbox.sqlite"
                before=path.read_bytes()
                self.assertEqual(pf.run(home,self.qid,aid,"de","Japan")["decision"],"human_review_required")
                with self.assertRaises(ValueError):
                    pf.run(home,self.qid,"f"*64,"de","Japan")
                self.assertEqual(path.read_bytes(),before)
            with patch.object(pf.dna,"run",side_effect=ValueError("changed")):
                self.assertEqual(pf.run(home,self.qid,aid,"de","Japan")["decision"],"blocked_stale_report")
            self.assertEqual(path.read_bytes(),before)
