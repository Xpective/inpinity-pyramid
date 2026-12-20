from datetime import datetime, timedelta
import unittest

import supply_check as check
import test_restart_evidence as fixtures


def event(kind, value):
    return {"type": kind, "attributes": [{"key": "amount", "value": value}]}


class SupplyTest(unittest.TestCase):
    def setUp(self):
        self.node = fixtures.RestartTest()
        self.node.setUp()
        self.addCleanup(self.node.doCleanups)
        self.fault = None

    def rpc(self, method, **params):
        height = params.get("height", 0)
        if method == "block_results":
            return {"height": str(height), "finalize_block_events": [
                event("coinbase", "3stake,4other"), event("mint", "3stake")],
                "txs_results": [{"events": [event("burn", "1stake")]}]}
        data = self.node.rpc(method, **params)
        if method in ("block", "commit"):
            header = data["block" if method == "block" else "signed_header"]["header"]
            when = datetime(2026, 1, 1) + timedelta(seconds=height*6)
            header["time"] = when.isoformat() + ".000000001Z"
        return data

    def sdk(self, path, height):
        total = 100000000 + 2*height + int(self.fault == "drift" and height == 149)
        if path.endswith("/params"):
            return {"params": {"bond_denom": "stake"}}
        if "/supply/" in path:
            return {"amount": {"denom": "stake", "amount": str(total)}}
        if "denom_owners" in path:
            balances = [("pool", 100000000), ("wallet", total-100000002), ("fees", 2)]
            if self.fault == "duplicate":
                balances.append(balances[0])
            if self.fault == "missing":
                balances.pop()
            return {"denom_owners": [{"address": a, "balance": {"denom": "stake", "amount": str(n)}}
                                     for a, n in balances], "pagination": {"next_key": None}}
        if path.endswith("/module_accounts"):
            return {"accounts": [{"name": n, "base_account": {"address": a}} for n, a in
                                 (("bonded_tokens_pool", "pool"), ("not_bonded_tokens_pool", "empty"),
                                  ("fee_collector", "fees"))]}
        if path.endswith("/pool"):
            return {"pool": {"bonded_tokens": "1" if self.fault == "pool" else "100000000",
                             "not_bonded_tokens": "0"}}
        raise AssertionError(path)

    def test_supply_and_clock(self):
        result = check.audit(self.rpc, self.node.path, sdk=self.sdk)
        self.assertEqual(result["heights"], [50, 149])
        self.assertEqual((result["minted"], result["burned"]), (297, 99))
        self.assertEqual(result["closing"]["non_module_total"], 296)
        self.assertEqual(result["net_per_transition"], "2")
        self.assertEqual(result["timing"]["drift_from_six_second_target_ns"], 0)

    def test_negative_balances_and_flows(self):
        for fault, message in (("duplicate", "Duplicate"), ("missing", "account balances"),
                               ("pool", "pool mismatch"), ("drift", "Supply mismatch")):
            self.fault = fault
            with self.subTest(fault=fault), self.assertRaisesRegex(ValueError, message):
                check.audit(self.rpc, self.node.path, sdk=self.sdk)

    def test_reject_ambiguous_events(self):
        data = {"height": "7", "txs_results": None, "finalize_block_events": None}
        self.assertEqual(check.flows(data, 7, "stake"), (0, 0))
        for value in ("1stake,1stake", "-1stake", "2.5stake", "03stake"):
            data["finalize_block_events"] = [event("burn", value)]
            with self.assertRaises(ValueError):
                check.flows(data, 7, "stake")

    def test_exact_nanoseconds(self):
        prefix = "2026-01-01T00:00:00"
        self.assertEqual(check.timestamp_ns(prefix+".000000001Z") - check.timestamp_ns(prefix+"Z"), 1)

    def test_original_millennium_gross_and_net(self):
        model, six, eighteen = check.projections()
        self.assertEqual(model["gross"], 99792140309640000)
        self.assertEqual(model["net"], 89812926523080000)
        self.assertEqual(model["gross"], model["net"] + model["reward_burn"])
        self.assertEqual(model["gross"], sum(model["buckets"].values()))

        self.assertEqual(six["gross"], 99892140309640000)
        self.assertEqual(eighteen["gross"], 99892140625 * 10**18)
        self.assertEqual(eighteen["net"], 899129265625 * 10**17)
        for case in (six, eighteen):
            self.assertEqual(case["gross"], case["genesis"] + sum(case["buckets"].values()))
            self.assertEqual(case["gross"], case["net"] + case["reward_burn"])
