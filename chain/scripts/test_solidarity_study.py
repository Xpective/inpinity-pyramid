import unittest

import solidarity_study as s


class SolidarityStudyTest(unittest.TestCase):
    def test_credit_window(self):
        self.assertEqual(s.active_credits(24, list(range(25)) + [24, 24]), 12)
        self.assertEqual(s.active_credits(24, [12, 13, 24]), 2)
        self.assertEqual(s.active_credits(0, [0, 0]), 1)
        with self.assertRaises(ValueError):
            s.active_credits(24, [25])

    def test_tier_boundaries(self):
        self.assertEqual([s.tier_weight(i) for i in range(13)],
                         [100,105,105,110,110,110,115,115,115,120,120,120,120])
        for bad in (-1, 13, True):
            with self.assertRaises(ValueError):
                s.tier_weight(bad)

    def test_budget_cap(self):
        self.assertEqual(s.budgets(10000, 2000, True), (8000, 2000))
        self.assertEqual(s.budgets(10000, 300, True), (9700, 300))
        self.assertEqual(s.budgets(10000, 9000, False), (10000, 0))
        self.assertEqual(s.budgets(4, 4, True), (4, 0))
        with self.assertRaises(ValueError):
            s.budgets(10, 11, True)

    def test_demo(self):
        d = s.demo()
        self.assertEqual(d["regular"]["projects"], [4000, 4000])
        self.assertEqual(d["bonus"]["projects"], [909, 1091])

    def test_abstention_and_quorum(self):
        ballots = [(12, (5000, 0))]
        self.assertEqual(s.allocate(100, ballots, 2, True, True),
                         {"projects": [50, 0], "retained": 50})
        self.assertEqual(s.allocate(100, ballots, 2, True, False)["retained"], 100)
        self.assertEqual(s.allocate(100, [], 2, quorum=True)["retained"], 100)

    def test_integer_rounding_and_replay(self):
        ballots = [(0, (3333, 3333, 3334))]
        self.assertEqual(s.allocate(2, ballots, 3, quorum=True)["projects"], [1,0,1])
        a = s.allocate(s.MAX_AMOUNT, ballots, 3, quorum=True)
        self.assertEqual(sum(a["projects"]) + a["retained"], s.MAX_AMOUNT)
        self.assertEqual(a, s.allocate(s.MAX_AMOUNT, ballots, 3, quorum=True))

    def test_invalid_ballots(self):
        for ballot in ((0, (10001, 0)), (0, (5001, 5000)),
                       (0, (-1, 0)), (0, (1,)), (True, (0, 0))):
            with self.subTest(ballot=ballot), self.assertRaises(ValueError):
                s.allocate(100, [ballot], 2, quorum=True)


if __name__ == "__main__":
    unittest.main()
