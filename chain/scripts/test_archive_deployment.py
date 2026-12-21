import json
import random
import shutil
import tempfile
import unittest
from pathlib import Path
from copy import deepcopy
import os
import event_index as e
import event_portable as p
import archive_network as a
import recovery_witness as w
import recovery_scheduler as s
import deployment_profile as d
import test_event_index
import test_recovery_witness

class ArchiveDeploymentTest(unittest.TestCase):
    def test_portable(self):
        f=test_event_index.IndexTest();f.setUp();self.addCleanup(f.doCleanups)
        pin=e.append(f.path,f.p,[f.fixture(2),f.fixture(3)])["head"]
        doc=p.export_sqlite(f.path,pin)
        self.assertEqual(p.validate(doc,pin)["blocks"],2)
        bad=deepcopy(doc);bad["rows"][0][1]="{}"
        with self.assertRaises((ValueError,KeyError)):p.validate(bad,pin)
        with self.assertRaises(ValueError):p.export_sqlite(f.path,"0"*64)

    def test_fragment_reconstruction(self):
        f=test_recovery_witness.RecoveryTest();f.setUp();self.addCleanup(f.doCleanups)
        raw=f.export(random.Random(7).randbytes(700000).hex())
        pin=w.archive(raw,f.a);shutil.copytree(f.a,f.b)
        (f.a/"0000.part").unlink();(f.b/"0001.part").unlink()
        restored,report=a.reconstruct([f.a,f.b],pin)
        self.assertEqual(restored,raw);self.assertEqual(report["selected_replica_indices"][:2],[1,0])
        self.assertFalse(report["app_hash_recovered"])
        self.assertFalse((f.a/"0000.part").exists());self.assertFalse((f.b/"0001.part").exists())
        self.assertFalse(a.review_bounties(report,3,2)["payment_authorized"])
        (f.a/"0001.part").unlink()
        with self.assertRaises(ValueError):a.reconstruct([f.a,f.b],pin)

    def test_schedule(self):
        r=s.report(18091,[16000],[])["body"]
        self.assertEqual(r["checkpoints"]["missing_count"],17)
        self.assertEqual(r["restore_drills"]["missing_count"],1)
        self.assertEqual(s.missing(1001,1000,[])["latest_eligible"],0)
        self.assertEqual(s.missing(1002,1000,[])["latest_eligible"],1000)
        with self.assertRaises(ValueError):s.missing(18091,1000,[16000,16000])
        self.assertLessEqual(len(s.missing(2**63-1,1000,[])["missing_ranges"]),1)

    def test_profile(self):
        r=d.profile()
        self.assertEqual(r["go"],"1.26.11")
        self.assertEqual(r["dependencies"]["github.com/cosmos/cosmos-sdk"],"v0.55.2")
        self.assertFalse(r["deployment_authorized"])
        self.assertFalse(r["roles"]["rpc"]["validator_key_required"])
        with self.assertRaises(ValueError):d.check_image("golang:latest")

    @unittest.skipUnless(os.environ.get("INPINITY_POSTGRES_FIXTURE")=="1","requires disposable PostgreSQL CI service")
    def test_postgres_roundtrip(self):
        import psycopg
        f=test_event_index.IndexTest();f.setUp();self.addCleanup(f.doCleanups)
        pin=e.append(f.path,f.p,[f.fixture(2),f.fixture(3)])["head"]
        doc=p.export_sqlite(f.path,pin)
        with psycopg.connect(autocommit=True) as conn:
            self.assertEqual(p.import_postgres(conn,doc,pin)["head"],pin)
            with self.assertRaises(psycopg.errors.DuplicateSchema):p.import_postgres(conn,doc,pin)
            with conn.cursor() as cur:
                self.assertEqual(p.read_postgres(cur,pin),doc)
                with self.assertRaises(ValueError):p.read_postgres(cur,"0"*64)
