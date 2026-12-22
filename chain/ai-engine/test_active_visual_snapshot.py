from copy import deepcopy
import json
from pathlib import Path
import shutil
import tempfile
import unittest

from knowledge import visual_memory as vm, visual_snapshot as v, active_snapshot as local


class VisualSnapshotTests(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root=Path(tmp.name)
        self.home=self.root/"original"
        self.mask=("1"*16+"0"*16)*32
        self.vector=[80,30,60,255]*16

    def observe(self,key,home=None):
        return vm.process(home or self.home,dict(op="observe",id=key*64,mask=self.mask,
                    vector=self.vector,template="Rechteck"))

    def correct(self,image,word,home=None):
        return vm.process(home or self.home,dict(op="review",id=image["id"],revision=image["revision"],
                    language="de",word=word,verdict="correct",confirm=True,note="Fixture"))

    def fixture(self):
        self.correct(self.observe("a"),"Buch")
        self.correct(self.observe("a"),"Heft")
        deleted=self.correct(self.observe("b"),"Test")
        vm.process(self.home,dict(op="forget",id=deleted["id"],revision=deleted["revision"],confirm=True))
        self.observe("c")
        return self.home/"visual-memory/examples.sqlite"

    def test_server_restore_and_watermark(self):
        db=self.fixture()
        snap=v.capture(db)
        pin=snap["snapshot_sha256"]
        self.assertEqual(snap["server"]["review_sequence"],3)
        self.assertEqual(snap["server_derived"]["stats"]["steps"],2)
        path=self.root/"private.json"
        local.write_new(path,snap)
        recovered=self.root/"recovered"
        report=v.restore(local.read(path),pin,recovered)
        self.assertFalse(report["historical_review_replay_verified"])
        self.assertFalse(report["live_activation"])
        copy=recovered/"visual-memory/examples.sqlite"
        self.assertEqual(v.capture(copy),snap)
        query=dict(op="motif",word="Heft",language="de")
        self.assertEqual(vm.process(self.home,query),vm.process(recovered,query))
        self.assertEqual(self.observe("c")["suggestion"],self.observe("c",recovered)["suggestion"])
        a=self.correct(self.observe("c"),"Heft")
        b=self.correct(self.observe("c",recovered),"Heft",recovered)
        self.assertEqual(a["history"][0]["seq"],4)
        self.assertEqual(b["history"][0]["seq"],4)
        with self.assertRaises(FileExistsError):
            v.restore(snap,pin,recovered)
        bad=deepcopy(snap);bad["server"]["images"][0]["vector"]="[]"
        with self.assertRaises(ValueError):
            v.restore(bad,pin,self.root/"failed")
        self.assertFalse((self.root/"failed").exists())
        with self.assertRaises(ValueError):
            v.verify(snap,"0"*64)
        with self.assertRaises(ValueError):
            v.capture(self.root/"missing")

    @unittest.skipUnless(shutil.which("node"),"existing Vision validator requires Node")
    def test_browser_and_combined_package(self):
        export=self.root/"browser.json"
        rows=[dict(id=str(i+1)*64,word="Testwürfel",language="de",
                   vector=self.vector,mask=self.mask,view={"object":"Testwürfel-01","direction":direction})
              for i,direction in enumerate(("front","side","top"))]
        export.write_text(json.dumps({"schema":"inpinity-visual-examples-v1","examples":rows}))
        browser=v.capture(browser_path=export)
        self.assertEqual(browser["browser_examples"],3)
        self.assertIsNone(browser["server"])
        snap=v.capture(self.fixture(),export)
        recovered=self.root/"combined"
        v.restore(snap,snap["snapshot_sha256"],recovered)
        self.assertEqual(v.capture(recovered/"visual-memory/examples.sqlite",
                                   recovered/"inpinity-bildwissen.json"),snap)
        self.assertEqual([r["view"]["direction"] for r in snap["browser"]["examples"]],
                         ["front","side","top"])
        bad=deepcopy(snap);bad["browser"]["examples"][0]["mask"]="0"*1024
        with self.assertRaises(ValueError):
            v.verify(bad,snap["snapshot_sha256"])


if __name__=="__main__":
    unittest.main()
