import copy
import unittest
from contract_event_reader import digest
from project_compatibility import SCHEMA, review


class TestProjectCompatibility(unittest.TestCase):
    def manifest(self):
        def row(key, kind):
            return {"id": key, "kind": kind, "version": "v1", "artifact": "c"*64, "interface": "d"*64}
        return {"schema": SCHEMA, "origin_pin": "a"*64, "genesis_hash": "b"*64,
                "components": [row("runtime", "runtime"), row("token", "native"), row("forge", "contract"), row("item", "nft")],
                "dependencies": [["forge","runtime"],["forge","token"],["item","forge"],["token","forge"]]}

    def test_transitive_impact_and_cycles(self):
        a = self.manifest()
        b = copy.deepcopy(a)
        b["components"][0]["interface"] = "e"*64
        result = review(a,digest(a),b,digest(b))
        body = result["body"]
        self.assertEqual(body["affected"], ["forge","item","runtime","token"])
        self.assertIn({"id":"runtime","status":"INTERFACE_CHANGED_REVIEW"}, body["matrix"])
        self.assertFalse(body["upgrade_authorized"])
        self.assertFalse(body["compatibility_proven"])
        self.assertEqual(result["report_sha256"],digest(body))
        same = review(a,digest(a),a,digest(a))
        self.assertEqual(same["body"]["affected"],[])
        self.assertFalse(same["body"]["compatibility_proven"])

    def test_edges_and_identity(self):
        a = self.manifest()
        b = copy.deepcopy(a)
        b["dependencies"].pop()
        self.assertEqual(review(a,digest(a),b,digest(b))["body"]["changed_dependencies"],[["token","forge"]])
        for bad in ("foreign", "duplicate", "dangling", "wrong-pin"):
            b = copy.deepcopy(a)
            if bad == "foreign":
                b["origin_pin"] = "f"*64
            elif bad == "duplicate":
                b["components"].append(copy.deepcopy(b["components"][0]))
            elif bad == "dangling":
                b["dependencies"].append(["forge","unknown"])
            with self.assertRaises(ValueError):
                review(a,digest(a),b,"f"*64 if bad=="wrong-pin" else digest(b))


if __name__ == "__main__":
    unittest.main()
