import unittest

import economy_study as economy
from validator_budget import demo, distribute


class BudgetTest(unittest.TestCase):
    def test_economy_example(self):
        result = demo()
        self.assertEqual(result["validator_pool_units"], 450 * economy.UNIT)
        self.assertEqual(result["groups"]["a"], dict(operator=60 * economy.UNIT,
                                                      delegators=90 * economy.UNIT))

    def test_remainders_and_order(self):
        groups = {"b": (1, 2, 0), "a": (3, 0, 10000)}
        for budget in (0, 1, 2, 17, 10**28+1):
            result = distribute(budget, groups)
            self.assertEqual(result, distribute(budget, dict(reversed(groups.items()))))
            self.assertEqual(sum(sum(row.values()) for row in result.values()), budget)
        self.assertEqual(distribute(1, groups)["a"]["operator"], 1)

    def test_bad_inputs(self):
        for groups in ({}, {"a": (0, 1, 1)}, {"b": (1, 0, 10001)}, {"a": (1, -1, 0)}):
            with self.assertRaises(ValueError):
                distribute(10, groups)
