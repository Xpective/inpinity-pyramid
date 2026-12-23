import json
from pathlib import Path
import unittest

from hybrid_liquidity_study import (
    Budget, CASES, DAILY_HYBRID, GENESIS, I, Q, RATES,
    allocate, buy, scenario, vectors,
)
from liquidity_study import Pool


class HybridStudyTest(unittest.TestCase):
    def setUp(self):
        self.p = Pool.bootstrap(40_000_000 * I, 20_000 * Q)
        self.b = Budget(GENESIS, GENESIS, GENESIS)
        self.gates = dict(approved=True, reference_ok=True, depth_ok=True)

    def test_exact_cross_language_fixture(self):
        path = Path(__file__).parent / "fixtures" / "hybrid_liquidity_vectors_v1.json"
        expected = json.loads(path.read_text(encoding="utf-8"))
        self.assertEqual(len(expected), 15)
        self.assertEqual(vectors(), expected)

    def test_allocation_actual_reward_and_cap(self):
        self.assertEqual(allocate(45 * I, GENESIS),
                         (4275 * I // 100, 1575 * I // 1000,
                          45 * I // 100, 225 * I // 1000))
        for reward in (0, 1, 19, 20, 99, 45 * I, 45 * I // 2):
            for cap in (0, 1, 19, GENESIS):
                f, r, h, m = allocate(reward, cap)
                self.assertEqual(f + r + h + m, reward)
                self.assertLessEqual(r + h + m, cap)
                self.assertEqual(h, (r + h + m) * 20 // 100)
                self.assertEqual(m, (r + h + m) * 10 // 100)
        with self.assertRaises(ValueError):
            allocate(-1, GENESIS)

    def test_default_and_each_gate_fallback(self):
        normal, amount = self.p.swap("buy_inpi", 100 * Q, 1)
        for missing in ("approved", "reference_ok", "depth_ok"):
            gates = dict(self.gates)
            gates[missing] = False
            b = buy(self.p, 100 * Q, 1, 31410, self.b, **gates)
            self.assertEqual((b.pool, b.reference, b.rate, b.budget),
                             (normal, amount, 0, self.b))
        self.assertEqual(buy(self.p, 100 * Q, 1, 31410, self.b).rate, 0)

    def test_budget_ladder_and_cumulative_window(self):
        low = buy(self.p, 100 * Q, 1, 3141, self.b, **self.gates)
        b = Budget(GENESIS, low.vault, GENESIS)
        chosen = buy(self.p, 100 * Q, 1, 31410, b, **self.gates)
        self.assertEqual(chosen.rate, 3141)
        self.assertEqual(chosen.budget.window_remaining, 0)
        again = buy(chosen.pool, 100 * Q, 1, 31410, chosen.budget, **self.gates)
        self.assertEqual(again.rate, 0)
        self.assertEqual(again.budget, chosen.budget)
        for limit in (Budget(0, GENESIS, GENESIS), Budget(GENESIS, GENESIS, 1)):
            self.assertEqual(buy(self.p, 100 * Q, 1, 31410, limit, **self.gates).rate, 0)

    def test_public_lp_is_excluded(self):
        p, _ = self.p.add(self.p.x, self.p.y)
        result = buy(p, 100 * Q, 1, 31410, self.b, **self.gates)
        self.assertEqual(result.rate, 0)
        self.assertEqual(result.pool.shares, p.shares)
        self.assertEqual(result.pool.locked, p.locked)

    def test_slippage_failure_and_invalid_inputs(self):
        for amount, minimum, rate in ((100 * Q, self.p.x, 10000),
                                      (True, 1, 10000), (100 * Q, 1, 31411),
                                      (100 * Q, 1, False), (0, 1, 10000)):
            with self.subTest(amount=amount, minimum=minimum, rate=rate):
                with self.assertRaises(ValueError):
                    buy(self.p, amount, minimum, rate, self.b, **self.gates)
        with self.assertRaises(ValueError):
            self.b.spend(GENESIS + 1)
        self.assertEqual(self.p.x, 40_000_000 * I)
        self.assertEqual(self.b.balance, GENESIS)

    def test_seven_year_scenarios(self):
        path = Path(__file__).parent / "fixtures" / "hybrid_liquidity_seven_year_v1.json"
        expected = json.loads(path.read_text(encoding="utf-8"))
        self.assertEqual(set(expected), set(CASES))
        for name in CASES:
            self.assertEqual(set(expected[name]), {str(rate) for rate in RATES})
            baseline = scenario(name, 0)
            for rate in RATES:
                rows = scenario(name, rate)
                self.assertEqual(len(rows), 7)
                actual = []
                for row in rows:
                    flat = {key: value for key, value in row.items() if key != "pool"}
                    for key in ("inpi_reserve_units", "quote_reserve_units"):
                        flat[key] = row["pool"][key]
                    actual.append(flat)
                self.assertEqual(actual, expected[name][str(rate)])
                spent = 0
                for year, row in enumerate(rows, 1):
                    funded = DAILY_HYBRID * 365 * year
                    self.assertEqual(int(row["hybrid_funded"]), funded)
                    current = int(row["hybrid_spent"])
                    self.assertGreaterEqual(current, spent)
                    self.assertLessEqual(current - spent, DAILY_HYBRID * 365)
                    self.assertEqual(int(row["hybrid_remaining"]) + current, funded)
                    self.assertLessEqual(int(row["genesis_used"]), GENESIS)
                    self.assertEqual(row["pool"]["public_lp_shares"], "0")
                    spent = current
                if rate == 0 or name in ("reference", "stress"):
                    self.assertEqual(rows, baseline)
        self.assertEqual(scenario("reference", 0)[-1]["pool"]["quote_reserve_units"],
                         str(50_000 * Q))
        self.assertEqual(scenario("stress", 0)[-1]["pool"]["quote_reserve_units"],
                         "8134782557")
        self.assertEqual(scenario("middle", 0)[-1]["pool"]["quote_reserve_units"],
                         "70346694054")
        self.assertEqual(scenario("growth", 0)[-1]["pool"]["quote_reserve_units"],
                         "85721610390")


if __name__ == "__main__":
    unittest.main()
