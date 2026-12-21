import unittest
from copy import deepcopy
from native_migration_modules import project, decimal

class ModuleProjectionTest(unittest.TestCase):
    def fixture(self):
        module=lambda name,address:{"@type":"/cosmos.auth.v1beta1.ModuleAccount","name":name,"base_account":{"address":address}}
        coin=lambda amount:{"denom":"stake","amount":amount}
        return {"chain_id":"test","app_state":{
            "bank":{"balances":[{"address":"bond","coins":[coin("100000000")]},{"address":"unbond","coins":[coin("5")]}],
                    "supply":[coin("100000005")]},
            "auth":{"accounts":[module("bonded_tokens_pool","bond"),module("not_bonded_tokens_pool","unbond")]},
            "staking":{"params":{"bond_denom":"stake","key_rotation_fee":coin("1")},
                       "validators":[{"tokens":"100000000","delegator_shares":"100000000.000000000000000000",
                                      "min_self_delegation":"1","status":"BOND_STATUS_BONDED"}],
                       "unbonding_delegations":[{"entries":[{"initial_balance":"5","balance":"5"}]}]},
            "mint":{"params":{"mint_denom":"stake"}},
            "distribution":{"fee_pool":{"community_pool":[coin("1.125")]},
                 "validator_historical_rewards":[{"rewards":{"cumulative_reward_ratio":[coin("0.001")]}}],
                 "delegator_starting_infos":[{"starting_info":{"stake":"100000000.000000000000000000"}}]},
            "gov":{"params":{"min_deposit":[coin("10")]}}}}
    def test_power_and_pools(self):
        d=self.fixture()
        a=project(d,1,18);b=project(d,10**18,18)
        self.assertTrue(a["power_safe_at_unchanged_reduction"])
        self.assertFalse(b["power_safe_at_unchanged_reduction"])
        self.assertEqual(a["source_voting_power"],"100")
        self.assertEqual(b["candidate_voting_power"],str(10**20))
        self.assertTrue(b["staking_pools"]["bonded_tokens_pool"]["matches"])
        self.assertTrue(b["staking_pools"]["not_bonded_tokens_pool"]["matches"])
        self.assertFalse(b["upgrade_ready"])
        self.assertEqual(d,self.fixture())
    def test_unreconciled_and_invalid(self):
        d=self.fixture();d["app_state"]["staking"]["validators"][0]["tokens"]="99999999"
        r=project(d,1,18)
        self.assertFalse(r["staking_pools"]["bonded_tokens_pool"]["matches"])
        self.assertFalse(r["upgrade_ready"])
        with self.assertRaises(ValueError):decimal("0.0000000000000000001")
        with self.assertRaises(ValueError):decimal("NaN")
