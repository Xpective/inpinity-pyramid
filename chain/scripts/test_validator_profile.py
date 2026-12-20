import base64
import hashlib
from unittest import TestCase
from unittest.mock import patch

import validator_profile as vp
import validator_budget as vb
import test_validator_window as fixtures

KEY = hashlib.sha256(bytes(32)).digest()[:20].hex().upper()
OP = "inpivaloper1" + "a"*38


def fixture(path):
    if path.endswith("/params"):
        return {"params": {"bond_denom": "stake"}}
    if path.endswith("/pool"):
        return {"pool": {"bonded_tokens": "100000001", "not_bonded_tokens": "0"}}
    if "/supply/" in path:
        return {"amount": {"denom": "stake", "amount": "9007199254740993"}}
    if "/validators?" in path:
        return {"validators": [{
            "operator_address": OP, "tokens": "100000001", "delegator_shares": "10.0",
            "status": "BOND_STATUS_BONDED", "jailed": False,
            "consensus_pubkey": {"@type": "/cosmos.crypto.ed25519.PubKey",
                                 "key": base64.b64encode(bytes(32)).decode()}}],
            "pagination": {"next_key": None}}
    if "/delegations?" in path:
        return {"delegation_responses": [
            {"delegation": {"delegator_address": "inpi1" + c*38, "shares": "5", "validator_address": OP},
             "balance": {"denom": "stake", "amount": "50000000"}} for c in "ab"],
            "pagination": {"next_key": None}}
    if path.endswith("/commission"):
        return {"commission": {"commission": [{"denom": "stake", "amount": "0.1"}]}}
    if path.endswith("/outstanding_rewards"):
        return {"rewards": {"rewards": [{"denom": "stake", "amount": "0.300000000000000001"}]}}
    raise AssertionError(path)


class ProfileTest(TestCase):
    def test_pinned_height_and_split(self):
        node = fixtures.ValidatorTest()
        node.setUp()
        self.addCleanup(node.doCleanups)

        def rpc(method, **params):
            if method == "validators":
                return dict(block_height=params["height"], total=1, count=1,
                            validators=[dict(address=KEY, voting_power="100")])
            result = node.node.rpc(method, **params)
            if method == "commit":
                result["signed_header"]["commit"]["signatures"] = [fixtures.vote(KEY)]
            return result

        def read(path, height):
            self.assertEqual(height, 147)
            return fixture(path)

        result = vp.profile(rpc, node.node.path, sdk=read)
        row = result["validators"][KEY]
        self.assertEqual(row["self_units"], "50000000")
        self.assertEqual(row["external_units"], "50000000")
        self.assertEqual(row["rounding_units"], "1")
        self.assertEqual(row["rewards"]["stake"]["remaining"], "0.200000000000000001")
        self.assertEqual(result["window"]["participation"][KEY]["commit"], 100)

    def test_wrong_consensus_set(self):
        for powers in ({KEY: 99}, {KEY: 100, "other": 1}, {"unknown": 100}):
            with self.assertRaises(ValueError):
                vp.reconcile(fixture, powers)

    def test_inconsistent_balances(self):
        for key, value in [("pool", {"bonded_tokens": "100000002", "not_bonded_tokens": "0"}),
                           ("amount", {"amount": "1", "denom": "stake"}),
                           ("delegation_responses", []),
                           ("commission", {"commission": [{"denom": "stake", "amount": "1"}]})]:
            def read(path):
                data = fixture(path)
                if key in data:
                    data[key] = value
                return data
            with self.assertRaises(ValueError):
                vp.reconcile(read, {KEY: 100})

    def test_height_header_required(self):
        with patch.object(vp, "HTTPConnection") as conn:
            response = conn.return_value.getresponse.return_value
            response.status = 200
            for header in (None, "148"):
                response.getheader.return_value = header
                with self.assertRaisesRegex(ValueError, "confirm height"):
                    vp.sdk_get("/test", 147)

    def test_invalid_coins(self):
        for bad in ("1e3", "-1", "1.0000000000000000001", "00", 1.0):
            with self.assertRaises(ValueError):
                vp.atomic(bad)
        with self.assertRaises(ValueError):
            vp.coins([{"denom": "stake", "amount": "1"}]*2)

    def test_reward_ledger(self):
        groups = {"a": (1, 1, 0)}
        paid = {"a": dict(operator=4, delegators=5)}
        self.assertEqual(vb.reconcile(3, 10, groups, paid, 4)["unpaid"], 1)
        with self.assertRaises(ValueError):
            vb.reconcile(3, 10, groups, paid, 3)
        with self.assertRaises(ValueError):
            vb.reconcile(3, 10, groups, {"a": dict(operator=6, delegators=3)}, 4)
