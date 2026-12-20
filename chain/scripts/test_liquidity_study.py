import unittest

from liquidity_study import Pool, demo, INPI_UNIT, QUOTE_UNIT, RESERVE_INPI


class LiquidityStudyTest(unittest.TestCase):
    def setUp(self):
        self.p = Pool.bootstrap(100_000*INPI_UNIT, 500*QUOTE_UNIT)

    def test_locked_bootstrap_and_reserve(self):
        self.assertEqual(self.p.locked, self.p.shares)
        self.assertEqual(self.p.public_shares, 0)
        with self.assertRaises(ValueError):
            self.p.withdraw_public(1)
        with self.assertRaises(ValueError):
            Pool.bootstrap(RESERVE_INPI+1, 1)

    def test_public_deposit_and_withdrawal(self):
        q, shares = self.p.add(self.p.x, self.p.y)
        self.assertEqual(q.spot, self.p.spot)
        self.assertEqual(q.locked, self.p.locked)
        self.assertEqual(q.public_shares, shares)
        restored, assets = q.withdraw_public(shares)
        self.assertEqual(restored, self.p)
        self.assertEqual(assets, (self.p.x, self.p.y))
        with self.assertRaises(ValueError):
            q.withdraw_public(shares+1)

    def test_additional_locked_deposit(self):
        q, shares = self.p.add(self.p.x, self.p.y, lock=True)
        self.assertEqual(q.locked, self.p.locked+shares)
        self.assertEqual(q.public_shares, 0)

    def test_swaps_keep_lock_and_invariant(self):
        for direction, amount in (("buy_inpi", 100*QUOTE_UNIT),
                                  ("sell_inpi", 1000*INPI_UNIT)):
            q, out = self.p.swap(direction, amount, 1)
            self.assertGreater(out, 0)
            self.assertGreaterEqual(q.x*q.y, self.p.x*self.p.y)
            self.assertEqual(q.locked, self.p.locked)
            self.assertEqual(q.shares, self.p.shares)
            if direction == "buy_inpi":
                self.assertGreater(q.spot, self.p.spot)
            else:
                self.assertLess(q.spot, self.p.spot)

    def test_invalid_and_slippage(self):
        with self.assertRaises(ValueError):
            self.p.add(self.p.x, self.p.y+1)
        with self.assertRaises(ValueError):
            self.p.swap("buy_inpi", 1, self.p.x)
        with self.assertRaises(ValueError):
            self.p.swap("unknown", 1, 1)
        with self.assertRaises(ValueError):
            self.p.swap("buy_inpi", True, 1)

    def test_demo_preserves_locked_position(self):
        d = demo()
        self.assertEqual(d["status"], "SYNTHETIC_OFFLINE_ONLY")
        self.assertEqual(d["after_public_withdrawal"]["locked_lp_shares"],
                         d["initial"]["locked_lp_shares"])
        self.assertEqual(d["after_public_withdrawal"]["public_lp_shares"], "0")
        self.assertGreater(int(d["after_public_withdrawal"]["quote_reserve_units"]), 0)


if __name__ == "__main__":
    unittest.main()
