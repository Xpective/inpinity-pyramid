import unittest

import economy_distribution as d
import economy_study as e


class DistributionTest(unittest.TestCase):
    def setUp(self):
        self.u=10**18
        self.s=d.Study.open(100001100*self.u,synthetic_funding=1100*self.u).event("e","emit",1,100)

    def test_split_and_replay(self):
        self.assertEqual(sum(d.SHARES.values()),100)
        self.assertEqual(d.split(100)["token_creator"],13)
        self.assertEqual(d.split(100)["rarity"],2)
        for n in range(500):
            self.assertEqual(sum(d.split(n).values()),n)
        with self.assertRaises(ValueError):
            self.s.event("new","emit",100,101)
        with self.assertRaises(ValueError):
            self.s.event("e","emit",101,101)
        s=self.s.event("next","emit",101,e.EPOCH_BLOCKS+1)
        s.assert_conservation()
        self.assertEqual(s.gross,e.simulate(e.EPOCH_BLOCKS+1,s.genesis,"humanity",18)["gross_issued_units"])

    def test_rarity_strict_and_dedup(self):
        with self.assertRaises(ValueError):
            self.s.event("r","find",1,190,[],10)
        s=self.s.event("r","find",1,195,[("a",True,1),("a",True,1),("b",True,1),("c",False,1),("d",True,0)],10)
        self.assertEqual(s.balances["wallet:a"],5)
        self.assertEqual(s.balances["wallet:b"],5)
        self.assertNotIn("wallet:c",s.balances)
        self.assertNotIn("wallet:d",s.balances)
        with self.assertRaises(ValueError):
            s.event("r2","find",1,195,[("a",True,1)],10)
        no=s.event("empty","find",2,220,[],10)
        self.assertEqual(no.balances,s.balances)

    def test_fee_and_help_atomic(self):
        with self.assertRaises(ValueError):
            self.s.event("locked","fund","genesis_locked","wallet:a",1)
        with self.assertRaises(ValueError):
            self.s.event("help","help","p1","project",1001*self.u)
        s=self.s.event("h","help","p1","project",50)
        self.assertEqual(s.balances["wallet:project"],45)
        self.assertEqual(s.burned-self.s.burned,5)
        with self.assertRaises(ValueError):
            s.event("h2","help","p1","project",50)
        s=s.event("f2","fund","synthetic_funding","wallet:a",1000*self.u)
        s=s.event("fee","fee","a")
        self.assertEqual(s.balances["wallet:a"],0)
        self.assertEqual(s.burned-self.s.burned,5+500*self.u)
        with self.assertRaises(ValueError):
            s.event("fee2","fee","a")
        self.assertEqual(self.s.balances.get("wallet:project"),None)
        self.assertEqual(s.balances["genesis_locked"],100000000*self.u)
        for event in s.audit:
            self.assertEqual(sum(event["balance_deltas"].values())+event["burn_delta"],event["gross_delta"])

    def test_donation_rounding_and_replay(self):
        s=self.s.event("fund","fund","synthetic_funding","wallet:donor",101)
        before=s.burned
        s=s.event("d","donate","donor",101)
        self.assertEqual(s.burned,before)
        s=s.event("h","help","invoice","project",101)
        self.assertEqual(s.balances["wallet:project"],91)
        self.assertEqual(s.burned-before,10)
        with self.assertRaises(ValueError):
            s.event("other","help","invoice","project",101)
        s=s.event("tiny","help","tiny-id","project",1)
        self.assertEqual(s.burned-before,10)
        self.assertEqual(s.balances["wallet:project"],92)

    def test_vesting_and_volume(self):
        s=self.s.event("f","fund","synthetic_funding","vesting_reserve",100)
        s=s.event("v","vest","creator","inpi",100,0,10,20)
        with self.assertRaises(ValueError):
            s.event("c0","claim","creator",9)
        s=s.event("c1","claim","creator",10)
        self.assertEqual(s.balances["wallet:creator"],50)
        s=s.event("c2","claim","creator",20)
        self.assertEqual(s.balances["wallet:creator"],100)
        trades=[d.Trade("a","c","x","y",100,10,True),
                d.Trade("b","bad","z","z",1000,100,True),
                d.Trade("c","bad","p","q",1000,100,True),
                d.Trade("d","bad","q","p",1000,100,True)]
        self.assertEqual(d.volume_awards(100,trades,100),{"c":10})
        with self.assertRaises(ValueError):
            d.volume_awards(100,trades+trades,100)
        s=s.event("volume","volume",100,trades,100)
        self.assertEqual(s.balances["wallet:c"],10)
        with self.assertRaises(ValueError):
            s.event("new-window","volume",100,trades,100)

    def test_no_remint_after_burn(self):
        cap=100000000000*self.u
        s=d.Study.open(cap-3,synthetic_funding=10).event("e","emit",1,1)
        s=s.event("f","fund","synthetic_funding","wallet:a",10)
        s=s.event("d","donate_burn","a",10)
        after=s.event("next","emit",2,100)
        self.assertEqual(after.gross,cap)
        self.assertEqual(after.burned,s.burned)
        self.assertEqual(after.balances,s.balances)


if __name__=="__main__":
    unittest.main()
