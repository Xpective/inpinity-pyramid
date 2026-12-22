import base64
import copy
import json
import unittest

import release_check as r
import proof_cost as cost
from interop_review import Origin


class ReleaseTest(unittest.TestCase):
    def setUp(self):
        def enc(data):
            return base64.b64encode(data).decode()
        self.compiled = dict(schema="inpinity.compiled.v1", go="go1.26.11", block=11, app_version="fixture",
                             modules=dict(pyramid=1, bank=1, staking=1, gov=1, mint=1))
        self.trail = dict(genesis_slot_root=r.ROOT, steps=[])
        p = dict(schema_version=1, genesis_complete_rows="1000", genesis_slot_count="1000000",
                 genesis_slot_root=enc(bytes.fromhex(r.ROOT)))
        for key, integer in (("pi", "3"), ("phi", "1")):
            packed = key.encode()
            p[key+"_integer_part"] = integer
            p[key+"_digits_gzip"] = enc(packed)
            p[key+"_digits_sha256"] = enc(bytes(32))
            p[key+"_digits_uncompressed_length"] = "1000000"
            self.trail["steps"].extend([
                dict(kind=key+"_compressed_artifact", payload=dict(sha256=r.sha(packed), bytes=len(packed))),
                dict(kind=key+"_uncompressed_digits", payload=dict(sha256="00"*32, bytes=1000000))])
        self.doc = dict(chain_id="fixture", app_state=dict(pyramid=p,
            staking=dict(params=dict(bond_denom="stake")), mint=dict(params=dict(mint_denom="stake")),
            gov=dict(params=dict(min_deposit=[dict(denom="stake")]))))

    def check(self, doc):
        r.check_state(doc, "fixture", "stake", r.local_reference(), self.compiled, self.trail)

    def test_matrix(self):
        for params in ("consensus_params", "consensus"):
            doc = copy.deepcopy(self.doc)
            version = {"version": {"app": "1"}}
            doc[params] = version if params == "consensus_params" else {"params": version}
            with self.assertRaises(ValueError):
                self.check(doc)
        for block in (True, 10, 12):
            with self.assertRaises(ValueError):
                r.check_versions(self.doc, dict(self.compiled, block=block))

    def test_archive_budget(self):
        self.assertEqual(r.decode_archive("YWJj", 3), b"abc")
        for value, size in (("YWJj", 2), ("YWJj", 4), ("A"*1000000, 3), ("!!!!", 3)):
            with self.assertRaises(ValueError):
                r.decode_archive(value, size)

    def test_contract_corpus(self):
        ref = cost.reference
        contract = json.loads(r.CONTRACT.read_bytes())
        self.assertEqual(contract["production"], json.loads((r.BASE/"manifest.json").read_bytes()))
        self.assertEqual(len(contract["cases"]), 3)
        for case in contract["cases"]:
            count = case["slots"]
            data = ref.GenesisArtifacts({"genesis_slot_count": count}, case["pi"].encode(), case["phi"].encode())
            self.assertEqual(ref.compute_genesis_root(data).hex(), case["root"])
            for name in ("pi", "phi"):
                self.assertEqual(r.sha(case[name][:count-1].encode()), case[name+"Hash"])

    def test_profile(self):
        self.check(self.doc)
        for version in (True, 2, "1"):
            self.compiled["modules"]["pyramid"] = version
            with self.assertRaises(ValueError):
                self.check(self.doc)

    def test_drift(self):
        for path, value in [("chain_id","other"), ("app_state.mint.params.mint_denom","other"),
                            ("app_state.staking.params.bond_denom","other"),
                            ("app_state.gov.params.min_deposit",[]),
                            ("app_state.pyramid.pi_digits_gzip","AAAA"),
                            ("app_state.pyramid.phi_digits_sha256","AAAA"),
                            ("app_state.pyramid.genesis_slot_root","AAAA"),
                            ("app_state.pyramid.schema_version",True),
                            ("app_state.pyramid.genesis_slot_count",999999)]:
            doc = copy.deepcopy(self.doc)
            node = doc
            *keys, field = path.split(".")
            for key in keys:
                node = node[key]
            node[field] = value
            with self.subTest(path=path), self.assertRaises(ValueError):
                self.check(doc)

    def test_fingerprint(self):
        body = {"compiled": self.compiled, "genesis_sha256": "a"*64, "binary_sha256": "b"*64}
        observed = r.report(body)
        self.assertEqual(observed["status"], "OBSERVED")
        pin = observed["fingerprint"]
        self.assertEqual(r.report(dict(reversed(list(body.items()))), pin)["status"], "MATCH")
        for field in ("binary_sha256", "genesis_sha256"):
            with self.assertRaisesRegex(ValueError, "fingerprint mismatch"):
                r.report({**body, field: "c"*64}, pin)
        self.compiled["modules"]["bank"] += 1
        with self.assertRaisesRegex(ValueError, "fingerprint mismatch"):
            r.report(body, pin)

    def test_duplicate(self):
        with self.assertRaises(ValueError):
            json.loads('{"a":{"height":1,"height":2}}', object_pairs_hook=r.unique)

    def test_shared_paths(self):
        origin = Origin("test-1","3b0de0e9d4329457a107a9d7a53dfc6bf4898961604a9fc9a6aaf1e2b46755b1",3)
        data = cost.reference.GenesisArtifacts({"genesis_slot_count":3}, b"141", b"618")
        a,b,c = cost.vectors(data, [(1,1),(2,1),(2,2)], origin.root)
        self.assertEqual(cost.measure(origin,[a,b])["external_hashes"],1)
        self.assertEqual(cost.measure(origin,[b,c])["external_hashes"],2)
        self.assertEqual(cost.measure(origin,[a,b,c])["potential_bytes_saved"],160)
        for batch in ([], [b,a], [a,c], [a,a], [dict(a,pi=7)]):
            with self.assertRaises(ValueError):
                cost.measure(origin,batch)

    def test_supply_summary(self):
        coins = [dict(denom="stake", amount=str(2**100)), dict(denom="other", amount="3")]
        balances = [dict(address=k, coins=coins) for k in ("a", "b")]
        supply = [dict(denom="other", amount="6"), dict(denom="stake", amount=str(2**101))]
        bank = dict(balances=balances, supply=supply)
        expected = dict(owners=2, declared=True, supply=dict(stake=str(2**101), other="6"))
        self.assertEqual(r.bank_summary(bank, "stake"), expected)
        self.assertEqual(r.bank_summary(dict(balances=balances), "stake"), dict(expected, declared=False))
        for bad in [dict(bank, supply=supply[:1]), dict(bank, supply=coins),
                    dict(bank, balances=balances*2), dict(bank, supply=supply*2)]:
            with self.assertRaises(ValueError):
                r.bank_summary(bad, "stake")
        with self.assertRaises(ValueError):
            r.bank_summary(bank, "missing")

    def test_supply_bounds(self):
        for amount in (True, 1, "0", "01", "-1", "1.1", str(2**256), str(2**255)):
            balances = [dict(address=k, coins=[dict(denom="stake", amount=amount)]) for k in ("a", "b")]
            with self.subTest(amount=amount), self.assertRaises(ValueError):
                r.bank_summary(dict(balances=balances), "stake")

    def test_bound_proof_response(self):
        from slot_response import verify_response
        origin = Origin("test-1","3b0de0e9d4329457a107a9d7a53dfc6bf4898961604a9fc9a6aaf1e2b46755b1",3)
        data = cost.reference.GenesisArtifacts({"genesis_slot_count":3}, b"141", b"618")
        for path in cost.vectors(data, [(1,1),(2,1),(2,2)], origin.root):
            reply = dict(path, schema="inpinity.slot-proof.draft.v1", network=origin.network,
                         root=origin.root, slots=3, version=1, height=101)
            args = (origin, 101, path["row"], path["position"])
            self.assertEqual(verify_response(*args, reply).pi, path["pi"])
            for field, value in dict(schema="info", network="foreign", height=100, root="0"*64,
                                     slots=4, version=2, row=True, position=5, pi=(path["pi"]+1)%10,
                                     siblings=["0"*64]*2, extra=True).items():
                with self.subTest(field=field), self.assertRaises(ValueError):
                    verify_response(*args, {**reply, field:value})


    def test_opt_in_proof_contract_fingerprint(self):
        import merkle_freeze_candidate as freeze
        body = {"schema": "inpinity.release-check.v1", "genesis_sha256": "a"*64}
        bound = dict(body, proof_contract=freeze.inspect(freeze.PIN))
        original = r.report(body)["fingerprint"]
        pinned = r.report(bound)["fingerprint"]
        self.assertNotEqual(original, pinned)
        self.assertEqual(r.report(bound, pinned)["status"], "MATCH")
        for changed in (body, dict(bound, proof_contract=dict(bound["proof_contract"], format_frozen=True))):
            with self.assertRaises(ValueError):
                r.report(changed, pinned)
