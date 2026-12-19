import unittest

from knowledge import pyramid_relations as pr


class RelationsTests(unittest.TestCase):
    def test_pair_geometry(self):
        self.assertEqual(list(pr.pairs(3,"mirror")),[(2,4),(5,9),(6,8)])
        self.assertEqual(len(list(pr.pairs(3,"horizontal"))),6)
        self.assertEqual(list(pr.pairs(3,"vertical")),[(1,3),(2,6),(3,7),(4,8)])

    def test_operations(self):
        self.assertEqual([pr.calculate(0,8,op) for op in pr.OPERATIONS],
                         ["8","8","0","08","80"])
        self.assertEqual(pr.calculate(5,9,"product"),"45")

    def test_arithmetic_samples(self):
        pi=phi="123456789"
        queries=pr.arithmetic(pi,phi,"10",3)
        self.assertEqual(len(queries),62)
        q=next(q for q in queries if q["family"]=="mirror" and
               q["channels"]==["pi","pi"] and q["operation"]=="sum")
        self.assertEqual(q["windows"],3)
        self.assertEqual(q["hits"],0)
        q=next(q for q in pr.arithmetic(pi,phi,"14",3) if q["family"]=="mirror"
               and q["channels"]==["pi","pi"] and q["operation"]=="sum")
        self.assertEqual(q["hits"],2)
        self.assertEqual([s["slots"] for s in q["samples"]],[[5,9],[6,8]])
        q=next(q for q in pr.arithmetic(pi,phi,"9",3) if q["family"]=="row")
        self.assertEqual(q["samples"][0]["row"],2)

    def test_segments(self):
        self.assertEqual(pr.shared_segment([1,2,3,4],[5,4,3,2]),(2,3,4))
        self.assertEqual(pr.shared_segment([1,2,3,4],[1,3,2,4]),(2,3))

    def test_overlap_classification(self):
        def example(code,slots):
            return {"code":code,"sample":{"slots":slots},"words":[{"word":code}]}
        r=pr.overlaps([example("a",[1,2,3,4]),example("b",[4,3,2]),
                       example("c",[2,3,4,5])])
        self.assertEqual(len(r),3)
        self.assertEqual({x["relation"] for x in r},{"contained","partial"})
        self.assertTrue(all(x["sample_only"] for x in r))

    def test_validation(self):
        for target in ("","x","12345"):
            with self.assertRaises(ValueError):
                pr.arithmetic("123456789","123456789",target,3)
        with self.assertRaises(ValueError):
            pr.arithmetic("1","1","1",3)
