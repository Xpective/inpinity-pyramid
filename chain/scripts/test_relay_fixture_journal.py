import base64
import json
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
