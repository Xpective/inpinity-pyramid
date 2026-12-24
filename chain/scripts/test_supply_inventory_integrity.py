import copy
import unittest
import supply_inventory_integrity as s


def fixture():
    root = s.PROJECT + "/cmd/chaind"
    money = s.PROJECT + "/x/monetary/keeper"
    target = "example.org/bank"
    source = "a" * 64
    site = dict(zip(s.SITE, (target, "keeper.go", "<package>", "MintCoins", "bank.MintCoins", "selector_call", "BANK", 7)))
    entry = dict(zip(s.ENTRY, (s.go_digest(s.COVERAGE + "/site", {"Source": source, "Index": 0, "Site": site}), 0, "BANK", "OPEN_SITE_REVIEW")))
    rule = dict(zip(s.RULE, ("BANK", "Review & verify", [], ["resolve caller"])))
    c = dict(zip(s.REGISTRY, (s.COVERAGE, source, "", [rule], [entry], 1, 1, 0, False, False, False)))
    c["RegistrySHA256"] = s.go_digest(s.COVERAGE, c)
    t = dict(zip(s.TARGET, (target, [root, money], [root, target], [money, target])))
    d = dict(zip(s.DEP, (s.DEPENDENCY, source, "b" * 64, "", root, [money], 3, 2, [t], False, False, False, False)))
    d["ReviewSHA256"] = s.go_digest(s.DEPENDENCY, d)
    return {"Schema": "inpinity.supply-path-inventory.study.v1", "SourceSHA256": source, "Packages": 3, "Sites": [site], "Coverage": c, "DependencyReview": d, **dict.fromkeys(s.FLAGS, False)}


class InventoryIntegrityTest(unittest.TestCase):
    def test_pins_and_legacy(self):
        r = fixture()
        out = s.verify(r)
        self.assertEqual(out["sites_recomputed"], 1)
        self.assertEqual(out["dependency_review_sha256"], r["DependencyReview"]["ReviewSHA256"])
        self.assertFalse(out["function_reachability_verified"] or out["full_import_graph_recomputed"])
        # JSON object key order is irrelevant to the canonical Go digest.
        r["Sites"][0] = dict(reversed(list(r["Sites"][0].items())))
        self.assertEqual(out, s.verify(r))
        del r["DependencyReview"]
        with self.assertRaises(ValueError):
            s.verify(r)
        self.assertIsNone(s.verify(r, require_dependency=False)["dependency_review_sha256"])

    def test_tampering(self):
        for mutate in (
            lambda r: r["Sites"][0].update(Line=8),
            lambda r: r["Coverage"]["Entries"][0].update(ID="b"*64),
            lambda r: r["Coverage"]["Rules"][0].update(RequiredControl="changed"),
            lambda r: r["Coverage"].update(Pending=True),
            lambda r: r["DependencyReview"].update(SourceSHA256="b"*64),
            lambda r: r["DependencyReview"].update(GraphSHA256="c"*64),
            lambda r: r["DependencyReview"].update(FunctionReachabilityVerified=True),
            lambda r: r["DependencyReview"]["Targets"][0].update(DaemonPath=["wrong", "example.org/bank"]),
            lambda r: r["DependencyReview"]["Targets"][0].update(DirectImporters=[]),
            lambda r: r["DependencyReview"].update(Targets=[]),
        ):
            r = fixture(); mutate(r)
            with self.assertRaises(ValueError):
                s.verify(r)

    def test_rehashed_invalid_structure(self):
        for field, value in (("DaemonPath", ["wrong", "example.org/bank"]), ("DirectImporters", [])):
            r = fixture(); d = r["DependencyReview"]
            d["Targets"][0][field] = value
            d["ReviewSHA256"] = ""
            d["ReviewSHA256"] = s.go_digest(s.DEPENDENCY, d)
            with self.assertRaises(ValueError):
                s.verify(r)


if __name__ == "__main__":
    unittest.main()
