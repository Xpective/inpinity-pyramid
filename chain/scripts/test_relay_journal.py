import copy
import hashlib
import json
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
import sqlite3
import struct
import tempfile
import unittest

import relay_journal as j

def h(n):
    return hashlib.sha256(str(n).encode()).hexdigest()

def packet(source="a",seq=1,data="payload"):
    data_hash=h(data)
    rev=1 if source=="a" else 0
    return {"source":source,"sequence":seq,"data_sha256":data_hash,"timeout_revision":rev,
            "timeout_height":100,"timeout_timestamp_ns":0,
            "commitment":hashlib.sha256(struct.pack(">QQQ",0,rev,100)+bytes.fromhex(data_hash)).hexdigest()}

def evidence(action,source="a",n=1,ack="success"):
    side=j.other(source) if action.startswith("receive_") else source
    out={"network":"source" if side=="a" else "destination-1","tx_sha256":h(n),"height":20+n,
         "app_hash":h("root"+str(n)),"artifact_sha256":h("proof"+str(n))}
    if action.startswith(("receive_","ack_")):
        out["ack_sha256"]=h(ack)
    if action=="timeout":
        out.update(proof_revision=1 if source=="a" else 0,proof_height=100,proof_timestamp_ns=0)
    return out

class RelayJournalTest(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.path=Path(self.temp.name)/"relay.sqlite"
        self.p={"a":{"network":"source","genesis_sha256":h("a"),"port":"transfer","channel":"channel-0"},
                "b":{"network":"destination-1","genesis_sha256":h("b"),"port":"transfer","channel":"channel-7"}}
        self.head=j.init(self.path,self.p)

    def add(self,action,n=1,p=None,ev=None):
        p=p or packet()
        row={"packet":p,"action":action,"evidence":evidence(action,p["source"],n) if ev is None else ev}
        result=j.append(self.path,self.head,row)
        self.head=result["head"]
        return result

    def state(self):
        return j.status(self.path,self.head)

    def test_roundtrip_reopen_and_replay(self):
        self.add("send")
        self.add("prepare_receive",ev={"tx_sha256":h(2)})
        self.assertIn("reconcile",self.state()["packets"][0]["next_review"])
        self.add("receive_success",2)
        self.add("prepare_ack",ev={"tx_sha256":h(3)})
        self.add("ack_success",3)
        final=self.head
        self.assertFalse(self.add("send")["inserted"])
        self.assertFalse(self.add("ack_success",3)["inserted"])
        self.assertEqual(self.head,final)
        report=self.state()
        self.assertEqual(report["records"],5)
        self.assertEqual(report["packets"][0]["stage"],"acknowledged_success")
        self.assertFalse(report["broadcast_enabled"] or report["evidence_authenticated"])

    def test_error_ack_and_opposite_direction(self):
        for source in ("a","b"):
            p=packet(source)
            self.add("send",p=p)
            self.add("receive_error",2,p, evidence("receive_error",source,2,"error"))
            with self.assertRaises(ValueError):
                self.add("ack_success",3,p)
            with self.assertRaises(ValueError):
                self.add("ack_error",3,p)
            self.add("ack_error",3,p,evidence("ack_error",source,3,"error"))
        self.assertEqual(len(self.state()["packets"]),2)
        self.assertTrue(all(x["stage"]=="acknowledged_error" for x in self.state()["packets"]))

    def test_timeout_and_identity_conflict(self):
        self.add("send")
        old=self.head
        bad=evidence("timeout",n=2);bad["proof_height"]=99
        with self.assertRaisesRegex(ValueError,"premature"):
            self.add("timeout",ev=bad)
        with self.assertRaisesRegex(ValueError,"identity reused"):
            self.add("send",p=packet(data="different"))
        self.assertEqual(self.state()["head"],old)
        self.add("timeout",2)
        with self.assertRaises(ValueError):
            self.add("receive_success",3)
        self.assertEqual(self.state()["packets"][0]["stage"],"timed_out")

    def test_interrupted_preparation_conflict(self):
        self.add("send")
        self.add("prepare_timeout",ev={"tx_sha256":h(2)})
        with self.assertRaisesRegex(ValueError,"reconciliation"):
            self.add("prepare_receive",ev={"tx_sha256":h(3)})
        self.add("receive_success",4)
        row=self.state()["packets"][0]
        self.assertEqual(row["stage"],"received_success")
        self.assertEqual(len(row["conflicts"]),1)
        self.assertIn("reconcile",row["next_review"])
        with self.assertRaises(ValueError):
            self.add("prepare_ack",ev={"tx_sha256":h(5)})
        self.add("ack_success",6)
        self.assertEqual(len(self.state()["packets"][0]["conflicts"]),1)

    def test_stale_pin_and_tamper(self):
        stale=self.head
        self.add("send")
        with self.assertRaisesRegex(ValueError,"pin mismatch"):
            j.status(self.path,stale)
        with self.assertRaisesRegex(ValueError,"pin mismatch"):
            j.append(self.path,stale,{"packet":packet(),"action":"timeout","evidence":evidence("timeout")})
        db=sqlite3.connect(self.path)
        with db:
            db.execute("UPDATE journal SET body=replace(body,'send','sEnd')")
        db.close()
        with self.assertRaisesRegex(ValueError,"digest mismatch"):
            self.state()

    def test_crash_between_commit_and_pin_export(self):
        self.add("send")
        saved=self.head
        self.add("prepare_receive",ev={"tx_sha256":h(2)})
        self.add("receive_success",2)
        with self.assertRaises(ValueError):
            j.status(self.path,saved)
        report=j.recover(self.path,saved)
        self.assertEqual(report["candidate_head"],self.head)
        self.assertEqual(report["unreviewed_records"],2)
        self.assertEqual([x["ordinal"] for x in report["extension"]],[2,3])
        self.assertTrue(report["manual_review_required"])
        self.assertFalse(report["candidate_head_authenticated"] or report["automatic_adoption"])
        self.assertFalse(report["broadcast_enabled"])
        self.assertEqual(j.recover(self.path,self.head)["extension"],[])
        with self.assertRaises(ValueError):
            j.recover(self.path,h("unknown"))
        with self.assertRaises(ValueError):
            j.append(self.path,saved,{"packet":packet(),"action":"ack_success","evidence":evidence("ack_success")})
        self.assertEqual(self.state()["records"],3)
        db=sqlite3.connect(self.path)
        with db:
            db.execute("UPDATE journal SET head=? WHERE ordinal=3",(h("tampered"),))
        db.close()
        with self.assertRaisesRegex(ValueError,"digest mismatch"):
            j.recover(self.path,saved)

    def test_portable_restore_preserves_unresolved_intent(self):
        self.add("send")
        self.add("prepare_receive",ev={"tx_sha256":h(2)})
        self.add("send",p=packet("b"))
        self.add("timeout",4,p=packet("b"))
        expected=self.state()
        archive=self.path.with_name("archive.json")
        exported=j.export_archive(self.path,self.head,archive)
        self.assertEqual(exported["archive_sha256"],hashlib.sha256(archive.read_bytes()).hexdigest())
        with self.assertRaises(ValueError):
            j.export_archive(self.path,self.head,archive)
        self.path.unlink()
        restored=j.restore_archive(self.path,self.head,archive)
        self.assertEqual(restored["archive_sha256"],exported["archive_sha256"])
        self.assertEqual(self.state(),expected)
        self.assertFalse(restored["automatic_retry_enabled"] or restored["broadcast_enabled"])
        with self.assertRaises(ValueError):
            j.restore_archive(self.path,self.head,archive)
        with self.assertRaises(ValueError):
            self.add("prepare_timeout",ev={"tx_sha256":h(7)})
        self.add("receive_success",2)
        self.add("ack_success",3)
        self.assertEqual(self.state()["records"],6)

    def test_archive_tamper_and_wrong_pin_leave_no_database(self):
        self.add("send")
        archive=self.path.with_name("archive.json")
        j.export_archive(self.path,self.head,archive)
        target=self.path.with_name("restored.sqlite")
        original=archive.read_bytes()
        doc=json.loads(original)
        with self.assertRaises(ValueError):
            j.restore_archive(target,h("wrong"),archive)
        self.assertFalse(target.exists())
        for mutation in ("change","omit","duplicate"):
            bad=copy.deepcopy(doc)
            if mutation=="change":
                bad["records"][0]["evidence"]["app_hash"]=h("forged")
            elif mutation=="omit":
                bad["records"]=[]
            else:
                bad["records"].append(copy.deepcopy(bad["records"][0]))
            archive.write_text(j.canonical(bad))
            with self.assertRaises(ValueError):
                j.restore_archive(target,self.head,archive)
            self.assertFalse(target.exists())
        archive.write_bytes(original+b"\n")
        with self.assertRaisesRegex(ValueError,"noncanonical"):
            j.restore_archive(target,self.head,archive)
        self.assertFalse(target.exists())
        archive.write_bytes(original)
        j.restore_archive(target,self.head,archive)
        self.assertEqual(j.status(target,self.head),self.state())

    def test_concurrent_append_compare_and_swap(self):
        self.add("send")
        pin=self.head
        rows=[{"packet":packet(),"action":action,"evidence":{"tx_sha256":h(action)}}
              for action in ("prepare_receive","prepare_timeout")]
        def attempt(row):
            try:
                return j.append(self.path,pin,row)
            except ValueError as exc:
                self.assertIn("pin mismatch",str(exc))
                return None
        with ThreadPoolExecutor(max_workers=2) as pool:
            outcomes=list(pool.map(attempt,rows))
        winners=[x for x in outcomes if x is not None]
        self.assertEqual(len(winners),1)
        self.head=winners[0]["head"]
        self.assertEqual(self.state()["records"],2)
        self.assertIsNotNone(self.state()["packets"][0]["intent"])

    def test_invalid_inputs_and_atomic_init(self):
        with self.assertRaises(ValueError):
            j.init(self.path,self.p)
        bad=copy.deepcopy(packet());bad["commitment"]=h("bad")
        with self.assertRaisesRegex(ValueError,"commitment mismatch"):
            self.add("send",p=bad)
        bad=evidence("send");bad["network"]="wrong"
        with self.assertRaisesRegex(ValueError,"wrong transaction"):
            self.add("send",ev=bad)
        with self.assertRaises(ValueError):
            self.add("receive_success")
        self.assertEqual(self.state()["records"],0)
        with self.assertRaises(ValueError):
            j.decode('{"x":1,"x":2}')
        link=self.path.with_name("link.sqlite");link.symlink_to(self.path)
        with self.assertRaises(ValueError):
            j.status(link,self.head)

if __name__=="__main__":
    unittest.main()
