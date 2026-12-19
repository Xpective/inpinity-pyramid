import tempfile
import unittest
from pathlib import Path
from answer_inbox import Inbox, annotate, validate


def fixture():
    return annotate({"kind":"inpinity-contextual-questions","local_only":True,
                     "queue":{"lesson_head":"lesson","link_head":"link"},
                     "questions":[{"id":"a"*64,"resolved":True,"question":"Welche Bedeutung hat Bank?",
                                   "context":{"sentence":"Die Bank am Fluss"},"evidence":[]}]})


class InboxTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.path = Path(self.temp.name)/"private"/"inbox.sqlite"
        self.inbox = Inbox(self.path)
        self.report = fixture()
        self.data = {"task_id":"a"*64,"snapshot_sha256":self.report["questions"][0]["snapshot_sha256"],
                     "answer":"Sitzplatz","source":"Beispiel"}

    def test_persistence_and_idempotence(self):
        self.assertEqual(self.inbox.list(), [])
        self.assertFalse(self.path.exists())
        record = self.inbox.submit(self.data,self.report)
        self.assertEqual(Inbox(self.path).list(), [record])
        self.assertEqual(self.inbox.submit(self.data,self.report),record)
        self.assertEqual(record["status"],"pending_review")
        self.assertFalse(record["learning_mutated"])
        self.assertFalse(record["reward_reserved"])
        self.assertEqual(self.path.stat().st_mode & 0o777, 0o600)

    def test_changed_question(self):
        self.report["questions"][0]["question"]="Changed"
        with self.assertRaisesRegex(ValueError,"changed"):
            self.inbox.submit(self.data,self.report)
        self.assertFalse(self.path.exists())

    def test_duplicate_changed_answer(self):
        self.inbox.submit(self.data,self.report)
        with self.assertRaisesRegex(ValueError,"already"):
            self.inbox.submit(dict(self.data,answer="Other"),self.report)
        self.assertEqual(len(self.inbox.list()),1)

    def test_input_validation(self):
        for data in (dict(self.data,answer=""),dict(self.data,answer="a"*1001),
                     dict(self.data,source="x"*301),dict(self.data,reward=1),
                     dict(self.data,task_id="../private")):
            with self.assertRaises(ValueError):
                validate(data)
