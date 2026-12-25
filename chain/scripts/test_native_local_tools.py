import hashlib
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch
import native_local_tools as n
from native_validator_drill_gate import checkpoint_gate
import copy

class NativeLocalToolsTests(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.user=Path(self.tmp.name)
        self.home,self.tools=n.home_paths(self.user)
        self.home.mkdir(mode=0o700);self.tools.mkdir(mode=0o700)
        (self.home/"config").mkdir()
        network="inpinity-local-"+"a"*24
        raw=json.dumps({"chain_id":network}).encode()
        (self.home/"config/genesis.json").write_bytes(raw)
        self.pin=hashlib.sha256(raw).hexdigest()
        self.sha=hashlib.sha256(b"old binary").hexdigest()
        self.binary=self.tools/("nativenode-"+self.sha)
        self.binary.write_bytes(b"old binary");self.binary.chmod(0o700)
        self.identity={"Schema":"inpinity.local-native-home.v1","Network":network,
                       "GenesisSHA256":self.pin,"AppStateSHA256":"b"*64,"BinarySHA256":self.sha,
                       "ValidatorAddress":"c"*40,"NodeID":"d"*40}
        self.marker=self.home/"identity.json"
        self.marker.write_text(json.dumps(self.identity))

    def test_existing_never_builds(self):
        with patch.object(n,"checked_revision",side_effect=AssertionError("unexpected build")):
            result=n.prepare(self.user)
        self.assertFalse(result["build_performed"])
        self.assertEqual(result["binary"],str(self.binary))
        self.assertEqual(result["genesis_pin"],self.pin)
        self.binary.write_bytes(b"changed")
        with self.assertRaises(ValueError):n.prepare(self.user)

    def test_candidate_review_never_mutates(self):
        candidate=self.user/"next";candidate.write_bytes(b"candidate")
        pin=hashlib.sha256(b"candidate").hexdigest()
        before=self.marker.read_bytes()
        result=n.review(self.user,self.pin,candidate,pin)
        self.assertEqual(result["body"]["source_binary_sha256"],self.sha)
        self.assertFalse(result["body"]["upgrade_authorized"])
        self.assertEqual(result,n.review(self.user,self.pin,candidate,pin))
        self.assertEqual(self.marker.read_bytes(),before)
        self.assertEqual(self.binary.read_bytes(),b"old binary")
        for path,wrong in ((candidate,"0"*64),(self.binary,self.sha)):
            with self.assertRaises(ValueError):n.review(self.user,self.pin,path,wrong)
        with self.assertRaises(ValueError):n.review(self.user,"0"*64,candidate,pin)

    def test_changed_genesis_and_symlink(self):
        g=self.home/"config/genesis.json"
        raw=g.read_bytes();g.write_bytes(raw+b" ")
        with self.assertRaises(ValueError):n.prepare(self.user)
        g.write_bytes(raw)
        self.binary.unlink()
        other=self.user/"other";other.write_bytes(b"old binary");other.chmod(0o700)
        self.binary.symlink_to(other)
        with self.assertRaises(ValueError):n.prepare(self.user)

class ValidatorDrillGateTests(unittest.TestCase):
    def test_exact_four_peer_sample(self):
        ids=[{"Slot":i,"NodeID":str(i)*40} for i in range(1,5)]
        addresses={i:"10.20.0."+str(i) for i in range(1,5)}
        point={"Height":38,"AppHash":"a"*64,"BlockHash":"b"*64,"FollowingBlockHash":"c"*64,"ArchivePin":"d"*64}
        cp={"height":38,"app_hash":"a"*64,"block_hash":"b"*64,"following_block_hash":"c"*64,"archive_pin":"d"*64}
        obs={"checkpoint_agreement":"four_peer_reported_match","nodes":[{"slot":i["Slot"],"node_id":i["NodeID"],"status":"observed","checkpoint":dict(cp)} for i in ids]}
        snapshots=[{"Slot":i["Slot"],"NodeID":i["NodeID"],"Running":True,"CatchingUp":False,"PeerPolicySHA256":"e"*64,
                    "PrivateTopology":True,"Point":dict(point),"Proof":{},"AuthenticatedPeers":[{"NodeID":j["NodeID"],"RemoteIP":addresses[j["Slot"]],"IdentityAndAddressMatch":True} for j in ids if j!=i]} for i in ids]
        def gate(samples,minimum=38):
            return checkpoint_gate(obs,samples,ids,"e"*64,True,addresses,minimum)
        self.assertIsNone(gate(snapshots))
        self.assertEqual(gate(snapshots,39),"minimum checkpoint height")
        bad=copy.deepcopy(snapshots);bad[0]["AuthenticatedPeers"].pop()
        self.assertEqual(gate(bad),"missing authenticated peer")
        bad=copy.deepcopy(snapshots);bad[0]["AuthenticatedPeers"][0]["RemoteIP"]="8.8.8.8"
        self.assertEqual(gate(bad),"authenticated peer mismatch")
        bad=copy.deepcopy(snapshots);bad[0]["Point"]["Height"]+=1
        self.assertEqual(gate(bad),"monitor snapshot advanced")
        bad=copy.deepcopy(snapshots);bad[0]["Point"]["ArchivePin"]="f"*64
        self.assertEqual(gate(bad),"monitor snapshot advanced")
        bad=copy.deepcopy(snapshots);bad[0]["PeerPolicySHA256"]="0"*64
        self.assertEqual(gate(bad),"peer policy")
        bad=copy.deepcopy(snapshots);bad[0]["Proof"]=None
        self.assertEqual(gate(bad),"checkpoint or proof unavailable")
        bad=copy.deepcopy(snapshots);bad[0]["Slot"]=2
        self.assertEqual(gate(bad),"snapshot identity")

if __name__=="__main__":unittest.main()
