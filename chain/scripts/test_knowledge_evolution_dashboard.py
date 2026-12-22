from copy import deepcopy
import unittest
from unittest.mock import patch

import knowledge_evolution_dashboard as d


def record(kind):
    return {"ChainID":"fixture","GenesisRoot":d.private.opening.GENESIS,"Authority":"inpi1fixture",
            "WindowEnd":100,"IncludedHeight":114,"PreviousWindow":0,"MissingWindows":0,
            "PreviousRecordSHA256":"","RecordSHA256":"a"*64 if kind=="public" else "b"*64,
            "ContentSHA256":"c"*64,"CommitmentSHA256":"d"*64}


class DashboardTests(unittest.TestCase):
    def test_build_projection_and_mismatched_roots(self):
        def evidence(start,end):
            return {"entries":[{"commit":{"signed_header":{"header":{"height":str(h)}}}}
                               for h in range(start,end+1)]}
        def item(start,end):
            return {"through_height":end,"as_of":"2026-01-01T00:00:00+00:00",
                    "public":[evidence(start,end)]*2,"private":[evidence(start,end)]*2}
        def pub(e,**args):
            h=args["last_height"]
            return {"last_block":"1"*64 if h==102 else "2"*64,"app_hash":"3"*64,
                    "record":None if h==102 else record("public")}
        def pri(e,**args):
            r=pub(e,**args)
            r["record"]=None if args["last_height"]==102 else record("private")
            return r
        kw=dict(network="fixture",authority="inpi1fixture",anchor="0"*64,anchor_height=101,trusting_seconds=86400)
        items=[item(101,102),item(102,115)]
        with patch.object(d.public,"verify",side_effect=pub) as p,patch.object(d.private,"verify_pair",side_effect=pri) as q:
            result=d.build(items,**kw)
            self.assertEqual(p.call_count,4);self.assertEqual(q.call_count,2)
            self.assertEqual(q.call_args.kwargs["anchor"],"1"*64)
            self.assertIsNone(result["rows"][0]["private"])
            self.assertEqual(result["rows"][1]["private"]["content"],"d"*64)
            self.assertFalse(result["complete_history"])
            self.assertFalse(result["private_opening_verified"])
        def mismatch(e,**args):
            return dict(pri(e,**args),app_hash="f"*64)
        with patch.object(d.public,"verify",side_effect=pub),patch.object(d.private,"verify_pair",side_effect=mismatch):
            with self.assertRaises(ValueError):d.build(items,**kw)

    def test_reject_rollback_and_changed_head(self):
        old=d.project(record("private"),"private",115,"fixture","inpi1fixture")
        d.advance(old,old)
        with self.assertRaises(ValueError):d.advance(old,None)
        with self.assertRaises(ValueError):d.advance(old,dict(old,content="f"*64))
        new=dict(old,window="200",included="205",previous_window="100",previous_record="f"*64)
        with self.assertRaises(ValueError):d.advance(old,new)
        with self.assertRaises(ValueError):d.project(dict(record("private"),MissingWindows=2),"private",115,"fixture","inpi1fixture")


if __name__=="__main__":unittest.main()
