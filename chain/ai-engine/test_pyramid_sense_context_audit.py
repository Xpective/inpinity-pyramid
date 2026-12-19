import unittest
from knowledge import learning_core as lc, pyramid_sense_contrast as sc
from knowledge import pyramid_sense_context_audit as ca
from test_pyramid_sense_contrast import report


class ContextAuditTests(unittest.TestCase):
    def test_fixed_diagnostic_exposes_shortcut_without_relabeling(self):
        core = lc.Core()
        before = core.state()
        r = ca.build(core, report(core))
        self.assertEqual(r, ca.build(core, report(core)))
        self.assertEqual([x["review_status"] for x in r["groups"][0]["cases"]],
                         ["single_context_coverage"]*2)
        self.assertEqual([x["review_status"] for x in r["groups"][1]["cases"]],
                         ["no_prediction"]*4)
        control = r["groups"][2]["cases"][0]
        self.assertFalse(control["original_correct"])
        self.assertEqual(control["original_answer"], "a"*64)
        self.assertEqual(control["review_status"], "partial_context_review")
        self.assertEqual(control["uncovered_tokens"], ["להרמה"])
        self.assertEqual(r["ambiguous"]["review_status"], "no_prediction")
        self.assertEqual(r["ambiguous"]["original_reason"], "tie")
        self.assertEqual(core.state(), before)
        self.assertFalse(r["prediction_policy_changed"])

    def test_union_is_not_single_context_coverage(self):
        core = lc.Core()
        for uid, sentence in (("x","Bank Geld."),("y","Bank Kredit.")):
            core.apply(dict(id=uid, source="fixture", task="sense", language="de",
                            word="Bank", sentence=sentence, label="finance"))
        r = ca.inspect(core, "de", "Bank", "Bank Geld Kredit.")
        self.assertEqual(r["original_answer"],"finance")
        self.assertEqual(r["uncovered_tokens"],[])
        self.assertEqual(r["review_status"],"partial_context_review")
        self.assertEqual(len(r["best_single_context_uncovered"]),1)

    def test_exact_recall_and_conflict(self):
        core = lc.Core()
        item = dict(id="x",source="fixture",task="sense",language="de",
                    word="Bank",sentence="Die Bank.",label="finance")
        core.apply(item)
        self.assertEqual(ca.inspect(core,"de","Bank","Die Bank.")["review_status"],"exact_recall")
        core.apply(dict(item,id="y",source="other",label="bench"))
        r = ca.inspect(core,"de","Bank","Die Bank.")
        self.assertEqual(r["review_status"],"no_prediction")
        self.assertEqual(r["original_reason"],"conflict")

    def test_active_only_and_no_state_change(self):
        core = lc.Core()
        item = sc.lesson("x","האבן קשה מאוד.","a"*64)
        core.apply(item)
        core.apply(dict(item,id="revision",label="b"*64))
        before = core.state()
        r = ca.inspect(core,sc.LANGUAGE,sc.WORD,"האבן קשה.")
        self.assertEqual(r["original_answer"],"b"*64)
        self.assertEqual(r["supporting_contexts"][0]["ids"],["revision"])
        self.assertTrue(r["human_review_required"])
        self.assertEqual(core.state(),before)
