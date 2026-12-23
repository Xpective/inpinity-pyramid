import unittest
import native_row_economy as n
from growth_economy import study
from block_evidence import digest

class GrowthEconomyTest(unittest.TestCase):
    def test_boundaries(self):
        b=n.boundary(1)
        out=study([1000000,1000001,1002001,1002002,b,b+1],100000000*n.UNIT,1002001)
        p=out["body"]["points"]
        self.assertEqual(p[1]["uncovered_complete_row_slots"],"0")
        self.assertEqual(p[3]["uncovered_complete_row_slots"],"2003")
        self.assertEqual(p[-2]["scheduled_uinpi"],str(100*n.UNIT))
        self.assertEqual(p[-1]["scheduled_uinpi"],str(50*n.UNIT))
        self.assertTrue(p[-1]["mathematical_compute_budget_exceeded"])
        for x in p:
            self.assertEqual(int(x["gross_uinpi"])-int(x["regular_burn_uinpi"]),int(x["net_uinpi"]))
            self.assertFalse(x["rarity_claims_verified"])
            self.assertIsNone(x["resource_production"])
        self.assertEqual(out["report_sha256"],digest(out["body"]))
    def test_exhausted_cap_continues_geometry(self):
        p=study([1,1000001],n.CAP,1000000)["body"]["points"]
        self.assertEqual(p[1]["issued_uinpi"],"0")
        self.assertEqual(p[1]["candidate_row"],"1001")
        self.assertEqual(p[1]["block_rarity_allocation_uinpi"],"0")
        for a,b in (([2,1],1000000),([1,1],1000000),([0],1000000),([1],1000001)):
            with self.assertRaises(ValueError):study(a,0,b)
