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


if __name__=="__main__":unittest.main()
