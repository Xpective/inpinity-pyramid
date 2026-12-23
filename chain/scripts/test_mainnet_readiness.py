import unittest,copy
import mainnet_readiness as m
from block_evidence import digest

class MainnetReadinessTest(unittest.TestCase):
    def test_actual_checkout_and_detached_ci(self):
        actual=m.inspect();b=actual["body"]
        self.assertEqual(actual["report_sha256"],digest(b))
        self.assertEqual(b["gate_count"],94)
        self.assertEqual(b["formal_acceptance_verified"],0)
        self.assertEqual(len(b["groups"]),16)
        self.assertIn("monetary",b["tracked_module_directories"])
        self.assertEqual(len(b["ai_gates"]),10)
        self.assertIsNone(b["compiled_legacy_profile"])
        self.assertEqual(b["reported_successful_workflows"],0)
        rows=[{"name":n,"head_sha":b["revision"],"id":i+1,"status":"completed","conclusion":"success"}
              for i,n in enumerate(("repository-checks","go-ci"))]
        report=m.inspect(ci=rows)["body"]
        self.assertEqual(report["reported_successful_workflows"],2)
        self.assertFalse(report["ci_source_authenticated"])
        self.assertEqual(report["formal_acceptance_verified"],0)
        self.assertFalse(report["mainnet_authorized"])
        wrong=copy.deepcopy(rows);wrong[0]["head_sha"]="0"*40
        with self.assertRaises(ValueError):m.inspect(ci=wrong)
        with self.assertRaises(ValueError):m.inspect(ci=rows[:1]*2)
    def test_checked_markers_are_not_acceptance(self):
        b=m.inspect()["body"]
        text=(m.ROOT_DIR/m.PRODUCTION_MASTER).read_text().replace("- [ ] **F1.1","- [x] **F1.1")
        review=m.build(text,b["revision"],True,["chain/x/pyramid/keeper.go"],[],m.ai.inspect(m.ROOT_DIR))["body"]
        self.assertTrue(review["groups"][0]["gates"][0]["document_checked"])
        self.assertFalse(review["groups"][0]["gates"][0]["acceptance_verified"])
        self.assertFalse(review["production_authorized"])


    def test_priority_review_covers_all_existing_gates(self):
        report=m.inspect()["body"]
        p=report["review_priorities"];queue=p["queue"]
        self.assertEqual(len(queue),16)
        self.assertEqual(queue[0]["group"],"F3")
        expected={g["id"] for group in report["groups"] for g in group["gates"]}
        assigned=[g for q in queue for g in q["gate_ids"]]
        self.assertEqual(len(assigned),94);self.assertEqual(set(assigned),expected)
        self.assertFalse(p["release_scope_approved"]);self.assertFalse(p["automatic_activation"])
        self.assertTrue(all(q["status"]=="REVIEW_REQUIRED" and not q["formal_acceptance_verified"] for q in queue))
        broken=copy.deepcopy(m.REVIEW_PRIORITIES)
        kind,reason,ids=broken["F1"];broken["F1"]=(kind,reason,ids[:-1])
        from unittest.mock import patch
        with patch.object(m,"REVIEW_PRIORITIES",broken):
            with self.assertRaises(ValueError):m.inspect()
