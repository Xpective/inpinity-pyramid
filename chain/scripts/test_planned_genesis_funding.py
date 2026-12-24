import unittest
import native_row_economy as n

class PlannedGenesisFundingTest(unittest.TestCase):
    def test_exact_plan(self):
        target=133029919700542365143803014
        p=n.planned_genesis_review(target)
        self.assertEqual(p["genesis_total_units"],str(target))
        self.assertEqual(p["scheduled_emission_units"],"99866970080299457634856196986")
        self.assertEqual(p["remaining_liquidity_capacity_units"],"14866970080299457634856196986")
        self.assertEqual(p["unallocated_above_matching_ceiling_units"],"33029919700542365143803014")
        self.assertEqual(n.project(n.MAX,target)["gross"],n.CAP)
        self.assertTrue(p["matches_planned_supply"])
        self.assertFalse(p["allocations_reconciled"] or p["production_authorized"])
        for bad in (0,100000000*n.UNIT,target-1,target+1):
            self.assertFalse(n.planned_genesis_review(bad)["matches_planned_supply"])
        for bad in (-1,n.CAP+1):
            with self.assertRaises(ValueError):
                n.planned_genesis_review(bad)
