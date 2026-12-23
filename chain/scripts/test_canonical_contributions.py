import tempfile,unittest,copy,base64,sys
from pathlib import Path
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
import gmpy2 as g
import canonical_work as w
import canonical_contributions as c
from block_evidence import digest

class ContributionTest(unittest.TestCase):
    def test_signed_contribution_review(self):
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp).resolve();job=root/"job";pin=w.initialize(job,2000,17)
            plan=w.load(job,pin);key=Ed25519PrivateKey.generate();other=Ed25519PrivateKey.generate()
            roster=c.roster(pin,[c.public(key)]);rp=digest(roster)
            reg=root/"roster.json";w.write_new(reg,roster)
            archive=root/"archive";archive.mkdir()
            part=w.task(plan,0)
            envelope=c.sign(plan,roster,part,key)
            source=root/"part.json";w.write_new(source,envelope)
            self.assertEqual(c.accept(archive,plan,roster,source)["index"],0)
            before={x.name:x.read_bytes() for x in archive.iterdir()}
            with self.assertRaises(ValueError):c.accept(archive,plan,roster,source)
            with self.assertRaises(ValueError):c.sign(plan,roster,part,other)
            bad=copy.deepcopy(envelope);bad["signature"]="0"*128
            with self.assertRaisesRegex(ValueError,"invalid worker signature"):c.verify(plan,roster,bad)
            bad=copy.deepcopy(envelope);bad["statement"]["roster_sha256"]="0"*64
            with self.assertRaises(ValueError):c.verify(plan,roster,bad)
            bad=copy.deepcopy(envelope);raw=base64.b64decode(bad["part"]["body"]["triple"][2])
            bad["part"]["body"]["triple"][2]=base64.b64encode(g.to_binary(g.from_binary(raw)+1)).decode()
            bad["part"]["part_sha256"]=digest(bad["part"]["body"])
            bad["statement"]=c.statement(plan,roster,bad["part"],c.public(key))
            bad["signature"]=key.sign(c.DOMAIN+w.canonical(bad["statement"])).hex()
            with self.assertRaisesRegex(ValueError,"arithmetic mismatch"):c.verify(plan,roster,bad)
            with self.assertRaises(ValueError):c.review(job,pin,reg,"0"*64,archive)
            report=c.review(job,pin,reg,rp,archive);self.assertEqual(report["body"]["reviewed_intervals"],1)
            self.assertFalse(report["body"]["all_intervals_covered"])
            self.assertFalse(report["body"]["final_prefix_verified"])
            self.assertFalse(report["body"]["economic_rights"])
            # Actual AI read-only entry point: recompute from archive, not from claims in a report.
            sys.path.insert(0,str(Path(__file__).resolve().parents[1]/"ai-engine"))
            from knowledge import mathematical_contributions
            result=mathematical_contributions.run(job,pin,reg,rp,archive)
            self.assertEqual(result["evidence"],report);self.assertFalse(result["learning_mutated"])
            self.assertFalse(result["reward_reserved"])
            self.assertEqual(before,{x.name:x.read_bytes() for x in archive.iterdir()})
            self.assertFalse((job/w.part_name(0)).exists())
    def test_private_key(self):
        with tempfile.TemporaryDirectory() as tmp:
            path=Path(tmp)/"worker.key";pub=c.make_key(path)
            self.assertEqual(pub,c.public(c.read_key(path)))
            with self.assertRaises(FileExistsError):c.make_key(path)
            path.chmod(0o644)
            with self.assertRaises(ValueError):c.read_key(path)
if __name__=="__main__":unittest.main()
