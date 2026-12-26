import unittest
import testnet_readiness as readiness

class TestnetCIGatesTest(unittest.TestCase):
    def test_missing_failed_pending_and_green_detached_reports(self):
        revision="a"*40
        names=("repository-checks","go-ci","sc-reference")
        def row(name,status,conclusion):
            return {"name":name,"head_sha":revision,"id":names.index(name)+1,
                    "status":status,"conclusion":conclusion}
        pending=row("go-ci","queued",None)
        failed=row("repository-checks","completed","failure")
        observations=readiness.ci_observations([pending,failed],revision)
        self.assertEqual(readiness.ci_blockers(observations),["repository-checks:failure","go-ci:queued","sc-reference:missing"])
        self.assertTrue(all(not r["source_authenticated"] for r in observations))
        self.assertEqual(readiness.ci_blockers(readiness.ci_observations([],revision)),[name+":missing" for name in names])
        both=[row(name,"completed","success") for name in names[:2]]
        self.assertEqual(readiness.ci_blockers(readiness.ci_observations(both,revision)),["sc-reference:missing"])
        for status,conclusion in (("queued",None),("in_progress",None),("completed","failure"),("completed","skipped"),("completed","cancelled")):
            with self.subTest(status=status,conclusion=conclusion):
                observations=readiness.ci_observations(both+[row("sc-reference",status,conclusion)],revision)
                self.assertEqual(readiness.ci_blockers(observations),["sc-reference:"+(conclusion or status)])
        all_green=both+[row("sc-reference","completed","success")]
        observations=readiness.ci_observations(all_green,revision)
        self.assertEqual(readiness.ci_blockers(observations),[])
        self.assertTrue(all(not r["source_authenticated"] for r in observations))
        for bad in ([pending,pending], [None], [dict(all_green[0],name="unknown")],
                    [all_green[0],dict(all_green[1],id=all_green[0]["id"])],
                    both+[dict(all_green[2],head_sha="b"*40)],
                    both+[dict(all_green[2],status="in_progress")]):
            with self.subTest(bad=bad), self.assertRaises(ValueError):
                readiness.ci_observations(bad,revision)
        with self.assertRaises(ValueError):
            readiness.ci_observations(all_green,"b"*40)


class ProtocolReviewTest(unittest.TestCase):
    def test_decision_drift_and_evidence_precedence(self):
        import mainnet_readiness as m
        decisions=(m.ROOT_DIR/"docs/OPEN_DECISIONS.md").read_text()
        scope=m.release_scope(decisions)
        self.assertEqual(next(r["scope"] for r in scope["matrix"] if r["decision"]=="DEC-022"),"disabled")
        for changed in (decisions.replace("optional, nicht v1.0","enabled"),decisions+decisions,
                        decisions.replace("### DEC-008","### DEC-999")):
            with self.assertRaises(ValueError):
                m.release_scope(changed)
        gates=m.production_gates((m.ROOT_DIR/m.PRODUCTION_MASTER).read_text())
        rows=[dict(gate_id="H2.1",kind="capability",reference="fixture",artifact_sha256=str(i)*64,result=r)
              for i,r in enumerate(("pass","pending","fail"),1)]
        for n,state in enumerate(("missing","reported_only","pending","failed")):
            data={"revision":"a"*40,"entries":rows[:n]}
            reg=m.evidence_review(data,m.digest(data),"a"*40,gates)
            review=m.gate_diagnostics(gates,reg,readiness.ci_observations([],"a"*40))
            self.assertEqual(len(review["gates"]),94)
            self.assertEqual(len(review["supplemental_review_required"]),11)
            self.assertEqual(len(review["reported_ci_blockers"]),3)
            self.assertTrue(all(g["review_role"] and not g["formal_acceptance_verified"] for g in review["gates"]))
            self.assertEqual(next(g["evidence"] for g in review["gates"] if g["id"]=="H2.1"),state)

    def test_pinned_release_supply_capabilities_and_recovery(self):
        import hashlib,json,tempfile
        from pathlib import Path
        import mainnet_readiness as m
        from release_check import bank_summary
        rev="a"*40
        network="inpinity-testnet-lab"
        bank={"balances":[{"address":"owner","coins":[{"denom":"uinpi","amount":"17"}]}],
              "supply":[{"denom":"uinpi","amount":"17"}]}
        genesis={"chain_id":network,"app_state":{"staking":{"params":{"bond_denom":"uinpi"}},
                 "mint":{"params":{"mint_denom":"uinpi"}},"bank":bank}}
        raw=json.dumps(genesis).encode()
        sha=lambda data: hashlib.sha256(data).hexdigest()
        binary=b"fixture only"
        compiled={"schema":"inpinity.compiled.v1","block":11,"modules":{"pyramid":1,"inpinity_monetary":1},
                  "vcs.revision":rev,"vcs.modified":"false"}
        body={"schema":"inpinity.release-check.v1","identity":{"chain_id":network,"genesis_slot_root":m.ROOT},
              "genesis_sha256":sha(raw),"genesis_bytes":len(raw),"binary_sha256":sha(binary),
              "binary_bytes":len(binary),"compiled":compiled,"source":{"checkout":rev},"denom":"uinpi",
              "bank":bank_summary(bank,"uinpi")}
        with tempfile.TemporaryDirectory() as folder:
            g=Path(folder)/"genesis.json"
            g.write_bytes(raw)
            bins=[Path(folder)/name for name in ("one","two")]
            for path in bins:
                path.write_bytes(binary)
            def pair():
                pin=m.digest(body)
                return readiness.release_pair([{"release":body,"fingerprint":pin}]*2,pin,bins,g,network,rev)
            release=pair()
            bins[1].write_bytes(binary+b"x")
            with self.assertRaises(ValueError):
                pair()
            bins[1].write_bytes(binary)
            body["bank"]["supply"]["uinpi"]="18"
            with self.assertRaises(ValueError):
                pair()
            body["bank"]["supply"]["uinpi"]="17"
            self.assertEqual(release,pair())
        cap=json.dumps({"status":"TYPED_SELECTOR_REVIEW_ONLY","production_authorized":False,
                        "sites":["fixture"],"capability_sha256":"b"*64}).encode()
        evidence={"revision":rev,"entries":[dict(gate_id="H2.1",kind="capability",reference="fixture",
                                                result="pass",artifact_sha256=sha(cap))]}
        master=(m.ROOT_DIR/m.PRODUCTION_MASTER).read_text()
        configs=[dict(role=r,release_fingerprint=release["fingerprint"]) for r in readiness.ROLES]
        def review(data,pin=None):
            result=readiness.build(release,configs,master,[],evidence=evidence,
                                   evidence_pin=m.digest(evidence),capability=data,profile_pin=pin)
            self.assertFalse(result["body"]["public_testnet_ready"])
            return result["body"]["protocol_dna"]
        self.assertIn("capability:missing",review(None)["profile"]["blockers"])
        first=review(cap)
        self.assertEqual(first["profile_sha256"],m.digest(first["profile"]))
        self.assertEqual(first["profile"]["capability"]["artifact_sha256"],sha(cap))
        with self.assertRaises(ValueError):
            review(cap+b" ")
        self.assertEqual(first,review(cap,first["profile_sha256"]))
        with self.assertRaises(ValueError):
            review(cap,"0"*64)
        release["module_versions"]["evm"]=1
        self.assertIn("DEC-022:unexpected_module:evm",review(cap)["profile"]["blockers"])
