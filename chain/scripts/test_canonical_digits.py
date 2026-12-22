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
            self.assertEqual(d.registry.audit(p,out["registry"]["cursor_sha256"]),out["registry"])
            print("Canonical extension census",{"last":out["last"],"root":out["manifest"]["range_root"],
                  "qualifying_slots":out["qualifying_slots"],"cursor_sha256":out["registry"]["cursor_sha256"]},flush=True)
