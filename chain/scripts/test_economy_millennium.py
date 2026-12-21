import unittest

import economy_study as e
import economy_millennium as m


class MillenniumTest(unittest.TestCase):
    def test_calendar_and_precision(self):
        s = m.scenario(6000, 18, "original")
        self.assertEqual(s["first_epoch_duration_years_exact"], "95")
        self.assertEqual(s["points"][2]["reward_ordinals"], e.EPOCH_BLOCKS)
        self.assertEqual(s["points"][2]["next_scheduled_reward_units"], 50 * 10**18)
        self.assertEqual(s["points"][4]["gross_units"], 99_892_140_625 * 10**18)
        # Infinite unrounded schedule: 99.864B rewards + 0.1B reserve.
        # Integer rounding can only lower this, so cap is not reached.
        self.assertIsNone(s["first_cap_ordinal"])
        self.assertLess(s["points"][-1]["gross_units"], s["cap_units"])
        self.assertGreaterEqual(s["points"][-1]["remaining_cap_units"], 36_000_000 * 10**18)
        self.assertEqual(s["points"][-1]["next_effective_reward_units"], 0)
        self.assertLess(m.scenario(4000, 18, "original")["points"][2]["remaining_cap_units"],
                        s["points"][2]["remaining_cap_units"])
        for ms in (0, 999, 60001, True):
            with self.assertRaises(ValueError):
                m.scenario(ms, 18, "original")

    def test_exact_cap_ordinal(self):
        for d in (6, 18):
            for policy in e.SHARES:
                self.assertIsNone(m.first_cap_ordinal(e.GENESIS_LIQUIDITY_RESERVE_INPI * 10**d, policy, d))
                # Counterfactual larger Genesis allocation exercises cap clipping.
                g = 200_000_000 * 10**d
                n = m.first_cap_ordinal(g, policy, d)
                self.assertIsNotNone(n)
                cap = 100_000_000_000 * 10**d
                self.assertEqual(e.simulate(n, g, policy, d)["gross_issued_units"], cap)
                self.assertLess(e.simulate(n-1, g, policy, d)["gross_issued_units"], cap)
                self.assertIsNone(m.first_cap_ordinal(0, policy, d))
                self.assertEqual(m.first_cap_ordinal(cap, policy, d), 0)

    def test_batch_and_replay_guard(self):
        g = 100_000_000 * 10**18
        a = m.Ledger.open(g)
        n = e.EPOCH_BLOCKS
        events = []
        for last, burn in ((n-1, 0), (n+1, 9), (n+100, 0)):
            buckets = m.expected_buckets(a, last)
            event = (a.ordinal+1, last, buckets, burn)
            events.append(event)
            a = a.advance(*event)
        self.assertEqual(a, m.replay(g, "original", 18, events))
        r = e.simulate(a.ordinal, g, "original", 18, 9)
        self.assertEqual(a.net, r["net_supply_units"])
        with self.assertRaises(ValueError):
            a.advance(*events[-1])
        with self.assertRaises(ValueError):
            a.advance(a.ordinal+2, a.ordinal+2, m.expected_buckets(a, a.ordinal+2))
        bad = m.expected_buckets(a, a.ordinal+1)
        bad["validators"] += 1
        with self.assertRaises(ValueError):
            a.advance(a.ordinal+1, a.ordinal+1, bad)
        self.assertEqual(a, m.replay(g, "original", 18, events))

    def test_cap_partial_burn_no_remint(self):
        cap = 100_000_000_000 * 10**18
        a = m.Ledger.open(cap - 3)
        a = a.advance(1, 1, m.expected_buckets(a, 1), 1)
        self.assertEqual(a.gross, cap)
        b = a.advance(2, 1000, m.expected_buckets(a, 1000))
        self.assertEqual(b.net, a.net)
        self.assertEqual(b.gross, cap)
        with self.assertRaises(ValueError):
            b.advance(1001, 1001, m.expected_buckets(b, 1001), b.net+1)

    def test_json_integers_are_strings(self):
        r = m.report((6000,))
        self.assertEqual(r["status"], "DRAFT_OFFLINE_ONLY")
        self.assertIsNone(r["live_supply"])
        self.assertEqual(len(r["scenarios"]), 4)
        self.assertEqual(r["scenarios"][0]["cap_units"], str(10**17))
        self.assertEqual(r["scenarios"][2]["cap_units"], str(10**29))
        self.assertEqual(r, m.report((6000,)))


if __name__ == "__main__":
    unittest.main()
