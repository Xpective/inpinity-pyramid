import unittest

import treasury_risk_study as s


class TreasuryRiskStudyTest(unittest.TestCase):
    def test_rewards_are_funded(self):
        self.assertEqual(s.funded_rewards(1000, 1200, [1, 2, 1]),
                         {"rewards": [250, 500, 250], "remaining": 0})
        self.assertEqual(s.funded_rewards(1000, 100, [1, 1])["remaining"], 900)

    def test_no_stake_or_budget(self):
        self.assertEqual(s.funded_rewards(100, 100, [0, 0]),
                         {"rewards": [0, 0], "remaining": 100})
        self.assertEqual(s.funded_rewards(0, 100, [1])["rewards"], [0])

    def test_rounding_conserves(self):
        r = s.funded_rewards(2, 10, [1, 1, 1, 0])
        self.assertEqual(r["rewards"], [1, 1, 0, 0])
        r = s.funded_rewards(s.MAX, s.MAX, [s.MAX, 2, 1])
        self.assertEqual(sum(r["rewards"]) + r["remaining"], s.MAX)

    def test_stress(self):
        self.assertEqual(s.demo()["treasury_stress"]["before"], 2500)
        self.assertEqual(s.demo()["treasury_stress"]["after"], 2012)
        self.assertEqual(s.stress_basket({"TEST_BTC": 100}, {"TEST_BTC": -10000})["after"], 0)

    def test_invalid_inputs(self):
        for args in ((True, 1, [1]), (1, -1, [1]), (1, 1, [-1])):
            with self.assertRaises(ValueError):
                s.funded_rewards(*args)
        for values, shocks in (({"TEST_BTC": 1}, {}), ({"TEST_BTC": 1}, {"TEST_BTC": -10001}),
                               ({"BTC": 1}, {"BTC": 0})):
            with self.assertRaises(ValueError):
                s.stress_basket(values, shocks)

    def intent(self, **changes):
        args = dict(action="buy", asset="TEST_USDC", purpose="operational_rebalance",
                    amount=10, available=100, per_tx=20, period_remaining=30,
                    approved=True, valid_window=True, independent_review=True,
                    conflicts_clear=True)
        args.update(changes)
        return s.review_intent(**args)

    def test_review_only(self):
        self.assertEqual(self.intent(), "ELIGIBLE_FOR_FURTHER_REVIEW_ONLY")
        self.assertEqual(self.intent(action="sell", asset="TEST_BTC"),
                         "ELIGIBLE_FOR_FURTHER_REVIEW_ONLY")
        self.assertEqual(self.intent(action="burn", asset="TEST_INPI",
                                     purpose="approved_supply_burn"),
                         "ELIGIBLE_FOR_FURTHER_REVIEW_ONLY")
        with self.assertRaises(ValueError):
            self.intent(execution_enabled=True)

    def test_budget_and_review(self):
        for key in ("available", "per_tx", "period_remaining"):
            self.assertEqual(self.intent(**{key: 9}), "REJECT_BUDGET")
        for key in ("approved", "valid_window", "independent_review", "conflicts_clear"):
            self.assertEqual(self.intent(**{key: False}), "REJECT_REVIEW")

    def test_scope_and_asset(self):
        self.assertEqual(self.intent(asset="TEST_INPI"), "REJECT_SCOPE")
        self.assertEqual(self.intent(purpose="price_support"), "REJECT_SCOPE")
        self.assertEqual(self.intent(action="mint"), "REJECT_SCOPE")
        self.assertEqual(self.intent(asset="UNKNOWN"), "REJECT_ASSET")
        self.assertEqual(self.intent(action="burn"), "REJECT_SCOPE")


if __name__ == "__main__":
    unittest.main()
