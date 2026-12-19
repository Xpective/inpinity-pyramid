import tempfile
import unittest
from pathlib import Path
from answer_inbox import Inbox
from test_answer_review import fixture
import followup_dialogue as fd


class FollowupTests(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.inbox=Inbox(Path(tmp.name)/"private"/"inbox.sqlite")
        self.record,self.report=fixture()
        self.review=fd.view(self.inbox,self.record,self.report)
        self.data={"answer_id":self.record["id"],"review_sha256":self.review["review_sha256"],
                   "index":0,"answer":"A specific passage supports the claim.","source":"Manual section 4"}

    def test_persistence_and_replay(self):
        row=fd.submit(self.inbox,self.record,self.report,self.data)
        self.assertEqual(fd.submit(self.inbox,self.record,self.report,self.data),row)
        result=fd.view(Inbox(self.inbox.path),self.record,self.report)
        self.assertEqual(result["replies"],[row])
        self.assertFalse(result["dialogue_complete"])
        self.assertFalse(row["learning_mutated"])
        self.assertFalse(row["real_payment"])

    def test_complete_not_approved(self):
        fd.submit(self.inbox,self.record,self.report,self.data)
        fd.submit(self.inbox,self.record,self.report,dict(self.data,index=1,answer="No independent source."))
        result=fd.view(self.inbox,self.record,self.report)
        self.assertTrue(result["dialogue_complete"])
        self.assertFalse(result["admitted"])
        self.assertFalse(result["reward_reserved"])

    def test_duplicate_changed(self):
        fd.submit(self.inbox,self.record,self.report,self.data)
        with self.assertRaisesRegex(ValueError,"already"):
            fd.submit(self.inbox,self.record,self.report,dict(self.data,answer="Changed"))

    def test_stale(self):
        row=fd.submit(self.inbox,self.record,self.report,self.data)
        self.report["queue"]["lesson_head"]="changed"
        result=fd.view(self.inbox,self.record,self.report)
        self.assertEqual(result["historical_replies"],[row])
        self.assertFalse(result["can_reply"])
        with self.assertRaisesRegex(ValueError,"stale"):
            fd.submit(self.inbox,self.record,self.report,dict(self.data,index=1))

    def test_validation(self):
        for d in (dict(self.data,index=True),dict(self.data,index=3),
                  dict(self.data,answer=""),dict(self.data,answer="x"*801),
                  dict(self.data,reward=1),dict(self.data,review_sha256="bad")):
            with self.assertRaises(ValueError):
                fd.validate(d)
