"""Regression candidates for exact row periods and v2 journal replay."""
from dataclasses import asdict
from pathlib import Path
import tempfile
import unittest

from economy_distribution import split
from native_row_economy import CAP, INITIAL, boundary, project, reward
from hybrid_liquidity_rewards import projection, delta, DAY, YEAR, LIQUIDITY_CAP
from hybrid_liquidity_study import allocate, I, Q, GENESIS
from hybrid_liquidity_policy import Observation
from hybrid_liquidity_profile import configuration, evidence_pin
from hybrid_liquidity_ledger import initialize, execute, recover
from liquidity_study import Pool


class HybridProfileTest(unittest.TestCase):
    def test_exact_row_and_cap_tail(self):
        end = boundary(1)
        self.assertEqual(end, 499343716)
        for n in (1, end, end+1, boundary(2)+1):
            actual = delta(n,n)
            self.assertEqual(actual["gross"],reward(n))
            f,r,h,m = allocate(split(reward(n))["validators"],LIQUIDITY_CAP-GENESIS)
            self.assertEqual((actual["f1"],actual["long_term"],actual["hybrid"],actual["matching"]),
                             (f,r,h,m))
        self.assertEqual(delta(end,end)["hybrid"],45*I//100)
        self.assertEqual(delta(end+1,end+1)["hybrid"],225*I//1000)
        g = CAP-INITIAL-31
        tail = delta(2,2,g)
        self.assertEqual(tail["gross"],31)
        self.assertEqual(tail["f1"]+tail["long_term"]+tail["hybrid"]+tail["matching"],
                         split(31)["validators"])
        self.assertEqual(delta(3,3,g)["gross"],0)
        for cap in (0,1,11,225*I//100,5*I):
            p = projection(3,capacity=cap)
            self.assertEqual(p["long_term"]+p["hybrid"]+p["matching"],
                             cap-p["liquidity_remaining"])
            self.assertEqual(p["f1"]+p["long_term"]+p["hybrid"]+p["matching"],135*I)
            self.assertGreaterEqual(p["liquidity_remaining"],0)

    def test_long_range_conservation(self):
        for years in (7,20,95,250,1000,10000):
            n = years*YEAR
            p = projection(n)
            native = project(n,GENESIS)
            self.assertEqual(p["gross"],native["gross"])
            self.assertEqual(p["f1"]+p["long_term"]+p["hybrid"]+p["matching"],
                             native["buckets"]["validators"])
            self.assertEqual(p["long_term"]+p["hybrid"]+p["matching"]+
                             p["liquidity_remaining"],LIQUIDITY_CAP-GENESIS)
        self.assertEqual(projection(7*YEAR)["hybrid"],16_556_400*I)

    def test_unified_journal_fees_replay_and_periods(self):
        p = Pool.bootstrap(40_000_000*I,20_000*Q)
        rows = [dict(route="a",pool=asdict(p),
                     observation=asdict(Observation(n,p.y,1000*Q,10,0,10,True,True,True)))
                for n in (100,200,300)]
        cfg = configuration({"a":p,"b":p},rows,evidence_pin(rows),approved=True)
        with tempfile.TemporaryDirectory() as tmp:
            path=Path(tmp)/"v2.sqlite"
            pin=initialize(path,cfg)
            head=pin
            def append(command):
                nonlocal head
                head,result=execute(path,pin,head,command)
                return result
            for index,n in enumerate((100,200,300)):
                append(dict(id=f"advance{n}",kind="advance",ordinal=n))
                r=append(dict(id=f"observe{n}",kind="observe",index=index))
            self.assertEqual(r["controller"]["rate"],3141)
            append(dict(id="advance301",kind="advance",ordinal=301))
            trade=dict(kind="buy_inpi",amount=50_000,minimum=1)
            first=append(dict(id="buy-a",route="a",**trade))
            self.assertEqual(first["rate"],3141)
            self.assertEqual(first["protocol_fee"],25)
            self.assertGreater(first["vault"],0)
            second=append(dict(id="buy-b",route="b",**trade))
            self.assertEqual(second["vault"],0)  # no route-bound evidence
            third=append(dict(id="buy-a2",route="a",**trade))
            self.assertEqual(third["vault"],0)  # shared current block limit
            sell=append(dict(id="sell",kind="sell_inpi",route="a",
                             amount=first["output"],minimum=1))
            self.assertEqual(sell["vault"],0)
            self.assertGreater(sell["state"]["fee_inpi"],0)
            self.assertEqual(sell["state"]["fee_quote"],75)
            pools,state,count=recover(path,pin,head)
            self.assertEqual(state["balance"]+state["spent"],state["funded"])
            for cmd in (dict(id="advance-replay",kind="advance",ordinal=301),
                        dict(id="obs-replay",kind="observe",index=2),
                        dict(id="buy-a",route="a",**trade)):
                with self.assertRaises(ValueError):
                    execute(path,pin,head,cmd)
            self.assertEqual(recover(path,pin,head),(pools,state,count))
            r=append(dict(id="next-day",kind="advance",ordinal=DAY+1))
            self.assertEqual(r["state"]["day_spent"],0)
            self.assertEqual(r["state"]["year_spent"],first["vault"])
            r=append(dict(id="next-year",kind="advance",ordinal=YEAR+1))
            self.assertEqual(r["state"]["year_spent"],0)
            r=append(dict(id="halve",kind="advance",ordinal=boundary(1)+1))
            self.assertEqual(r["allocation"]["hybrid"],projection(boundary(1)+1)["hybrid"])
            self.assertEqual(r["state"]["balance"]+r["state"]["spent"],r["state"]["funded"])
            self.assertEqual(recover(path,pin,head)[1],r["state"])

    def test_wrong_observation_pin_and_snapshot(self):
        p=Pool.bootstrap(40_000_000*I,20_000*Q)
        row=dict(route="a",pool=asdict(p),
                 observation=asdict(Observation(100,p.y,1000*Q,0,0,0,True,True,True)))
        with self.assertRaises(ValueError):
            configuration({"a":p},[row],"0"*64)
        with tempfile.TemporaryDirectory() as tmp:
            path=Path(tmp)/"bad.sqlite"
            cfg=configuration({"a":p},[row],evidence_pin([row]),approved=True)
            pin=initialize(path,cfg)
            head,_=execute(path,pin,pin,dict(id="advance",kind="advance",ordinal=100))
            head,_=execute(path,pin,head,dict(id="buy",kind="buy_inpi",route="a",
                                              amount=Q,minimum=1))
            with self.assertRaises(ValueError):
                execute(path,pin,head,dict(id="observe",kind="observe",index=0))


if __name__=="__main__":
    unittest.main()
