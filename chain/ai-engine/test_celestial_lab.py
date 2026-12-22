"""Offline celestial laboratory, fixed-policy controls and no writes."""
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

from knowledge import celestial_lab as lab
from pyramid_language import commitment


FOCUS = ("hip:102098", "hip:91262", "hip:97649")


class CelestialLabTests(unittest.TestCase):
    def setUp(self):
        self.raw = lab.CATALOG.read_bytes()
        self.pin = lab.catalogue_pin(self.raw)

    def test_reference_and_growth(self):
        a = lab.build(self.raw, self.pin, FOCUS)
        b = lab.build(self.raw, self.pin, FOCUS, 5256000000)
        self.assertEqual(a["pairs"], [{"ids":["hip:102098","hip:11767"],"separation_arcsec":160897},{"ids":["hip:102098","hip:91262"],"separation_arcsec":85850},{"ids":["hip:102098","hip:97649"],"separation_arcsec":136850},{"ids":["hip:11767","hip:91262"],"separation_arcsec":185662},{"ids":["hip:11767","hip:97649"],"separation_arcsec":292548},{"ids":["hip:91262","hip:97649"],"separation_arcsec":123103}])
        self.assertEqual(a["focus"]["sides_arcsec"], [85850,123103,136850])
        self.assertEqual(len(a["controls"]), 3)
        self.assertEqual(a["projected_slots"]["hip:11767"], "22")
        self.assertEqual(b["projected_slots"]["hip:11767"], "87976")
        self.assertEqual(b["complete_rows"], "72498")
        self.assertEqual(a["focus"], b["focus"])
        self.assertEqual(a["comparison"], b["comparison"])
        self.assertNotEqual(a["report_sha256"], b["report_sha256"])
        self.assertEqual(a, lab.build(self.raw, self.pin, list(reversed(FOCUS))))
        report = dict(a)
        digest = report.pop("report_sha256")
        self.assertEqual(digest, commitment(report))
        self.assertEqual(a["decision"], "review_required")
        for key in ("learning_mutated", "promoted", "consensus_mutated", "reward_reserved"):
            self.assertFalse(a[key])
        self.assertIn("no_held_out_data", a["limitations"])

    def test_geometry_controls(self):
        self.assertEqual(lab.separation_arcsec((0,0),(324000000,0)), 324000)
        self.assertEqual(lab.separation_arcsec((0,0),(648000000,0)), 648000)
        self.assertEqual(lab.separation_arcsec((0,324000000),(12345,324000000)), 0)
        self.assertIsNone(lab.ratios([0,1,2]))
        self.assertTrue(lab.ratios([100000,120000,161803])["phi"]["within_fixed_tolerance"])
        self.assertFalse(lab.ratios([100000,120000,161803])["pi"]["within_fixed_tolerance"])
        self.assertEqual(lab.slot((0,324000000), (1<<64)-1), 1)
        self.assertEqual(lab.slot((0,0), 1), 1)
        for slots in (0,-1,1<<64,True):
            with self.assertRaises(ValueError):
                lab.slot((0,0), slots)

    def test_reject(self):
        for focus in (FOCUS[:2], (FOCUS[0],FOCUS[0],FOCUS[1]), ("unknown",*FOCUS[:2])):
            with self.assertRaises(ValueError):
                lab.build(self.raw,self.pin,focus)
        with self.assertRaises(ValueError):
            lab.build(self.raw+b" ",self.pin,FOCUS)
        with self.assertRaises(ValueError):
            lab.build(self.raw,"0"*64,FOCUS)
        for raw in (self.raw.replace(b'"ra_mas":"1117288727"',b'"ra_mas":"1296000000"'),
                    self.raw.replace(b'"active":true',b'"active":1',1),
                    self.raw.replace(b'"schema":',b'"schema":"duplicate","schema":',1)):
            with self.assertRaises(ValueError):
                lab.build(raw,lab.catalogue_pin(raw),FOCUS)

    def test_cli_no_private_writes(self):
        with tempfile.TemporaryDirectory() as folder:
            home = Path(folder)/"unused"
            cmd=[sys.executable,"-B",str(Path(__file__).with_name("ai_core.py")),
                 "--home",str(home),"celestial-lab","--catalogue-pin",self.pin]
            for star in FOCUS:
                cmd.extend(("--star",star))
            result=json.loads(subprocess.check_output(cmd))
            self.assertEqual(result["focus"]["ids"],sorted(FOCUS))
            self.assertFalse(home.exists())


if __name__ == "__main__":
    unittest.main()
