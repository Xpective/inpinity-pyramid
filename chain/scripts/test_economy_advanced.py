import unittest
from unittest.mock import patch
import economy_advanced as a
import economy_distribution as d
import economy_study as e
import crosschain_coverage as c
import pyramid_origin as p

class AdvancedTest(unittest.TestCase):
    def test_windows_and_epoch_cap(self):
        u=10**18
        s=d.Study.open(100000000*u).event("emit","emit",1,200)
        trade=[d.Trade("t","c","x","y",100,10,True)]
        with self.assertRaises(ValueError):s.event("skip","creator_window",200,100,trade,100)
        with self.assertRaises(ValueError):s.event("over","creator_window",100,1300*u+1,trade,100)
        s2=s.event("w","creator_window",100,100,trade,100)
        self.assertEqual(s2.balances["wallet:c"],10)
        self.assertEqual(s2.gross,s.gross)
        with self.assertRaises(ValueError):s2.event("repeat","creator_window",100,100,[],100)
        with self.assertRaises(ValueError):s2.event("legacy","volume",100,[],100)
        with self.assertRaises(ValueError):s2.event("replay","creator_window",200,100,trade,100)
        end=s2.event("empty","creator_window",200,0,[],100)
        end.assert_conservation()
        self.assertEqual(a.epoch_budget(0,100000000000*u-3)["gross_budget"],3)
    def test_qf_and_burn(self):
        C=a.Contribution
        one=[C("a","x","p",100,True),C("b","x","p",100,True)]
        self.assertEqual(a.matching(100,one,200,100),{})
        two=one+[C("c","y","p",100,True)]
        self.assertEqual(a.matching(100,two,200,60),{"p":60})
        s=d.Study.open(1000,synthetic_funding=200)
        s=s.event("fund","fund","synthetic_funding","matching_reserve",100)
        s=s.event("m","match",1,100,two,200,60)
        self.assertEqual(s.balances["matching_reserve"],40)
        with self.assertRaises(ValueError):s.event("again","match",1,40,two,200,60)
        with self.assertRaises(ValueError):s.event("new-round","match",2,40,two,200,60)
        s=s.event("fund2","fund","synthetic_funding","buyback_inventory",20)
        s=s.event("burn","buyback_burn","receipt",20)
        self.assertEqual(s.burned,20)
        with self.assertRaises(ValueError):s.event("again","buyback_burn","receipt",1)
        s.assert_conservation()
    def test_coverage(self):
        s=c.Coverage.open(100).apply("a","send","route","1",60)
        self.assertEqual(s.free,40)
        s=s.apply("b","ack","route","1")
        self.assertEqual(s.vouchers["route"],60)
        with self.assertRaises(ValueError):s.apply("c","timeout","route","1")
        with self.assertRaises(ValueError):s.apply("c","send","route","1",1)
        t=s.apply("d","return","route","2",30)
        t=t.apply("e","timeout","route","2")
        self.assertEqual(t.vouchers["route"],60)
        t=t.apply("f","return","route","3",60).apply("g","ack","route","3")
        self.assertEqual(t.free,100);t.validate()
    def test_origin_no_rights_and_demo(self):
        with patch.object(p,"verify",return_value={"pi":3,"phi":1}) as verify:
            doc=p.origin({},0)
            verify.assert_called_once_with({},p.ROOT,1000000,0)
        self.assertEqual(doc["slot_id"],"1")
        self.assertFalse(doc["nft_minted"]);self.assertFalse(doc["creator_rights"])
        r=a.demo()
        self.assertEqual(int(r["net_units"])+int(r["burned_units"]),int(r["gross_units"]))
        self.assertFalse(r["live_execution"])
