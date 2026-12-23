import os,shutil,subprocess,sys,tempfile,unittest
from pathlib import Path
from knowledge import mathematical_archive as archive, mathematical_genome as companion, mathematical_graph as graph, mathematical_hypotheses as hypotheses, coordinated_genome as coordinated
from test_active_coordinated_genome import fixture_args

class MathematicalArchiveTest(unittest.TestCase):
    def test_sidecar_and_hypotheses(self):
        sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"scripts"))
        from test_research_arithmetic import admit
        from block_evidence import digest
        import canonical_work as w
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp).resolve();home=root/"ai";home.mkdir()
            rows=sorted([admit(home,root,k,v) for k,v in (("fibonacci-v1",{"n":12}),("prime-list-v1",{"limit":30}),("sqrt2-prefix-v1",{"digits":20}),("e-prefix-v1",{"digits":20}))],key=lambda x:x["task_pin"])
            selection=root/"selection.json";sp=digest(rows);w.write_new(selection,rows)
            g=graph.run(home,selection,sp)
            req={"kind":"constant-less-than-v1","left":"sqrt2","right":"e"}
            self.assertEqual(hypotheses.evaluate(g,req,digest(req))["body"]["verdict"],"established")
            req={"kind":"constant-less-than-v1","left":"e","right":"sqrt2"}
            self.assertEqual(hypotheses.evaluate(g,req,digest(req))["body"]["verdict"],"refuted")
            fib=next(n for n in g["body"]["nodes"] if n["kind"]=="fibonacci-v1")
            prime=next(n for n in g["body"]["nodes"] if n["kind"]=="prime-list-v1")
            req={"kind":"fibonacci-prime-v1","fibonacci_task":fib["task_sha256"],"prime_task":prime["task_sha256"]}
            result=hypotheses.evaluate(g,req,digest(req))["body"]
            self.assertEqual(result["verdict"],"refuted");self.assertEqual(result["witness"]["divisor"],"2")
            with self.assertRaises(ValueError):hypotheses.evaluate(g,req,"0"*64)
            for n,expected in ((7,"established"),(31,"inconclusive")):
                new=admit(home,root,"fibonacci-v1",{"n":n})
                sel=sorted([new,next(x for x in rows if x["task_pin"]==prime["task_sha256"])],key=lambda x:x["task_pin"])
                rg=graph.build(home,sel,digest(sel))
                rq={"kind":"fibonacci-prime-v1","fibonacci_task":new["task_pin"],"prime_task":prime["task_sha256"]}
                self.assertEqual(hypotheses.evaluate(rg,rq,digest(rq))["body"]["verdict"],expected)
            args=fixture_args(root);base=root/"base"
            captured=coordinated.capture(**args,destination=base);bp=captured["manifest_sha256"]
            result=companion.assemble(home,selection,sp,base,bp);cp=result["companion_sha256"]
            payload=archive.assemble(home,selection,sp,base,bp,cp)
            self.assertEqual(archive.verify_payload(payload,base,bp,cp),result)
            with self.assertRaises(ValueError):archive.verify_payload(payload,base,bp,"0"*64)
            if shutil.which("age") is None or shutil.which("age-keygen") is None:
                if os.getenv("INPINITY_REQUIRE_AGE")=="1":self.fail("age required")
                self.skipTest("age unavailable")
            identity=root/"key.txt"
            subprocess.run(["age-keygen","-o",str(identity)],check=True,capture_output=True)
            identity.chmod(0o600)
            recipient=subprocess.check_output(["age-keygen","-y",str(identity)],text=True).strip()
            cipher=root/"math.age"
            sealed=archive.seal(home,selection,sp,base,bp,cp,[recipient],cipher)
            dest=root/"recovered"
            opened=archive.open_sidecar(cipher,sealed["ciphertext_sha256"],base,bp,cp,identity,dest)
            self.assertTrue(opened["age_authenticated"]);self.assertFalse(opened["live_activation"])
            relocated=graph.run(dest/"ai",dest/"selection.json",opened["relocated_selection_sha256"])
            self.assertEqual(relocated["body"]["nodes"],g["body"]["nodes"])
            self.assertEqual(relocated["body"]["edges"],g["body"]["edges"])
            with self.assertRaises(ValueError):archive.open_sidecar(cipher,"0"*64,base,bp,cp,identity,root/"bad")
            self.assertFalse((root/"bad").exists())
            with self.assertRaises(ValueError):archive.open_sidecar(cipher,sealed["ciphertext_sha256"],base,bp,cp,identity,dest)
