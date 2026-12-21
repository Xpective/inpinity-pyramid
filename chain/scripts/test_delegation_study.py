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
