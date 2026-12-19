import unittest
from knowledge import learning_core as lc, pyramid_sense_contrast as sc
from pyramid_language import commitment


def report(core):
    r=dict(schema=1,kind="inpinity-pyramid-word-senses",word=sc.WORD,
           language=sc.LANGUAGE,code="1003005",lesson_head=core.head,sentence=None,
           local_only=True,learning_mutated=False,consensus_mutated=False,
           semantic_admitted=False,source_verified=False,real_payment=False,reward_reserved=False,
           candidates=[dict(sense_id=c*64,pos="adj",glosses=[g],excerpt_truncated=False)
                       for c,g in zip("ab",sc.GLOSSES)])
    return dict(r,report_sha256=commitment(r))


def rehash(r):
    r.pop("report_sha256")
    r["report_sha256"]=commitment(r)
    return r


class SenseContrastTests(unittest.TestCase):
    def test_groups_and_shortcut_control(self):
        core=lc.Core()
        before=core.state()
        r=sc.build(core,report(core))
        self.assertEqual(r,sc.build(core,report(core)))
        self.assertEqual(r["groups"][0]["temporary"],dict(correct=2,wrong=0,abstained=0))
        self.assertEqual(r["groups"][1]["temporary"],dict(correct=0,wrong=0,abstained=4))
        self.assertEqual(r["groups"][2]["temporary"],dict(correct=0,wrong=1,abstained=0))
        self.assertEqual(r["ambiguous"]["reason"],"tie")
        self.assertIsNone(r["ambiguous"]["answer"])
        self.assertEqual(r["temporary_lesson_count"],2)
        self.assertEqual(core.state(),before)
        self.assertFalse(r["learning_mutated"])

    def test_stale_or_ambiguous_source_blocks(self):
        core=lc.Core()
        r=report(core)
        with self.assertRaises(ValueError):
            sc.build(core,dict(r,code="bad"))
        r["candidates"].append(dict(r["candidates"][0],sense_id="c"*64))
        with self.assertRaises(ValueError):
            sc.build(core,rehash(r))
        r=report(core)
        core.apply(dict(id="existing",source="fixture",task="pos",language="de",
                        word="Japan",sentence="Japan ist ein Land.",label="name"))
        with self.assertRaises(ValueError):
            sc.build(core,r)

    def test_any_historical_overlap_blocks(self):
        core=lc.Core()
        core.apply(sc.lesson("previous",sc.DEMO[0][0],"a"*64))
        before=core.state()
        with self.assertRaises(ValueError):
            sc.build(core,report(core))
        self.assertEqual(core.state(),before)

    def test_replays_other_memory_without_mutation(self):
        core=lc.Core()
        core.apply(dict(id="existing",source="fixture",task="pos",language="de",
                        word="Japan",sentence="Japan ist ein Land.",label="name"))
        before=core.state()
        r=sc.build(core,report(core))
        self.assertEqual(r["original"],before)
        self.assertEqual(r["temporary_lesson_count"],3)
        self.assertEqual(core.state(),before)
        self.assertEqual(r["groups"][0]["baseline"]["abstained"],2)
