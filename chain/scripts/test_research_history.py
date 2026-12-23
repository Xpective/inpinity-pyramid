import tempfile,unittest,copy
from pathlib import Path
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
import canonical_work as w
import canonical_contributions as c
import research_history as r
from block_evidence import digest

class ResearchHistoryTest(unittest.TestCase):
    def test_assignment_and_monotonic_history(self):
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp).resolve();jobdir=root/"job";pin=w.initialize(jobdir,2000,17)
            job=w.load(jobdir,pin)
            keys={c.public(k):k for k in [Ed25519PrivateKey.generate(),Ed25519PrivateKey.generate()]}
            roster=c.roster(pin,sorted(keys));a=r.assignment(job,roster)
            ap=root/"assignment.json";w.write_new(ap,a)
            self.assertEqual(r.load_assignment(ap,digest(a),job,roster),a)
            with self.assertRaises(ValueError):r.load_assignment(ap,"0"*64,job,roster)
            archive=root/"archive";archive.mkdir();history=root/"history";history.mkdir()
            def insert(i,key):
                src=root/("input-%d.json"%i);v=c.sign(job,roster,w.task(job,i),keys[key])
                w.write_new(src,v);c.accept(archive,job,roster,src)
            insert(0,a["assignments"][0]["worker_public_key"])
            first=r.append_history(history,"0"*64,job,roster,a,archive);head=first["checkpoint_sha256"]
            with self.assertRaises(ValueError):r.append_history(history,head,job,roster,a,archive)
            insert(1,a["assignments"][1]["worker_public_key"])
            with self.assertRaises(ValueError):r.context(job,roster,a,archive,history,head)
            second=r.append_history(history,head,job,roster,a,archive);head2=second["checkpoint_sha256"]
            result=r.context(job,roster,a,archive,history,head2)
            self.assertEqual(result["body"]["checkpoints"],2)
            self.assertEqual(result["body"]["review"]["reviewed_intervals"],2)
            self.assertEqual(sum(x["reviewed_terms"] for x in result["body"]["review"]["workers"]),34)
            self.assertFalse(result["body"]["review"]["proof_of_effort"])
            self.assertFalse(result["body"]["economic_rights"])
            self.assertEqual(result["report_sha256"],digest(result["body"]))
            with self.assertRaises(ValueError):r.context(job,roster,a,archive,history,head)
            # A correctly signed contribution from a non-assigned roster
            # member is admissible in the legacy archive, not this study.
            assigned=a["assignments"][2]["worker_public_key"]
            insert(2,next(k for k in keys if k!=assigned))
            with self.assertRaisesRegex(ValueError,"not assigned"):r.review(job,roster,a,archive)
            (archive/c.name(2)).unlink()
            (archive/c.name(0)).unlink()
            with self.assertRaises(ValueError):r.append_history(history,head2,job,roster,a,archive)
            f=r.history_path(history,2);f.unlink()
            with self.assertRaises(ValueError):r.load_history(history,head2,job,roster,a)
