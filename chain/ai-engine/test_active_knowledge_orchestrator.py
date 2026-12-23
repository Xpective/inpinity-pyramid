"""Real local capture/seal/replay/outbox; the report fixture is not a chain proof."""
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"scripts"))
import knowledge_cycle_orchestrator as g
import knowledge_cycle_resume as recovery
import knowledge_cycle_replica as replica
import knowledge_cycle_admission as admission
from datetime import datetime, timezone, timedelta
from test_private_genome_cycle import report
from test_active_coordinated_genome import fixture_args


class OrchestratorTests(unittest.TestCase):
    def setUp(self):
        if not shutil.which("age") or not shutil.which("age-keygen"):
            if os.environ.get("INPINITY_REQUIRE_AGE")=="1":
                self.fail("age required")
            self.skipTest("age required")
        tmp=tempfile.TemporaryDirectory();self.addCleanup(tmp.cleanup)
        self.root=Path(tmp.name)
        source=self.root/"source";source.mkdir()
        args=fixture_args(source)
        args["browser_export"]=None
        self.config=json.loads(json.dumps(args,default=str))
        self.config_pin=g.c.pin(g.SCHEMA+".config",self.config)
        self.plan=g.cycle.plan(report(),"")["plan_sha256"]
        self.keys=[]
        for i in range(2):
            key=self.root/("identity-"+str(i)+".agekey")
            subprocess.run(["age-keygen","-o",str(key)],check=True,
                           stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
            key.chmod(0o600);self.keys.append(key)
        self.output=self.root/"cycles";self.output.mkdir(mode=0o700)

    def run_cycle(self,**kwargs):
        options=dict(root=self.output,config=self.config,expected_config=self.config_pin,
                     primary=self.keys[0],recovery=self.keys[1])
        options.update(kwargs)
        return g.run(report(),"",self.plan,**options)

    def test_real_cycle_and_no_overwrite(self):
        from knowledge_cycle_timing import Timing
        timing=Timing()
        with timing.measure("orchestrate"):
            result=self.run_cycle()
        print("AI_LOCAL_CAPTURE_SEAL_REPLAY_MS", (timing.values["orchestrate"]+999999)//1000000, flush=True)
        self.assertTrue(result["dual_recipient_replay_verified"])
        self.assertTrue(result["fresh_reconciliation_required"])
        self.assertFalse(result["execution_authorized"])
        self.assertNotIn("unsigned_message",result)
        folder=self.output/"100";previous=""
        for index,name in enumerate(("reserved","captured","sealed","recovered","prepared"),1):
            body=json.loads((folder/(str(index).zfill(2)+"-"+name+".json")).read_bytes())
            self.assertEqual(body["previous_sha256"],previous)
            self.assertEqual(body["ordinal"],index)
            previous=g.c.pin(g.STAGE,body)
        self.assertEqual(previous,result["last_stage_sha256"])
        receipt=json.loads((folder/"CYCLE.json").read_bytes())
        self.assertEqual(g.c.pin(g.SCHEMA,receipt),result["cycle_sha256"])
        work=g.cycle.load_work(folder/"outbox/100",result["work_sha256"])
        self.assertEqual(work["message"]["commitment_sha256"],result["commitment_sha256"])
        with self.assertRaises(FileExistsError):self.run_cycle()
        self.assertEqual(g.cycle.load_work(folder/"outbox/100",result["work_sha256"]),work)

    def test_failure_retains_completed_stages(self):
        with self.assertRaises(ValueError):self.run_cycle(expected_config="0"*64)
        with self.assertRaises(ValueError):self.run_cycle(recovery=self.keys[0])
        self.assertFalse((self.output/"100").exists())
        with patch.object(g.encrypted,"seal",side_effect=ValueError("test failure")):
            with self.assertRaises(ValueError):self.run_cycle()
        folder=self.output/"100"
        self.assertTrue((folder/"02-captured.json").is_file())
        self.assertTrue((folder/"package").is_dir())
        self.assertFalse((folder/"CYCLE.json").exists())
        self.assertFalse((folder/"outbox").exists())
        with self.assertRaises(FileExistsError):self.run_cycle()


    def resume_cycle(self,expected_stage=None,**kwargs):
        folder=self.output/"100"
        options=dict(folder=folder,expected_config=self.config_pin,
                     expected_stage=expected_stage or recovery.inspect(folder)["candidate_stage_sha256"],
                     primary=self.keys[0],recovery=self.keys[1])
        options.update(kwargs)
        return recovery.resume(report(),"",self.plan,**options)

    def test_resume_captured_without_recapture(self):
        with patch.object(g.encrypted,"seal",side_effect=ValueError("test failure")):
            with self.assertRaises(ValueError):self.run_cycle()
        folder=self.output/"100"
        before=(folder/"02-captured.json").read_bytes()
        candidate=recovery.inspect(folder)
        self.assertEqual(candidate["last_stage"],"captured")
        self.assertFalse(candidate["external_pin_verified"])
        self.assertFalse(candidate["artifact_replay_verified"])
        with self.assertRaises(ValueError):self.resume_cycle("0"*64)
        with self.assertRaises(ValueError):self.resume_cycle(expected_config="0"*64)
        with g.locked(folder):
            with self.assertRaises(BlockingIOError):self.resume_cycle()
        with patch.object(g.coordinated,"capture",side_effect=AssertionError("recapture forbidden")):
            result=self.resume_cycle()
        self.assertEqual((folder/"02-captured.json").read_bytes(),before)
        self.assertTrue(result["dual_recipient_replay_verified"])
        self.assertFalse(result["execution_authorized"])
        self.assertEqual(recovery.inspect(folder)["last_stage"],"prepared")

    def test_resume_sealed_and_preserve_nonce_after_final_receipt_failure(self):
        with patch.object(g.health,"inspect_encrypted",side_effect=ValueError("test failure")):
            with self.assertRaises(ValueError):self.run_cycle()
        folder=self.output/"100"
        self.assertEqual(recovery.inspect(folder)["last_stage"],"sealed")
        ciphertext=(folder/"backup.age").read_bytes()
        real_write=g.local.write_new
        def fail_final(path,body):
            if Path(path).name=="CYCLE.json":raise OSError("simulated interruption")
            return real_write(path,body)
        with patch.object(g.encrypted,"seal",side_effect=AssertionError("reseal forbidden")),patch.object(g.local,"write_new",side_effect=fail_final):
            with self.assertRaises(OSError):self.resume_cycle()
        self.assertEqual(recovery.inspect(folder)["last_stage"],"prepared")
        self.assertFalse((folder/"CYCLE.json").exists())
        opening=folder/"outbox/100/opening.json";work=folder/"outbox/100/work.json"
        original=(opening.read_bytes(),work.read_bytes())
        with patch.object(g.cycle,"prepare",side_effect=AssertionError("nonce replacement forbidden")),patch.object(g.encrypted,"seal",side_effect=AssertionError("reseal forbidden")):
            result=self.resume_cycle()
            self.assertEqual(self.resume_cycle(),result)
        self.assertEqual((opening.read_bytes(),work.read_bytes()),original)
        self.assertEqual((folder/"backup.age").read_bytes(),ciphertext)
        self.assertEqual(result["cycle_sha256"],g.c.pin(g.SCHEMA,json.loads((folder/"CYCLE.json").read_bytes())))
        self.assertNotIn("unsigned_message",result)
        # Recomputed stage pin alone cannot rescue altered artifacts.
        (folder/"backup.age").write_bytes(ciphertext+b"x")
        with self.assertRaises(ValueError):self.resume_cycle()

    def test_orphan_and_stage_tamper_stop(self):
        with patch.object(g.encrypted,"seal",side_effect=ValueError("test failure")):
            with self.assertRaises(ValueError):self.run_cycle()
        folder=self.output/"100"
        stage=folder/"02-captured.json"
        original=stage.read_bytes();pin=recovery.inspect(folder)["candidate_stage_sha256"]
        (folder/"backup.age").write_bytes(b"orphan")
        with self.assertRaises(ValueError):self.resume_cycle(pin)
        (folder/"backup.age").unlink()
        altered=json.loads(original);altered["payload"]["capture_sha256"]="0"*64
        stage.write_bytes(g.c.canonical(altered))
        with self.assertRaises(ValueError):self.resume_cycle(pin)
        # Even if the operator recomputes the candidate pin, real
        # component replay must reject the false capture identity.
        with self.assertRaises(ValueError):self.resume_cycle()
        stage.write_bytes(original)
        self.assertEqual(recovery.inspect(folder)["candidate_stage_sha256"],pin)


    def test_encrypted_replica_survives_loss_of_source_cycle(self):
        result=self.run_cycle()
        source=self.output/"100"
        root=self.root/"replicas";root.mkdir(mode=0o700)
        target=root/"first"
        original=(source/"outbox/100/opening.json").read_bytes()
        original_work=(source/"outbox/100/work.json").read_bytes()
        cipher=(source/"backup.age").read_bytes()
        # A same-device fixture is never represented as independent storage.
        with self.assertRaises(ValueError):
            replica.create(source,target,result["cycle_sha256"],*self.keys)
        with self.assertRaises(ValueError):
            replica.create(source,target,"0"*64,*self.keys,allow_same_device=True)
        proof=replica.create(source,target,result["cycle_sha256"],*self.keys,allow_same_device=True)
        self.assertFalse(proof["different_source_device_observed"])
        self.assertTrue(proof["two_recipient_replays_verified"])
        self.assertEqual({p.name for p in target.iterdir()},{"backup.age","metadata.age","REPLICA.json"})
        self.assertEqual((target/"backup.age").read_bytes(),cipher)
        for file in target.iterdir():self.assertEqual(file.stat().st_mode&0o077,0)
        self.assertNotIn(json.loads(original)["fields"][-1].encode(),(target/"REPLICA.json").read_bytes())
        with self.assertRaises(FileExistsError):
            replica.create(source,target,result["cycle_sha256"],*self.keys,allow_same_device=True)
        # Simulated loss affects generated test data only.
        shutil.rmtree(source)
        self.keys[0].unlink()
        pin=proof["replica_sha256"];cycle_pin=result["cycle_sha256"]
        self.assertTrue(replica.verify(target,pin,cycle_pin,self.keys[1])["archive_replay_verified"])
        with self.assertRaises(ValueError):replica.verify(target,"0"*64,cycle_pin,self.keys[1])
        with self.assertRaises(ValueError):replica.verify(target,pin,"0"*64,self.keys[1])
        dest=self.root/"isolated-restore"
        restored=replica.verify(target,pin,cycle_pin,self.keys[1],dest)
        self.assertTrue(restored["restored_to_isolated_directory"])
        self.assertEqual(restored["commitment_sha256"],result["commitment_sha256"])
        self.assertFalse(restored["chain_admission_verified"])
        self.assertEqual((dest/"work/opening.json").read_bytes(),original)
        self.assertEqual((dest/"work/work.json").read_bytes(),original_work)
        self.assertTrue((dest/"state/RECOVERY_VERIFIED.json").is_file())
        self.assertTrue((dest/"state/lessons/lessons.sqlite").is_file())
        with self.assertRaises(FileExistsError):replica.verify(target,pin,cycle_pin,self.keys[1],dest)
        # Corrupt each encrypted file independently; no new restore allowed.
        for name in ("metadata.age","backup.age"):
            file=target/name;raw=file.read_bytes();file.write_bytes(raw+b"x")
            with self.assertRaises(ValueError):
                replica.verify(target,pin,cycle_pin,self.keys[1],self.root/"rejected-restore")
            self.assertFalse((self.root/"rejected-restore").exists())
            file.write_bytes(raw)


    def test_two_step_admission_replays_replicas_and_rejects_stale_review(self):
        completed=self.run_cycle()
        source=self.output/"100"
        target=self.root/"replica"
        proof=replica.create(source,target,completed["cycle_sha256"],*self.keys,allow_same_device=True)
        now=datetime(2026,1,1,12,0,tzinfo=timezone.utc)
        signed_time=(now-timedelta(seconds=10)).isoformat()
        e={"entries":[{"commit":{"signed_header":{"header":{"time":signed_time}}}}]}
        evidence=[e,e]
        linked=dict(report(115),anchor="b"*64,anchor_height=102)
        kwargs=dict(source=source,replica_dir=target,expected_cycle=completed["cycle_sha256"],
                    expected_replica=proof["replica_sha256"],primary=self.keys[0],recovery=self.keys[1],
                    network="study",authority="inpi1fixture",anchor="b"*64,anchor_height=102,
                    last_height=115,trusting_seconds=86400,allow_same_device_test=True)
        original=(source/"outbox/100/opening.json").read_bytes()
        with patch.object(admission,"utc_now",return_value=now),patch.object(g.cycle,"verify_pair",return_value=linked):
            with self.assertRaises(ValueError):
                admission.review(evidence,**dict(kwargs,allow_same_device_test=False))
            with self.assertRaises(ValueError):
                admission.review(evidence,**dict(kwargs,recovery=self.keys[0]))
            with self.assertRaises(ValueError):
                admission.review(evidence,**dict(kwargs,last_height=189))
            with self.assertRaises(ValueError):
                admission.review(evidence,**dict(kwargs,anchor="0"*64))
            first=admission.review(evidence,**kwargs)
            self.assertNotIn("unsigned_message",first)
            self.assertFalse(first["execution_authorized"])
            self.assertEqual(first["remaining_blocks_at_observation"],85)
            self.assertTrue(first["same_device_fixture_mode"])
            with self.assertRaises(ValueError):
                admission.review(evidence,expected_review="0"*64,**kwargs)
            final=admission.review(evidence,expected_review=first["review_sha256"],**kwargs)
            self.assertEqual(final["review_sha256"],first["review_sha256"])
            self.assertEqual(final["unsigned_message"],g.cycle.load_work(source/"outbox/100",completed["work_sha256"])["message"])
            self.assertFalse(final["signed"]);self.assertFalse(final["broadcast"])
            self.assertEqual((source/"outbox/100/opening.json").read_bytes(),original)
            # Changing the commitment at the target is no longer pending.
            conflict=dict(linked,record={"WindowEnd":100,"RecordSHA256":"d"*64,
                        "CommitmentSHA256":"e"*64,"PreviousRecordSHA256":""})
            with patch.object(g.cycle,"verify_pair",return_value=conflict):
                with self.assertRaises(ValueError):admission.review(evidence,**kwargs)
            # Fresh replay must reject corruption even with a retained review.
            path=target/"metadata.age";raw=path.read_bytes();path.write_bytes(raw+b"x")
            with self.assertRaises(ValueError):
                admission.review(evidence,expected_review=first["review_sha256"],**kwargs)
            path.write_bytes(raw)
        with patch.object(admission,"utc_now",return_value=now+timedelta(seconds=181)):
            with self.assertRaises(ValueError):
                admission.review(evidence,expected_review=first["review_sha256"],**kwargs)


    def test_scoped_review_preserves_original_work_and_binds_operator(self):
        from copy import deepcopy
        from knowledge_scoped_admission import address_hex, SCHEMA
        principal="inpi1qyqszqgpqyqszqgpqyqszqgpqyqszqgpl478c4"
        operator="inpi1qgpqyqszqgpqyqszqgpqyqszqgpqyqszw3cznr"
        other="inpi1qvpsxqcrqvpsxqcrqvpsxqcrqvpsxqcr0perez"
        self.assertEqual(address_hex(principal),"01"*20)
        self.assertEqual(address_hex(operator),"02"*20)
        with self.assertRaises(ValueError):address_hex(operator[:-1]+"q")
        initial=dict(report(),authority=principal)
        completed=g.run(initial,"",g.cycle.plan(initial,"")["plan_sha256"],
                        root=self.output,config=self.config,expected_config=self.config_pin,
                        primary=self.keys[0],recovery=self.keys[1])
        source=self.output/"100";target=self.root/"replica"
        replica_pin=replica.create(source,target,completed["cycle_sha256"],*self.keys,allow_same_device=True)["replica_sha256"]
        now=datetime(2026,1,1,12,0,tzinfo=timezone.utc)
        signed_time=(now-timedelta(seconds=10)).isoformat()
        evidence=[{"entries":[{"commit":{"signed_header":{"header":{"time":signed_time}}}}]}]*2
        policy_evidence=[dict(e,head={},current={},previous={}) for e in evidence]
        linked=dict(report(115),authority=principal,anchor="b"*64,anchor_height=102)
        policy=dict(linked,principal_hex=address_hex(principal),
                    policy_head_verified_relative_to_anchor=True,latest_policy_transition_verified=True,
                    policy_namespace_empty_verified_relative_to_anchor=False,execution_authorized=False,
                    record={"SHA256":"d"*64,"State":{"Identity":{"ChainID":"study",
                        "GenesisRoot":linked["expected_genesis_root"],"Principal":address_hex(principal)},
                        "Revision":2,"ChangedAt":110,"Paused":False,
                        "Grant":{"Operator":address_hex(operator),"Scope":2,"Window":100,
                                 "FromHeight":111,"ThroughHeight":188}}})
        kwargs=dict(source=source,replica_dir=target,expected_cycle=completed["cycle_sha256"],
                    expected_replica=replica_pin,primary=self.keys[0],recovery=self.keys[1],network="study",
                    authority=principal,anchor="b"*64,anchor_height=102,last_height=115,trusting_seconds=86400,
                    allow_same_device_test=True,policy_evidence=policy_evidence,operator=operator)
        work=source/"outbox/100/work.json";opening=source/"outbox/100/opening.json"
        original=(work.read_bytes(),opening.read_bytes())
        with patch.object(admission,"utc_now",return_value=now),patch.object(g.cycle,"verify_pair",return_value=linked),patch.object(admission.scoped,"verify",return_value=policy) as verify:
            first=admission.review(evidence,**kwargs)
            self.assertEqual(first["schema"],SCHEMA)
            self.assertNotIn("unsigned_message",first)
            self.assertEqual(first["policy_revision"],"2")
            self.assertEqual(first["policy_remaining_blocks_at_observation"],73)
            self.assertFalse(first["execution_authorized"])
            final=admission.review(evidence,expected_review=first["review_sha256"],**kwargs)
            self.assertEqual(final["unsigned_message"],{
                "@type":"/inpinity.ai.v1.MsgSubmitScopedPrivateGenome","signer":operator,
                "expected_revision":"2","window_end":"100","expected_previous_record_sha256":"",
                "commitment_sha256":completed["commitment_sha256"]})
            self.assertEqual(verify.call_count,2)
            for changed in (dict(kwargs,operator=other),dict(kwargs,operator=None),
                            dict(kwargs,policy_evidence=None),dict(kwargs,operator=principal)):
                with self.assertRaises(ValueError):admission.review(evidence,**changed)
            # Even with a valid previous approval, a different revision or
            # policy evidence cannot silently release another message.
            altered=deepcopy(policy);altered["record"]["State"]["Revision"]=3
            with patch.object(admission.scoped,"verify",return_value=altered):
                with self.assertRaises(ValueError):admission.review(evidence,expected_review=first["review_sha256"],**kwargs)
            for field,value in (("Scope",1),("Window",200),("ThroughHeight",126),("FromHeight",117)):
                altered=deepcopy(policy);altered["record"]["State"]["Grant"][field]=value
                with patch.object(admission.scoped,"verify",return_value=altered):
                    with self.assertRaises(ValueError):admission.review(evidence,**kwargs)
            altered=deepcopy(policy);altered["record"]["State"]["Paused"]=True
            with patch.object(admission.scoped,"verify",return_value=altered):
                with self.assertRaises(ValueError):admission.review(evidence,**kwargs)
            with patch.object(admission.scoped,"verify",return_value=dict(policy,app_hash="f"*64)):
                with self.assertRaises(ValueError):admission.review(evidence,**kwargs)
            with self.assertRaises(ValueError):admission.review(evidence,expected_review=first["review_sha256"],
                    **dict(kwargs,operator=None,policy_evidence=None))
            self.assertEqual((work.read_bytes(),opening.read_bytes()),original)


if __name__=="__main__":unittest.main()
