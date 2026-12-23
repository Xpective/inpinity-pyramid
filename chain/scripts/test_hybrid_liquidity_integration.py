import shutil
import sqlite3
import tempfile
import unittest
from pathlib import Path

from hybrid_liquidity_adaptive import adaptive, SyntheticPolicy
from hybrid_liquidity_fees import settle
from hybrid_liquidity_ledger import config, initialize, execute, recover
from hybrid_liquidity_policy import Controller, GlobalBudget
from hybrid_liquidity_study import Budget, CASES, GENESIS, I, Q, RATES, buy, scenario
from liquidity_study import Pool


class HybridIntegrationTest(unittest.TestCase):
    def setUp(self):
        self.p = Pool.bootstrap(40_000_000 * I, 20_000 * Q)
        self.b = Budget(GENESIS, GENESIS, GENESIS)

    def test_all_fee_modes_preserve_reference(self):
        for amount in (1, 100 * Q, 1000 * Q, 10000 * Q):
            _, reference = self.p.swap("buy_inpi", amount, 1)
            for rate in RATES:
                for fee in (0, 5, 30):
                    b = settle(self.p, "buy_inpi", amount, 1, self.b, rate,
                               approved=True, protocol_bps=fee)
                    self.assertEqual(b.output, reference)
                    self.assertEqual(b.protocol_fee, amount * fee // 10000)
                    self.assertEqual(b.pool.y + b.protocol_fee, self.p.y + amount)
                    self.assertEqual(b.pool.x + b.output, self.p.x + b.vault)
                    self.assertEqual(b.budget.balance + b.vault, self.b.balance)
                    if fee == 0:
                        old = buy(self.p, amount, 1, rate, self.b, approved=True,
                                  reference_ok=True, depth_ok=True)
                        self.assertEqual((b.pool, b.output, b.vault, b.rate),
                                         (old.pool, old.reference, old.vault, old.rate))
                    s = settle(b.pool, "sell_inpi", b.output, 1, b.budget, rate,
                               approved=True, protocol_bps=fee) if amount > 1 else None
                    if s:
                        self.assertEqual(s.protocol_fee, b.output * fee // 10000)
                        self.assertEqual(s.pool.x + s.protocol_fee, b.pool.x + b.output)
                        self.assertEqual(s.pool.y + s.output, b.pool.y)
                        self.assertEqual(s.vault, 0)
                        self.assertLessEqual(s.output, amount)
                        self.assertEqual(s.budget, b.budget)

    def test_fee_ownership_and_slippage(self):
        p, _ = self.p.add(self.p.x, self.p.y)
        b = settle(p, "buy_inpi", 100 * Q, 1, self.b, 31410, approved=True)
        self.assertEqual((b.rate, b.vault, b.budget), (0, 0, self.b))
        for fee in (-1, 31, True):
            with self.assertRaises(ValueError):
                settle(self.p, "buy_inpi", 100 * Q, 1, self.b, protocol_bps=fee)
        with self.assertRaises(ValueError):
            settle(self.p, "buy_inpi", 100 * Q, self.p.x, self.b, 31410, approved=True)

    def test_adaptive_observation_regimes(self):
        for name in CASES:
            base = scenario(name, 0)
            self.assertEqual(adaptive(name, "unverified"), base)
            if name in ("reference", "stress"):
                self.assertEqual(adaptive(name, "risk_shocks"), base)
            else:
                for profile in ("clean_fixture", "risk_shocks"):
                    rows = adaptive(name, profile)
                    self.assertEqual(len(rows), 7)
                    for row in rows:
                        self.assertEqual(int(row["hybrid_remaining"]) + int(row["hybrid_spent"]),
                                         int(row["hybrid_funded"]))
                        self.assertLessEqual(int(row["genesis_used"]), GENESIS)
                    self.assertEqual(sum(rows[-1]["effective_buy_counts"].values()), 2555)
                    expected = {
                        ("middle", "clean_fixture"): ("70483734431", "350462362547035958878005", (1, 1253, 1301)),
                        ("middle", "risk_shocks"): ("70479282805", "340075320862469678866500", (91, 1193, 1271)),
                        ("growth", "clean_fixture"): ("86892560983", "802882133524255416861046", (1, 404, 2150)),
                        ("growth", "risk_shocks"): ("86855088108", "779727562721517844526550", (91, 374, 2090)),
                    }
                    quote, spent, counts = expected[name, profile]
                    last = rows[-1]
                    self.assertEqual(last["pool"]["quote_reserve_units"], quote)
                    self.assertEqual(last["hybrid_spent"], spent)
                    self.assertEqual(tuple(last["effective_buy_counts"][str(r)] for r in RATES),
                                     counts + (0, 0))
        selector = SyntheticPolicy("clean_fixture")
        with self.assertRaises(ValueError):
            selector(1, self.p, 100 * Q, 0)

    def test_journal_recovery_replay_and_atomic_failure(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "journal.sqlite"
            initial = GlobalBudget(10000 * I, 2000 * I, 4000 * I, 2000 * I)
            cfg = config({"a": self.p, "b": self.p}, initial,
                         Controller(1200, 31410), 1201, approved=True)
            pin = initialize(path, cfg)
            with self.assertRaises(FileExistsError):
                initialize(path, cfg)
            pools, budget, count = recover(path, pin, pin)
            self.assertEqual((pools["a"], budget, count), (self.p, initial, 0))
            before = Path(tmp) / "before.sqlite"
            shutil.copyfile(path, before)
            command = dict(id="one", route="a", amount=100 * Q, minimum=1)
            head, r = execute(path, pin, pin, command)
            self.assertGreater(r["vault"], 0)
            with self.assertRaises(ValueError):
                execute(path, pin, head, command)
            with self.assertRaises(ValueError):
                execute(path, pin, pin, dict(command, id="two"))
            for changes in (dict(id="bad", route="missing"), dict(id="bad", minimum=self.p.x)):
                with self.assertRaises(ValueError):
                    execute(path, pin, head, dict(command, **changes))
            pools, budget, count = recover(path, pin, head)
            self.assertEqual(count, 1)
            self.assertEqual(pools["b"], self.p)
            self.assertEqual(initial.balance - budget.balance, r["vault"])
            head2, r2 = execute(path, pin, head, dict(command, id="two", route="b"))
            pools, budget, count = recover(path, pin, head2)
            self.assertEqual(count, 2)
            self.assertEqual(initial.balance - budget.balance, r["vault"] + r2["vault"])
            self.assertLessEqual(r["vault"] + r2["vault"], initial.block_remaining)
            with self.assertRaises(ValueError):
                recover(before, pin, head2)
            with self.assertRaises(ValueError):
                recover(path, "0" * 64, head2)
            db = sqlite3.connect(path)
            try:
                with db:
                    db.execute("UPDATE journal SET receipt='{}' WHERE seq=1")
            finally:
                db.close()
            with self.assertRaises(ValueError):
                recover(path, pin, head2)


if __name__ == "__main__":
    unittest.main()
