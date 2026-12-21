import base64
from copy import deepcopy
from pathlib import Path
import sqlite3
import tempfile
import unittest
from unittest.mock import patch
import event_index as e
import subbatch_archive as a

class IndexTest(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.path=Path(tmp.name)/"events.sqlite"
        self.p=e.profile("test","a"*64,"rpc-observation")
    def fixture(self,h=2):
        tx=b"fixture"
        entry={"height":h,"block":f"{h:064x}","prior_app":f"{100+h:064x}",
               "data_hash":a.data_hash([tx]).hex(),"txs":[base64.b64encode(tx).decode()],"codes":[5]}
        result={"height":h,"txs_results":[{"code":5,"events":[{"type":"message","attributes":[{"key":"x","value":"y"}]}]}],
                "finalize_block_events":[{"type":"mint","attributes":[]}]}
        return e.row(entry,f"{h-1:064x}",f"{101+h:064x}",result)
    def test_resume_atomic_and_audit(self):
        r=self.fixture()
        one=e.append(self.path,self.p,[r])
        self.assertEqual(e.append(self.path,self.p,[r])["inserted"],0)
        two=e.append(self.path,self.p,[r,self.fixture(3)])
        self.assertEqual(two["inserted"],1)
        self.assertEqual(e.audit(self.path,two["head"])["blocks"],2)
        with self.assertRaises(ValueError):e.audit(self.path,one["head"])
        with self.assertRaises(ValueError):e.append(self.path,self.p,[self.fixture(4),self.fixture(6)])
        self.assertEqual(e.audit(self.path)["blocks"],2)
        bad=deepcopy(r);bad["transactions"][0]["code"]=0
        with self.assertRaises(ValueError):e.append(self.path,self.p,[bad])
        with self.assertRaises(ValueError):e.append(self.path,dict(self.p,fingerprint="b"*64),[self.fixture(4)])
        s=e.summary(self.path)
        self.assertEqual(s["recent"][0]["event_count"],2)
        self.assertEqual(s["recent"][0]["failed"],1)
        self.assertNotIn("attributes_sha256",str(s))
        with sqlite3.connect(self.path) as db:db.execute("UPDATE journal SET body='{}' WHERE height=2")
        with self.assertRaises((ValueError,KeyError)):e.audit(self.path)
    def test_checkpoint_projection(self):
        entry={"height":2,"block":"b"*64,"prior_app":"c"*64,"data_hash":a.data_hash([]).hex(),"txs":[],"codes":[]}
        raw=a.serialize({"network":"test","fingerprint":"a"*64,"blocks":[entry]})
        evidence={"headers":[{"last_block_id":{"hash":"a"*64}}]}
        body={"checkpoint":{"app_hash":"d"*64}}
        with patch.object(e.checkpoint,"verify",return_value={"body":body}) as checked:
            p,rows=e.verified_window({},evidence,raw,"e"*64)
            checked.assert_called_once()
        e.append(self.path,p,rows)
        s=e.summary(self.path)
        self.assertIsNone(s["recent"][0]["event_count"])
        self.assertEqual(s["recent"][0]["checkpoint_pin"],"e"*64)
        self.assertFalse(s["independent_chain_trust"])
    def test_missing_database_and_invalid_tx(self):
        with self.assertRaises(ValueError):e.summary(self.path)
        self.assertFalse(self.path.exists())
        with self.assertRaises(ValueError):e.row({"txs":[],"codes":[],"data_hash":"0"*64},"a"*64,"b"*64)

    def test_atomic_initial_publish_and_order(self):
        with self.assertRaises(ValueError):e.append(self.path,self.p,[self.fixture(2),self.fixture(4)])
        self.assertFalse(self.path.exists())
        bad=self.fixture();bad["checkpoint_pin"]="a"*64
        with self.assertRaises(ValueError):e.append(self.path,self.p,[bad])
        self.assertFalse(self.path.exists())
        e.append(self.path,self.p,[self.fixture(2),self.fixture(3)])
        with self.assertRaises(ValueError):e.append(self.path,self.p,[self.fixture(3),self.fixture(2)])
