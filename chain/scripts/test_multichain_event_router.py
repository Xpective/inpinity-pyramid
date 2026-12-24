import copy
import unittest
from contract_event_reader import digest
from project_multichain import component_id, network_id, SCHEMA
from multichain_event_router import route


class TestMultichainEventRouter(unittest.TestCase):
    def fixture(self):
        def net(family,ref,genesis,caps):
            return {"family":family,"reference":ref,"genesis_hash":genesis,"runtime_version":"v1",
                    "capability_pin":"c"*64,"capabilities":caps}
        sdk=net("cosmos","fixture-1","a"*64,["event-read","ibc-route"])
        evm=net("evm","8453","b"*64,["event-read"])
        s,e=network_id(sdk),network_id(evm)
        def component(network,id,kind,locator):
            return {"network":network,"id":id,"kind":kind,"locator":locator,"version":"v1",
                    "artifact":"c"*64,"interface":"d"*64}
        token,forge=component_id(s,"token"),component_id(e,"forge")
        manifest={"schema":SCHEMA,"origin_pin":"9"*64,"origin_network":s,"networks":[sdk,evm],
                  "components":[component(s,"token","native","uinpi"),component(e,"forge","contract","0x"+"1"*40)],
                  "dependencies":[{"caller":forge,"target":token,"kind":"external-observation","evidence_pin":"e"*64}]}
        observation={"tx":"f"*64,"height":10,"block_hash":"7"*64,"position":{"receipt_log":0},"payload_pin":"6"*64}
        row={"network":e,"adapter":"evm-receipt-log-v1","observation":observation,"observation_pin":digest(observation),
             "components":[forge],"accounts":[{"account":"0x"+"2"*40,"role":"participant"}]}
        profiles={e:{"model":"evm-rollup","checkpoint_height":10,"checkpoint_hash":"7"*64,"trust_pin":"5"*64}}
        return manifest,row,profiles,token

    def review(self,m,b,p):
        return route(m,digest(m),b,digest(b),p,digest(p))["body"]

    def test_duplicates_divergence_and_graph(self):
        m,r,p,_=self.fixture()
        same=self.review(m,[r,copy.deepcopy(r)],p)
        self.assertEqual(same["unique_events"],1)
        self.assertEqual(same["observations"],2)
        self.assertEqual(len(same["events"][0]["variants"]),1)
        self.assertEqual(len(same["graph"]["edges"]),3)
        self.assertEqual(same["events"][0]["variants"][0]["finality"]["status"],"DECLARED_CHECKPOINT_MATCH")
        self.assertFalse(same["finality_verified"])
        self.assertFalse(same["graph"]["accounts"][0]["ownership_verified"])
        other=copy.deepcopy(r);other["observation"]["block_hash"]="8"*64
        other["observation_pin"]=digest(other["observation"])
        result=self.review(m,[r,other],p)
        self.assertEqual(result["unique_events"],1)
        self.assertEqual(result["divergent_events"],1)
        self.assertEqual(len(result["events"][0]["variants"]),2)
        self.assertEqual({v["finality"]["status"] for v in result["events"][0]["variants"]},
                         {"DECLARED_CHECKPOINT_MATCH","DECLARED_CHECKPOINT_CONFLICT"})
        self.assertFalse(result["settlement_authorized"])

    def test_checkpoint_boundary_and_missing_profile(self):
        m,r,p,_=self.fixture()
        for height,status in ((9,"ANCESTRY_REQUIRED"),(11,"AFTER_DECLARED_CHECKPOINT")):
            x=copy.deepcopy(r);x["observation"]["height"]=height;x["observation_pin"]=digest(x["observation"])
            got=self.review(m,[x],p)["events"][0]["variants"][0]["finality"]
            self.assertEqual(got["status"],status)
            self.assertFalse(got["proof_verified"])
        self.assertEqual(self.review(m,[r],{})["events"][0]["variants"][0]["finality"]["status"],"UNCONFIGURED")

    def test_reject_foreign_and_forged_inputs(self):
        m,r,p,token=self.fixture()
        for case in ("foreign-component","foreign-adapter","bad-pin","foreign-model","flag","bad-account","wrong-batch"):
            with self.subTest(case=case):
                x=copy.deepcopy(r);profiles=copy.deepcopy(p)
                if case=="foreign-component":x["components"]=[token]
                if case=="foreign-adapter":x["adapter"]="cosmos-message-v1"
                if case=="bad-pin":x["observation_pin"]="8"*64
                if case=="foreign-model":profiles[x["network"]]["model"]="cometbft"
                if case=="flag":x["observation"]["finality_verified"]=True
                if case=="bad-account":x["accounts"][0]["account"]="1"*32
                with self.assertRaises(ValueError):
                    route(m,digest(m),[x],"1"*64 if case=="wrong-batch" else digest([x]),profiles,digest(profiles))


if __name__=="__main__":
    unittest.main()
