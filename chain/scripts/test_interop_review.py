from contextlib import closing
from dataclasses import replace
from pathlib import Path
import sqlite3
import tempfile
import unittest

import interop_review as r


class Review(unittest.TestCase):
    def setUp(self):
        self.origin = r.Origin("test-1", "3b0de0e9d4329457a107a9d7a53dfc6bf4898961604a9fc9a6aaf1e2b46755b1", 3)
        data = r.reference.GenesisArtifacts({"genesis_slot_count": 3}, b"141", b"618")
        first, last = r.vectors(data, [(1, 1), (2, 2)], self.origin.root)
        def slot(v):
            return r.Slot(self.origin, 1, **{**v, "siblings": tuple(v["siblings"])})
        self.a, self.b = slot(first), slot(last)
        self.client = r.Client("remote", "channel-1", 1, 10, 5)
        self.asset = r.Asset("test-1", "abc", 6, "remote", "wrapped", 18, "mint", "burn")
        self.key = ("test-1", "abc", "remote")
        self.assets = r.registry([self.asset])

    def test_binding(self):
        self.assertEqual(r.verify(self.origin, self.b)[-2:], (2, 2))
        for change in (dict(origin=replace(self.origin, network="foreign")),
                       dict(origin=replace(self.origin, root="0"*64)), dict(version=2),
                       dict(position=3), dict(position=1), dict(pi=9), dict(phi=True),
                       dict(siblings=()), dict(siblings=self.b.siblings[::-1])):
            with self.subTest(change=change), self.assertRaises(ValueError):
                r.verify(self.origin, replace(self.b, **change))

    def test_upgrade_expiry(self):
        new = self.client.upgrade(14, 2, True)
        new.check(18)
        for t, version, ok in [(9, 2, True), (15, 2, True), (12, 1, True),
                               (11, 3, True), (11, 2, False)]:
            with self.assertRaises(ValueError):
                self.client.upgrade(t, version, ok)
        with self.assertRaises(ValueError):
            new.check(19)

    def test_receipts_after_restart(self):
        with tempfile.TemporaryDirectory() as folder:
            path = Path(folder) / "review.db"
            with closing(sqlite3.connect(path)) as db:
                r.record(db, self.origin, self.client, 11, 1, self.a)
            with closing(sqlite3.connect(path)) as db:
                new = self.client.upgrade(12, 2, True)
                for seq, slot in [(1, self.a), (1, self.b), (2, self.a)]:
                    with self.assertRaises(ValueError):
                        r.record(db, self.origin, new, 13, seq, slot)
                r.record(db, self.origin, new, 13, 2, self.b)
                self.assertEqual(db.execute("SELECT COUNT(*) FROM receipts").fetchone()[0], 2)

    def test_cache_cannot_authorize(self):
        r._membership.cache_clear()
        for _ in range(2):
            r.verify(self.origin, self.a)
        self.assertEqual(r._membership.cache_info().hits, 1)
        with closing(sqlite3.connect(":memory:")) as db:
            for now, paused in [(15, False), (10, True)]:
                with self.assertRaises(ValueError):
                    r.record(db, self.origin, replace(self.client, paused=paused), now, 1, self.a)
            r.record(db, self.origin, self.client, 10, 1, self.a)

    def test_mapping(self):
        for changes in [dict(denom="other"), dict(voucher="other"), dict(precision=37),
                        dict(minter=""), dict(burner=""), dict(source="remote")]:
            with self.assertRaises(ValueError):
                r.registry([self.asset, replace(self.asset, **changes)])
        for field in ("minter", "burner"):
            with self.assertRaises(ValueError):
                r.registry([replace(self.asset, **{field: ""})])

    def test_probes(self):
        self.assertEqual(r.health([(3, True), (4, False), (None, False)]),
                         dict(reachability="2/3", error_rate="2/3", mean_ms="7/2"))
        self.assertIsNone(r.health([(None, False)])["mean_ms"])
        for bad in [[], [(None, True)], [(-1, False)]]:
            with self.assertRaises(ValueError):
                r.health(bad)

    def test_backing(self):
        n = 10**31
        rows = [(i*3600, n*2, n, n*10**12+d) for i, d in enumerate([0, 1, -1])]
        reports = r.reconcile(self.assets, self.key, rows)
        self.assertEqual(reports[0]["flags"], [])
        for i, sign in [(1, ""), (2, "-")]:
            self.assertEqual(reports[i]["excess"], sign+"1/1000000000000000000")
            self.assertEqual(reports[i]["flags"], ["backing_mismatch"])

    def test_hourly(self):
        for total, flag in [(50, False), (150, False), (49, True), (151, True)]:
            result = r.reconcile(self.assets, self.key, [(0, 100, 0, 0), (3600, total, 0, 0)])
            self.assertEqual("supply_change_over_half" in result[-1]["flags"], flag)
        result = r.reconcile(self.assets, self.key, [(0, 0, 0, 0), (3600, 1, 0, 0)])
        self.assertEqual(result[-1]["flags"], ["zero_baseline"])

    def test_bad_samples(self):
        for row in [(3599, 1, 0, 0), (3600, 0, 1, 0), (3600, 1, 0, -1), (3600, True, 0, 0)]:
            with self.assertRaises(ValueError):
                r.reconcile(self.assets, self.key, [(0, 1, 0, 0), row])

    def test_creator_boundaries(self):
        for delta in (-1, 0, 1):
            row = r.creator_signals("alpha", "fixture", 48*3600, launched=max(0, -delta),
                                    liquidity=100*10**18+delta, inpi_decimals=18,
                                    creator_units=9*10**40-delta, supply=10**41)
            self.assertEqual(list(row["checks"].values()), [delta < 0]*3)
            self.assertEqual(row["mode"], "offline_review_only")

    def test_creator_unknown_and_invalid(self):
        args = dict(launched=None, liquidity=None, inpi_decimals=6, creator_units=0, supply=0)
        def run(**changes):
            return r.creator_signals("alpha", "fixture", 12, **dict(args, **changes))["checks"]
        self.assertEqual(list(run().values()), [None]*3)
        self.assertTrue(run(liquidity=0)["liquidity_under_100_inpi"])
        for bad in (dict(launched=13), dict(liquidity=True), dict(creator_units=1),
                    dict(supply=-1), dict(inpi_decimals=37)):
            with self.assertRaises(ValueError):
                run(**bad)
