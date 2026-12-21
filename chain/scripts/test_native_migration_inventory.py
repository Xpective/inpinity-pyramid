import unittest
from native_migration_inventory import inspect,unique

class InventoryTest(unittest.TestCase):
    def fixture(self):
        return {"chain_id":"test","app_state":{"bank":{"balances":[{"address":"a","coins":[{"denom":"stake","amount":"100"}]}],"supply":[{"denom":"stake","amount":"100"}]},"staking":{"params":{"bond_denom":"stake"}},"mint":{"params":{"mint_denom":"stake"}},"distribution":{"rewards":[{"denom":"stake","amount":"1.5"}]}}}
    def test_inventory(self):
        d=self.fixture()
        r=inspect(d)
        self.assertEqual(r["stake_units"],"100")
        self.assertIn("distribution.rewards.[].denom",r["literal_denom_paths"])
        self.assertEqual(r["candidate_1_to_10pow18_base_units"],str(100*10**18))
        self.assertEqual(d,self.fixture())
    def test_invalid(self):
        d=self.fixture()
        d["app_state"]["bank"]["supply"][0]["amount"]="99"
        with self.assertRaises(ValueError):inspect(d)
        with self.assertRaises(ValueError):unique([("x",1),("x",2)])
