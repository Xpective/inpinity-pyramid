import unittest

import economy_study as e


class EconomyStudyTest(unittest.TestCase):
    def test_epoch_boundaries(self):
        for epoch in range(27):
            first = epoch * e.EPOCH_BLOCKS + 1
            last = (epoch + 1) * e.EPOCH_BLOCKS
            self.assertEqual(e.scheduled_reward(first), e.INITIAL_REWARD >> epoch)
            self.assertEqual(e.scheduled_reward(last), e.INITIAL_REWARD >> epoch)
        self.assertEqual(e.scheduled_reward(e.MAX_BLOCKS), 0)

    def test_split_conservation_and_zero_share(self):
        for amount in range(1001):
            for policy in e.SHARES:
                split = e.split_reward(amount, policy)
                self.assertEqual(sum(split.values()), amount)
                self.assertGreaterEqual(min(split.values()), 0)
                if policy == "original":
                    self.assertEqual(split["humanity"], 0)

    def test_initial_reward(self):
        r = e.simulate(1, 0, "humanity")
        self.assertEqual(r["buckets_units"], {
            "validators": 45*e.UNIT, "community": 10*e.UNIT,
            "chain_creator": 10*e.UNIT, "token_creator": 15*e.UNIT,
            "burn": 10*e.UNIT, "humanity": 10*e.UNIT})
        self.assertEqual(r["net_supply_units"], 90*e.UNIT)

    def test_cross_epoch(self):
        r = e.simulate(e.EPOCH_BLOCKS + 1, 0, "humanity")
        self.assertEqual(r["gross_reward_units"],
                         e.EPOCH_BLOCKS*e.INITIAL_REWARD + e.INITIAL_REWARD//2)
        self.assertEqual(len(r["epochs"]), 2)

    def test_cap_partial_and_no_remint(self):
        for policy in e.SHARES:
            genesis = e.CAP - e.INITIAL_REWARD - 3
            r = e.simulate(100, genesis, policy)
            self.assertEqual(r["gross_issued_units"], e.CAP)
            self.assertEqual(r["reward_bearing_blocks"], 2)
            self.assertEqual(r["epochs"][0]["partial_reward_units"], 3)
            self.assertEqual(r["unissued_capacity_units"], 0)
            self.assertLess(r["net_supply_units"], e.CAP)
            self.assertEqual(r["gross_reward_units"], e.INITIAL_REWARD+3)
        self.assertEqual(e.simulate(100, e.CAP, "humanity")["gross_reward_units"], 0)

    def test_zero_and_invalid_inputs(self):
        self.assertEqual(e.simulate(0, 7, "humanity")["net_supply_units"], 7)
        for args in ((-1,0,"original"),(True,0,"original"),(1,-1,"humanity"),
                     (1,e.CAP+1,"humanity"),(e.MAX_BLOCKS+1,0,"humanity"),
                     (1,0,"unknown")):
            with self.subTest(args=args), self.assertRaises(ValueError):
                e.simulate(*args)

    def test_1000_year_reference(self):
        n = 1000*e.BLOCKS_PER_YEAR
        a, b = (e.simulate(n, 0, p) for p in e.SHARES)
        expected = sum(min(e.EPOCH_BLOCKS, max(0,n-i*e.EPOCH_BLOCKS)) *
                       (e.INITIAL_REWARD >> i) for i in range(11))
        self.assertEqual(a["gross_reward_units"], expected)
        self.assertEqual(a["gross_reward_units"], b["gross_reward_units"])
        self.assertEqual(a["burned_reward_units"], b["burned_reward_units"])
        self.assertGreater(b["buckets_units"]["humanity"], 0)
        self.assertEqual(sum(b["buckets_units"].values()), expected)

    def test_per_block_equivalence(self):
        for n in (1, 2, 31):
            for policy in e.SHARES:
                genesis = e.CAP - n*e.INITIAL_REWARD + 7
                result = e.simulate(n+10, genesis, policy)
                totals = dict.fromkeys(e.BUCKETS, 0)
                used = genesis
                for block in range(1,n+11):
                    reward = min(e.scheduled_reward(block), e.CAP-used)
                    used += reward
                    for k,v in e.split_reward(reward, policy).items():
                        totals[k] += v
                self.assertEqual(result["buckets_units"], totals)

    def test_far_future_bounded(self):
        r = e.simulate(e.MAX_BLOCKS, 0, "humanity")
        self.assertLessEqual(len(r["epochs"]), e.INITIAL_REWARD.bit_length())
        self.assertLessEqual(r["gross_issued_units"], e.CAP)
        self.assertEqual(r, e.simulate(e.MAX_BLOCKS, 0, "humanity"))

    def test_eighteen_decimal_cap_and_reserve(self):
        unit = 10**18
        genesis = e.GENESIS_LIQUIDITY_RESERVE_INPI * unit
        r = e.simulate(1000*e.BLOCKS_PER_YEAR, genesis, "humanity", 18)
        self.assertEqual(r["cap_units"], 10**29)
        self.assertEqual(r["genesis_units"], 10**26)
        self.assertEqual(r["gross_reward_units"], 99_792_140_625 * unit)
        self.assertEqual(r["gross_issued_units"], 99_892_140_625 * unit)
        self.assertGreater(r["cap_units"], e.MAX_BLOCKS)
        self.assertEqual(e.string_integers(r)["cap_units"], str(10**29))

    def test_voluntary_burn_does_not_restore_capacity(self):
        genesis = e.CAP - e.INITIAL_REWARD
        a = e.simulate(3, genesis, "humanity")
        b = e.simulate(3, genesis, "humanity", voluntary_burn_units=123)
        self.assertEqual(a["gross_reward_units"], b["gross_reward_units"])
        self.assertEqual(a["unissued_capacity_units"], 0)
        self.assertEqual(b["unissued_capacity_units"], 0)
        self.assertEqual(a["net_supply_units"] - b["net_supply_units"], 123)
        with self.assertRaises(ValueError):
            e.simulate(0, 0, "humanity", voluntary_burn_units=1)
        with self.assertRaises(ValueError):
            e.simulate(1, 0, "humanity", decimals=8)

    def test_block_count_crosses_genesis_million(self):
        a = e.simulate(1_000_000, 0, "humanity")
        b = e.simulate(1_000_001, 0, "humanity")
        self.assertEqual(b["gross_reward_units"] - a["gross_reward_units"], e.INITIAL_REWARD)


if __name__ == "__main__":
    unittest.main()
