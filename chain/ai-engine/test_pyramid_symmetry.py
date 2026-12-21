import unittest
from knowledge import pyramid_symmetry as s


class SymmetryTest(unittest.TestCase):
    def test_row_and_compare(self):
        row=s.observe("3141","1618",2)
        self.assertEqual(row["pi_mirror_left"],[1])
        self.assertEqual(row["phi_mirror_left"],[])
        self.assertEqual(row["pi_phi_matches"],[])
        doc=dict(schema="inpinity.pyramid.symmetry.v1",genesis_root=s.ROOT,
                 genesis_slots=1000000,classification="deterministic_observation",result=row)
        self.assertTrue(s.compare(doc,row)["artifact_node_match"])
        with self.assertRaises(ValueError):
            s.compare(dict(doc, result=dict(row,pi="142")),row)
        with self.assertRaises(ValueError):
            s.observe("3141","1618",1001)
