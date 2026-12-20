import unittest

from liquidity_growth_study import INPI, QUOTE, RESERVE, plan


class LiquidityGrowthStudyTest(unittest.TestCase):
    def test_target_5000_spot_value(self):
        r = plan(2500*QUOTE)
        self.assertEqual(int(r["sale_inpi_units"]), 4_000_000*INPI)
        self.assertEqual(int(r["matching_inpi_units"]), 4_000_000*INPI)
        self.assertEqual(int(r["target_pool_inpi_units"]), 5_000_000*INPI)
        self.assertEqual(int(r["target_pool_quote_units"]), 2500*QUOTE)
        self.assertEqual(int(r["spot_valued_pool_quote_units"]), 5000*QUOTE)
        self.assertEqual(int(r["unused_reserve_units"]), 91_000_000*INPI)

    def test_no_growth(self):
        r = plan(500*QUOTE)
        self.assertEqual(r["sale_inpi_units"], "0")
        self.assertEqual(r["matching_inpi_units"], "0")
        self.assertEqual(int(r["unused_reserve_units"]), 99_000_000*INPI)

    def test_full_reserve_boundary(self):
        r = plan(25250*QUOTE)
        self.assertEqual(int(r["total_reserve_committed_units"]), RESERVE)
        self.assertEqual(r["unused_reserve_units"], "0")
        with self.assertRaises(ValueError):
            plan(25250*QUOTE+1)

    def test_invalid_inputs(self):
        for args in ((0,), (True,), (499*QUOTE,), (1, 0, 1),
                     (1, RESERVE+1, 1), (2, 1, 3)):
            with self.subTest(args=args), self.assertRaises(ValueError):
                plan(*args)
        with self.assertRaises(ValueError):
            plan(4, 1, 3)

    def test_conservation_and_price(self):
        for q in (500*QUOTE, 501*QUOTE, 1000*QUOTE, 2500*QUOTE):
            r = plan(q)
            self.assertEqual(int(r["sale_inpi_units"]) +
                             int(r["target_pool_inpi_units"]) +
                             int(r["unused_reserve_units"]), RESERVE)
            self.assertEqual(int(r["target_pool_inpi_units"])*500*QUOTE,
                             q*1_000_000*INPI)
            self.assertEqual(r, plan(q))


if __name__ == "__main__":
    unittest.main()
