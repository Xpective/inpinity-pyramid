import unittest
from answer_inbox import digest, snapshot
from answer_review import assess, validate_request


def fixture(kind="source_check", answer="Manual section 4", source="Manual"):
    q = {"id":"a"*64,"resolved":True,"question":"Does this source support the claim?",
         "context":{"sentence":"Example sentence"},
         "evidence":[{"version":1,"locator":"Manual section 4","source":"Manual"}]}
    report = {"kind":"inpinity-contextual-questions","local_only":True,
              "queue":{"lesson_head":"lesson","link_head":"link","tasks":[
                  {"id":q["id"],"kind":kind,"flags":["no_direct_support"]}]},
              "questions":[q]}
    record = {"task_id":q["id"],"snapshot_sha256":snapshot(report,q),
              "answer":answer,"source":source,"status":"pending_review"}
    record["id"]=digest(record)
    return record,report


class ReviewTests(unittest.TestCase):
    def test_existing_reference(self):
        record,report=fixture()
        r=assess(record,report)
        self.assertIn("existing_reference_mentioned",r["flags"])
        self.assertIn("no_direct_support",r["prior_review_flags"])
        self.assertIn("bereits",r["followups"][0])
        self.assertFalse(r["source_verified"])
        self.assertFalse(r["admitted"])

    def test_new_source_not_verified(self):
        r=assess(*fixture(answer="Other reference",source="Other source"))
        self.assertEqual(r["matched_references"],[])
        self.assertIn("source_independence_not_established",r["flags"])
        self.assertFalse(r["real_payment"])

    def test_language_followup(self):
        r=assess(*fixture(kind="review",answer="Sitzplatz",source=""))
        self.assertIn("source_field_empty",r["flags"])
        self.assertIn("grammatischen",r["followups"][0])
        self.assertFalse(r["learning_mutated"])

    def test_stale(self):
        record,report=fixture()
        report["queue"]["lesson_head"]="changed"
        r=assess(record,report)
        self.assertEqual(r["decision"],"stale_question")
        self.assertFalse(r["reward_reserved"])

    def test_tamper_and_invalid_input(self):
        record,report=fixture()
        record["answer"]="changed"
        with self.assertRaises(ValueError):
            assess(record,report)
        with self.assertRaises(ValueError):
            validate_request({"answer_id":"../private"})
        with self.assertRaises(ValueError):
            validate_request({"answer_id":"a"*64,"approve":True})
