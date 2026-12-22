from copy import deepcopy
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import knowledge_observation_store as j


class ObservationJournalTests(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root=Path(tmp.name)/"journal"
        self.p=j.policy("study","a"*64,"actor",100,"b"*64,86400)
        # Mock only the Go boundary; actual signature/state proof replay
        # is exercised by the disposable multi-epoch network drill.
        mock=patch.object(j.obs,"verify",side_effect=self.verify)
        mock.start();self.addCleanup(mock.stop)

    def verify(self,e,*,anchor,network,genesis,authority,as_of,trusting_seconds,last_height):
        if e["anchor"]!=anchor or e["end"]!=last_height or e.get("invalid"):
            raise ValueError("fixture signature rejection")
        return {"last_block":e["block"],"app_hash":"f"*64,"record":e["record"],
                "network":network,"expected_genesis_root":genesis,"authority":authority,
                "verified_through_height":str(last_height),"state_height":str(last_height-1)}

    def item(self,start,end,anchor,block,record=None,at="2026-01-01T00:00:00Z"):
        e={"anchor":anchor,"end":end,"block":block,"record":record,
           "entries":[{"commit":{"signed_header":{"header":{"height":str(h)}}}}
                      for h in range(start,end+1)]}
        return {"through_height":end,"as_of":at,"evidence":[e,deepcopy(e)]}

    def test_roundtrip_resume_and_external_tail(self):
        a=self.item(100,102,"b"*64,"c"*64)
        one=j.append(self.root,self.p,"",[a])
        self.assertEqual(one,j.verify(self.root,self.p,one["tail"]))
        record={"WindowEnd":100,"IncludedHeight":105,"RecordSHA256":"d"*64,
                "PreviousWindow":0,"PreviousRecordSHA256":""}
        b=self.item(102,106,"c"*64,"e"*64,record)
        two=j.append(self.root,self.p,one["tail"],[b])
        self.assertEqual(two,j.verify(self.root,self.p,two["tail"]))
        self.assertEqual(one,j.verify(self.root,self.p,one["tail"]))
        self.assertEqual(two,j.append(self.root,self.p,one["tail"],[b]))
        self.assertFalse(j.summary(self.p,two)["current_freshness_verified"])
        self.assertFalse(j.summary(self.p,two)["execution_authorized"])
        with self.assertRaises(ValueError):
            j.verify(self.root,dict(self.p,authority="other"),two["tail"])
        with self.assertRaises(ValueError):
            j.append(self.root,self.p,two["tail"],[b])
        with self.assertRaises(ValueError):
            j.append(self.root,self.p,two["tail"],[self.item(106,202,"e"*64,"a"*64)])
        p=self.root/(one["tail"]+".json")
        p.unlink()
        with self.assertRaises(ValueError):
            j.verify(self.root,self.p,two["tail"])

    def test_invalid_peer_and_rehashed_report(self):
        a=self.item(100,102,"b"*64,"c"*64)
        bad=deepcopy(a);bad["evidence"][1]["block"]="d"*64
        with self.assertRaises(ValueError):
            j.append(self.root,self.p,"",[bad])
        self.assertFalse(self.root.exists())
        bad=deepcopy(a);bad["evidence"][1]["invalid"]=True
        with self.assertRaises(ValueError):
            j.append(self.root,self.p,"",[bad])
        one=j.append(self.root,self.p,"",[a])
        body,_=j.read(self.root,one["tail"])
        body["report"]["last_block"]="d"*64
        forged,_=j.publish(self.root,body)
        with self.assertRaises(ValueError):
            j.verify(self.root,self.p,forged)
        b=self.item(102,106,"c"*64,"e"*64,at="2025-01-01T00:00:00Z")
        with self.assertRaises(ValueError):
            j.append(self.root,self.p,one["tail"],[b])
        path=self.root/(one["tail"]+".json")
        path.write_bytes(path.read_bytes()+b" ")
        with self.assertRaises(ValueError):
            j.verify(self.root,self.p,one["tail"])


if __name__=="__main__":
    unittest.main()
