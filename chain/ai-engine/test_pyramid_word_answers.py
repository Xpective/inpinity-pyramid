import copy
import sqlite3
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch
from knowledge import pyramid_word_answers as wa, pyramid_word_questions as q
from pyramid_language import commitment


def fixture():
    p=dict(word="Japan",language="de",code="10116114",encoding=dict(sum=42),
           dna_sha256="a"*64,report_sha256="b"*64,index_snapshot="c"*64,
           sample=dict(slots=list(range(1,9))),
           source_records=[dict(source="fixture",line=65,source_sha256="d"*64,
               payload_sha256="e"*64,senses=[dict(glosses=["Land"])])])
    r=dict(schema=1,kind="inpinity-pyramid-word-dna",local_only=True,
           learning_mutated=False,consensus_mutated=False,reward_reserved=False,
           semantic_evidence=False,real_payment=False,source_verified=False,
           research_questions=q.build([p],None,[]))
    return dict(r,report_sha256=commitment(r))


class WordAnswerTests(unittest.TestCase):
    def setUp(self):
        self.db=sqlite3.connect(":memory:")
        self.addCleanup(self.db.close)
        self.r=fixture()
        self.id=self.r["research_questions"][0]["id"]
        self.digest=self.r["report_sha256"]

    def save(self,answer="Ein Land.",source="fixture:65",confirm=True):
        return wa.submit(self.db,self.r,self.id,self.digest,answer,source,confirm)

    def test_immutable_and_idempotent(self):
        a=self.save()
        self.assertEqual(a,self.save())
        self.assertEqual(a,wa.load(self.db,self.id))
        self.assertEqual(wa.catalog(self.db)[0]["title"],"Bedeutung und Gebrauch: Japan")
        self.assertEqual(a["status"],"pending_review")
        for key in ("learning_mutated","reward_reserved","semantic_admitted","real_payment"):
            self.assertFalse(a[key])
        with self.assertRaises(ValueError):
            self.save(answer="Other")
        self.assertEqual(a,wa.load(self.db,self.id))

    def test_stale_and_invalid(self):
        for args in (("", "source",True),("x"*601,"source",True),
                     ("answer","",True),("answer","source",False)):
            with self.assertRaises(ValueError):
                self.save(*args)
        for qid,rid in (("f"*64,self.digest),(self.id,"f"*64)):
            with self.assertRaises(ValueError):
                wa.submit(self.db,self.r,qid,rid,"answer","source",True)
        changed=copy.deepcopy(self.r)
        changed["research_questions"][0]["question"]="changed"
        with self.assertRaises(ValueError):
            wa.submit(self.db,changed,self.id,self.digest,"answer","source",True)

    def test_capacity_and_integrity(self):
        with patch.object(wa,"CAPACITY",0):
            with self.assertRaises(ValueError):
                self.save()
        a=self.save()
        self.db.execute("UPDATE answers SET payload=? WHERE question_id=?",("{}",self.id))
        with self.assertRaises(ValueError):
            wa.load(self.db,self.id)

    def test_local_restart_and_no_read_creation(self):
        with tempfile.TemporaryDirectory() as tmp:
            home=Path(tmp)
            self.assertIsNone(wa.run(home,"status",qid=self.id)["answer_record"])
            self.assertEqual(wa.run(home,"list")["answers"],[])
            self.assertFalse((home/"pyramid-word-answers").exists())
            with patch.object(wa.dna,"run",return_value=self.r) as read:
                result=wa.run(home,"submit",qid=self.id,report_id=self.digest,
                    language="de",word="Japan",answer="Land",source="fixture",confirm=True)
                read.assert_called_once_with(home,"de","Japan",None,None)
            self.assertEqual(result["answer_record"],wa.run(home,"status",qid=self.id)["answer_record"])
            self.assertEqual(len(wa.run(home,"list")["answers"]),1)
