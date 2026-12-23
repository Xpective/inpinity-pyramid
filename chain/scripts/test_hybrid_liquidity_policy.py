import unittest
from dataclasses import replace

from hybrid_liquidity_policy import (
    Observation, Controller, GlobalBudget, WINDOW, ceiling, depth_ok, fund_actual,
)
from hybrid_liquidity_study import Budget, buy, RATES, I, Q, GENESIS
from liquidity_study import Pool


def observation(end, **changes):
    return replace(Observation(end, 250000 * Q, 1000 * Q, 10, 10, 10,
                               True, True, True), **changes)


GATES = dict(approved=True, reference_ok=True, depth_ok=True)


class RiskPolicyTest(unittest.TestCase):
    def test_exact_depth_and_five_levels(self):
        for quote, rate in ((0, 0), (19999, 0), (20000, 3141),
                            (50000, 10000), (100000, 16180), (250000, 31410)):
            self.assertEqual(ceiling(observation(100, quote=quote * Q)), rate)
        self.assertFalse(depth_ok(20_000 * Q, 10_000 * Q))
        self.assertFalse(depth_ok(92_505 * Q, 10_000 * Q))
        self.assertTrue(depth_ok(92_506 * Q, 10_000 * Q))

    def test_all_rungs_and_stale_or_replayed_windows(self):
        c = Controller()
        for index in range(1, 13):
            c = c.observe(observation(index * WINDOW))
            self.assertEqual(c.rate, RATES[index // 3])
        self.assertEqual(c.effective(1201), 31410)
        self.assertEqual(c.effective(1301), 0)
        with self.assertRaises(ValueError):
            c.observe(observation(1200))
        self.assertEqual(c.observe(observation(1400)).rate, 0)

    def test_safety_downshift_and_recovery(self):
        c = Controller(1200, 31410)
        for changes in (dict(verified=False), dict(activity_ok=False),
                        dict(ownership_ok=False), dict(depeg_bps=51),
                        dict(volatility_bps=101), dict(deviation_bps=101),
                        dict(notional=1000000 * Q)):
            stopped = c.observe(observation(1300, **changes))
            self.assertEqual(stopped.rate, 0)
            for i in (1400, 1500):
                stopped = stopped.observe(observation(i))
                self.assertEqual(stopped.rate, 0)
            self.assertEqual(stopped.observe(observation(1600)).rate, 3141)
        self.assertEqual(c.observe(observation(1300, quote=50000 * Q)).rate, 10000)

    def test_global_budget_shared_across_routes(self):
        p = Pool.bootstrap(40_000_000 * I, 20_000 * Q)
        c = Controller(1200, 31410)
        start = GlobalBudget(100_000 * I, 4000 * I, 10000 * I, 4000 * I)
        b = start
        total = 0
        # The exact same global owner is carried from one route to the next.
        for _ in range(64):
            result, b = b.spend(p, 100 * Q, 1, c, 1201,
                                approved=True, reference_ok=True, depth_gate=True)
            total += result.vault
            self.assertEqual(b.balance + total, start.balance)
            self.assertLessEqual(total, start.block_remaining)
        self.assertGreater(total, 0)
        self.assertEqual(result.rate, 0)
        self.assertLess(b.block_remaining, 620 * I)
        normal, out = p.swap("buy_inpi", 100 * Q, 1)
        for ordinal, live in ((1400, True), (1201, False)):
            result, same = start.spend(p, 100 * Q, 1, c, ordinal,
                                       approved=live, reference_ok=True, depth_gate=True)
            self.assertEqual((result.pool, result.reference, same), (normal, out, start))

    def test_current_route_cannot_use_stale_deep_pool_tier(self):
        p = Pool.bootstrap(40_000_000 * I, 20_000 * Q)
        c = Controller(1200, 31410)
        b = GlobalBudget(GENESIS, GENESIS, GENESIS, GENESIS)
        result, _ = b.spend(p, 100 * Q, 1, c, 1201,
                            approved=True, reference_ok=True, depth_gate=True)
        self.assertEqual(result.rate, 3141)
        result, same = b.spend(p, 10_000 * Q, 1, c, 1201,
                               approved=True, reference_ok=True, depth_gate=True)
        self.assertEqual(result.rate, 0)
        self.assertEqual(same, b)

    def test_actual_rewards_at_halving_and_cap(self):
        self.assertEqual(fund_actual(45 * I, GENESIS)[2], 45 * I // 100)
        self.assertEqual(fund_actual(45 * I // 2, GENESIS)[2], 225 * I // 1000)
        self.assertEqual(fund_actual(45 * I, 0)[2], 0)
        self.assertEqual(fund_actual(45 * I, 11), (45 * I - 11, 8, 2, 1))

    def test_repeated_round_trips_and_split_buys(self):
        for rate in RATES:
            for size in (1, 100, 1000, 10000):
                p = Pool.bootstrap(40_000_000 * I, 20_000 * Q)
                b = Budget(100000 * I, 100000 * I, 6480 * I)
                spent = 0
                paid = 0
                for _ in range(32):
                    result = buy(p, size * Q, 1, rate, b, **GATES)
                    p, back = result.pool.swap("sell_inpi", result.reference, 1)
                    self.assertLessEqual(back, size * Q)
                    spent += result.vault
                    paid += size * Q - back
                    b = result.budget
                self.assertGreaterEqual(paid, 0)
                self.assertEqual(p.x, 40_000_000 * I + spent)
                self.assertEqual(p.y, 20_000 * Q + paid)
                self.assertEqual(spent + b.balance, 100000 * I)
        # 64 consecutive split buys use one window; no per-call reset.
        p = Pool.bootstrap(40_000_000 * I, 20_000 * Q)
        b = Budget(GENESIS, 6480 * I, 6480 * I)
        total = received = 0
        for _ in range(64):
            result = buy(p, 100 * Q, 1, 31410, b, **GATES)
            p, b = result.pool, result.budget
            total += result.vault
            received += result.reference
        self.assertLessEqual(total, 6480 * I)
        self.assertEqual(p.x + received, 40_000_000 * I + total)
        self.assertEqual(p.y, 26400 * Q)

    def test_public_lp_and_low_price_stress(self):
        p = Pool.bootstrap(40_000_000 * I, 20_000 * Q)
        for _ in range(5):
            augmented, shares = p.add(p.x, p.y)
            result = buy(augmented, 100 * Q, 1, 31410,
                         Budget(GENESIS, GENESIS, GENESIS), **GATES)
            self.assertEqual(result.vault, 0)
            p, _ = result.pool.withdraw_public(shares)
        # Reduce quote at fixed INPI inventory: 50/90/99% modeled price decline.
        for quote in (10000, 2000, 200):
            p = Pool.bootstrap(40_000_000 * I, quote * Q)
            c = Controller(1200, 31410).observe(observation(1300, quote=quote * Q))
            self.assertEqual(c.rate, 0)
            b = GlobalBudget(GENESIS, 6480 * I, 6480 * I, 6480 * I)
            result, same = b.spend(p, 100 * Q, 1, c, 1301,
                                   approved=True, reference_ok=True, depth_gate=True)
            self.assertEqual(result.vault, 0)
            self.assertEqual(same, b)

    def test_invalid_inputs(self):
        for end in (0, 1, 101):
            with self.assertRaises(ValueError):
                observation(end)
        with self.assertRaises(ValueError):
            Controller(100, 0, 0, 1)
        with self.assertRaises(ValueError):
            GlobalBudget(-1, 0, 0, 0)


if __name__ == "__main__":
    unittest.main()
