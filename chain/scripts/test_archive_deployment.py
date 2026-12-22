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
        from block_evidence import digest
        rewards=a.review_bounties(report,digest(report),3,2)
        self.assertFalse(rewards["payment_authorized"])
        self.assertEqual(sum(int(v["candidate_units"]) for v in rewards["awards"])+int(rewards["remaining"]),3)
        with self.assertRaises(ValueError):a.review_bounties(report,"0"*64,3,2)
        self.assertEqual(report["manifest_raw_cid_candidate"],a.raw_cid(pin))
        self.assertFalse(report["ipfs_pinned"])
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
        from unittest.mock import patch
        with psycopg.connect(autocommit=True) as conn:
            # Inject a readback failure after rows were inserted: schema creation
            # and all data must roll back, then a fresh import must succeed.
            with patch.object(p,"read_postgres",side_effect=ValueError("fixture failure")):
                with self.assertRaises(ValueError):p.import_postgres(conn,doc,pin)
            self.assertEqual(p.import_postgres(conn,doc,pin)["head"],pin)
            with self.assertRaises(psycopg.errors.DuplicateSchema):p.import_postgres(conn,doc,pin)
            with conn.cursor() as cur:
                self.assertEqual(p.read_postgres(cur,pin),doc)
                with self.assertRaises(ValueError):p.read_postgres(cur,"0"*64)

    def test_checkpoint_inventory_identity(self):
        from unittest.mock import patch
        from block_evidence import ROOT
        fixture={"network":"test","fingerprint":"a"*64,"genesis_root":ROOT,"height":16000}
        with patch("guardian_attestation.verified_target",return_value=fixture):
            targets=s.verify_targets([("unused","b"*64)],"test","a"*64)
            self.assertEqual(s.report(18091,[],[],targets)["body"]["checkpoints"]["missing_count"],17)
            with self.assertRaises(ValueError):s.verify_targets([("unused","b"*64)],"other","a"*64)


    def test_module_manifest_atomic_recovery(self):
        import sdk_recovery_manifest as m
        f=test_recovery_witness.RecoveryTest();f.setUp();self.addCleanup(f.doCleanups)
        doc=json.loads(f.export(random.Random(9).randbytes(700000).hex()))
        doc["app_state"]["bank"]={"balances":[]}
        raw=w.encode(doc)
        trusted=w.archive(raw,f.a);shutil.copytree(f.a,f.b)
        body=m.build(raw,trusted,"old",104,["bank","pyramid"])
        pin=m.pin(body)
        self.assertEqual(m.verify(raw,body,pin),body)
        self.assertEqual(m.build(raw,trusted,"old",104,["pyramid","bank"]),body)
        for network,height,modules in (("other",104,["bank","pyramid"]),
                                      ("old",105,["bank","pyramid"]),("old",104,["pyramid"])):
            with self.assertRaises(ValueError):m.build(raw,trusted,network,height,modules)
        (f.a/"manifest.json").unlink()
        (f.a/"0000.part").unlink()
        (f.b/"0001.part").unlink()
        destination=f.a.parent/"verified.json"
        changed=deepcopy(body);changed["modules"][0]["sha256"]="0"*64
        with self.assertRaises(ValueError):m.recover([f.a,f.b],changed,m.pin(changed),destination)
        self.assertFalse(destination.exists())
        report=m.recover([f.a,f.b],body,pin,destination)
        self.assertEqual(destination.read_bytes(),raw)
        self.assertEqual(report["fragments"]["pinned_manifest_replica_indices"],[1])
        self.assertEqual(report["fragments"]["selected_replica_indices"][:2],[1,0])
        self.assertFalse(report["app_hash_recovered"])
        with self.assertRaises(ValueError):m.recover([f.a,f.b],body,pin,destination)
        destination.unlink()
        (f.b/"manifest.json").unlink()
        with self.assertRaises(ValueError):m.recover([f.a,f.b],body,pin,destination)
        self.assertFalse(destination.exists())
