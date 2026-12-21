import tempfile
from pathlib import Path
from copy import deepcopy
import sqlite3
import unittest
from unittest.mock import patch
import range_registry as r
import genesis_trust as t
from test_production_readiness import fixture

class PersistentP0Test(unittest.TestCase):
    def test_range_registry_replay_and_damage(self):
        with tempfile.TemporaryDirectory() as tmp:
            p=Path(tmp)/"ranges.sqlite";initial=r.create(p)
            a=r.fixture_segment(r.audit(p,initial)["cursor"],1001)
            first=r.append(p,initial,*a)
            with self.assertRaises(ValueError):r.append(p,initial,*a)
            b=r.fixture_segment(r.audit(p,first)["cursor"],1002)
            bad=deepcopy(b);bad[3][0]["pi_sha256"]="0"*64
            with self.assertRaises(ValueError):r.append(p,first,*bad)
            self.assertEqual(r.audit(p,first)["cursor"]["segments"],1)
            second=r.append(p,first,*b)
            self.assertEqual(r.audit(p,second)["cursor"]["last"],1004004)
            self.assertEqual(r.score(p,second,1000002)["score"],195)
            self.assertIsNone(r.score(p,second,1004005)["score"])
            with self.assertRaises(FileExistsError):r.create(p)
            with sqlite3.connect(p) as db:db.execute("UPDATE segments SET pi=? WHERE id=2",(b"0"*2003,))
            with self.assertRaises(ValueError):r.audit(p,second)
    def test_trust_bind_and_reject(self):
        compiled=fixture();compiled["revision"]="a"*40;compiled["modified"]=False
        c={"checkpoint":{"network":t.NETWORK,"root":t.ROOT,"height":16000,"block":"1"*64,"app_hash":"2"*64},
           "genesis_root":t.ROOT,"fingerprint":"f"*64,"validator_set_hash":"3"*64,
           "following_validator_set_hash":"4"*64,"following_block":"5"*64,"signed_power":100,"total_power":100,
           "archive":{"sha256":"6"*64}}
        cp={"body":c,"checkpoint_sha256":t.cp.pin(c)};pin=cp["checkpoint_sha256"]
        target={"network":t.NETWORK,"genesis_root":t.ROOT,"fingerprint":"f"*64,"height":16000,"checkpoint_sha256":pin}
        b={"schema":t.master.SCHEMA,"network":t.NETWORK,"genesis_root":t.ROOT,"revision":compiled["revision"],
           "compiled_profile_sha256":t.digest(compiled),"source_inventory":{"compiled_revision_matches_clean_checkout":True},
           "local_evidence":{"checkpoint":target,"journal":{"profile":dict(target)}},
           "release_gates":{k:{"status":"BLOCKED"} for k in t.master.BLOCKERS},
           **dict.fromkeys(("production_authorized","public_testnet_authorized","native_upgrade_authorized","consensus_changed","state_written"),False)}
        report={"body":b,"report_sha256":t.digest(b)}
        mp=report["report_sha256"]
        out=t.bind(cp,report,mp,compiled,pin,"3"*64)
        self.assertTrue(out["body"]["optional_validator_pin_checked"])
        self.assertFalse(out["body"]["independent_chain_trust"])
        self.assertEqual(t.verify(out,out["certificate_sha256"]),out["body"])
        with self.assertRaises(ValueError):t.bind(cp,report,mp,compiled,pin,"0"*64)
        with self.assertRaises(ValueError):t.bind(cp,report,mp,dict(compiled,modified=True),pin)
        with self.assertRaises(ValueError):t.verify(out,"0"*64)
        cp["body"]["signed_power"]=66
        with self.assertRaises(ValueError):t.bind(cp,report,mp,compiled,pin)
