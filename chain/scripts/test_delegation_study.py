import unittest
from delegation_study import Event, snapshot


class DelegationTest(unittest.TestCase):
    def tally(self, events, ballots, height=10, cap=3, mode="delegated"):
        return snapshot(["a","b","c"], events, ballots, height, cap=cap, mode=mode)

    def test_expiry_and_revocation(self):
        events = [Event(1,"a","b",20), Event(4,"b","c",11), Event(12,"a",None)]
        votes = [("c","yes")]
        self.assertEqual(self.tally(events, votes)["totals"]["yes"], 3)
        self.assertEqual(self.tally(events, votes, 11)["totals"]["missing"], 2)
        self.assertEqual(self.tally(events, votes, 12)["peak"], 1)
        self.assertEqual(self.tally(events, votes, mode="direct")["totals"]["yes"], 1)

    def test_override_and_cap(self):
        events = [Event(1,"a","b",20), Event(1,"b","c",20)]
        with self.assertRaisesRegex(ValueError, "cap"):
            self.tally(events, [("c","yes")], cap=2)
        self.assertEqual(self.tally(events, [("b","abstain"),("c","no")], cap=2)["totals"],
                         dict(yes=0, no=1, abstain=2, missing=0))

    def test_invalid_inputs(self):
        for events in ([Event(1,"a","b",20),Event(2,"b","a",20)],
                       [Event(2,"a",None),Event(1,"a",None)], [Event(1,"a","d",2)],
                       [Event(1,"a","b",1)], [Event(True,"a",None)]):
            with self.assertRaises(ValueError):
                self.tally(events, [])
        with self.assertRaises(ValueError):
            self.tally([], [("a","yes"),("a","no")])

    def test_receipt_direct_quorum(self):
        from delegation_study import receipt
        from block_evidence import digest
        events = [Event(1,"a","b",20), Event(1,"c","b",20)]
        def run(votes, quorum=5000, approval=10000):
            return receipt(["a","b","c"], events, votes, 10, mode="delegated",
                           cap=3, proposal="ab"*32, quorum_bps=quorum, approval_bps=approval)
        self.assertFalse(run([("b","yes")])["body"]["quorum_met"])
        votes = [("b","yes"), ("a","abstain")]
        report = run(votes)
        self.assertTrue(report["body"]["passed"])
        self.assertEqual(report, run(votes[::-1]))
        self.assertEqual(report["sha256"], digest(report["body"]))
        self.assertFalse(run([("a","abstain"),("b","abstain")])["body"]["passed"])
        split = [("b","yes"), ("a","no")]
        self.assertTrue(run(split, approval=6666)["body"]["passed"])
        self.assertFalse(run(split, approval=6667)["body"]["passed"])
        for bad in (0, True, 10001):
            with self.assertRaises(ValueError):
                run(votes, bad)

    def test_appeal(self):
        from delegation_study import receipt, review
        def count(choice, cutoff=3):
            return receipt(["a"], [], [("a", choice)], cutoff, mode="direct", cap=1,
                           proposal="ab"*32, quorum_bps=5000, approval_bps=5100)
        first, second = count("no"), count("yes")
        evidence = "cd"*32
        opened = review(first, evidence)
        result = review(first, evidence, corrected=second)["body"]
        self.assertEqual(result["state"], "corrected")
        self.assertEqual(result["appeal"], opened["sha256"])
        self.assertEqual(review(first, evidence, corrected=first)["body"]["state"], "confirmed")
        self.assertFalse(first["body"]["passed"])
        with self.assertRaisesRegex(ValueError, "Snapshot drift"):
            review(first, evidence, corrected=count("yes", 4))
        second["body"]["passed"] = False
        with self.assertRaisesRegex(ValueError, "Receipt drift"):
            review(first, evidence, corrected=second)
