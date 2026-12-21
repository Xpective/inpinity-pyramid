import unittest
from copy import deepcopy
from native_migration_plan import plan,compare_bank

class MigrationPlanTest(unittest.TestCase):
    def fixture(self):
        return {"chain_id":"test","app_state":{
            "bank":{"balances":[{"address":"a","coins":[{"denom":"stake","amount":"100"},{"denom":"other","amount":"7"}]},
                                {"address":"b","coins":[{"denom":"stake","amount":"9"}]}],
                    "supply":[{"denom":"stake","amount":"109"},{"denom":"other","amount":"7"}]},
            "staking":{"params":{"bond_denom":"stake"}},"mint":{"params":{"mint_denom":"stake"}}}}
    def test_projection_and_reconcile(self):
        before=self.fixture()
        p=plan(before,10**18,18)
        self.assertEqual(p["target_inpi_units"],str(109*10**18))
        self.assertEqual(p["owners_with_stake"],2)
        self.assertFalse(p["upgrade_ready"])
        self.assertEqual(before,self.fixture())
        after=deepcopy(before)
        bank=after["app_state"]["bank"]
        for b in bank["balances"]+[{"coins":bank["supply"]}]:
            for c in b["coins"]:
                if c["denom"]=="stake":
                    c["denom"]="inpi"
                    c["amount"]=str(int(c["amount"])*10**18)
        self.assertTrue(compare_bank(before,after,10**18,18)["bank_projection_match"])
        # Preserve total supply but steal one unit across owners.
        for b,delta in zip(bank["balances"],(-1,1)):
            b["coins"][0]["amount"]=str(int(b["coins"][0]["amount"])+delta)
        with self.assertRaises(ValueError):compare_bank(before,after,10**18,18)
    def test_collision_and_cap(self):
        d=self.fixture()
        with self.assertRaises(ValueError):plan(d,10**18,6)
        with self.assertRaises(ValueError):plan(d,2,18)
        d["app_state"]["bank"]["denom_metadata"]=[{"base":"inpi"}]
        with self.assertRaises(ValueError):plan(d,1,18)
        d=self.fixture()
        d["app_state"]["bank"]["supply"].append({"denom":"inpi","amount":"1"})
        d["app_state"]["bank"]["balances"][0]["coins"].append({"denom":"inpi","amount":"1"})
        with self.assertRaises(ValueError):plan(d,1,18)
