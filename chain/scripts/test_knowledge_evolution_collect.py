from pathlib import Path
import base64
import json
import tempfile
import unittest
from unittest.mock import patch

import knowledge_evolution_collect as g


class RPC:
    def __init__(self,*,public=100,private=200,tip=250):
        self.public=public;self.private=private;self.tip=tip;self.calls=[];self.fail=False
    def __call__(self,method,**kw):
        self.calls.append((method,kw))
        if method=="status":
            return {"node_info":{"network":"study"},"sync_info":{"catching_up":False,"latest_block_height":str(self.tip)}}
        if method=="commit":return {"signed_header":{"header":{"height":str(kw["height"])}}}
        if method!="abci_query":raise AssertionError(method)
        key=bytes.fromhex(kw["data"][2:]);prefix=key[0];w=self.public if prefix==7 else self.private
        value=None
        if len(key)==9:
            n=int.from_bytes(key[1:],"big")
            if n==0 and w:value=w.to_bytes(8,"big")
            elif n==w and w:value=json.dumps({"IndexSHA256":"a"*64} if prefix==7 else {"CommitmentSHA256":"b"*64}).encode()
        return {"response":{"height":str(kw["height"]),"key":base64.b64encode(key).decode(),
                "value":base64.b64encode(value).decode() if value is not None else None,
                "code":1 if self.fail else 0,"proofOps":{"ops":[{}]}}}


class CollectorTests(unittest.TestCase):
    def test_bounded_height_selection(self):
        self.assertEqual(g.select_height([500,450],100),228)
        self.assertEqual(g.select_height([250,230],200),229)
        self.assertEqual(g.select_height([250,230],200,220),220)
        for end in (200,230,400):
            with self.assertRaises(ValueError):g.select_height([250,230],200,end)
        with self.assertRaises(ValueError):g.select_height([201,201],200)

    def test_shared_headers_and_public_witness(self):
        rpc=RPC()
        witness={"fixture":True}
        with patch.object(g.cp,"validators",return_value=[{}]) as v:
            pub,pri=g.capture_pair(rpc,"study",220,223,{"a"*64:witness})
        self.assertIs(pub["entries"],pri["entries"])
        self.assertEqual(v.call_count,4)
        self.assertEqual(pub["witness"],witness)
        self.assertNotIn("witness",pri)
        keys=[kw["data"] for method,kw in rpc.calls if method=="abci_query"]
        self.assertEqual(keys,["0x070000000000000000","0x070000000000000064",
                               "0x080000000000000000","0x0800000000000000c8"])
        self.assertTrue(all(kw["height"]==222 and kw["prove"]=="true"
                           for method,kw in rpc.calls if method=="abci_query"))
        with patch.object(g.cp,"validators",return_value=[{}]):
            with self.assertRaisesRegex(ValueError,"missing witness"):g.capture_pair(rpc,"study",220,223,{})

    def test_empty_and_rpc_failure_are_distinct(self):
        rpc=RPC(public=0,private=0)
        with patch.object(g.cp,"validators",return_value=[{}]):
            pub,pri=g.capture_pair(rpc,"study",220,223,{})
        self.assertIsNone(pub["record"]);self.assertIsNone(pub["witness"]);self.assertIsNone(pri["record"])
        keys=[kw["data"] for method,kw in rpc.calls if method=="abci_query"]
        self.assertEqual(keys,["0x070000000000000000","0x07","0x080000000000000000","0x08"])
        rpc.fail=True
        with self.assertRaises(ValueError):g.capture_namespace(rpc,b"\x07",222,{})

    def test_acquire_verification_and_publish(self):
        sources=[RPC(public=0,private=0),RPC(public=0,private=0,tip=249)]
        kw=dict(network="study",authority="inpi1fixture",anchor="c"*64,anchor_height=220,
                as_of="2026-01-01T00:00:00Z",trusting_seconds=86400,witnesses={})
        body={"rows":[{"header":"248"}]}
        with patch.object(g.cp,"validators",return_value=[{}]),patch.object(g.dashboard,"build",return_value=body) as verify:
            items,result=g.acquire(sources,**kw)
        self.assertEqual(items[0]["through_height"],248)
        self.assertEqual(verify.call_args.args[0],items)
        self.assertEqual(result,body)
        with patch.object(g.cp,"validators",return_value=[{}]),patch.object(g.dashboard,"build",side_effect=ValueError("proof rejected")):
            with self.assertRaises(ValueError):g.acquire(sources,**kw)
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp)/"collection"
            receipt=g.publish(root,items,body)
            self.assertEqual(receipt["dashboard_sha256"],g.c.pin(g.dashboard.SCHEMA,body))
            self.assertEqual(json.loads((root/"observations.json").read_bytes()),items)
            self.assertEqual(json.loads((root/"COLLECTION.json").read_bytes()),receipt)
            with self.assertRaises(FileExistsError):g.publish(root,items,body)


if __name__=="__main__":unittest.main()
