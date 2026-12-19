import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch
from contextlib import closing

from knowledge import pyramid_archive as pa, pyramid_review, numeric_index as ni


class ArchiveTests(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.home=Path(tmp.name)
        self.path=self.home/"pyramid-research"/"archive.sqlite"
        self.report=pyramid_review.build("8"*9,"8"*9,rows=3,trials=3)
        self.uid=self.report["report_sha256"]
        self.qid=self.report["questions"][0]["id"]

    def prepare(self):
        with patch.object(pyramid_review,"run",return_value=self.report):
            return pa.run(self.home,"prepare")

    def decide(self,**kw):
        args=dict(report_id=self.uid,question_id=self.qid,
                  decision="confirmed_observation",note="fixture reviewed",confirm=True)
        args.update(kw)
        return pa.run(self.home,"review",**args)

    def test_prepare_and_readonly(self):
        self.assertEqual(pa.run(self.home,"status")["reports"],[])
        self.assertFalse(self.path.exists())
        self.assertEqual(self.prepare()["report_sha256"],self.uid)
        self.assertEqual(self.prepare()["report_sha256"],self.uid)
        before=self.path.read_bytes()
        self.assertEqual(pa.run(self.home,"show",report_id=self.uid)["report"],self.report)
        self.assertEqual(pa.run(self.home,"status")["reports"][0]["pending"],4)
        self.assertEqual(before,self.path.read_bytes())

    def test_review_idempotence_and_no_admission(self):
        self.prepare()
        a=self.decide()
        self.assertEqual(a,self.decide())
        self.assertFalse(a["review"]["semantic_admitted"])
        self.assertFalse(a["real_payment"])
        self.assertEqual(pa.run(self.home,"status")["reports"][0]["reviewed"],1)
        with self.assertRaises(ValueError):
            self.decide(note="changed")
        self.assertEqual(len(pa.run(self.home,"show",report_id=self.uid)["reviews"]),1)

    def test_explicit_confirmation_and_binding(self):
        self.prepare()
        for kw in (dict(confirm=False),dict(question_id="a"*64),dict(report_id="b"*64),
                   dict(note=""),dict(decision="approve_semantics")):
            with self.assertRaises(ValueError):
                self.decide(**kw)
        self.assertEqual(pa.run(self.home,"status")["reports"][0]["reviewed"],0)

    def test_tamper(self):
        self.prepare()
        with closing(ni.writable(self.path)) as db, db:
            db.execute("UPDATE reports SET payload='{}'")
        with self.assertRaises(ValueError):
            pa.run(self.home,"show",report_id=self.uid)

    def test_review_without_archive(self):
        with self.assertRaises(ValueError):
            self.decide()
        self.assertFalse(self.path.exists())
