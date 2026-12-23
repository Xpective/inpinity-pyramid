import unittest
from copy import deepcopy
import base64
import genesis_integrity as g
import transaction_order_lab as order
from subbatch_archive import data_hash

class IntegrityTest(unittest.TestCase):
    def test_compact_from_legacy(self):
        a=g.g.reference.slot_leaf_hash(1,1,3,1)
        b=g.g.reference.slot_leaf_hash(2,1,1,6)
        root=g.g.reference.internal_hash(a,b).hex()
        v=[{"row":1,"position":1,"pi":3,"phi":1,"siblings":[b.hex()]},
           {"row":2,"position":1,"pi":1,"phi":6,"siblings":[a.hex()]}]
        p=g.compact(v,2,root)
        self.assertEqual(p["nodes"],[])
        self.assertEqual(g.compact(list(reversed(v)),2,root),p)
        bad=deepcopy(p);bad["nodes"]=[{"index":2,"hash":a.hex()}]
        with self.assertRaises(ValueError):g.verify(bad,root,2,[(1,1),(2,1)])
        bad=deepcopy(p);bad["leaves"][1]["pi"]=2
        with self.assertRaises(ValueError):g.verify(bad,root,2,[(1,1),(2,1)])
    def test_order_is_not_execution(self):
        tx=[b"one",b"two",b"three"]
        row={"height":10,"txs":[base64.b64encode(t).decode() for t in tx],
             "codes":[0,5,0],"data_hash":data_hash(tx).hex()}
        a={"schema":"inpinity.isbp.archive.v0","blocks":[row]}
        before=deepcopy(a);r=order.compare(a)
        self.assertEqual(a,before);self.assertEqual(r,order.compare(a))
        self.assertFalse(r["execution_replayed"])
        self.assertEqual(sorted(r["rows"][0]["candidate_original_indices"]),[0,1,2])
        row["txs"].reverse()
        with self.assertRaises(ValueError):order.compare(a)

    def test_artifact_recovery_rejects_changed_pin(self):
        from pathlib import Path
        import tempfile
        with tempfile.TemporaryDirectory() as tmp:
            d=Path(tmp)
            for name in g.FILES:(d/name).write_bytes(b"fixture")
            hashes=g.artifact_hashes(d)
            (d/"phi_int.txt").write_bytes(b"changed")
            with self.assertRaises(ValueError):g.recover(d,hashes,"0"*64)

    def test_compact_rejects_noncanonical_json_shape(self):
        a=g.g.reference.slot_leaf_hash(1,1,3,1)
        b=g.g.reference.slot_leaf_hash(2,1,1,6)
        root=g.g.reference.internal_hash(a,b).hex()
        v=[{"row":1,"position":1,"pi":3,"phi":1,"siblings":[b.hex()]}]
        p=g.compact(v,2,root)
        self.assertTrue(g.verify(p,root,2,[(1,1)]))
        changes=(
            ("boolean version",lambda q:q.update(version=True)),
            ("float encoding",lambda q:q.update(encoding_version=1.0)),
            ("float count",lambda q:q.update(count=2.0)),
            ("extra field",lambda q:q.update(ownership=True)),
            ("leaf extra field",lambda q:q["leaves"][0].update(owner="x")),
            ("boolean coordinate",lambda q:q["leaves"][0].update(row=True)),
            ("tuple leaves",lambda q:q.update(leaves=tuple(q["leaves"]))),
            ("helper extra field",lambda q:q["nodes"][0].update(extra=1)),
            ("float helper",lambda q:q["nodes"][0].update(index=3.0)),
            ("uppercase helper",lambda q:q["nodes"][0].update(hash=b.hex().upper())),
            ("tuple nodes",lambda q:q.update(nodes=tuple(q["nodes"]))),
        )
        for name,change in changes:
            bad=deepcopy(p);change(bad)
            with self.subTest(name=name), self.assertRaises(ValueError):
                g.verify(bad,root,2,[(1,1)])
        for coords in ([(True,1)],[(1.0,1)],[(1,1),(1,1)]):
            with self.assertRaises(ValueError):g.verify(p,root,2,coords)

    def test_audit_rejects_wrong_external_artifact_pin_before_loading(self):
        from pathlib import Path
        import tempfile
        with tempfile.TemporaryDirectory() as tmp:
            directory=Path(tmp)
            for name in g.FILES:(directory/name).write_bytes(b"fixture")
            with self.assertRaisesRegex(ValueError,"external artifact set pin mismatch"):
                g.audit(directory,expected_artifact_set="0"*64)
