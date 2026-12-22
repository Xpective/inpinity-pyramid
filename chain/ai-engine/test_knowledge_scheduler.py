from pathlib import Path
import tempfile
import unittest

from knowledge import continuity as c, continuity_scheduler as s, continuity_pages as pages
from knowledge import continuity_index as idx, celestial_lab


class SchedulerTests(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root=Path(tmp.name)
        self.args=dict(network="study",genesis="a"*64,observed_tip=102,
                       archive_root=self.root/"archive",tail="",keeper_window=0,keeper_record="")
        raw=celestial_lab.CATALOG.read_bytes()
        self.content=dict(raw=raw,catalogue_pin=celestial_lab.catalogue_pin(raw),
                          focus=c.FOCUS,slots=1000000,pattern=c.PATTERN)

    def test_boundaries_and_no_backfill(self):
        for tip,window,action in ((0,0,"idle"),(100,0,"idle"),(101,0,"idle"),
                                  (102,100,"capture_current"),(201,100,"capture_current"),
                                  (202,200,"capture_current"),(502,500,"capture_current")):
            p=s.plan(**dict(self.args,observed_tip=tip))
            self.assertEqual(p["latest_eligible"],str(window))
            self.assertEqual(p["action"],action)
        args=dict(self.args,observed_tip=502)
        p=s.plan(**args)
        self.assertEqual(p["missing_capture_windows"],"4")
        self.assertFalse(self.args["archive_root"].exists())
        result=s.capture(p["plan_sha256"],**self.content,**args)
        self.assertEqual(result["tip"]["window_end"],"500")
        self.assertEqual(result["tip"]["missing_windows_before"],"4")
        self.assertFalse(result["historical_capture_verified"])
        self.assertEqual(pages.verify(args["archive_root"],result["tail_page_sha256"])["passports"],1)

    def test_capture_prepare_reconcile(self):
        p=s.plan(**self.args)
        a=s.capture(p["plan_sha256"],**self.content,**self.args)
        self.assertEqual(a,s.capture(p["plan_sha256"],**self.content,**self.args))
        args=dict(self.args,tail=a["tail_page_sha256"],observed_tip=302)
        p=s.plan(**args)
        self.assertEqual((p["action"],p["target_window"]),("prepare_existing","100"))
        index=self.root/"index.sqlite"
        m=idx.build(args["archive_root"],args["tail"],index)
        work=s.prepare(p["plan_sha256"],index_path=index,index_pin=m["index_sha256"],**args)
        self.assertTrue(work["semantic_replay_verified"])
        for flag in ("signed","broadcast","stored_on_chain","authority_assigned","observations_authenticated","active_knowledge"):
            self.assertFalse(work[flag])
        self.assertEqual(work,s.prepare(p["plan_sha256"],index_path=index,index_pin=m["index_sha256"],**args))
        with self.assertRaises(ValueError):
            s.prepare(p["plan_sha256"],index_path=index,index_pin="0"*64,**args)
        with self.assertRaises(ValueError):
            s.prepare(p["plan_sha256"],index_path=index,index_pin=m["index_sha256"],**dict(args,observed_tip=303))
        next_args=dict(args,keeper_window=100,keeper_record="b"*64)
        self.assertEqual(s.plan(**next_args)["target_window"],"300")
        self.assertEqual(s.plan(**dict(next_args,observed_tip=201))["action"],"idle")
        self.assertEqual(s.plan(**dict(next_args,keeper_window=200))["action"],"reconcile_archive")
        self.assertEqual(s.plan(**dict(args,tail=""))["action"],"capture_current")
        with self.assertRaises(ValueError):
            s.capture(p["plan_sha256"],**self.content,**args)
        with self.assertRaises(ValueError):
            s.plan(**dict(args,network="other"))
        with self.assertRaises(ValueError):
            s.plan(**dict(args,observed_tip=101))

    def test_invalid_observations(self):
        for override in ({"observed_tip":True},{"observed_tip":-1},{"keeper_window":100},
                         {"keeper_record":"a"*64},{"genesis":"bad"},{"tail":"b"*64},
                         {"network":"other chain"}):
            with self.assertRaises((ValueError,OSError)):
                s.plan(**dict(self.args,**override))
        p=s.plan(**self.args)
        with self.assertRaises(ValueError):
            s.capture(p["plan_sha256"],**self.content,**dict(self.args,observed_tip=103))
        self.assertFalse(self.args["archive_root"].exists())


if __name__=="__main__":
    unittest.main()
