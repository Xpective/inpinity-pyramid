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


    def test_public_testnet_readiness(self):
        import testnet_readiness as r
        from block_evidence import ROOT,digest
        with tempfile.TemporaryDirectory() as tmp:
            directory=Path(tmp)
            a,b,g=[directory/name for name in ("build-a","build-b","genesis.json")]
            a.write_bytes(b"synthetic executable bytes");b.write_bytes(a.read_bytes())
            network="inpinity-testnet-review-1";revision="a"*40
            def bank(denom):
                coins=[{"denom":denom,"amount":"17"}]
                return {"balances":[{"address":"fixture","coins":coins}],"supply":coins}
            g.write_text(json.dumps({"chain_id":network,"app_state":{"bank":bank("stake"),"staking":{"params":{"bond_denom":"stake"}},
                                  "mint":{"params":{"mint_denom":"stake"}}}}))
            import hashlib
            sha=lambda p:hashlib.sha256(p.read_bytes()).hexdigest()
            body={"schema":"inpinity.release-check.v1","identity":{"chain_id":network,"genesis_slot_root":ROOT},
                  "source":{"checkout":revision},"compiled":{"schema":"inpinity.compiled.v1","block":11,
                  "vcs.revision":revision,"vcs.modified":"false","modules":{"pyramid":1}},
                  "bank":{"owners":1,"declared":True,"supply":{"stake":"17"}},
                  "denom":"stake","genesis_sha256":sha(g),"genesis_bytes":g.stat().st_size,
                  "binary_sha256":sha(a),"binary_bytes":a.stat().st_size}
            pin=digest(body);reports=[{"release":body,"fingerprint":pin}]*2
            release=r.release_pair(reports,pin,[a,b],g,network,revision)
            self.assertTrue(release["byte_identical_build_outputs"])
            self.assertFalse(release["regular_native_profile_observed"])
            self.assertFalse(release["native_module_and_denom_reported"])
            native=json.loads(g.read_text())
            original=g.read_bytes()
            missing=deepcopy(native)
            del missing["app_state"]["bank"]
            g.write_text(json.dumps(missing))
            invalid=dict(body,genesis_sha256=sha(g),genesis_bytes=g.stat().st_size)
            with self.assertRaisesRegex(ValueError,"missing bank"):
                r.release_pair([{"release":invalid,"fingerprint":digest(invalid)}]*2,digest(invalid),[a,b],g,network,revision)
            native["app_state"]["bank"]=bank("uinpi")
            native["app_state"]["staking"]["params"]["bond_denom"]="uinpi"
            native["app_state"]["mint"]["params"]["mint_denom"]="uinpi"
            g.write_text(json.dumps(native))
            candidate=deepcopy(body)
            candidate["denom"]="uinpi"
            candidate["bank"]["supply"]={"uinpi":"17"}
            candidate["compiled"]["modules"]["inpinity_monetary"]=1
            candidate["genesis_sha256"]=sha(g);candidate["genesis_bytes"]=g.stat().st_size
            native_pin=digest(candidate)
            native_result=r.release_pair([{"release":candidate,"fingerprint":native_pin}]*2,native_pin,[a,b],g,network,revision)
            self.assertTrue(native_result["native_module_and_denom_reported"])
            self.assertFalse(native_result["regular_native_profile_observed"])
            self.assertFalse(native_result["native_policy_authorized"])
            g.write_bytes(original)
            self.assertEqual(release,r.release_pair(reports,pin,[a,b],g,network,revision))
            with self.assertRaises(ValueError):r.release_pair(reports,pin,[a,a],g,network,revision)
            b.write_bytes(b"changed")
            with self.assertRaises(ValueError):r.release_pair(reports,pin,[a,b],g,network,revision)
            b.write_bytes(a.read_bytes())
            with self.assertRaises(ValueError):r.release_pair(reports,pin,[a,b],g,"inpinity-pyramid-1",revision)
        cfg={"rpc":{"laddr":"tcp://127.0.0.1:26657","unsafe":False,"pprof_laddr":""},
             "p2p":{"allow_duplicate_ip":False,"pex":False,"persistent_peers":"sentry@private:26656"},
             "instrumentation":{"prometheus":False},"tx_index":{"indexer":"kv"}}
        app={"api":{"address":"tcp://127.0.0.1:1317","swagger":False,"enabled-unsafe-cors":False,"enable":False},
             "grpc":{"address":"127.0.0.1:9090","enable":False},"pruning":"nothing"}
        profiles=[r.audit_configs(cfg,app,role,release) for role in r.ROLES]
        for key,value in (("laddr","tcp://0.0.0.0:26657"),("unsafe",True),("pprof_laddr","localhost:6060")):
            bad=deepcopy(cfg);bad["rpc"][key]=value
            with self.assertRaises(ValueError):r.audit_configs(bad,app,"rpc",release)
        bad=deepcopy(app);bad["api"]["enable"]=True
        with self.assertRaises(ValueError):r.audit_configs(cfg,bad,"validator",release)
        master=(Path(__file__).resolve().parents[2]/"docs/CRITICAL_PRODUCTION_MASTERPLAN_V1.md").read_text()
        ci=[{"name":"go-ci","head_sha":revision,"id":1,"status":"completed","conclusion":"success"}]
        result=r.build(release,profiles,master,ci)
        self.assertEqual(len(result["body"]["fundament_gates"]),24)
        self.assertEqual(len(result["body"]["harmonized_gates"]),70)
        self.assertFalse(result["body"]["mainnet_ready"])
        self.assertEqual(result["body"]["formal_acceptance_verified"],0)
        self.assertEqual(result,r.build(release,profiles[::-1],master,ci))
        with self.assertRaises(ValueError):r.build(release,profiles,master,[dict(ci[0],head_sha="b"*40)])
        with self.assertRaises(ValueError):r.build(release,profiles,master+"\n- [x] **F1.1 — duplicate**",ci)
        with self.assertRaises(ValueError):r.build(release,profiles[:-1],master,ci)
