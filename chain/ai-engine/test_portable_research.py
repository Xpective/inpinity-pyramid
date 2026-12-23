import tempfile,unittest,sys,shutil,subprocess,os,copy
from pathlib import Path
from knowledge import mathematical_archive as archive, mathematical_genome as companion, mathematical_graph as graph, mathematical_cycle as cycle, mathematical_evidence as evidence, coordinated_genome as coordinated, encrypted_genome as age
from test_active_coordinated_genome import fixture_args

class PortableResearchTest(unittest.TestCase):
    def setUp(self):
        sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"scripts"))
        tmp=tempfile.TemporaryDirectory();self.addCleanup(tmp.cleanup)
        self.root=Path(tmp.name).resolve();self.home=self.root/"ai";self.home.mkdir()

    def test_portable_pi_phi(self):
        from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
        import research_protocol as p
        import canonical_work as w
        import canonical_contributions as c
        import research_history as h
        from block_evidence import digest
        r=self.root;source=r/"source";source.mkdir();jobdir=source/"job";jp=w.initialize(jobdir,100,8);job=w.load(jobdir,jp)
        worker=Ed25519PrivateKey.generate();reg=c.roster(jp,[c.public(worker)]);rp=digest(reg)
        rf=source/"roster.json";w.write_new(rf,reg)
        ass=h.assignment(job,reg);af=source/"assignment.json";w.write_new(af,ass)
        arc=source/"archive";arc.mkdir();hist=source/"history";hist.mkdir()
        for i in range(len(job["ranges"])):
            part=w.task(job,i);w.write_new(jobdir/w.part_name(i),part);w.write_new(arc/c.name(i),c.sign(job,reg,part,worker))
        head=h.append_history(hist,"0"*64,job,reg,ass,arc)["checkpoint_sha256"]
        task=p.task("pi-phi-prefix-v1",{"plan_sha256":jp,"roster_sha256":rp,"assignment_sha256":digest(ass),"history_head":head});tp=digest(task)
        keys={c.public(k):k for k in [Ed25519PrivateKey.generate() for _ in range(2)]}
        authority=p.authority(tp,sorted(keys),2);ap=digest(authority)
        src={k:str(v) for k,v in {"job":jobdir,"roster":rf,"assignment":af,"archive":arc,"history":hist}.items()}
        sigs=[p.attest(task,tp,authority,ap,keys[k],src) for k in authority["keys"]]
        cert=p.certify(task,tp,authority,ap,sigs,src);cp=cert["certificate_sha256"]
        tf=source/"task.json";au=source/"authority.json";cf=source/"cert.json";sf=source/"sources.json"
        for path,obj in ((tf,task),(au,authority),(cf,cert),(sf,src)):w.write_new(path,obj)
        evidence.run(self.home,"admit",tf,tp,au,ap,cf,cp,sf,True)
        rows=[{"task":str(tf),"task_pin":tp,"authority":str(au),"authority_pin":ap,"certificate_pin":cp,"sources":str(sf)}]
        selection=source/"selection.json";sp=digest(rows);w.write_new(selection,rows)
        original=graph.run(self.home,selection,sp)
        base=r/"base";captured=coordinated.capture(**fixture_args(r),destination=base);bp=captured["manifest_sha256"]
        comp=companion.assemble(self.home,selection,sp,base,bp)["companion_sha256"]
        payload=archive.assemble(self.home,selection,sp,base,bp,comp)
        self.assertEqual(payload["schema"],archive.PORTABLE_SCHEMA)
        bad=copy.deepcopy(payload);bad["entries"][0]["worker_sources"]["contributions"][0]["signature"]="0"*128
        with self.assertRaises(ValueError):archive.verify_payload(bad,base,bp,comp)
        bad=copy.deepcopy(payload);bad["entries"][0]["worker_sources"]["contributions"].pop()
        with self.assertRaises(ValueError):archive.verify_payload(bad,base,bp,comp)
        if not shutil.which("age") or not shutil.which("age-keygen"):
            if os.getenv("INPINITY_REQUIRE_AGE")=="1":self.fail("age required")
            self.skipTest("age unavailable")
        key=r/"identity";subprocess.run(["age-keygen","-o",str(key)],check=True,capture_output=True);key.chmod(0o600)
        rec=subprocess.check_output(["age-keygen","-y",str(key)],text=True).strip()
        cipher=r/"math.age";sealed=archive.seal(self.home,selection,sp,base,bp,comp,[rec],cipher)
        base_cipher=r/"base.age";bc=age.seal(base,captured["capture_sha256"],bp,[rec],base_cipher)["ciphertext_sha256"]
        shutil.rmtree(source);shutil.rmtree(self.home);shutil.rmtree(base)
        dest=r/"recovered"
        report=archive.open_pair(base_cipher,bc,captured["capture_sha256"],bp,key,cipher,sealed["ciphertext_sha256"],comp,key,dest)
        self.assertTrue(report["body"]["worker_archives_replayed"]);self.assertFalse(report["body"]["source_free_tasks_only"])
        restored=graph.run(dest/"mathematical/ai",dest/"mathematical/selection.json",report["body"]["relocated_selection_sha256"])
        self.assertEqual(restored["body"]["nodes"],original["body"]["nodes"])
        self.assertEqual(restored["body"]["edges"],original["body"]["edges"])
        self.assertFalse(report["body"]["live_activation"])

    def test_revision_and_cycle(self):
        from test_research_arithmetic import admit
        from block_evidence import digest
        import canonical_work as w
        r=self.root;home=self.home
        fib=admit(home,r,"fibonacci-v1",{"n":7})
        small=admit(home,r,"prime-list-v1",{"limit":2})
        large=admit(home,r,"prime-list-v1",{"limit":3})
        journal=r/"findings";journal.mkdir()
        def inputs(prime):
            s=sorted([fib,prime],key=lambda x:x["task_pin"])
            q={"kind":"fibonacci-prime-v1","fibonacci_task":fib["task_pin"],"prime_task":prime["task_pin"]}
            return s,digest(s),q,digest(q)
        a=inputs(small);first=cycle.evaluate(home,*a)
        self.assertEqual(first["body"]["hypothesis_review"]["body"]["verdict"],"inconclusive")
        self.assertEqual(first["body"]["next_task_proposal"]["parameters"],{"limit":3})
        self.assertEqual(list(journal.iterdir()),[])
        with self.assertRaises(ValueError):cycle.append(home,journal,cycle.ZERO,*a,first["cycle_sha256"],"initial")
        v1=cycle.append(home,journal,cycle.ZERO,*a,first["cycle_sha256"],"initial",True)
        b=inputs(large);second=cycle.evaluate(home,*b)
        self.assertEqual(second["body"]["hypothesis_review"]["body"]["verdict"],"established")
        self.assertEqual(first["body"]["question_sha256"],second["body"]["question_sha256"])
        v2=cycle.append(home,journal,v1["revision_sha256"],*b,second["cycle_sha256"],"additional-evidence",True)
        head=v2["revision_sha256"]
        report=cycle.run(home,"verify",journal=journal,head=head)
        self.assertEqual(len(report["body"]["revisions"]),2);self.assertTrue(report["body"]["all_revisions_recomputed"])
        with self.assertRaises(ValueError):cycle.append(home,journal,head,*a,first["cycle_sha256"],"corrected-selection",True)
        with self.assertRaises(ValueError):cycle.replay(home,journal,v1["revision_sha256"])
        with self.assertRaises(ValueError):cycle.append(home,journal,head,*b,second["cycle_sha256"],"additional-evidence",True)
        original=cycle.revision_file(journal,1);value=w.read(original,1024*1024);original.unlink()
        value["body"]["cycle"]["body"]["decision"]="forged";value["revision_sha256"]=digest(value["body"]);w.write_new(original,value)
        with self.assertRaises(ValueError):cycle.replay(home,journal,head)
