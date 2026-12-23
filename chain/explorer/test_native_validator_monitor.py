import json,tempfile,unittest
from datetime import datetime,timezone
from pathlib import Path
import native_validator_monitor as m
class MonitorTest(unittest.TestCase):
    def test_comparison(self):
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp);now=1700000000
            self.assertEqual(m.inspect(root,now)["fresh_observations"],0)
            for s in range(1,5):
                d=root/(".inpinity-native-validator-v1-%d"%s);d.mkdir(mode=0o700)
                i={"Schema":"inpinity.local-validator-identity.v1","Slot":s,"NodeID":str(s)*40,"ValidatorAddress":str(s+4)*40}
                b={"Schema":"inpinity.local-validator-binding.v1","Network":"inpinity-testnet-review-"+"a"*12,"GenesisSHA256":"b"*64,"RosterSHA256":"c"*64,"Identity":i}
                o={**{k:b[k] for k in ("Network","GenesisSHA256","RosterSHA256")},**{k:i[k] for k in ("Slot","NodeID","ValidatorAddress")},
                   "Schema":"inpinity.local-validator-observation.v1","Running":True,"CatchingUp":False,"LatestHeight":12,
                   "ObservedAt":datetime.fromtimestamp(now,timezone.utc).isoformat(),"ProductionAuthorized":False,"IndependentOperatorsAuthenticated":False,"PublicRPCEnabled":False,
                   "Point":{"Height":10,"GenesisRoot":m.ROOT,"MonetaryMembershipsVerified":3,"AppHash":"d"*64,"BlockHash":"e"*64,"FollowingBlockHash":"f"*64,"ArchivePin":"a"*64}}
                (d/"binding.json").write_text(json.dumps(b));(d/"observation.json").write_text(json.dumps(o))
            self.assertEqual(m.inspect(root,now)["checkpoint_agreement"],"four_peer_reported_match")
            o["Point"]["AppHash"]="0"*64;(d/"observation.json").write_text(json.dumps(o))
            self.assertIn("SAME_HEIGHT_CHECKPOINT_DIVERGENCE",m.inspect(root,now)["warnings"])
            o["Point"]["Height"]=9;(d/"observation.json").write_text(json.dumps(o))
            self.assertEqual(m.inspect(root,now)["checkpoint_agreement"],"no_common_four_peer_checkpoint")
            self.assertEqual(m.inspect(root,now+20)["fresh_observations"],0)
            o["ProductionAuthorized"]=True;(d/"observation.json").write_text(json.dumps(o))
            self.assertEqual(m.inspect(root,now)["nodes"][3]["status"],"invalid")
            (d/"observation.json").unlink();(d/"observation.json").symlink_to(root/".inpinity-native-validator-v1-1/observation.json")
            self.assertEqual(m.inspect(root,now)["nodes"][3]["status"],"invalid")
