import tempfile
from pathlib import Path
import unittest
from unittest.mock import patch
import canonical_digits as d

class CanonicalDigitsTest(unittest.TestCase):
    def test_exact_bounds_and_implementation(self):
        for n in (3,20,100,1000):
            a,b=d.integer_prefix(n)
            self.assertEqual((a,b),d.mpmath_prefix(n))
            if n==20:
                self.assertEqual(a,b"14159265358979323846")
                self.assertEqual(b,b"61803398874989484820")
        with self.assertRaises(ValueError):d.integer_prefix(d.MAX_DIGITS+1)
    def test_partitioned_arithmetic(self):
        from canonical_compute_experiment import partitioned,experiment
        a,b,chunks=partitioned(2000,17)
        self.assertEqual((a,b),d.integer_prefix(2000))
        self.assertEqual(chunks[0]["first_term"],0)
        self.assertGreater(len(chunks),1)
        for x,y in zip(chunks,chunks[1:]):
            self.assertEqual(x["end_term_exclusive"],y["first_term"])
        self.assertEqual(partitioned(2000,31)[:2],(a,b))
        with self.assertRaises(ValueError):experiment(2000001)
        with self.assertRaises(ValueError):experiment(d.MAX_DIGITS)
        with self.assertRaises(ValueError):partitioned(2000,0)

    def test_bounded_lookahead(self):
        from frontier_pair import plan,pair
        self.assertEqual(plan(1,1004004)["additional_digits"],"0")
        self.assertEqual(plan(1004005,1004004)["bounded_target_rows"],"1005")
        self.assertEqual(plan(1004005,1004004)["additional_digits"],str(1005**2-1004004))
        self.assertTrue(plan(10**12,1004004)["current_candidate_outside_budget"])
        self.assertEqual(plan(10**12,1004004)["bounded_target_rows"],"1048")
        self.assertIsNone(pair(None,None)["body"]["plan"])
        for args in ((0,1000000),(1,1000001),(1,1000000,17)):
            with self.assertRaises(ValueError):plan(*args)

    def test_real_extension(self):
        with tempfile.TemporaryDirectory() as tmp:
            p=Path(tmp)/"canonical.sqlite"
            out=d.build(p,1002)["body"]
            self.assertEqual(out["last"],1004004)
            self.assertEqual(sum(out["score_histogram"].values()),4004)
            self.assertTrue(out["mathematical_interval_verified"])
            self.assertFalse(out["synthetic"])
            self.assertFalse(out["external_source_authenticated"])
            self.assertFalse(out["policy_activated"])
            pin=out["registry"]["cursor_sha256"]
            self.assertEqual(d.registry.audit(p,pin),out["registry"])
            before=p.read_bytes()
            # Reuse the already computed prefix for the read-only review
            # in this test; the real CLI always recomputes.
            actual=d.compute(out["last"])
            with patch.object(d,"compute",return_value=actual):
                report=d.verify_registry(p,pin)
                self.assertEqual(report["body"]["last_verified_slot"],"1004004")
                self.assertEqual(report["body"]["manifest_head"],d.digest(out["manifest"]))
                self.assertFalse(report["body"]["onchain_registered"])
                self.assertFalse(report["body"]["learning_mutated"])
                self.assertEqual(report["report_sha256"],d.digest(report["body"]))
                import range_observation
                ctx=range_observation.canonical_context(p,pin,1004004)
                self.assertTrue(ctx["slot_mathematically_reviewed"])
                self.assertFalse(ctx["learning_mutated"])
                self.assertFalse(ctx["onchain_registered"])
                from frontier_pair import pair
                envelope=pair(None,ctx)
                self.assertEqual(envelope["checkpoint_sha256"],d.digest(envelope["body"]))
                self.assertFalse(envelope["body"]["extension_admitted"])
                self.assertIsNone(envelope["body"]["plan"])
                missing=range_observation.canonical_context(p,pin,1004005,review=report)
                self.assertFalse(missing["slot_mathematically_reviewed"])
                bad={"body":dict(report["body"],last_verified_slot="1002001"),"report_sha256":report["report_sha256"]}
                with self.assertRaises(ValueError):range_observation.canonical_context(p,pin,review=bad)
            self.assertEqual(before,p.read_bytes())
            with self.assertRaises(ValueError):d.verify_registry(p,"0"*64)
            # Even a fully self-consistent synthetic registry with a valid
            # external pin must fail the mathematical recomputation.
            synthetic=Path(tmp)/"synthetic.sqlite"
            old=d.registry.create(synthetic)
            cursor=d.registry.audit(synthetic,old)["cursor"]
            fake=d.registry.append(synthetic,old,*d.registry.fixture_segment(cursor,1001))
            with patch.object(d,"compute",return_value=(actual[0][:1002000],actual[1][:1002000])):
                with self.assertRaisesRegex(ValueError,"digits differ"):
                    d.verify_registry(synthetic,fake)
            # Compute the expanded actual prefix once, exercise atomic pinned
            # append and independently replay all segments from that prefix.
            expanded=d.compute(1003**2)
            with patch.object(d,"compute",return_value=expanded):
                growth=d.extend(p,pin,1003)["body"]
                next_pin=growth["registry"]["cursor_sha256"]
                self.assertEqual(growth["first"],1004005)
                self.assertEqual(growth["last"],1006009)
                self.assertEqual(growth["manifest"]["previous"],d.digest(out["manifest"]))
                self.assertEqual(growth["registry"]["cursor"]["segments"],2)
                self.assertEqual(d.verify_registry(p,next_pin)["body"]["last_verified_slot"],"1006009")
                stable=p.read_bytes()
                for stale,rows in ((pin,1004),(next_pin,1003),(next_pin,1049)):
                    with self.assertRaises(ValueError):d.extend(p,stale,rows)
                self.assertEqual(stable,p.read_bytes())
            print("Canonical extension census",{"last":out["last"],"root":out["manifest"]["range_root"],
                  "qualifying_slots":out["qualifying_slots"],"cursor_sha256":out["registry"]["cursor_sha256"]},flush=True)
