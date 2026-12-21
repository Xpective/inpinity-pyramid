import json
import subprocess
import tempfile
from pathlib import Path
import unittest
from copy import deepcopy
import secret_guard as s
import legacy_migration_lab as m
import infrastructure_plan as i

class OperationsTest(unittest.TestCase):
    def test_staged_only(self):
        with tempfile.TemporaryDirectory() as tmp:
            d=Path(tmp)
            def git(*args):
                return subprocess.check_output(["git","-C",tmp,*args],stderr=subprocess.DEVNULL).decode().strip()
            git("init");git("config","user.name","fixture");git("config","user.email","fixture@example.invalid")
            (d/"readme").write_text("ordinary");git("add",".");git("commit","-m","base")
            base=git("rev-parse","HEAD")
            token="gh"+"p_"+"x"*36
            (d/"readme").write_text(token)
            self.assertEqual(s.report(d,baseline=base,staged=True)["new_findings"],0)
            git("add","readme");(d/"readme").write_text("safe unstaged")
            out=s.report(d,baseline=base,staged=True)
            self.assertEqual(out["new_findings"],1);self.assertNotIn(token,json.dumps(out))
            self.assertTrue(out["staged_index_scanned"])
            self.assertEqual(s.report(d,baseline=base)["new_findings"],0)
    def test_legacy_replay(self):
        reg={"schema":"inpinity.legacy-migration.study.v1","genesis_root":m.ROOT,"assets":[{"id":"a","source_network":"x","source_asset":"y","reserve_units":10,"evidence":"a"*64}]}
        c={"asset":"a","source_tx":"b"*64,"source_index":0,"destination":"owner","units":7,"evidence":"c"*64}
        pin=m.digest(reg)
        self.assertEqual(m.replay(reg,pin,[c])["remaining"],{"a":"3"})
        for claims in ([c,c],[dict(c,units=11)],[c,dict(c,source_index=1,units=4)]):
            with self.assertRaises(ValueError):m.replay(reg,pin,claims)
        self.assertFalse(m.demo()["assets_transferred"])
        with self.assertRaises(ValueError):m.replay(reg,"0"*64,[c])
    def test_capacity(self):
        r=i.project(4,10)
        self.assertEqual(int(r["blocks"]),21024000)
        self.assertEqual(int(r["transactions"]),1261440000)
        self.assertEqual(int(r["replicated_archive_bytes"]),3*(int(r["raw_archive_bytes"])+int(r["derived_index_bytes"])))
        self.assertEqual(i.project(250,0)["occupied_groups_per_block"],0)
        self.assertEqual(i.project(20,10)["hot_retention_bytes"],r["hot_retention_bytes"])
        self.assertFalse(i.build()["body"]["state_size_included"])
        with self.assertRaises(ValueError):i.project(4,-1)

    def test_gate_rejects_skipped_objects(self):
        from unittest.mock import patch
        import contextlib
        import io
        with patch.object(s,"report",return_value={"new_findings":0,"skipped":{"oversized_blob":1}}),patch("sys.argv",["secret_guard.py","--baseline","a"*40,"--fail-new"]),contextlib.redirect_stdout(io.StringIO()):
            self.assertEqual(s.main(),1)
