import unittest
import governance_study as g
import lending_study as l

class GovernanceTest(unittest.TestCase):
    def test_vote_budget_replay(self):
        s=g.Study.open({"a":100,"b":50},{"a":("x","y","z"),"b":("q",)})
        with self.assertRaises(ValueError):s.apply("p",1,"q","propose","a","p","x",1,5)
        with self.assertRaises(ValueError):s.apply("p",1,"x","propose","a","p","x",101,5)
        s=s.apply("p",1,"x","propose","a","p","x",80,5)
        self.assertEqual(s.budgets["a"],20)
        s=s.apply("v",2,"x","vote","p",True)
        with self.assertRaises(ValueError):s.apply("v2",2,"x","vote","p",True)
        with self.assertRaises(ValueError):s.apply("v",2,"y","vote","p",True)
        with self.assertRaises(ValueError):s.apply("c",4,"z","close","p")
        s=s.apply("c",5,"z","close","p")
        self.assertEqual(s.budgets,{"a":100,"b":50})
        s.validate()
    def test_bounty_and_lending(self):
        r=g.demo()
        self.assertEqual(r["zone_budgets"],{"north":"900","south":"500"})
        self.assertEqual(r["paid"]["worker"],"100")
        self.assertFalse(r["execution_enabled"])
        r=l.demo()
        self.assertTrue(r["eligible_candidate"])
        self.assertTrue(r["liquidation_candidate"])
        self.assertEqual(r["shortfall_if_liquidated"],"15")
        self.assertFalse(l.evaluate(pool=1000,principal=100,collateral_units=149,price_num=1,price_den=1,stress_bps=0,liquidation_cost_bps=0,reputation=100)["eligible_candidate"])
