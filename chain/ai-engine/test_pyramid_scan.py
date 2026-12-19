import unittest
from knowledge import pyramid_scan as ps, pyramid_lab as lab, pyramid_patterns as pp


class PyramidScanTests(unittest.TestCase):
    def test_reference_counts(self):
        pi,phi="3141592653589793","1618033988749894"
        for target in ("1","14","888","00","314"):
            result=ps.scan(pi,phi,target,4)
            expected=lab.examine(pi,phi,4,lab.board(pi,phi,4),target)
            zig=pp.exact_queries(pi,phi,target,4)
            by_key={(q["mode"],q["source"],q["reverse"]):(q["hits"],q["windows"]) for q in expected}
            by_key.update({(q["family"],q["source"],q["reverse"]):(q["hits"],q["windows"]) for q in zig})
            self.assertEqual(len(result),42)
            for q in result:
                self.assertEqual((q["hits"],q["windows"]),by_key[q["mode"],q["source"],q["reverse"]])
                self.assertEqual(bool(q["sample"]),bool(q["hits"]))
                for sample in q["sample"]:
                    for slot,source,digit in zip(sample["slots"],sample["sources"],target):
                        self.assertTrue(source=="phi" or pi[slot-1]==digit)
                        self.assertTrue(source=="pi" or phi[slot-1]==digit)

    def test_full_code_and_boundary(self):
        target="10820070400200"
        rows=10
        start=81
        pi="9"*start+target+"9"*(rows**2-start-len(target))
        result=ps.scan(pi,"9"*(rows**2),target,rows)
        row=next(q for q in result if q["mode"]=="row" and q["source"]=="pi" and not q["reverse"])
        self.assertEqual(row["hits"],1)
        self.assertEqual(row["sample"][0]["slots"],list(range(82,96)))
        pi="9"*78+target+"9"*(rows**2-78-len(target))
        r=ps.scan(pi,"9"*(rows**2),target,rows)
        self.assertEqual(next(q for q in r if q["mode"]=="row" and q["source"]=="pi" and not q["reverse"])["hits"],0)
        self.assertEqual(next(q for q in r if q["mode"]=="stream" and q["source"]=="pi" and not q["reverse"])["hits"],1)

    def test_reverse_and_hybrid(self):
        r=ps.scan("999999123"+"9"*7,"999999987"+"9"*7,"721",4)
        q=next(q for q in r if q["mode"]=="row" and q["source"]=="hybrid" and q["reverse"])
        self.assertEqual(q["hits"],1)
        self.assertEqual(q["sample"][0]["slots"],[9,8,7])
        self.assertEqual(q["sample"][0]["sources"],["phi","pi","pi"])

    def test_large_zigzag_layout(self):
        for mode in pp.ZIGZAG:
            self.assertEqual(sorted(s for p in pp.zigzag_paths(31,mode) for s in p),list(range(961)))

    def test_validation(self):
        for target in ("","x","1"*129):
            with self.assertRaises(ValueError):
                ps.scan("1","1",target,1)
        for rows in (0,1001,True,2):
            with self.assertRaises(ValueError):
                ps.scan("1","1","1",rows)
