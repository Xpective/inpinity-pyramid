import tempfile,unittest,copy
from pathlib import Path
import gmpy2 as g
import base64
import canonical_work as c
from block_evidence import digest

class CanonicalWorkTest(unittest.TestCase):
    def test_interruption_worker_import_and_resume(self):
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp).resolve();job=root/"job";pin=c.initialize(job,2000,17)
            first=c.resume(job,pin,1);self.assertEqual(first["completed"],1)
            saved=(job/c.part_name(0)).read_bytes()
            with self.assertRaises(ValueError):c.finalize(job,pin)
            plan=c.load(job,pin);external=root/"external.json"
            v=c.task(plan,2);c.write_new(external,v)
            self.assertEqual(c.accept(job,pin,external),2)
            with self.assertRaises(ValueError):c.accept(job,pin,external)
            bad=copy.deepcopy(c.task(plan,1))
            old=g.from_binary(base64.b64decode(bad["body"]["triple"][2]))
            bad["body"]["triple"][2]=base64.b64encode(g.to_binary(old+1)).decode()
            bad["part_sha256"]=digest(bad["body"])
            c.write_new(root/"bad.json",bad)
            with self.assertRaisesRegex(ValueError,"arithmetic mismatch"):c.accept(job,pin,root/"bad.json")
            with self.assertRaises(ValueError):c.resume(job,"0"*64)
            self.assertTrue(c.resume(job,pin,32,2)["complete"])
            self.assertEqual(saved,(job/c.part_name(0)).read_bytes())
            result=c.finalize(job,pin);self.assertTrue(result["body"]["all_parts_recomputed"])
            self.assertEqual(result,c.finalize(job,pin))
            self.assertFalse(result["body"]["genesis_prefix_checked"])
            self.assertFalse(result["body"]["production_authorized"])
            target=job/c.part_name(1);target.unlink();c.write_new(target,bad)
            with self.assertRaisesRegex(ValueError,"arithmetic mismatch"):c.finalize(job,pin)
    def test_limits(self):
        for args in ((2000001,4096),(2000,0),(2000000,1)):
            with self.assertRaises(ValueError):c.plan(*args)
if __name__=="__main__":unittest.main()
