import copy
import unittest

from contract_event_reader import digest
from contract_composer import SCHEMA, review_workflow
from project_multichain import SCHEMA as MANIFEST_SCHEMA, component_id, network_id


class TestContractComposer(unittest.TestCase):
    def fixture(self):
        def net(family,ref,genesis,caps):
            return {"family":family,"reference":ref,"genesis_hash":genesis,"runtime_version":"v1",
                    "capability_pin":"c"*64,"capabilities":caps}
        sdk=net("cosmos","fixture-1","a"*64,["bank-read","event-read"])
        evm=net("evm","8453","b"*64,["contract-read","event-read"])
        s,e=network_id(sdk),network_id(evm)
        def component(network,id,kind,locator):
            return {"network":network,"id":id,"kind":kind,"locator":locator,"version":"v1",
                    "artifact":"c"*64,"interface":"d"*64}
        token,forge,item=component_id(s,"token"),component_id(e,"forge"),component_id(e,"item")
        m={"schema":MANIFEST_SCHEMA,"origin_pin":"9"*64,"origin_network":s,"networks":[sdk,evm],
           "components":[component(s,"token","native","uinpi"),component(e,"forge","contract","0x"+"1"*40),
                         component(e,"item","nft","0x"+"2"*40)],
           "dependencies":[{"caller":forge,"target":token,"kind":"external-observation","evidence_pin":"e"*64},
                           {"caller":item,"target":forge,"kind":"local","evidence_pin":""},
                           {"caller":forge,"target":item,"kind":"local","evidence_pin":""}]}
        def step(id,cid,parents):
            return {"id":id,"component":cid,"mode":"read","interface_pin":"d"*64,"input_pin":"f"*64,"parents":parents}
        p={"schema":SCHEMA,"origin_pin":m["origin_pin"],"manifest_pin":digest(m),
           "steps":[step("item",item,["forge"]),step("forge",forge,[])]}
        return m,p,token

    def review(self,m,p,statuses=None,batch=None,profiles=None):
        statuses=statuses or {}
        batch=[] if batch is None else batch
        profiles={} if profiles is None else profiles
        outcomes=[]
        for step in p["steps"]:
            status=statuses.get(step["id"],"ok")
            outcomes.append({"step":step["id"],"status":status,"output_pin":"8"*64 if status=="ok" else ""})
        scenario={"plan_pin":digest(p),"outcomes":outcomes}
        return review_workflow(m,digest(m),p,digest(p),scenario,digest(scenario),
                               batch,digest(batch),profiles,digest(profiles))

    def test_order_and_failure_propagation(self):
        m,p,_=self.fixture()
        got=self.review(m,p)
        b=got["body"]
        self.assertEqual(b["execution_order"],["forge","item"])
        self.assertTrue(b["scenario_complete"])
        self.assertFalse(b["vm_executed"])
        self.assertFalse(b["atomicity_verified"])
        self.assertFalse(b["deployment_authorized"])
        self.assertFalse(b["risk_free"])
        self.assertEqual(got["report_sha256"],digest(b))
        failed=self.review(m,p,{"forge":"revert"})["body"]
        self.assertEqual([x["status"] for x in failed["results"]],["FIXTURE_REVERT","BLOCKED_BY_PARENT"])
        self.assertEqual(failed["results"][1]["output_pin"],"")
        self.assertFalse(failed["scenario_complete"])

    def test_cross_network_barrier(self):
        m,p,token=self.fixture()
        p["steps"].append({"id":"token","component":token,"mode":"read","interface_pin":"d"*64,"input_pin":"f"*64,"parents":[]})
        p["steps"][1]["parents"]=["token"]
        b=self.review(m,p)["body"]
        self.assertEqual([x["status"] for x in b["results"]],["FIXTURE_OK","CROSS_NETWORK_BARRIER","BLOCKED_BY_PARENT"])
        self.assertIn({"code":"NON_ATOMIC_NETWORK_BOUNDARY","scope":"forge","parent":"token"},b["risks"])
        self.assertFalse(b["settlement_authorized"])

    def test_reject_unsafe_plan(self):
        m,p,token=self.fixture()
        for case in ("cycle","interface","missing","undeclared","origin","mode","capability"):
            with self.subTest(case=case):
                x=copy.deepcopy(p);doc=copy.deepcopy(m)
                if case=="cycle":x["steps"][1]["parents"]=["item"]
                if case=="interface":x["steps"][0]["interface_pin"]="1"*64
                if case=="missing":x["steps"][0]["parents"]=["missing"]
                if case=="undeclared":x["steps"][1]["component"]=token
                if case=="origin":x["origin_pin"]="1"*64
                if case=="mode":x["steps"][0]["mode"]="deploy"
                if case=="capability":
                    doc["networks"][1]["capabilities"]=["event-read"]
                    x["manifest_pin"]=digest(doc)
                with self.assertRaises(ValueError):
                    self.review(doc,x)

    def test_event_risks_remain_unverified(self):
        m,p,_=self.fixture()
        key=m["components"][1]["network"]
        o={"tx":"f"*64,"height":10,"block_hash":"7"*64,"position":{"receipt_log":0},"payload_pin":"6"*64}
        row={"network":key,"adapter":"evm-receipt-log-v1","observation":o,"observation_pin":digest(o),
             "components":[m["components"][1]["network"]+"/forge"],"accounts":[]}
        other=copy.deepcopy(row)
        other["observation"]["block_hash"]="8"*64
        other["observation_pin"]=digest(other["observation"])
        b=self.review(m,p,batch=[row,other])["body"]
        codes={x["code"] for x in b["risks"]}
        self.assertIn("DIVERGENT_OBSERVATIONS",codes)
        self.assertIn("UNCONFIGURED",codes)
        self.assertFalse(b["finality_verified"])
        self.assertFalse(b["transaction_signing_authorized"])


if __name__=="__main__":
    unittest.main()
