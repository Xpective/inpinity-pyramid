import unittest
from knowledge import pyramid_controls as pc
from pyramid_language import commitment

class ControlsTests(unittest.TestCase):
    def test_reference_and_family(self):
        r=pc.build("123456789","132456789",rows=3,trials=3)
        self.assertEqual(r["family_size"],330)
        self.assertEqual(len(r["results"]),330)
        self.assertTrue(all(q["hits"]<=q["windows"] for q in r["results"]))
        self.assertEqual(r["p_denominator"],4)

    def test_constant_board(self):
        r=pc.build("8"*9,"8"*9,rows=3,trials=4,targets=("888",))
        self.assertEqual(r["family_size"],110)
        self.assertTrue(any(q["hits"] for q in r["results"]))
        for q in r["results"]:
            self.assertEqual(q["controls_at_least_observed"],4)
            self.assertEqual(q["control_hit_sum"],4*q["hits"])
            self.assertEqual(q["adjusted_numerator"],5)

    def test_reproducibility_and_flags(self):
        a=pc.build("312456789","161803398",rows=3,trials=5,targets=("45","08"))
        self.assertEqual(a,pc.build("312456789","161803398",rows=3,trials=5,targets=("45","08")))
        self.assertEqual(a["report_sha256"],commitment({k:v for k,v in a.items() if k!="report_sha256"}))
        for flag in ("learning_mutated","consensus_mutated","reward_reserved","semantic_evidence"):
            self.assertFalse(a[flag])

    def test_correction(self):
        r=pc.build("123456789","132456789",rows=3,trials=10,targets=("45",))
        for q in r["results"]:
            self.assertEqual(q["p_numerator"],q["controls_at_least_observed"]+1)
            self.assertEqual(q["adjusted_numerator"],min(11,110*q["p_numerator"]))
            if q["hits"]==0:
                self.assertEqual(q["p_numerator"],11)

    def test_validation(self):
        for args in ({"rows":True},{"trials":0},{"trials":10000},{"targets":("45","45")},
                     {"targets":("x",)},{"targets":()}):
            kw=dict(rows=3,trials=2)
            kw.update(args)
            with self.assertRaises(ValueError):
                pc.build("123456789","132456789",**kw)
