import unittest
from copy import deepcopy
import native_row_economy as n
import pyramid_range_study as r
import monetary_shadow as s
import economy_distribution as d

class NativeP0Test(unittest.TestCase):
    def test_private_app_overlay_anchors(self):
        from p0_sdk_overlay import CHAIN, PRIVATE_APP_CONSTRUCTOR_ANCHOR, APP_CONFIG_ANCHOR, prepend_app_config, replace_once
        source=(CHAIN/"app/app.go").read_text()
        self.assertEqual(source.count(PRIVATE_APP_CONSTRUCTOR_ANCHOR),1)
        self.assertEqual(source.count(APP_CONFIG_ANCHOR),1)
        private=source.index("func newAppWithConfig(")
        self.assertGreater(source.index(PRIVATE_APP_CONSTRUCTOR_ANCHOR),private)
        self.assertGreater(source.index(APP_CONFIG_ANCHOR),private)
        patched=replace_once(source,PRIVATE_APP_CONSTRUCTOR_ANCHOR,PRIVATE_APP_CONSTRUCTOR_ANCHOR+"\n// isolated guard")
        patched=prepend_app_config(patched,"isolatedProvider")
        self.assertEqual(patched[:private],source[:private])
        self.assertIn("isolatedProvider,\n\t\t\tconfig,",patched)
        with self.assertRaises(ValueError):prepend_app_config(source.replace(APP_CONFIG_ANCHOR,""),"x")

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

    def test_pinned_cursor_append_and_genesis(self):
        ranges,pin=s.fixture();manifest,pi,phi=ranges[0]
        cursor=r.initial_cursor();first=r.advance(cursor,n.digest(cursor),manifest,pi,phi,pin)
        self.assertEqual(first["last"],1002001)
        second_pi=second_phi=b"2"*2003
        second=r.make(1002002,1004004,second_pi,second_phi,pin,n.digest("synthetic second segment"))
        head=n.digest(second)
        next_cursor=r.advance(first,n.digest(first),second,second_pi,second_phi,head)
        self.assertEqual(next_cursor["last"],1004004)
        self.assertEqual(next_cursor["segments"],2)
        with self.assertRaises(ValueError):r.advance(first,"0"*64,second,second_pi,second_phi,head)
        with self.assertRaises(ValueError):r.advance(cursor,n.digest(cursor),second,second_pi,second_phi,head)
        with self.assertRaises(ValueError):r.advance(first,n.digest(first),manifest,pi,phi,pin)
        self.assertEqual(r.genesis_score(1)["score"],0)


    def test_joint_protocol_vectors(self):
        import json
        from pathlib import Path
        import protocol_candidate as protocol
        import block_slot_study as study
        fixture = json.loads((Path(__file__).resolve().parents[1] /
                              "offchain/monetary/testdata/protocol_v1.json").read_text())
        self.assertEqual(fixture["schema"], protocol.SCHEMA)
        self.assertEqual(len(fixture["points"]), 17)
        for vector in reversed(fixture["points"]):
            h, i, start, g = (int(vector[k]) for k in ("height", "initial", "start", "genesis"))
            result = protocol.protocol_at(h, i, start, g)
            self.assertEqual({k: str(v) for k, v in result.items()},
                             {k: vector[k] for k in result})
            if result["status"] == "genesis_reference":
                old = study.reference_range(h, i, start, 1)["first"]
                self.assertEqual((old["slot_index"], old["row"], old["position"]),
                                 (result["ordinal"], result["row"], result["position"]))
            self.assertEqual(result, protocol.protocol_at(h, i, start, g))

    def test_joint_protocol_invalid_inputs(self):
        import protocol_candidate as protocol
        for args in ((0,1,1,0), (1,0,1,0), (1,2,1,0), (1,1,3,0),
                     (True,1,1,0), (2**63,1,1,0), (1,1,1,-1),
                     (1,1,1,n.CAP+1)):
            with self.assertRaises(ValueError):
                protocol.protocol_at(*args)

    def test_protocol_window_boundaries_and_split_replay(self):
        import protocol_candidate as protocol
        b = n.boundary(1)
        m = protocol.MAX_HEIGHT
        cases = (
            (100, 102, 100, 100, 0, 3, 0, 3, 3*n.INITIAL),
            (100, 102, 100, 101, 0, 2, 0, 2, 2*n.INITIAL),
            (999999, 1000002, 1, 1, 0, 2, 2, 4, 4*n.INITIAL),
            (1000000, 1000003, 1, 2, 0, 2, 2, 4, 4*n.INITIAL),
            (b, b+1, 1, 1, 0, 0, 2, 2, 3*n.INITIAL//2),
            (1, 3, 1, 1, n.CAP-n.INITIAL-1, 3, 0, 2, n.INITIAL+1),
            (1, 3, 1, 1, n.CAP, 3, 0, 0, 0),
            (m-1, m, 1, 1, 0, 0, 2, 0, 0),
            (m-1, m, m-1, m, 0, 1, 0, 1, n.INITIAL),
        )
        for first, last, initial, start, g, refs, ext, rewards, issued in cases:
            with self.subTest(first=first, last=last, start=start, genesis=g):
                p = protocol.protocol_window(first, last, initial, start, g)
                self.assertEqual((p["blocks"], p["genesis_references"],
                                  p["extension_references"], p["reward_blocks"], p["issued"]),
                                 (last-first+1, refs, ext, rewards, issued))
                self.assertEqual(p, protocol.protocol_window(first, last, initial, start, g))
                left = protocol.protocol_window(first, first, initial, start, g)
                right = protocol.protocol_window(first+1, last, initial, start, g)
                self.assertEqual(left["gross_after"], right["gross_before"])
                self.assertEqual(left["issued"] + right["issued"], p["issued"])

    def test_protocol_window_invalid(self):
        import protocol_candidate as protocol
        for args in ((0,1,1,1,0), (2,1,1,1,0), (1,2,2,2,0),
                     (1,protocol.MAX_WINDOW+1,1,1,0), (1,2,1,3,0),
                     (1,2,0,1,0), (True,2,1,1,0), (1,2,1,1,None)):
            with self.subTest(args=args), self.assertRaises(ValueError):
                protocol.protocol_window(*args)

    def test_protocol_window_independent_of_subbatch_layout(self):
        import protocol_candidate as protocol
        import subbatch_study as isbp
        first, last = 1000000, 1000001
        expected = protocol.protocol_window(first, last, 1, 1, 0)
        self.assertEqual(expected["issued"], 2*n.INITIAL)
        roots = set()
        # Synthetic raw inclusion only: labels are not execution receipts.
        for group in isbp.GROUPS:
            for txs in ([], [b"repeat", b"failed", b"repeat"], [b"other"]*33):
                for height in (first, last):
                    ctx = isbp.Context("review-1", "11"*32, height, "22"*32, group)
                    root, _, _ = isbp.build(ctx, txs)
                    roots.add(root)
                self.assertEqual(protocol.protocol_window(first,last,1,1,0), expected)
        self.assertEqual(len(roots), 30)
