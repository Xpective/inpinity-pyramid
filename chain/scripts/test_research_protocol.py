import tempfile,unittest,copy,sys
from pathlib import Path
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
import research_protocol as p
import canonical_work as w
import canonical_contributions as c
import research_history as h
from block_evidence import digest

class ResearchProtocolTest(unittest.TestCase):
    def committee(self,tp):
        keys={c.public(k):k for k in [Ed25519PrivateKey.generate() for _ in range(3)]}
        a=p.authority(tp,sorted(keys),2)
        return a,digest(a),keys

    def test_fibonacci_quorum_and_ai_admission(self):
        t=p.task("fibonacci-v1",{"n":100});tp=digest(t)
        a,ap,keys=self.committee(tp)
        sigs=[p.attest(t,tp,a,ap,keys[k]) for k in a["keys"][:2]]
        result=p.evaluate(t,tp)
        self.assertEqual(result["result"]["value"],"354224848179261915075")
        self.assertEqual(p.evaluate(p.task("fibonacci-v1",{"n":0}),digest(p.task("fibonacci-v1",{"n":0})))["result"]["value"],"0")
        with self.assertRaises(ValueError):p.certify(t,tp,a,ap,sigs[:1])
        with self.assertRaises(ValueError):p.certify(t,tp,a,ap,[sigs[0],sigs[0]])
        with self.assertRaises(ValueError):p.certify(t,tp,a,"0"*64,sigs)
        bad=copy.deepcopy(sigs);bad[0]["signature"]="0"*128
        with self.assertRaises(ValueError):p.certify(t,tp,a,ap,bad)
        cert=p.certify(t,tp,a,ap,sigs);pin=cert["certificate_sha256"]
        self.assertEqual(cert,p.certify(t,tp,a,ap,list(reversed(sigs))))
        forged=copy.deepcopy(cert);forged["body"]["result"]["result"]["value"]="42"
        forged["certificate_sha256"]=digest(forged["body"])
        with self.assertRaises(ValueError):p.verify_certificate(forged,t,tp,a,ap)
        with self.assertRaises(ValueError):p.task("fibonacci-v1",{"n":10001})
        with self.assertRaises(ValueError):p.task("external-code",{})
        sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"ai-engine"))
        from knowledge import mathematical_evidence as e
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp).resolve();home=root/"ai";home.mkdir()
            tf=root/"task.json";af=root/"authority.json";cf=root/"cert.json"
            for file,v in ((tf,t),(af,a),(cf,cert)):w.write_new(file,v)
            with self.assertRaises(ValueError):e.run(home,"admit",tf,tp,af,ap,cf,pin)
            self.assertEqual(list(home.iterdir()),[])
            out=e.run(home,"admit",tf,tp,af,ap,cf,pin,confirm=True)
            self.assertTrue(out["evidence_written"]);self.assertFalse(out["model_weights_mutated"])
            with self.assertRaises(FileExistsError):e.run(home,"admit",tf,tp,af,ap,cf,pin,confirm=True)
            got=e.run(home,"read",tf,tp,af,ap,None,pin)
            self.assertFalse(got["evidence_written"]);self.assertEqual(out["verified_result"],got["verified_result"])
            with self.assertRaises(ValueError):e.run(home,"read",tf,tp,af,ap,None,"0"*64)
            self.assertFalse((home/"learning-core").exists())

    def test_complete_prefix_and_disjoint_reviewers(self):
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp).resolve();jobdir=root/"job";jp=w.initialize(jobdir,100,8);job=w.load(jobdir,jp)
            worker=Ed25519PrivateKey.generate();reg=c.roster(jp,[c.public(worker)]);rp=digest(reg)
            regfile=root/"roster.json";w.write_new(regfile,reg)
            assignment=h.assignment(job,reg);ass=root/"assignment.json";w.write_new(ass,assignment)
            arc=root/"archive";arc.mkdir();hist=root/"history";hist.mkdir()
            for i in range(len(job["ranges"])):
                part=w.task(job,i);w.write_new(jobdir/w.part_name(i),part)
                envelope=c.sign(job,reg,part,worker);w.write_new(arc/c.name(i),envelope)
            review=h.append_history(hist,"0"*64,job,reg,assignment,arc)
            t=p.task("pi-phi-prefix-v1",{"plan_sha256":jp,"roster_sha256":rp,"assignment_sha256":digest(assignment),"history_head":review["checkpoint_sha256"]})
            tp=digest(t);src={k:str(v) for k,v in {"job":jobdir,"roster":regfile,"assignment":ass,"archive":arc,"history":hist}.items()}
            a,ap,keys=self.committee(tp)
            sigs=[p.attest(t,tp,a,ap,keys[k],src) for k in a["keys"][:2]]
            cert=p.certify(t,tp,a,ap,sigs,src)
            self.assertEqual(cert["body"]["result"]["result"]["digits"],100)
            self.assertFalse(cert["body"]["result"]["result"]["genesis_prefix_checked"])
            overlap=p.authority(tp,sorted([c.public(worker),a["keys"][0]]),2)
            with self.assertRaisesRegex(ValueError,"overlaps"):p.attest(t,tp,overlap,digest(overlap),worker,src)
            (jobdir/w.part_name(0)).unlink()
            with self.assertRaises(ValueError):p.verify_certificate(cert,t,tp,a,ap,src)
