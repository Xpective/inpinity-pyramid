import tempfile,unittest,sys,copy
from pathlib import Path
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
import research_protocol as p
import canonical_work as w
import canonical_contributions as c
from block_evidence import digest

def admit(home,root,kind,params):
    sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"ai-engine"))
    from knowledge import mathematical_evidence as e
    t=p.task(kind,params);tp=digest(t)
    keys={c.public(k):k for k in [Ed25519PrivateKey.generate() for _ in range(2)]}
    a=p.authority(tp,sorted(keys),2);ap=digest(a)
    sigs=[p.attest(t,tp,a,ap,keys[k]) for k in a["keys"]]
    cert=p.certify(t,tp,a,ap,sigs);cp=cert["certificate_sha256"]
    tf=root/(tp+"-task.json");af=root/(tp+"-authority.json");cf=root/(tp+"-cert.json")
    for f,v in ((tf,t),(af,a),(cf,cert)):w.write_new(f,v)
    e.run(home,"admit",tf,tp,af,ap,cf,cp,confirm=True)
    return {"task":str(tf),"task_pin":tp,"authority":str(af),"authority_pin":ap,"certificate_pin":cp,"sources":None}

class ArithmeticGraphTest(unittest.TestCase):
    def test_exact_arithmetic(self):
        for kind,params,field,expected in [
            ("prime-list-v1",{"limit":30},"primes",[2,3,5,7,11,13,17,19,23,29]),
            ("sqrt2-prefix-v1",{"digits":20},"scaled_floor","141421356237309504880"),
            ("e-prefix-v1",{"digits":20},"scaled_floor","271828182845904523536")]:
            t=p.task(kind,params);self.assertEqual(p.evaluate(t,digest(t))["result"][field],expected)
        for kind,params in [("prime-list-v1",{"limit":10001}),("prime-list-v1",{"limit":True}),("sqrt2-prefix-v1",{"digits":1001}),("e-prefix-v1",{"digits":0})]:
            with self.assertRaises(ValueError):p.task(kind,params)
        for kind in ("sqrt2-prefix-v1","e-prefix-v1"):
            t=p.task(kind,{"digits":1000});self.assertEqual(len(p.evaluate(t,digest(t))["result"]["scaled_floor"]),1001)

    def test_certified_graph(self):
        sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"ai-engine"))
        from knowledge import mathematical_graph as g
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp).resolve();home=root/"ai";home.mkdir()
            s=sorted([admit(home,root,k,v) for k,v in (("prime-list-v1",{"limit":100}),("sqrt2-prefix-v1",{"digits":20}),
                            ("e-prefix-v1",{"digits":20}),("fibonacci-v1",{"n":12}))],key=lambda x:x["task_pin"])
            pin=digest(s);out=g.build(home,s,pin)
            self.assertEqual(out,g.build(home,s,pin))
            self.assertEqual(out["graph_sha256"],digest(out["body"]))
            edges=out["body"]["edges"]
            self.assertTrue(any(x["relation"]=="listed-primes-dividing-fibonacci" and x["evidence"]["divisors"]==[2,3] for x in edges))
            self.assertTrue(any(x["relation"]=="bounds-phi-by-consecutive-ratios" for x in edges))
            self.assertEqual(sum(x["relation"]=="strictly-less-than-by-disjoint-bounds" for x in edges),3)
            self.assertFalse(out["body"]["economic_rights"])
            with self.assertRaises(ValueError):g.build(home,s,"0"*64)
            with self.assertRaises(ValueError):g.build(home,list(reversed(s)),digest(list(reversed(s))))
            bad=copy.deepcopy(s);bad[0]["certificate_pin"]="0"*64
            with self.assertRaises(ValueError):g.build(home,bad,digest(bad))
            self.assertFalse((home/"learning-core").exists())
