from copy import deepcopy
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import knowledge_evidence_vault as v
import knowledge_observation_store as j
from knowledge import continuity as c, continuity_pages as pages, celestial_lab


class VaultTests(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root=Path(tmp.name)
        self.policy=j.policy("study","a"*64,"actor",101,"b"*64,86400)
        self.policy_pin=j.check_policy(self.policy)
        raw=celestial_lab.CATALOG.read_bytes()
        content=c.build_content(raw,celestial_lab.catalogue_pin(raw),c.FOCUS,1000000,c.PATTERN)
        h=c.pin(c.CONTENT,content)
        self.passport=c.receipt("study","a"*64,"100",h,None)
        self.archive=self.root/"archive"
        tail=pages.append(self.archive,[{"passport":self.passport,"content":content}])["tail_page_sha256"]
        self.record={"WindowEnd":100,"IncludedHeight":105,"PreviousWindow":0,"PreviousRecordSHA256":"",
                     "RecordSHA256":"d"*64,"PassportSHA256":self.passport["passport_sha256"],
                     "ContentSHA256":h,"PageSHA256":tail,"IndexSHA256":"e"*64,"MissingWindows":0}
        self.witness={"fixture":"mock boundary only"}
        self.jr=self.root/"journal"
        empty={"record":None,"checkpoint_prefix_empty_verified_relative_to_anchor":True,
               "last_block":"c"*64,"app_hash":"f"*64,"state_height":"101"}
        admitted={"record":self.record,"nonempty_head_verified_relative_to_anchor":True,
                  "last_block":"9"*64,"app_hash":"8"*64,"state_height":"105"}
        # Only the cryptographic boundary is mocked here. The network drill
        # exercises real signatures, IAVL and exact SDK transaction evidence.
        first={"previous_sha256":"","report":empty,"through_height":102,"evidence":[{},{}]}
        a,_=j.publish(self.jr,first)
        second={"previous_sha256":a,"report":admitted,"through_height":106,
                "evidence":[{"witness":self.witness},{"witness":self.witness}]}
        b,_=j.publish(self.jr,second)
        self.journal_tail=b
        self.report=admitted
        mock=patch.object(j,"verify",return_value={"height":106,"report":admitted})
        mock.start();self.addCleanup(mock.stop)
        mock=patch.object(v,"verify_tx",side_effect=self.verify_tx)
        mock.start();self.addCleanup(mock.stop)
        self.body=v.make(self.archive,tail,self.jr,b,self.policy,{"100":{"Headers":{},"Tx":"fixture"}})

    def verify_tx(self,e,successor,record,witness,policy):
        if e["Tx"]!="fixture" or successor!="9"*64 or witness!=self.witness:
            raise ValueError("fixture transaction rejected")
        return {"app_hash":self.report["app_hash"],"tx_hash":"7"*64}

    def check(self,body=None,destination=None):
        body=self.body if body is None else body
        return v.verify(body,v.pin(body),self.policy_pin,destination=destination)

    def test_roundtrip(self):
        path=self.root/"package.json"
        v.write_new(path,self.body)
        self.assertEqual(self.body,v.read(path))
        destination=self.root/"recovered"
        report=self.check(v.read(path),destination)
        self.assertEqual(report["records"][0]["included_height"],105)
        self.assertTrue(report["semantic_replay_verified"])
        self.assertFalse(report["current_freshness_verified"])
        self.assertFalse(report["active_knowledge"])
        self.assertTrue((destination/"review.json").is_file())
        self.assertEqual(pages.verify(destination/"archive",self.body["archive_tail"])["tip"],self.passport)
        with self.assertRaises(FileExistsError):
            self.check(destination=destination)
        with self.assertRaises(FileExistsError):
            v.write_new(path,self.body)
        with self.assertRaises(ValueError):
            v.verify(self.body,"0"*64,self.policy_pin)
        with self.assertRaises(ValueError):
            v.verify(self.body,v.pin(self.body),"0"*64)

    def test_missing_and_modified_objects(self):
        for kind in ("content","pages","journal"):
            bad=deepcopy(self.body);bad["objects"][kind].pop(next(iter(bad["objects"][kind])))
            with self.assertRaises(ValueError):
                self.check(bad)
        bad=deepcopy(self.body);bad["transactions"]={}
        with self.assertRaises(ValueError):
            self.check(bad)
        bad=deepcopy(self.body);bad["transactions"]["100"]["Tx"]="forged"
        with self.assertRaises(ValueError):
            self.check(bad,destination=self.root/"failed")
        self.assertFalse((self.root/"failed").exists())
        bad=deepcopy(self.body)
        key=next(iter(bad["objects"]["content"]))
        bad["objects"]["content"][key]["active_knowledge"]=True
        with self.assertRaises(ValueError):
            self.check(bad)
        bad=deepcopy(self.body);bad["objects"]["pages"]["../bad"]={}
        with self.assertRaises(ValueError):
            self.check(bad)


if __name__=="__main__":
    unittest.main()
