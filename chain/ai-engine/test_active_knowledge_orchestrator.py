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
        result=self.run_cycle()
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


if __name__=="__main__":unittest.main()
