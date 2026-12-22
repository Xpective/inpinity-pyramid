import itertools
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from knowledge import flower_symmetry as f
from pyramid_language import commitment


class FlowerSymmetryTest(unittest.TestCase):
    def test_hexagon(self):
        ring=[(1,0),(1,-1),(0,-1),(-1,0),(-1,1),(0,1)]
        self.assertEqual([f.cell(p) for p in ring],list(range(1,7)))
        self.assertEqual([f.transform((1,0),i) for i in range(6)],ring)
        r=f.analyze(ring)
        self.assertEqual((r["orbit_size"],r["stabilizer_size"]),(1,12))
        self.assertEqual(r["squared_origin_norms"],["1"]*6)
        self.assertEqual(f.analyze([(0,0)])["stabilizer_size"],12)

    def test_asymmetric_and_group(self):
        points=[(0,0),(1,0),(2,-1),(3,-1)]
        a=f.analyze(points)
        self.assertEqual((a["orbit_size"],a["stabilizer_size"]),(12,1))
        for k,mirror in itertools.product(range(6),(False,True)):
            b=f.analyze([f.transform(p,k,mirror) for p in points])
            self.assertEqual(b["pattern_sha256"],a["pattern_sha256"])
            self.assertEqual(b["squared_distances"],a["squared_distances"])
        self.assertNotEqual(a["pattern_sha256"],f.analyze([(q+1,t) for q,t in points])["pattern_sha256"])
        for p in points:
            for i,j in itertools.product(range(6),repeat=2):
                self.assertEqual(f.transform(f.transform(p,i),j),f.transform(p,(i+j)%6))
                self.assertEqual(f.transform(f.transform(p,i),0,True),f.transform(p,(-i)%6,True))
        self.assertEqual(a,f.analyze(list(reversed(points))))
        body=dict(a);pin=body.pop("report_sha256")
        self.assertEqual(pin,commitment(body))

    def test_exact_address_coverage_and_bounds(self):
        for k in range(1,31):
            cells=[(q,t) for q in range(-k,k+1) for t in range(-k,k+1)
                   if max(abs(q),abs(t),abs(q+t))==k]
            self.assertEqual(sorted(f.cell(p) for p in cells),list(range(1+3*(k-1)*k,1+3*k*(k+1))))
            for p in cells:
                self.assertEqual(f.norm(p),f.norm(f.transform(p,1,True)))
        k=f.MAX_RING
        self.assertEqual(f.cell((k-1,1)),3*k*(k+1))
        self.assertEqual(f.distance((k,0),(-k,0)),4*k*k)
        for points in ([],[(1,0)]*2,[(k+1,0)],[(k,k)],[(True,0)],[(0,)],[(0.0,0)]):
            with self.assertRaises(ValueError):
                f.analyze(points)

    def test_cli_no_writes(self):
        with tempfile.TemporaryDirectory() as d:
            home=Path(d)/"unused"
            out=subprocess.check_output([sys.executable,"-B",str(Path(__file__).with_name("ai_core.py")),
                "--home",str(home),"flower-symmetry","--cell=1,0","--cell=-1,0"])
            r=json.loads(out)
            self.assertEqual(r["orbit_size"]*r["stabilizer_size"],12)
            self.assertFalse(r["learning_mutated"])
            self.assertFalse(home.exists())


if __name__=="__main__":
    unittest.main()
