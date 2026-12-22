import base64
import hashlib
import json
from pathlib import Path
import tempfile
import unittest
from copy import deepcopy
from test_native_migration_modules import ModuleProjectionTest
import native_migration_draft as m
import production_upgrade_review as u

class NativeDraftTest(unittest.TestCase):
    def source(self):
        doc=ModuleProjectionTest().fixture()
        doc["app_state"]["pyramid"]={"genesis_slot_root":base64.b64encode(bytes.fromhex(m.ROOT)).decode()}
        return doc
    def test_copy_and_power(self):
        doc=self.source();before=deepcopy(doc)
        candidate,out=m.draft(doc,10**12);b=out["body"]
        self.assertEqual(doc,before)
        self.assertTrue(b["power_preserved"])
        self.assertTrue(all(v["matches"] for v in b["staking_pools"].values()))
        self.assertEqual(b["target_supply"],str(100000005*10**12))
        self.assertEqual(candidate["app_state"]["staking"]["delegations"] if "delegations" in candidate["app_state"]["staking"] else [],[])
        self.assertFalse(b["sdk_import_verified"])
        self.assertFalse(m.draft(doc,10**18)[1]["body"]["power_preserved"])
        doc["app_state"]["gov"]["opaque"]="stake"
        self.assertTrue(m.draft(doc,10**12)[1]["body"]["remaining_stake_paths"])
    def test_collision(self):
        doc=self.source()
        doc["app_state"]["bank"]["balances"][0]["coins"].append({"denom":"uinpi","amount":"1"})
        doc["app_state"]["bank"]["supply"].append({"denom":"uinpi","amount":"1"})
        with self.assertRaises(ValueError):m.draft(doc,10**12)
    def test_upgrade_pins(self):
        doc=self.source();pin=m.digest(doc)
        _,draft=m.draft(doc,10**12);dp=draft["report_sha256"]
        b={"schema":u.master.SCHEMA,"genesis_root":m.ROOT,"network":"test","revision":"a"*40,
           "state_review":{"state_sha256":pin},"release_gates":{k:{"status":"BLOCKED"} for k in u.master.BLOCKERS},
           **dict.fromkeys(("production_authorized","public_testnet_authorized","native_upgrade_authorized","consensus_changed","state_written"),False)}
        master={"body":b,"report_sha256":m.digest(b)}
        spec=json.dumps({"schema":"inpinity.upgrade-spec.study.v1","network":"test","genesis_root":m.ROOT,
                         "source_state_sha256":pin,"migration_report_sha256":dp,"target_revision":"b"*40}).encode()
        with tempfile.TemporaryDirectory() as folder:
            binary=Path(folder)/"fixture";binary.write_bytes(b"not an executable")
            package={"schema":u.manifest.SCHEMA,"network":"test","genesis_root":m.ROOT,"name":"native-candidate",
                     "height":100,"source_revision":"a"*40,"target_revision":"b"*40,
                     "binary_sha256":hashlib.sha256(binary.read_bytes()).hexdigest(),"binary_bytes":binary.stat().st_size,
                     "migration_spec_sha256":hashlib.sha256(spec).hexdigest()}
            args=dict(source=doc,source_pin=pin,migration_report=draft,migration_pin=dp,
                      master_report=master,master_pin=master["report_sha256"],package=package,package_pin=m.digest(package),
                      binary=binary,spec=spec,current_height=90)
            self.assertFalse(u.review(**args)["body"]["production_authorized"])
            with self.assertRaises(ValueError):u.review(**dict(args,current_height=100))
            with self.assertRaises(ValueError):u.review(**dict(args,source_pin="0"*64))
            binary.write_bytes(b"changed")
            with self.assertRaises(ValueError):u.review(**args)
