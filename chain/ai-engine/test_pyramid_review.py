import unittest

from knowledge import pyramid_review as review
from pyramid_language import commitment


class PyramidReviewTests(unittest.TestCase):
    def test_questions_and_hashes(self):
        r=review.build("8"*9,"8"*9,rows=3,trials=3)
        self.assertEqual(len(r["questions"]),4)
        self.assertEqual(len({q["id"] for q in r["questions"]}),4)
        self.assertEqual(r["budget"]["estimated_minutes_selected"],40)
        for q in r["questions"]:
            self.assertTrue(q["requires_human_review"])
            self.assertEqual(q["references"]["control_report_sha256"],r["controls"]["report_sha256"])
        self.assertEqual(r["report_sha256"],commitment({k:v for k,v in r.items() if k!="report_sha256"}))
        self.assertEqual(r,review.build("8"*9,"8"*9,rows=3,trials=3))

    def test_zero_and_positive_evidence(self):
        r=review.build("8"*9,"8"*9,rows=3,trials=3)
        by_target={q["context"]["target"]:q for q in r["questions"] if q["kind"]=="numeric_observation_review"}
        for target in ("45","74"):
            self.assertIsNone(by_target[target]["context"]["statistic"])
            self.assertEqual(by_target[target]["evidence"],[])
        q=by_target["888"]
        self.assertGreater(q["context"]["statistic"]["hits"],0)
        self.assertTrue(q["evidence"])
        self.assertEqual(q["references"]["evidence_sha256"],commitment(q["evidence"]))
        self.assertEqual(q["context"]["corrected_positive_queries"],0)

    def test_evidence_matches_all_queries(self):
        pi,phi="312456789","161803398"
        r=review.build(pi,phi,rows=3,trials=2)
        for q in r["controls"]["results"]:
            n,samples=review.evidence(pi,phi,3,q["target"])[commitment(review.query_identity(q))]
            self.assertEqual(n,q["hits"])
            self.assertEqual(bool(samples),bool(n))

    def test_no_admission(self):
        r=review.build("123456789","132456789",rows=3,trials=2)
        for flag in ("activated","executed","promoted","learning_mutated",
                     "consensus_mutated","reward_reserved","semantic_evidence"):
            self.assertFalse(r[flag])
        self.assertTrue(r["local_only"])
