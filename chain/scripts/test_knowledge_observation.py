from copy import deepcopy
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch
import base64

import knowledge_observation as o
from knowledge import continuity as c, continuity_pages as pages, celestial_lab


class ObservationTests(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root=Path(tmp.name)/"archive"
        raw=celestial_lab.CATALOG.read_bytes()
        content=c.build_content(raw,celestial_lab.catalogue_pin(raw),c.FOCUS,1000000,c.PATTERN)
        h=c.pin(c.CONTENT,content)
        self.passport=c.receipt("study","a"*64,"100",h,None)
        self.tail=pages.append(self.root,[{"passport":self.passport,"content":content}])["tail_page_sha256"]
        self.report={"network":"study","expected_genesis_root":"a"*64,"verified_through_height":"202",
                     "state_height":"201","record":{"WindowEnd":100,"IncludedHeight":105,
                     "RecordSHA256":"b"*64,"PassportSHA256":self.passport["passport_sha256"],
                     "ContentSHA256":h}}

    def test_reconciliation(self):
        report=o.local_plan(self.report,self.root,self.tail)
        self.assertEqual(report["effective_action"],"capture_current")
        self.assertEqual(report["reconciliation"],"passport_and_content_match")
        self.assertFalse(report["execution_authorized"])
        wrong=deepcopy(self.report)
        wrong["record"]["PassportSHA256"]="0"*64
        self.assertEqual(o.local_plan(wrong,self.root,self.tail)["effective_action"],"reconcile_archive")
        self.assertEqual(o.local_plan(self.report,self.root,"")["effective_action"],"reconcile_archive")
        wrong=deepcopy(self.report);wrong["record"]["IncludedHeight"]=202
        with self.assertRaises(ValueError):
            o.local_plan(wrong,self.root,self.tail)

    def test_capture_exact_read_only_keys(self):
        seen=[]
        def rpc(method,**kw):
            seen.append((method,kw))
            if method=="status":
                return {"node_info":{"network":"study"},"sync_info":{"catching_up":False,"latest_block_height":"109"}}
            if method=="commit":
                return {"height":kw["height"]}
            if method=="abci_query":
                key=bytes.fromhex(kw["data"][2:])
                val=(100).to_bytes(8,"big") if key[-8:]==bytes(8) else b"fixture"
                return {"response":{"height":"107","key":base64.b64encode(key).decode(),
                                    "value":base64.b64encode(val).decode(),"proofOps":{"ops":[]}}}
            raise AssertionError(method)
        with patch.object(o.cp,"validators",return_value=[{}]):
            e=o.capture(rpc,"study",107,108,{})
        self.assertEqual(len(e["entries"]),2)
        calls=[kw for method,kw in seen if method=="abci_query"]
        self.assertEqual([x["data"] for x in calls],["0x070000000000000000","0x070000000000000064"])
        self.assertTrue(all(x["height"]==107 and x["prove"]=="true" for x in calls))
        with self.assertRaises(ValueError):
            o.capture(rpc,"study",1,200,{})
        with self.assertRaises(ValueError):
            o.capture(rpc,"study",108,109,{})


if __name__=="__main__":
    unittest.main()
