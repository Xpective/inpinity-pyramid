import json
import sqlite3
import unittest

from knowledge import learning_core, sense_graph, semantic_bridge
from knowledge import pyramid_word_dna as dna, pyramid_word_senses as ws
from pyramid_language import commitment


class WordSenseTests(unittest.TestCase):
    def setUp(self):
        self.db=sqlite3.connect(":memory:")
        self.addCleanup(self.db.close)
        self.db.execute("CREATE TABLE dictionary_sources(id,digest,language,attribution)")
        self.db.execute("CREATE TABLE dictionary_entries(source,line,word,normalized,payload)")
        self.db.execute("INSERT INTO dictionary_sources VALUES('s',?,'de','fixture')",("a"*64,))
        self.entry=dict(word="Bank",pos="noun",senses=[
            dict(glosses=["financial institution"]),dict(glosses=["bench"]),
            dict(glosses=[]),dict(glosses=["x"*500])])
        self.db.execute("INSERT INTO dictionary_entries VALUES('s',1,'Bank','bank',?)",
                        (json.dumps(self.entry),))
        node=dict(source="s",language="de",code="211411",sample={"slots":[1]})
        word=dict(word="Bank",encoding=dict(system="latin-ordinal",sum=28))
        ref=dna.source_record(self.db,node,word,1,"a"*64)
        self.profile=dict(word="Bank",language="de",code=node["code"],source_records=[ref])
        r=dict(schema=1,kind="inpinity-pyramid-word-dna",profiles=[self.profile],
            local_only=True,learning_mutated=False,consensus_mutated=False,
            semantic_evidence=False,source_verified=False,real_payment=False,reward_reserved=False)
        self.report=dict(r,report_sha256=commitment(r))
        self.core=learning_core.Core()

    def test_existing_sense_identity_and_bounds(self):
        r=ws.build(self.db,self.core,self.report)
        graph=sense_graph.graph(semantic_bridge.lookup(self.db,"Bank","de"))
        ids={n["id"] for n in graph["nodes"] if n["kind"]=="sense"}
        self.assertEqual(r["candidate_count"],3)
        self.assertEqual([x["index"] for x in r["candidates"]],[0,1,3])
        self.assertTrue(all(x["sense_id"] in ids for x in r["candidates"]))
        self.assertEqual(len(r["candidates"][2]["glosses"][0]),400)
        self.assertTrue(r["candidates"][2]["excerpt_truncated"])
        self.assertIsNone(r["memory_prediction"])

    def test_context_prediction_is_separate(self):
        sentence="Die Bank verwaltet Geld."
        before=ws.build(self.db,self.core,self.report,sentence)
        self.assertIsNone(before["memory_prediction"]["answer"])
        self.assertEqual(before["memory_prediction"]["reason"],"unknown")
        sid=before["candidates"][0]["sense_id"]
        self.core.apply(dict(id="fixture",task="sense",language="de",word="Bank",
            sentence=sentence,label=sid,source="fixture"))
        head=self.core.head
        after=ws.build(self.db,self.core,self.report,sentence)
        self.assertTrue(after["memory_prediction"]["matches_archived_sense"])
        self.assertEqual(after["memory_prediction"]["reason"],"recall")
        self.assertEqual(after["memory_prediction"]["matched_sense"]["sense_id"],sid)
        self.assertEqual(self.core.head,head)
        self.assertFalse(after["learning_mutated"])
        self.assertFalse(after["semantic_admitted"])

    def test_unmatched_old_label_is_not_source_sense(self):
        sentence="Die Bank steht im Park."
        self.core.apply(dict(id="fixture",task="sense",language="de",word="Bank",
            sentence=sentence,label="bench",source="fixture"))
        r=ws.build(self.db,self.core,self.report,sentence)
        self.assertEqual(r["memory_prediction"]["answer"],"bench")
        self.assertFalse(r["memory_prediction"]["matches_archived_sense"])
        self.assertIsNone(r["memory_prediction"]["matched_sense"])

    def test_changed_source_rejected(self):
        self.entry["senses"][0]["glosses"]=["changed"]
        self.db.execute("UPDATE dictionary_entries SET payload=?",(json.dumps(self.entry),))
        with self.assertRaises(ValueError):
            ws.build(self.db,self.core,self.report)

    def test_changed_report_and_invalid_sentence(self):
        with self.assertRaises(ValueError):
            ws.build(self.db,self.core,dict(self.report,word="changed"))
        for sentence in ("Ein Satz ohne Fokus.","Bank Bank"):
            with self.assertRaises(ValueError):
                ws.build(self.db,self.core,self.report,sentence)
