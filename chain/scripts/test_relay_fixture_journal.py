import base64
import json
import subprocess
import sys
from pathlib import Path
import tempfile
import unittest

import relay_journal as j
import relay_ci_import as m
import relay_fixture_journal as f
from test_relay_ci_import import fixture,h

class FixtureJournalTest(unittest.TestCase):
    def test_prepare_check_observe_and_restore(self):
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp);db=root/"live.sqlite";report=root/"report.json"
            doc=fixture()
            report.write_text(j.canonical(doc))
            pin=m.hash_bytes(report.read_bytes())
            p,receipts,artifacts=m.read_report(report,pin)
            head=f.run(db,{"operation":"init","expected":"","profile":p})["head"]
            for receipt,artifact in zip(receipts,artifacts):
                row=m.decode_observation(p,receipt,artifact)
                if row["action"]!="send":
                    action="prepare_"+row["action"].split("_")[0]
                    prep={"operation":"prepare","expected":head,"packet":row["packet"],
                          "action":action,"tx_sha256":row["evidence"]["tx_sha256"]}
                    head=f.run(db,prep)["head"]
                    check={**prep,"operation":"check","expected":head}
                    self.assertTrue(f.run(db,check)["intent_verified"])
                    with self.assertRaises(ValueError):
                        f.run(db,{**check,"tx_sha256":h("wrong")})
                    with self.assertRaises(ValueError):
                        f.run(db,{**prep,"expected":head,"tx_sha256":h("conflict")})
                head=f.run(db,{"operation":"observe","expected":head,"receipt":receipt,"artifact":artifact})["head"]
            result=f.run(db,{"operation":"finish","expected":head})
            self.assertEqual(result["records"],31)
            imported=m.import_report(report,pin,root/"observed.sqlite")
            archive=root/"observed.json"
            j.export_archive(root/"observed.sqlite",imported["head"],archive)
            doc["handshake"]["Transfers"]["PreparedJournal"]=result
            report.write_text(j.canonical(doc))
            verified=f.verify(report,archive,root/"restored.sqlite")
            self.assertTrue(verified["intent_binding_verified"])
            self.assertEqual(j.status(db,head),j.status(root/"restored.sqlite",head))
            bad=dict(result)
            bad["archive_sha256"]=h("wrong")
            doc["handshake"]["Transfers"]["PreparedJournal"]=bad
            report.write_text(j.canonical(doc))
            with self.assertRaises(ValueError):
                f.verify(report,archive,root/"bad.sqlite")
            self.assertFalse((root/"bad.sqlite").exists())

    def test_abrupt_exit_after_prepare_before_pin_return(self):
        # The writer really exits without returning its new pin.
        # This is an offline journal-writer crash, not a network crash.
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp);db=root/"journal.sqlite";report=root/"report.json"
            report.write_text(j.canonical(fixture()))
            p,r,a=m.read_report(report,m.hash_bytes(report.read_bytes()))
            head=f.run(db,{"operation":"init","expected":"","profile":p})["head"]
            head=f.run(db,{"operation":"observe","expected":head,"receipt":r[0],"artifact":a[0]})["head"]
            row=m.decode_observation(p,r[1],a[1])
            prep={"operation":"prepare","expected":head,"packet":row["packet"],
                  "action":"prepare_receive","tx_sha256":row["evidence"]["tx_sha256"]}
            scripts=Path(f.__file__).resolve().parent
            worker=("import json,os,sys; from pathlib import Path; "
                    "import relay_fixture_journal as f; "
                    "f.run(Path(sys.argv[1]),json.load(sys.stdin)); os._exit(73)")
            exited=subprocess.run([sys.executable,"-B","-c",worker,str(db)],
                                  input=j.canonical(prep),text=True,cwd=scripts,
                                  capture_output=True,timeout=15)
            self.assertEqual(exited.returncode,73,exited.stderr)
            self.assertEqual(exited.stdout,"")
            with self.assertRaisesRegex(ValueError,"pin mismatch"):
                j.status(db,head)
            recovery=j.recover(db,head)
            expected_row={"packet":prep["packet"],"action":prep["action"],
                          "evidence":{"tx_sha256":prep["tx_sha256"]}}
            expected_head=j.digest({"previous":head,"row":expected_row})
            self.assertEqual(recovery["candidate_head"],expected_head)
            self.assertEqual(recovery["unreviewed_records"],1)
            self.assertEqual(recovery["extension"][0]["row"],expected_row)
            self.assertTrue(recovery["manual_review_required"])
            self.assertFalse(recovery["automatic_adoption"] or recovery["broadcast_enabled"])
            # Fixture controller knows the one exact expected row; review
            # that candidate explicitly, never adopt an arbitrary suffix.
            check={**prep,"operation":"check","expected":expected_head}
            restarted=subprocess.run([sys.executable,"-B",str(scripts/"relay_fixture_journal.py"),
                                      "--database",str(db)],input=j.canonical(check),
                                     text=True,cwd=scripts,capture_output=True,timeout=15)
            self.assertEqual(restarted.returncode,0,restarted.stderr)
            self.assertTrue(json.loads(restarted.stdout)["intent_verified"])
            self.assertFalse(json.loads(restarted.stdout)["broadcast_enabled"])
            with self.assertRaises(ValueError):
                f.run(db,{**prep,"expected":expected_head,"tx_sha256":h("replacement")})
            settled=f.run(db,{"operation":"observe","expected":expected_head,"receipt":r[1],"artifact":a[1]})
            state=j.status(db,settled["head"])
            self.assertEqual(state["records"],3)
            self.assertIsNone(state["packets"][0]["intent"])
            self.assertFalse(state["broadcast_enabled"] or state["evidence_authenticated"])

    def test_unprepared_observation_rejected(self):
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp);db=root/"journal.sqlite";report=root/"report.json"
            report.write_text(j.canonical(fixture()))
            p,r,a=m.read_report(report,m.hash_bytes(report.read_bytes()))
            head=f.run(db,{"operation":"init","expected":"","profile":p})["head"]
            head=f.run(db,{"operation":"observe","expected":head,"receipt":r[0],"artifact":a[0]})["head"]
            with self.assertRaisesRegex(ValueError,"prepared intent"):
                f.run(db,{"operation":"observe","expected":head,"receipt":r[1],"artifact":a[1]})
            self.assertEqual(j.status(db,head)["records"],1)

if __name__=="__main__":
    unittest.main()
