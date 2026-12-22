import unittest
from copy import deepcopy
import production_readiness as p

def fixture():
    modules=sorted(p.REQUIRED)
    return {"scope":"disposable_compiled_app_not_live_state","block_protocol":11,"go":"fixture",
            "revision":"fixture","modified":"false","dependencies":dict(p.PINS),
            "profile":{"schema":"inpinity.architecture-profile.v1","registered_modules":modules,
            "default_genesis_modules":modules,"compiled_versions":dict.fromkeys(modules,1),
            "verified_store_probes":["acc","bank","staking","mint","distribution","gov","upgrade","pyramid","chain","ibc","transfer"],
            "configured_module_permissions":{"mint":["minter"],"transfer":["minter","burner"]},
            "account_prefix":"inpi","coin_type":118,"default_bond_denom":"stake"}}

class ReadinessTest(unittest.TestCase):
    def test_graph_and_boundaries(self):
        r=p.build(fixture())
        seen=set()
        for level in r["gate_levels"]:
            for name in level:self.assertLessEqual(set(r["gates"][name]["depends_on"]),seen)
            seen.update(level)
        self.assertEqual(seen,set(p.GATES))
        self.assertFalse(r["upgrade_ready"]);self.assertFalse(r["scaffold_removal_authorized"])
        self.assertIsNone(r["state_review"])
    def test_unexpected_wiring(self):
        for mutation in (lambda d:d["profile"]["registered_modules"].append("creator"),
                         lambda d:d["profile"]["verified_store_probes"].remove("chain"),
                         lambda d:d["dependencies"].update({"github.com/cosmos/cosmos-sdk":"v0.53.0"}),
                         lambda d:d["profile"]["configured_module_permissions"].update({"creator":["minter"]})):
            d=fixture();mutation(d)
            with self.assertRaises(ValueError):p.build(d)
        with self.assertRaises(ValueError):p.build(fixture(),{"app_state":{}})

    def test_monetary_and_fixture_boundaries(self):
        for name in ("inpinity_monetary","creator_fixture"):
            doc=fixture()
            doc["profile"]["registered_modules"].append(name)
            with self.assertRaisesRegex(ValueError,"candidate activated"):p.build(doc)
        for name in ("inpinity_monetary","inpinity_monetary_rarity","inpinity_monetary_community"):
            doc=fixture()
            doc["profile"]["configured_module_permissions"][name]=[]
            with self.assertRaisesRegex(ValueError,"unexpected module permissions"):p.build(doc)
        doc=fixture()
        doc["profile"]["verified_store_probes"].append("inpinity_monetary")
        with self.assertRaisesRegex(ValueError,"candidate store probe"):p.build(doc)

    def test_quorum_matrix(self):
        for weights in ([100]*4,[80,80,80,120]):
            r=p.outage_matrix(weights)
            self.assertEqual(len(r["scenarios"]),16)
            for s in r["scenarios"]:
                self.assertEqual(s["quorum_possible"],3*s["active_power"]>2*sum(weights))
        r=p.outage_matrix([80,80,80,120])
        self.assertEqual(r["required_power"],241)
        self.assertFalse(next(x for x in r["scenarios"] if x["offline"]==[3])["quorum_possible"])
        self.assertTrue(next(x for x in r["scenarios"] if x["offline"]==[0])["quorum_possible"])
        with self.assertRaises(ValueError):p.outage_matrix([0,1])

    def test_tracked_source_inventory(self):
        r=p.source_inventory(fixture())
        self.assertGreater(r["tracked_source_count"],0)
        self.assertIn("pyramid",r["groups"])
        self.assertIn("chain/app/app.go",r["scaffold_reference_candidates"])
        self.assertFalse(r["compiled_revision_matches_clean_checkout"])

    def test_sdk_export_omits_only_known_stateless_modules(self):
        profile=fixture()["profile"]
        for k in ("runtime","06-solomachine","07-tendermint"):
            profile["default_genesis_modules"].append(k)
            profile["compiled_versions"][k]=0
        state=dict.fromkeys(p.REQUIRED,{})
        self.assertEqual(p.state_module_coverage(state,profile),["06-solomachine","07-tendermint","runtime"])
        with self.assertRaises(ValueError):p.state_module_coverage(dict(state,unknown={}),profile)
        with self.assertRaises(ValueError):p.state_module_coverage({k:v for k,v in state.items() if k!="bank"},profile)
        profile["compiled_versions"]["runtime"]=1
        with self.assertRaises(ValueError):p.state_module_coverage(state,profile)

    def test_consensus_export_is_separate(self):
        profile=fixture()["profile"]
        profile["default_genesis_modules"].append("consensus")
        profile["compiled_versions"]["consensus"]=1
        state=dict.fromkeys(p.REQUIRED,{})
        with self.assertRaises(ValueError):p.state_module_coverage(state,profile)
        self.assertEqual(p.state_module_coverage(state,profile,{"block":{"max_bytes":"22020096"}}),["consensus"])
        with self.assertRaises(ValueError):p.state_module_coverage(state,profile,{"block":{}})
