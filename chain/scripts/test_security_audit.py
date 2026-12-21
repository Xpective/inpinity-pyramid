import tempfile
from pathlib import Path
import subprocess
import unittest
from copy import deepcopy
import json
import secret_guard as s
import security_audit as a
import test_rule_window as r
import test_supply_check as bank

class SecurityTest(unittest.TestCase):
    def test_redacted_snapshot_comparison(self):
        with tempfile.TemporaryDirectory() as tmp:
            d=Path(tmp)
            def git(*args):
                return subprocess.check_output(["git","-C",tmp,*args],stderr=subprocess.DEVNULL).decode().strip()
            git("init");git("config","user.name","fixture");git("config","user.email","fixture@example.invalid")
            (d/"readme").write_text("ordinary text")
            git("add",".");git("commit","-m","base");base=git("rev-parse","HEAD")
            token="gh"+"p_"+"x"*36
            (d/"readme").write_text(token)
            git("add",".");git("commit","-m","fixture")
            out=s.report(d,baseline=base)
            self.assertEqual(out["new_findings"],1)
            self.assertNotIn(token,json.dumps(out))
            self.assertNotIn("readme",json.dumps(out))
            (d/"readme").write_text("not committed")
            self.assertEqual(s.report(d,baseline=base),out)

    def test_history_binding(self):
        n=r.RulesTest();n.setUp();self.addCleanup(n.doCleanups)
        x=bank.SupplyTest();x.setUp();self.addCleanup(x.doCleanups)
        bundle=a.b.capture(n.rpc,n.node.path,start=50,count=100)
        rr=n.run_window()
        bb=bank.check.audit(x.rpc,x.node.path,start=50,sdk=x.sdk)
        # Fixtures use separately constructed local genesis files; bind bank
        # summary to this fixture's exact block observation before testing.
        bb["block_evidence_sha256"]=bundle["evidence_sha256"]
        rows=bundle["evidence"]["records"]
        evidence={"headers":[n.rpc("block",height=q["height"])["block"]["header"] for q in rows]}
        verified={"network":a.b.NETWORK,"height":149,"following_height":150,"block":rows[-1]["block_hash"],
                  "app_hash_after_h":"b"*64,"signed_power":3,"total_power":4,
                  "rows":[{"height":q["height"],"block":q["block_hash"],"prior_app":q["prior_app_hash"]} for q in rows]}
        out=a.bind_history(bundle,rr,bb,evidence,verified)
        self.assertFalse(out["bank_state_proofs_verified"])
        for target,key in ((rr,"timeline_sha256"),(bb,"block_evidence_sha256")):
            bad=deepcopy(target);bad[key]="0"*64
            with self.assertRaises(ValueError):a.bind_history(bundle,bad if target is rr else rr,bad if target is bb else bb,evidence,verified)
        bad=deepcopy(bb);bad["minted"]+=1
        with self.assertRaises(ValueError):a.bind_history(bundle,rr,bad,evidence,verified)
        bad=deepcopy(evidence);bad["headers"][0]["consensus_hash"]="0"*64
        with self.assertRaises(ValueError):a.bind_history(bundle,rr,bb,bad,verified)
        bad=deepcopy(evidence);bad["headers"][0]["version"]["app"]="99"
        with self.assertRaises(ValueError):a.bind_history(bundle,rr,bb,bad,verified)
        bad=deepcopy(verified);bad["signed_power"]=2
        with self.assertRaises(ValueError):a.bind_history(bundle,rr,bb,evidence,bad)

    def test_report_pin(self):
        body={"schema":a.SCHEMA,"genesis_root":a.b.ROOT,"consensus_changed":False,"state_written":False,"production_authorized":False}
        doc=a.seal(body)
        self.assertEqual(a.verify(doc,doc["report_sha256"]),body)
        with self.assertRaises(ValueError):a.verify(doc,"0"*64)
        body["production_authorized"]=True
        doc=a.seal(body)
        with self.assertRaises(ValueError):a.verify(doc,doc["report_sha256"])

    def test_identity_separation(self):
        observed={"fingerprint":"a"*64,"first":17000}
        journal={"profile":{"network":a.b.NETWORK,"genesis_root":a.b.ROOT,"fingerprint":"a"*64},"external_pin_checked":True}
        target={"network":a.b.NETWORK,"genesis_root":a.b.ROOT,"fingerprint":"a"*64,"height":16000}
        a.bind_identity(observed,journal,target)
        with self.assertRaises(ValueError):a.bind_identity(observed,journal,dict(target,fingerprint="b"*64))
        with self.assertRaises(ValueError):a.bind_identity(observed,journal,dict(target,height=17000))
        with self.assertRaises(ValueError):a.bind_identity(observed,dict(journal,external_pin_checked=False),target)
