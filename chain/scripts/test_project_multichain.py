import copy
import unittest

from contract_event_reader import digest
from project_multichain import SCHEMA, component_id, network_id, review_multichain


class TestProjectMultichain(unittest.TestCase):
    def manifest(self):
        def net(family, reference, genesis, capabilities):
            return {"family": family, "reference": reference, "genesis_hash": genesis,
                    "runtime_version": "v1", "capability_pin": "c"*64, "capabilities": capabilities}
        sdk = net("cosmos", "inpinity-fixture-1", "a"*64, ["bank-read", "module-read"])
        eth = net("evm", "1", "b"*64, ["contract-read", "event-read"])
        base = net("evm", "8453", "d"*64, ["contract-read", "event-read"])
        # Canonical base58 for bytes 00..00 01, deliberately synthetic.
        sol = net("solana", "1"*31+"2", "0"*63+"1", ["program-read"])
        ns = [network_id(n) for n in (sdk,eth,base,sol)]
        addr = "0x"+"a"*40
        def row(n, id, kind, locator):
            return {"id": id, "network": n, "kind": kind, "locator": locator,
                    "version": "v1", "artifact": "c"*64, "interface": "e"*64}
        token = row(ns[0],"token","native","factory/"+"1"*40+"/pitrone")
        e = row(ns[1],"forge","contract",addr)
        b = row(ns[2],"forge","contract",addr)
        s = row(ns[3],"forge","program","1"*31+"3")
        def key(row):
            return component_id(row["network"],row["id"])
        def link(c,t,kind):
            return {"caller":key(c),"target":key(t),"kind":kind,"evidence_pin":"f"*64}
        doc = {"schema":SCHEMA,"origin_pin":"9"*64,"origin_network":ns[0],
               "networks":[sdk,eth,base,sol],"components":[token,e,b,s],
               "dependencies":[link(e,token,"external-observation"),link(s,e,"external-observation")]}
        return doc, ns, [key(x) for x in (token,e,b,s)]

    def test_isolation_and_cross_network_impact(self):
        a, ns, keys = self.manifest()
        self.assertEqual(len(set(keys)),4)
        b=copy.deepcopy(a)
        b["networks"][1]["runtime_version"]="v2"
        result=review_multichain(a,digest(a),b,digest(b))
        body=result["body"]
        self.assertEqual(body["changed_networks"],[ns[1]])
        self.assertEqual(body["affected"],sorted([keys[1],keys[3]]))
        self.assertNotIn(keys[2],body["affected"])
        self.assertFalse(body["settlement_authorized"])
        self.assertFalse(body["runtime_capabilities_verified"])
        self.assertFalse(body["compatibility_proven"])
        self.assertEqual(result["report_sha256"],digest(body))
        same=review_multichain(a,digest(a),a,digest(a))
        self.assertEqual(same["body"]["affected"],[])
        self.assertFalse(same["body"]["upgrade_authorized"])

    def test_route_revision_changes_impact(self):
        a, _, keys=self.manifest()
        b=copy.deepcopy(a)
        b["dependencies"][0]["kind"]="bridge-route"
        b["dependencies"][0]["evidence_pin"]="8"*64
        body=review_multichain(a,digest(a),b,digest(b))["body"]
        self.assertEqual(body["changed_dependencies"],[[keys[1],keys[0]]])
        self.assertEqual(body["affected"],sorted([keys[0],keys[1],keys[3]]))

    def test_reject_invalid_declarations(self):
        a, ns, keys=self.manifest()
        for case in ("origin","route","missing-proof","duplicate-network","duplicate-address","solana","evm","capability","unknown","wrong-pin"):
            with self.subTest(case=case):
                b=copy.deepcopy(a)
                if case=="origin": b["origin_pin"]="8"*64
                if case=="route": b["dependencies"][0]["kind"]="local"
                if case=="missing-proof": b["dependencies"][0]["evidence_pin"]=""
                if case=="duplicate-network": b["networks"].append(copy.deepcopy(b["networks"][1]))
                if case=="duplicate-address":
                    row=copy.deepcopy(b["components"][1]);row["id"]="other";row["kind"]="nft";b["components"].append(row)
                if case=="solana": b["components"][3]["locator"]="0x"+"a"*40
                if case=="evm": b["networks"][1]["reference"]="01"
                if case=="capability": b["networks"][3]["capabilities"]=["contract-deploy"]
                if case=="unknown": b["dependencies"][0]["target"]=component_id(ns[0],"missing")
                with self.assertRaises(ValueError):
                    review_multichain(a,digest(a),b,"8"*64 if case=="wrong-pin" else digest(b))

    def test_genesis_namespace_and_no_silent_relocation(self):
        a, ns, keys=self.manifest()
        b=copy.deepcopy(a)
        b["networks"][2]["genesis_hash"]="7"*64
        other=network_id(b["networks"][2])
        self.assertNotEqual(ns[2],other)
        b["components"][2]["network"]=other
        body=review_multichain(a,digest(a),b,digest(b))["body"]
        self.assertEqual(set(body["changed_networks"]),{ns[2],other})
        states={x["id"]:x["status"] for x in body["matrix"]}
        self.assertEqual(states[keys[2]],"REMOVED_REVIEW")
        self.assertEqual(states[component_id(other,"forge")],"ADDED_REVIEW")


if __name__ == "__main__":
    unittest.main()
