import unittest
from curriculum.semantic import examine
from evolution_controller import develop

class ControllerTests(unittest.TestCase):
    def test_reproducible_plan(self):
        c={"schema":1,"tasks":[{"id":"a","answer":"word"},{"id":"b","answer":"reason"}]}
        reports=[("one",examine(c,{"a":"wrong"}))]
        checkpoint={"count":1,"sha256":"0"*64}
        r=develop(c,reports,checkpoint)
        self.assertEqual(r,develop(c,iter(reports),checkpoint))
        self.assertEqual([x["reason"] for x in r["next_actions"]],["unresolved_error","unseen"])
        self.assertNotIn("answer",r["next_actions"][0]["task"])
    def test_correction(self):
        c={"schema":1,"tasks":[{"id":"a","answer":"word"}]}
        r=develop(c,[("one",examine(c,{"a":"wrong"})),("two",examine(c,{"a":"word"}))],{})
        self.assertEqual(r["consolidation"]["resolved_errors"],1)
        self.assertEqual(r["consolidation"]["open_errors"],0)
        self.assertEqual(r["next_actions"][0]["reason"],"scheduled_review")
