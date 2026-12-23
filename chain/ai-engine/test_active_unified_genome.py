from copy import deepcopy
import hashlib
import json
from pathlib import Path
import tempfile
import unittest

from dictionaries.registry import Registry
from knowledge_memory import Memory
from knowledge import (active_snapshot as lesson, memory_snapshot as memory,
                       visual_snapshot as visual, visual_memory as vm,
                       dictionary_snapshot as dictionary, model_snapshot as model,
                       learning_core as lc, unified_genome as g,
                       genome_recovery as historical, genome_v3 as v3, continuity as c, proofs)
from learning_cycle import run,persist
from pyramid_language import commitment
from test_genome_v3 import fixture


class UnifiedGenomeTests(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.work=Path(tmp.name)
        self.root=self.work/"components";self.root.mkdir()
        pins={}
        core=lc.Core()
        core.apply({"id":"one","task":"sense","language":"de","word":"Bank",
                    "sentence":"die Bank steht am Fluss","label":"seat","source":"fixture"})
        ledger=self.work/"lessons.sqlite"
        real,_=lc.transact(ledger,[{"id":"one","task":"sense","language":"de","word":"Bank",
                    "sentence":"die Bank steht am Fluss","label":"seat","source":"fixture"}])
        self.assertEqual(real.head,core.head)
        s=lesson.capture(ledger,core.head);lesson.write_new(self.root/"lessons.json",s)
        pins["lessons"]={"pin":s["snapshot_sha256"],"head":core.head}
        db=self.work/"memory.sqlite";m=Memory(db)
        try:
            m.append({"kind":"fixture","text":"reviewable"},"fixture")
            head=m.checkpoint()["sha256"]
        finally:m.close()
        s=memory.capture(db,self.work/"unused-artifacts",head);lesson.write_new(self.root/"memory.json",s)
        pins["memory"]={"pin":s["snapshot_sha256"],"checkpoint":head}
        home=self.work/"visual"
        vm.process(home,{"op":"observe","id":"a"*64,"mask":("1"*16+"0"*16)*32,
                         "vector":[80,30,60,255]*16,"template":"Rechteck"})
        s=visual.capture(home/"visual-memory/examples.sqlite");lesson.write_new(self.root/"visual.json",s)
        pins["visual"]={"pin":s["snapshot_sha256"]}
        raw=self.work/"de.jsonl"
        raw.write_text("".join(json.dumps({"lang_code":"de","word":"wort"+str(i)})+"\n" for i in range(150)))
        db=self.work/"dictionary.sqlite";registry=Registry(db)
        try:
            registry.ingest(raw,"fixture-de","de",hashlib.sha256(raw.read_bytes()).hexdigest(),"fixture")
            report=run(registry.db,"de",150)
            rp=persist(self.work/"reports",report)
        finally:registry.close()
        dp=dictionary.capture(db,{"fixture-de":str(raw)},self.root/"dictionary")["manifest_sha256"]
        pins["dictionary"]={"pin":dp}
        s=model.capture(self.root/"dictionary",dp,[self.work/"reports"/(rp+".json")])
        lesson.write_new(self.root/"models.json",s);pins["models"]={"pin":s["snapshot_sha256"]}
        self.pins=pins

    def test_roundtrip(self):
        result=g.build(self.root,self.pins);pin=result["manifest_sha256"]
        self.assertEqual(result["merkle"]["count"],5)
        self.assertFalse(result["cross_store_atomic_capture"])
        self.assertFalse(result["full_ai_state"])
        self.assertEqual(g.verify(self.root,pin),result)
        dest=self.work/"restored"
        self.assertEqual(g.verify(self.root,pin,dest),result)
        self.assertTrue((dest/"lessons/lessons.sqlite").is_file())
        self.assertTrue((dest/"memory/memory.sqlite").is_file())
        self.assertTrue((dest/"visual/visual-memory/examples.sqlite").is_file())
        self.assertTrue((dest/"dictionary/dictionary.sqlite").is_file())
        self.assertTrue((dest/"RECOVERY_VERIFIED.json").is_file())
        body=g.read_manifest(self.root,pin)
        p=g.component_proof(self.root,pin,"models")
        self.assertTrue(proofs.verify(p["proof"],body["merkle"]["root"]))
        self.assertFalse(p["payload_replay_verified"])
        self.assertEqual(p["proof"]["record"][3],{"dictionary":self.pins["dictionary"]["pin"]})
        with self.assertRaises(FileExistsError):g.verify(self.root,pin,dest)
        with self.assertRaises(ValueError):g.verify(self.root,pin,self.root/"nested")
        with self.assertRaises(ValueError):g.build(self.root,self.pins)

    def test_mathematical_genome_companion(self):
        import sys
        sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"scripts"))
        from test_research_arithmetic import admit
        from block_evidence import digest
        import canonical_work as w
        from knowledge import mathematical_genome as companion
        result=g.build(self.root,self.pins);pin=result["manifest_sha256"]
        before=(self.root/"manifest.json").read_bytes()
        home=self.work.resolve()/"math-home";home.mkdir()
        rows=[admit(home,self.work.resolve(),"fibonacci-v1",{"n":12})]
        selection=self.work/"math-selection.json";w.write_new(selection,rows)
        output=self.work/"companion.json"
        report=companion.run(home,"build",selection,digest(rows),self.root,pin,output)
        self.assertEqual(report["body"]["merkle"]["count"],3)
        self.assertTrue(all(proofs.verify(p,report["body"]["merkle"]["root"]) for p in report["memberships"]))
        self.assertFalse(report["body"]["encrypted"])
        self.assertEqual(report,companion.run(home,"verify",selection,digest(rows),self.root,pin,output,report["companion_sha256"]))
        self.assertEqual(before,(self.root/"manifest.json").read_bytes())
        with self.assertRaises(ValueError):companion.run(home,"verify",selection,digest(rows),self.root,pin,output,"0"*64)
        with self.assertRaises(FileExistsError):companion.run(home,"build",selection,digest(rows),self.root,pin,output)
        with self.assertRaises(ValueError):companion.run(home,"build",selection,digest(rows),self.root,pin,self.root/"extra.json")
        (home/"mathematical-evidence"/(rows[0]["task_pin"]+".json")).unlink()
        with self.assertRaises(FileNotFoundError):companion.run(home,"verify",selection,digest(rows),self.root,pin,output,report["companion_sha256"])

    def test_unified_research_dashboard(self):
        import sys
        sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"scripts"))
        from test_research_arithmetic import admit
        from block_evidence import digest
        import canonical_work as w
        from knowledge import mathematical_dashboard as dash, celestial_lab as celestial
        result=g.build(self.root,self.pins);pin=result["manifest_sha256"]
        home=self.work.resolve()/"math-dashboard";home.mkdir()
        rows=[admit(home,self.work.resolve(),"fibonacci-v1",{"n":12})]
        selection=self.work/"dashboard-selection.json";w.write_new(selection,rows)
        raw=celestial.CATALOG.read_bytes();cat=json.loads(raw)
        focus=[x["id"] for x in cat["stars"] if x["active"]][:3]
        req=[{"kind":"pyramid-row-v1","slot":1000001},{"kind":"flower-distance-v1","points":[[0,0],[1,0],[0,1]]},
             {"kind":"celestial-triangle-v1","catalogue":str(celestial.CATALOG),"catalogue_pin":celestial.catalogue_pin(raw),"focus":focus,"slots":1000000}]
        args=(home,selection,digest(rows),self.root,pin,req,digest(req))
        report=dash.build(*args);b=report["body"]
        self.assertEqual(report,dash.build(*args))
        self.assertEqual(report["report_sha256"],digest(b))
        self.assertEqual(len(b["geometry"]),3)
        self.assertTrue(all(x["body"]["graph_sha256"]==b["graph"]["graph_sha256"] for x in b["geometry"]))
        self.assertEqual(b["genome"]["body"]["graph_sha256"],b["graph"]["graph_sha256"])
        self.assertFalse(b["control_census"]["body"]["p_value_computed"])
        self.assertFalse(b["cross_store_atomic_capture"])
        self.assertFalse(b["production_authorized"])
        with self.assertRaises(ValueError):dash.build(*args[:-1],"0"*64)

    def test_research_question_to_genome_and_explorer(self):
        import sys,subprocess,shutil
        from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
        sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"scripts"))
        from test_research_arithmetic import admit
        from block_evidence import digest
        import canonical_work as w
        import canonical_contributions as c
        import research_protocol as p
        from knowledge import (mathematical_cycle as cycle, mathematical_queue as queue,
                               mathematical_execution_journal as ej, mathematical_evidence as evidence,
                               mathematical_dashboard as dash, celestial_lab as celestial)
        work=self.work.resolve()
        home=work/"e2e-ai";home.mkdir()
        fib=admit(home,work,"fibonacci-v1",{"n":7})
        small=admit(home,work,"prime-list-v1",{"limit":2})
        rows=sorted([fib,small],key=lambda x:x["task_pin"])
        request={"kind":"fibonacci-prime-v1","fibonacci_task":fib["task_pin"],"prime_task":small["task_pin"]}
        current=cycle.evaluate(home,rows,digest(rows),request,digest(request))
        self.assertEqual(current["body"]["hypothesis_review"]["body"]["verdict"],"inconclusive")
        findings=work/"findings";findings.mkdir()
        first=cycle.append(home,findings,cycle.ZERO,rows,digest(rows),request,digest(request),current["cycle_sha256"],"initial",True)
        inv=[{"journal":str(findings),"head":first["revision_sha256"]}];ip=digest(inv)
        inventory=work/"inventory.json";w.write_new(inventory,inv)
        q=queue.build(home,inv,ip)
        tp=q["body"]["tasks"][0]["task_sha256"];task=q["body"]["tasks"][0]["task"]
        job=work/"execution";plan=ej.init(home,inventory,ip,q["report_sha256"],1,3,job,True)
        done=ej.run(home,inventory,job,plan["plan_sha256"],"resume",plan["progress_head"],1,True)["body"]["final_report"]
        candidate=done["body"]["results"][0]["result"]
        self.assertFalse(done["body"]["reviewer_quorum_verified"])
        self.assertFalse((home/"mathematical-evidence"/(tp+".json")).exists())
        keys={c.public(k):k for k in [Ed25519PrivateKey.generate() for _ in range(2)]}
        authority=p.authority(tp,sorted(keys),2);ap=digest(authority)
        attest=[p.attest(task,tp,authority,ap,keys[k]) for k in authority["keys"]]
        cert=p.certify(task,tp,authority,ap,attest);cp=cert["certificate_sha256"]
        self.assertEqual(cert["body"]["result"],candidate)
        tf=work/"new-task.json";af=work/"new-authority.json";cf=work/"new-certificate.json"
        for path,obj in ((tf,task),(af,authority),(cf,cert)):w.write_new(path,obj)
        evidence.run(home,"admit",tf,tp,af,ap,cf,cp,confirm=True)
        rows=sorted([fib,{"task":str(tf),"task_pin":tp,"authority":str(af),"authority_pin":ap,"certificate_pin":cp,"sources":None}],key=lambda x:x["task_pin"])
        request=dict(request,prime_task=tp)
        current=cycle.evaluate(home,rows,digest(rows),request,digest(request))
        self.assertEqual(current["body"]["hypothesis_review"]["body"]["verdict"],"established")
        second=cycle.append(home,findings,first["revision_sha256"],rows,digest(rows),request,digest(request),current["cycle_sha256"],"additional-evidence",True)
        inv=[{"journal":str(findings),"head":second["revision_sha256"]}]
        resolved=queue.build(home,inv,digest(inv));self.assertEqual(resolved["body"]["tasks"],[])
        with self.assertRaises(ValueError):ej.run(home,inventory,job,plan["plan_sha256"],"inspect")
        base=g.build(self.root,self.pins);bp=base["manifest_sha256"]
        selection=work/"final-selection.json";w.write_new(selection,rows)
        raw=celestial.CATALOG.read_bytes();cat=json.loads(raw)
        focus=[x["id"] for x in cat["stars"] if x["active"]][:3]
        req=[{"kind":"pyramid-row-v1","slot":1000001},{"kind":"flower-distance-v1","points":[[0,0],[1,0],[0,1]]},
             {"kind":"celestial-triangle-v1","catalogue":str(celestial.CATALOG),"catalogue_pin":celestial.catalogue_pin(raw),"focus":focus,"slots":1000000}]
        dashboard=dash.build(home,selection,digest(rows),self.root,bp,req,digest(req))
        self.assertTrue(any(x["task_sha256"]==tp for x in dashboard["body"]["graph"]["body"]["certificates"]))
        self.assertTrue(any(row[1]=="certificate" and row[2]==tp for row in dashboard["body"]["genome"]["body"]["records"]))
        self.assertFalse(dashboard["body"]["automatic_learning"])
        # Real Python-produced JSON through existing browser validators and
        # canonical digest logic, rather than a synthetic JS-only fixture.
        node=shutil.which("node")
        if node is None:
            import os
            if os.getenv("CI")=="true":self.fail("Node required for cross-language regression")
            return
        module=Path(__file__).resolve().parents[1]/"explorer/research-center.js"
        js="""const c=require(process.argv[1]),crypto=require('node:crypto'),assert=require('node:assert/strict');
const v=JSON.parse(require('node:fs').readFileSync(0,'utf8'));
const sha=x=>crypto.createHash('sha256').update(c.canonical(x)).digest('hex');
const q=c.inspectQueue(v.queue),d=c.inspectDashboard(v.dashboard);
assert.equal(sha(q),v.queue.report_sha256);assert.equal(q.tasks.length,0);
assert.equal(q.findings[0].revisions.length,2);
assert.equal(sha(d),v.dashboard.report_sha256);
for(const [x,k] of [[d.graph,'graph_sha256'],[d.genome,'companion_sha256'],[d.control_census,'report_sha256'],...d.geometry.map(x=>[x,'report_sha256'])])assert.equal(sha(x.body),x[k]);"""
        proc=subprocess.run([node,"-e",js,str(module)],input=json.dumps({"queue":resolved,"dashboard":dashboard}),text=True,capture_output=True,timeout=30)
        self.assertEqual(proc.returncode,0,proc.stderr)

    def test_historical_optional(self):
        data=fixture();pins={k:commitment(v) for k,v in data.items()}
        gp=commitment(v3.manifest(pins));archive=historical.build(pins,data,gp)
        lesson.write_new(self.root/"historical-genome-v3.json",archive)
        self.pins["historical-genome-v3"]={"pin":archive["recovery_sha256"],"genome":gp}
        result=g.build(self.root,self.pins)
        self.assertEqual(result["merkle"]["count"],6)
        self.assertEqual(result["components"]["historical-genome-v3"]["selected_artifacts"],26)
        self.assertNotIn("selected-historical-genome-v3",result["unresolved"])
        self.assertEqual(g.verify(self.root,result["manifest_sha256"],self.work/"restored"),result)

    def test_wrong_pins_and_forgery(self):
        wrong=deepcopy(self.pins);wrong["lessons"]["head"]="0"*64
        with self.assertRaises(ValueError):g.build(self.root,wrong)
        self.assertFalse((self.root/"manifest.json").exists())
        result=g.build(self.root,self.pins);pin=result["manifest_sha256"]
        with self.assertRaises(ValueError):g.verify(self.root,"0"*64)
        body=g.read_manifest(self.root,pin)
        body["records"][0][4]["sources"]=99
        path=self.root/"manifest.json";path.write_bytes(c.canonical(body))
        with self.assertRaises(ValueError):g.verify(self.root,g.pin(body),self.work/"failed")
        self.assertFalse((self.work/"failed").exists())
        path.unlink()
        result=g.build(self.root,self.pins);pin=result["manifest_sha256"]
        (self.root/"models.json").unlink()
        with self.assertRaises(ValueError):g.verify(self.root,pin,self.work/"missing")
        self.assertFalse((self.work/"missing").exists())
        self.assertTrue((self.root/"lessons.json").is_file())


if __name__=="__main__":
    unittest.main()
