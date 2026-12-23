import tempfile
from pathlib import Path
import unittest

import ai_production_review as r


class ReviewTests(unittest.TestCase):
    def test_actual_candidate_profile(self):
        result=r.inspect()
        self.assertFalse(result["production_authorized"])
        self.assertFalse(result["migration_authorized"])
        self.assertEqual(len(result["gates"]),10)
        self.assertEqual(len(result["source_sha256"]),len(r.FILES))
        for kind in ("public_capacity","private_capacity"):
            self.assertEqual(result[kind]["record_limit"],100000)
            self.assertEqual(result[kind]["horizon_windows"],4993200)
            self.assertEqual(result[kind]["full_cadence_limit_seconds"],60000000)
            self.assertEqual(result[kind]["full_cadence_limit_days_floor"],694)
            self.assertEqual(result[kind]["horizon_excess_records"],4893200)

    def test_profile_drift_stops(self):
        with tempfile.TemporaryDirectory() as tmp:
            root=Path(tmp)
            for path in r.FILES.values():
                dest=root/path;dest.parent.mkdir(parents=True,exist_ok=True)
                dest.write_bytes((r.ROOT/path).read_bytes())
            module=root/r.FILES["module"]
            module.write_text(module.read_text().replace("m.k.ExportKnowledgeGenesis(ctx)","other(ctx)"))
            with self.assertRaises(ValueError):r.inspect(root)

    def test_capacity_bounds(self):
        for args in ((0,6,95),(100000,0,95),(100000,6,0),(True,6,95)):
            with self.assertRaises(ValueError):r.capacity(*args)
        self.assertEqual(r.capacity(100000,1,1)["horizon_windows"],315360)


if __name__=="__main__":unittest.main()
