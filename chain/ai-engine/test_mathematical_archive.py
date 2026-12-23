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
            for divisor,verdict,remainder in ((3,"established","0"),(5,"refuted","4")):
                req={"kind":"fibonacci-divisible-v1","fibonacci_task":fib["task_sha256"],"divisor":divisor}
                out=hypotheses.evaluate(g,req,digest(req))
                self.assertEqual(out["body"]["verdict"],verdict);self.assertEqual(out["body"]["witness"]["remainder"],remainder)
            req={"kind":"all-listed-primes-odd-v1","prime_task":prime["task_sha256"]}
            report=hypotheses.evaluate(g,req,digest(req));self.assertEqual(report["body"]["witness"]["counterexample"],2)
            rqfile=root/"hypothesis.json";rpfile=root/"hypothesis-report.json"
            w.write_new(rqfile,req);w.write_new(rpfile,report)
            self.assertEqual(hypotheses.run(home,selection,sp,rqfile,digest(req),rpfile,report["report_sha256"]),report)
            with self.assertRaises(ValueError):hypotheses.run(home,selection,sp,rqfile,digest(req),rpfile,"0"*64)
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
            from knowledge import encrypted_genome as age
            base_cipher=root/"base.age";capture_pin=captured["capture_sha256"]
            base_sealed=age.seal(base,capture_pin,bp,[recipient],base_cipher)
            original_base_inventory=age.inventory(base)
            # Recover from ciphertexts alone, no original plaintext base,
            # math home or external task/authority paths.
            shutil.rmtree(base);shutil.rmtree(home);selection.unlink()
            for row in rows:
                Path(row["task"]).unlink();Path(row["authority"]).unlink()
            def pair(destination=None,math_pin=sealed["ciphertext_sha256"],base_pin=base_sealed["ciphertext_sha256"]):
                return archive.open_pair(base_cipher,base_pin,capture_pin,bp,identity,
                                         cipher,math_pin,cp,identity,destination)
            check=pair();self.assertTrue(check["body"]["both_age_archives_authenticated"])
            self.assertFalse(check["body"]["restored_to_new_directory"])
            fresh=root/"paired"
            out=pair(fresh);self.assertTrue(out["body"]["restored_to_new_directory"])
            self.assertEqual(age.inventory(fresh/"base"),original_base_inventory)
            replay=graph.run(fresh/"mathematical/ai",fresh/"mathematical/selection.json",out["body"]["relocated_selection_sha256"])
            self.assertEqual(replay["body"]["nodes"],g["body"]["nodes"]);self.assertEqual(replay["body"]["edges"],g["body"]["edges"])
            self.assertEqual(w.read(fresh/"RECOVERY_VERIFIED.json",65536),out)
            with self.assertRaises(ValueError):pair(fresh)
            with self.assertRaises(ValueError):pair(root/"bad-pair",math_pin="0"*64)
            self.assertFalse((root/"bad-pair").exists())
            with self.assertRaises(ValueError):pair(root/"bad-base",base_pin="0"*64)
            self.assertFalse((root/"bad-base").exists())
            import hashlib
            raw=cipher.read_bytes();cipher.write_bytes(raw[:-1]+bytes([raw[-1]^1]))
            with self.assertRaises(ValueError):pair(root/"corrupt-pair",math_pin=hashlib.sha256(cipher.read_bytes()).hexdigest())
            self.assertFalse((root/"corrupt-pair").exists())
