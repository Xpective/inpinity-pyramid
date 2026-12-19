import unittest

from knowledge import pyramid_patterns as pp


class PatternTests(unittest.TestCase):
    def test_partition(self):
        for rows in (1,2,3,10,30):
            for mode in pp.ZIGZAG:
                chains=list(pp.zigzag_paths(rows,mode))
                self.assertEqual(sorted(s for p in chains for s in p),list(range(rows**2)))

    def test_zigzag_coordinates(self):
        self.assertEqual(next(pp.zigzag_paths(3,"zigzag_plus")),(0,3,6))
        self.assertEqual(next(pp.zigzag_paths(3,"zigzag_minus")),(0,1,6))

    def test_exact_and_reverse(self):
        for target,reverse,slots in (("147",False,[1,4,7]),("741",True,[7,4,1])):
            q=next(q for q in pp.queries("123456789","123456789",target,3)
                   if q["family"]=="zigzag_plus" and q["source"]=="pi" and q["reverse"]==reverse)
            self.assertEqual(q["hits"],1)
            self.assertEqual(q["samples"][0]["slots"],slots)

    def test_hybrid(self):
        q=next(q for q in pp.queries("123456789","123856789","187",3)
               if q["family"]=="zigzag_plus" and q["source"]=="hybrid" and not q["reverse"])
        self.assertEqual(q["samples"][0]["sources"],["both","phi","both"])

    def test_aggregate(self):
        r=pp.queries("123456789","123456789","11",3)
        self.assertEqual(len(r),18)
        q=next(q for q in r if q["family"]=="vertical" and q["source"]=="pi")
        self.assertEqual(q["windows"],3)
        self.assertEqual(q["hits"],1)
        self.assertEqual(q["samples"][0]["slots"],[1,3,7])
        self.assertEqual(q["samples"][0]["total"],11)
        r=pp.queries("1","1","1",1)
        self.assertTrue(all(q["windows"]==0 for q in r if q["operation"]=="full_path_sum"))

    def test_validation(self):
        for target in ("","x","1"*385):
            with self.assertRaises(ValueError):
                pp.queries("123456789","123456789",target,3)
        for pi,rows in (("1",3),("12345678x",3),("123456789",True)):
            with self.assertRaises(ValueError):
                pp.queries(pi,"123456789","1",rows)
