from copy import deepcopy
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch
from types import SimpleNamespace

import private_genome_cycle as g
from knowledge import private_genome_commitment as o, active_snapshot as local, continuity as c


def report(h=102,record=None):
    return {"schema":"inpinity.private-genome-head-observation.study.v1","network":"study",
            "expected_genesis_root":o.GENESIS,"authority":"inpi1fixture","anchor":"a"*64,
            "verified_through_height":str(h),"state_height":str(h-1),"last_block":"b"*64,"app_hash":"c"*64,
            "record":record,"header_lineage_verified_relative_to_anchor":True,
            "private_prefix_empty_verified_relative_to_anchor":record is None,"empty_head_verified":record is None,
            "nonempty_head_verified_relative_to_anchor":record is not None,
            "independent_anchor_authenticated":False,"latest_network_tip_verified":False,
            "private_opening_verified":False,"backup_availability_verified":False,"genesis_state_proof_verified":False}


class PrivateCycleTests(unittest.TestCase):
    def test_schedule(self):
        for h,w in ((101,0),(102,100),(199,100),(200,0),(201,0),(202,200),(402,400)):
            self.assertEqual(g.plan(report(h),"")["target_window"],w)
        self.assertEqual(g.plan(report(402),"")["missing_windows"],3)
        r=report(202,{"WindowEnd":100,"RecordSHA256":"d"*64})
        self.assertEqual(g.plan(r,"")["action"],"reconcile_head")
        self.assertEqual(g.plan(r,"d"*64)["target_window"],200)

    def test_verifier_boundary(self):
        # Unit test simulates only subprocess output; real signed proofs
        # are exercised separately in the four-validator network drill.
        e={"entries":[{"commit":{"signed_header":{"header":{"height":str(h)}}}} for h in (101,102)],
           "head":{},"record":None}
        args=dict(network="study",authority="inpi1fixture",anchor="a"*64,anchor_height=101,last_height=102,
                  as_of="2026-01-01T00:00:00+00:00",trusting_seconds=86400)
        good=SimpleNamespace(returncode=0,stdout=json.dumps(report()).encode())
        with patch.object(g.subprocess,"run",return_value=good) as run:
            self.assertEqual(g.verify_pair([e,e],**args),dict(report(),anchor_height=101))
            self.assertEqual(run.call_count,2)
            self.assertIn("--private-genome-head",run.call_args.args[0])
        bad=report();bad["latest_network_tip_verified"]=True
        with patch.object(g.subprocess,"run",return_value=SimpleNamespace(returncode=0,stdout=json.dumps(bad).encode())):
            with self.assertRaises(ValueError):g.verify_pair([e,e],**args)
        with patch.object(g.subprocess,"run",side_effect=[good,SimpleNamespace(returncode=1,stdout=b"")]):
            with self.assertRaises(ValueError):g.verify_pair([e,e],**args)

    def test_outbox_retry_and_reconciliation(self):
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp);p=g.plan(report(),"")
            fields=[o.SCHEMA,"study",o.GENESIS,"inpi1fixture","100","","d"*64,"e"*64,"f"*64,"1"*64]
            private={"schema":o.SCHEMA,"fields":fields,"commitment_sha256":o.commitment(fields)}
            kwargs=dict(outbox=root,archive=root/"fixture.age",ciphertext="d"*64,capture="e"*64,
                        manifest="f"*64,identity=root/"fixture.key")
            with patch.object(o,"prepare",return_value=private) as prepare:
                with self.assertRaises(ValueError):g.prepare(report(),"","0"*64,**kwargs)
                result=g.prepare(report(),"",p["plan_sha256"],**kwargs)
                with self.assertRaises(FileExistsError):g.prepare(report(),"",p["plan_sha256"],**kwargs)
                self.assertEqual(prepare.call_count,1)
            folder=root/"100";pin=result["work_sha256"]
            def linked(h,record=None):
                return dict(report(h,record),anchor="b"*64,anchor_height=102)
            with self.assertRaises(ValueError):g.reconcile(dict(report(103),anchor_height=101),folder,pin)
            work=g.reconcile(linked(103),folder,pin)
            self.assertEqual(work["action"],"pending_manual_approval")
            self.assertEqual(work["unsigned_message"]["commitment_sha256"],private["commitment_sha256"])
            for secret in fields[6:]:self.assertNotIn(secret,str(work))
            self.assertFalse(work["execution_authorized"])
            self.assertEqual(g.reconcile(linked(200),folder,pin)["action"],"expired")
            record={"WindowEnd":100,"RecordSHA256":"2"*64,"CommitmentSHA256":private["commitment_sha256"],"PreviousRecordSHA256":""}
            self.assertEqual(g.reconcile(linked(120,record),folder,pin)["action"],"included_at_observed_head")
            self.assertEqual(g.reconcile(linked(120,dict(record,CommitmentSHA256="3"*64)),folder,pin)["action"],"conflicting_commitment")
            self.assertEqual(g.reconcile(linked(203,dict(record,WindowEnd=200)),folder,pin)["action"],"historical_record_proof_required")
            with self.assertRaises(ValueError):g.reconcile(report(101),folder,pin)
            with self.assertRaises(ValueError):g.reconcile(report(),folder,"0"*64)
            body=json.loads((folder/"work.json").read_bytes());body["message"]["authority"]="other"
            (folder/"work.json").write_bytes(c.canonical(body))
            with self.assertRaises(ValueError):g.reconcile(report(),folder,g.work_pin(body))


if __name__=="__main__":unittest.main()
