import base64
import unittest
from unittest.mock import patch

import knowledge_policy_observation as p


class PolicyObservationTests(unittest.TestCase):
    def test_exact_key_selection(self):
        for rev in (0,1,3):
            seen=[]
            def rpc(method,**kw):
                if method=="status":
                    return {"node_info":{"network":"study"},"sync_info":{"catching_up":False,"latest_block_height":"110"}}
                if method=="commit":return {"height":kw["height"]}
                raise AssertionError(method)
            def query(_,key,height,**kw):
                seen.append((key,height,kw))
                return {"Key":base64.b64encode(key).decode(),"Value":base64.b64encode(rev.to_bytes(8,"big")).decode(),"Proof":{}}
            with patch.object(p.cp,"validators",return_value=[{}]),patch.object(p.obs,"state_query",side_effect=query):
                e=p.capture(rpc,"study",107,108,empty=rev==0)
            keys=[x[0] for x in seen]
            expected=[b"\x09"] if rev==0 else [b"\x09"+bytes(8),b"\x09"+rev.to_bytes(8,"big")]
            if rev>1:expected.append(b"\x09"+(rev-1).to_bytes(8,"big"))
            self.assertEqual(keys,expected)
            self.assertTrue(all(x[1]==107 for x in seen))
            self.assertEqual(e["previous"] is None,rev<=1)

    def test_pair_rejects_disagreement_and_same_root_binding(self):
        args=dict(anchor="a"*64,network="study",genesis="b"*64,principal="c"*40,
                  as_of="2026-01-01T00:00:00Z",trusting_seconds=86400,last_height=108,empty=False)
        e={"entries":[],"head":{},"current":{},"previous":None}
        r={"schema":p.SCHEMA,"anchor":args["anchor"],"network":"study","expected_genesis_root":args["genesis"],
           "principal_hex":args["principal"],"verified_through_height":"108","state_height":"107",
           "last_block":"d"*64,"app_hash":"e"*64,"record":{},
           "header_lineage_verified_relative_to_anchor":True,"policy_head_verified_relative_to_anchor":True,
           "policy_namespace_empty_verified_relative_to_anchor":False,"latest_policy_transition_verified":True,
           "independent_anchor_authenticated":False,"latest_network_tip_verified":False,
           "full_policy_history_verified":False,"execution_authorized":False,"production_authorized":False}
        self.assertEqual(p.verify_pair([e,e],lambda *a:r,**args),r)
        bad=dict(r,app_hash="f"*64)
        with self.assertRaises(ValueError):p.verify_pair([e,e],unittest.mock.Mock(side_effect=[r,bad]),**args)
        with self.assertRaises(ValueError):p.verify_pair([e,e],lambda *a:dict(r,execution_authorized=True),**args)
        self.assertTrue(p.same_state(r,r)["same_state_observation"])
        with self.assertRaises(ValueError):p.same_state(r,bad)
        with self.assertRaises(ValueError):p.same_state(r,dict(r,state_height="106"))


if __name__=="__main__":unittest.main()
