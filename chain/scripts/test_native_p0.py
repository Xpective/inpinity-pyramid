import unittest
from copy import deepcopy
import native_row_economy as n
import pyramid_range_study as r
import monetary_shadow as s
import economy_distribution as d

class NativeP0Test(unittest.TestCase):
    def test_exact_native_units_and_power(self):
        for x in (0,1,n.UNIT-1,n.UNIT,n.INITIAL,n.CAP):
            self.assertEqual(n.units(n.display(x)),x)
        for x in ("1e18","-1","01","1.0000000000000000001","100000000000.000000000000000001"):
            with self.assertRaises(ValueError):n.units(x)
        self.assertTrue(n.power([1,n.UNIT,n.CAP-n.UNIT-1])["safe_at_cap"])
        self.assertEqual(n.power([1,n.UNIT])["zero_positive_stakes"],1)
        self.assertFalse(n.power([1],10**6)["safe_at_cap"])
    def test_boundaries_and_continuity(self):
        self.assertEqual(n.boundary(1),499343716)
        self.assertEqual(n.boundary(2),998686404)
        for k in range(1,68):
            b=n.boundary(k)
            self.assertEqual(n.epoch(b),k);self.assertEqual(n.epoch(b+1),k+1)
            self.assertEqual(n.coordinate(b)["position"],n.coordinate(b)["width"])
        self.assertEqual(n.coordinate(1000001)["digit_offset"],999999)
        self.assertEqual(n.reward(1000001),n.INITIAL)
        self.assertEqual(n.reward(n.MAX),0)
    def test_cap_and_splits(self):
        z=n.project(3,n.CAP-n.INITIAL-1)
        self.assertEqual(z["gross"],n.CAP);self.assertEqual(z["reward_bearing_blocks"],2)
        self.assertEqual(z["buckets"],{k:d.split(n.INITIAL)[k]+d.split(1)[k] for k in d.SHARES})
        self.assertEqual(n.project(n.MAX,n.CAP-1)["gross"],n.CAP)
        self.assertEqual(n.project(n.boundary(1)+1,0)["gross"],n.boundary(1)*n.INITIAL+n.INITIAL//2)
    def test_range_chain_and_score(self):
        ranges,pin=s.fixture()
        self.assertEqual(r.verify_chain(ranges,pin),1002001)
        self.assertEqual(r.score(1000002,ranges,pin)["score"],195)
        self.assertIsNone(r.score(1002002,ranges,pin)["score"])
        self.assertIsNone(r.score(1000001,[],n.ROOT)["score"])
        with self.assertRaises(ValueError):s.Shadow.open(1,6)
        with self.assertRaises(ValueError):r.verify_chain(ranges,"0"*64)
        m,pi,phi=ranges[0]
        with self.assertRaises(ValueError):r.verify_chain([(m,b"2"+pi[1:],phi)],pin)
        with self.assertRaises(ValueError):r.make(1000002,1002001,pi[1:],phi[1:],n.ROOT,m["source_sha256"])
    def test_shadow_reservation_replay_expiry_and_burn(self):
        ranges,pin=s.fixture()
        x=s.Shadow.open(100000000*n.UNIT).event("emit","emit",1,1000002)
        y=x.event("reserve","reserve",1000002,ranges,pin,[("a",True,1),("b",True,1),("a",True,1)],10*n.UNIT,1000004)
        fid=next(iter(y.reservations));self.assertEqual(y.report()["body"]["rarity_reserved"],str(10*n.UNIT))
        self.assertFalse(x.reservations)
        with self.assertRaises(ValueError):y.event("again","reserve",1000002,ranges,pin,[("a",True,1)],1,1000004)
        z=y.event("claim","rarity_claim",fid,"a")
        with self.assertRaises(ValueError):z.event("again","rarity_claim",fid,"a")
        with self.assertRaises(ValueError):z.event("early","expire",fid)
        z=z.event("next","emit",1000003,1000004)
        with self.assertRaises(ValueError):z.event("late","rarity_claim",fid,"b")
        before=z.balances["rarity"];z=z.event("expire","expire",fid)
        self.assertEqual(before,z.balances["rarity"]);self.assertFalse(z.reservations)
        self.assertEqual(z.gross,n.project(z.ordinal,z.genesis)["gross"])
        self.assertFalse(s.demo()["body"]["live_execution"])
