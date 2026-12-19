import json
import sqlite3
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch
from knowledge import learning_core
from knowledge import pyramid_word_answers as wa, pyramid_word_review as rv
from knowledge import pyramid_word_preflight as pf, pyramid_word_lesson as wl
from knowledge import pyramid_word_dna as dna, pyramid_word_senses as ws
from knowledge import pyramid_sense_lesson as sl
from pyramid_language import commitment
from test_pyramid_word_lesson import report_fixture


class SenseLessonTests(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.home=Path(tmp.name)
        self.path=self.home/"learning-core"/"lessons.sqlite"
        self.dictionary=self.home/"dictionaries.sqlite"
        self.entry=dict(word="Japan",pos="name",senses=[
            dict(glosses=["country in East Asia"]),dict(glosses=["second fixture meaning"])])
        self.report=report_fixture()
        p=self.report["profiles"][0]
        with sqlite3.connect(self.dictionary) as db:
            db.execute("CREATE TABLE dictionary_sources(id,digest,language,attribution)")
            db.execute("CREATE TABLE dictionary_entries(source,line,word,normalized,payload)")
            db.execute("INSERT INTO dictionary_sources VALUES('fixture',?,'de','fixture')",("d"*64,))
            db.execute("INSERT INTO dictionary_entries VALUES('fixture',65,'Japan','japan',?)",
                       (json.dumps(self.entry),))
            node=dict(source="fixture",language="de",code="10116114")
            word=dict(word="Japan",encoding=dict(system="latin-ordinal",sum=42))
            p["source_records"]=[dna.source_record(db,node,word,65,"d"*64)]
            self.senses=ws.inventory(db,p)
        self.report.pop("report_sha256")
        self.report["report_sha256"]=commitment(self.report)
        self.qid=self.report["research_questions"][0]["id"]
        self.sentence="Japan ist ein Land."
        self.sid=self.senses[0]["sense_id"]
        p=patch.object(dna,"run",return_value=self.report)
        p.start()
        self.addCleanup(p.stop)
        self.a=wa.run(self.home,"submit",qid=self.qid,report_id=self.report["report_sha256"],
            language="de",word="Japan",answer=self.sentence,source="fixture",confirm=True)["answer_record"]
        self.aid=self.a["answer_sha256"]
        self.pre=pf.run(self.home,self.qid,self.aid,"de","Japan")

    def review(self,decision="accepted_proposal"):
        return rv.run(self.home,"decide",self.qid,self.aid,self.pre["preflight_sha256"],
                      decision,"fixture",True,"de","Japan")["review_record"]["review_sha256"]

    def invoke(self,rid,action="preview",sid=None,sentence=None,**kwargs):
        return sl.run(self.home,action,self.qid,self.aid,rid,"de","Japan",
                      self.sentence if sentence is None else sentence,
                      self.sid if sid is None else sid,**kwargs)

    def test_explicit_sense_selection_and_pins(self):
        rid=self.review()
        p=self.invoke(rid)
        self.assertEqual(p["status"],"ready_for_explicit_sense_confirmation")
        self.assertEqual(p["candidate"]["payload"]["label"],self.sid)
        self.assertEqual(p["candidate"]["payload"]["task"],"sense")
        self.assertFalse(self.path.exists())
        for opts in (dict(expected=p["lesson_head"],preview_id=p["preview_sha256"],confirm=False),
                     dict(expected=p["lesson_head"],preview_id="f"*64,confirm=True),
                     dict(expected="f"*64,preview_id=p["preview_sha256"],confirm=True)):
            with self.assertRaises(ValueError):
                self.invoke(rid,"apply",**opts)
        self.assertFalse(self.path.exists())
        r=self.invoke(rid,"apply",expected=p["lesson_head"],preview_id=p["preview_sha256"],confirm=True)
        self.assertTrue(r["added"])
        self.assertFalse(r["additional_reward_eligible"])
        self.assertFalse(r["real_payment"])
        self.assertEqual(self.invoke(rid)["status"],"already_recorded")
        self.assertEqual(learning_core.transact(self.path)[0].predict("sense","de","Japan",self.sentence)["answer"],self.sid)
        self.assertFalse((self.home/"pyramid-word-rewards").exists())

    def test_pos_coexists_and_old_origin_unchanged(self):
        rid=self.review()
        args=(self.qid,self.aid,rid,"de","Japan",self.sentence)
        p=wl.run(self.home,"preview",*args)
        wl.run(self.home,"apply",*args,expected=p["lesson_head"],preview_id=p["preview_sha256"],confirm=True)
        p=self.invoke(rid)
        self.invoke(rid,"apply",expected=p["lesson_head"],preview_id=p["preview_sha256"],confirm=True)
        core=learning_core.transact(self.path)[0]
        self.assertEqual(len(core.events),2)
        self.assertEqual(core.events["pyramid-word-review:"+rid]["task"],"pos")
        self.assertEqual(core.predict("pos","de","Japan",self.sentence)["answer"],"name")
        self.assertEqual(core.predict("sense","de","Japan",self.sentence)["answer"],self.sid)
        self.assertEqual(wl.run(self.home,"preview",*args)["status"],"already_recorded")

    def test_reject_changed_selection_and_sentence(self):
        rid=self.review()
        p=self.invoke(rid)
        other=self.senses[1]["sense_id"]
        self.assertNotEqual(p["preview_sha256"],self.invoke(rid,sid=other)["preview_sha256"])
        with self.assertRaises(ValueError):
            self.invoke(rid,"apply",sid=other,expected=p["lesson_head"],preview_id=p["preview_sha256"],confirm=True)
        for kwargs in (dict(sid="f"*64),dict(sentence="Japan ist eine Insel.")):
            with self.assertRaises(ValueError):
                self.invoke(rid,**kwargs)
        self.assertFalse(self.path.exists())

    def test_existing_context_blocked(self):
        rid=self.review()
        learning_core.transact(self.path,[dict(id="prior",task="sense",language="de",
            word="Japan",sentence=self.sentence,label=self.senses[1]["sense_id"],source="fixture")])
        before=self.path.read_bytes()
        self.assertEqual(self.invoke(rid)["status"],"blocked_existing_context_or_conflict")
        self.assertEqual(self.path.read_bytes(),before)

    def test_review_and_source_required(self):
        rid=self.review("rejected")
        with self.assertRaises(ValueError):
            self.invoke(rid)
        self.assertFalse(self.path.exists())

    def test_changed_dictionary_payload_blocks(self):
        rid=self.review()
        self.entry["senses"][0]["glosses"]=["changed"]
        with sqlite3.connect(self.dictionary) as db:
            db.execute("UPDATE dictionary_entries SET payload=?",(json.dumps(self.entry),))
        with self.assertRaises(ValueError):
            self.invoke(rid)
        self.assertFalse(self.path.exists())
