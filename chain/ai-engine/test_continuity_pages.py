from copy import deepcopy
from pathlib import Path
import tempfile
import unittest

from knowledge import continuity as c, continuity_pages as p, celestial_lab


class ContinuityPagesTests(unittest.TestCase):
    def setUp(self):
        temp=tempfile.TemporaryDirectory()
        self.addCleanup(temp.cleanup)
        self.root=Path(temp.name)/"archive"
        raw=celestial_lab.CATALOG.read_bytes()
        self.params=dict(chain_id="study",genesis_root="a"*64,raw=raw,
                         catalogue_pin=celestial_lab.catalogue_pin(raw),
                         focus=c.FOCUS,slots=1000000,pattern=c.PATTERN)
        self.content=c.build_content(raw,self.params["catalogue_pin"],c.FOCUS,1000000,c.PATTERN)
        self.h=c.pin(c.CONTENT,self.content)

    def entries(self,ends,previous=None,content=None):
        obj=self.content if content is None else content
        h=c.pin(c.CONTENT,obj)
        out=[]
        for end in ends:
            previous=c.receipt("study","a"*64,str(end),h,previous)
            out.append({"passport":previous,"content":obj})
        return out

    def test_import_and_growth(self):
        old=c.append([],"",window_end="100",**self.params)
        first=p.import_v1(self.root,old,old[-1]["passport"]["passport_sha256"])
        second=p.append(self.root,self.entries(range(200,13000,100),first["tip"]),first["tail_page_sha256"])
        third=p.append(self.root,self.entries([13100,13200],second["tip"]),second["tail_page_sha256"])
        tip=third["tail_page_sha256"]
        r=p.verify(self.root,tip,window="100")
        self.assertEqual((r["pages"],r["passports"]),(3,131))
        self.assertEqual(r["selected"],old[0])
        self.assertEqual(len(list((self.root/"content").glob("*.json"))),1)
        self.assertEqual(len(list((self.root/"pages").glob("*.json"))),3)
        self.assertEqual(third["tip"]["change"],"unchanged")
        self.assertEqual(p.verify(self.root,tip,window="13100")["selected"]["passport"]["missing_windows_before"],"1")
        self.assertEqual(p.verify(self.root,first["tail_page_sha256"])["tip"],old[0]["passport"])
        with self.assertRaises(ValueError):
            p.verify(self.root,tip,window="13000")
        with self.assertRaises(ValueError):
            p.verify(self.root,tip,scan_limit=2)

    def test_changed_content_and_return(self):
        a=p.append(self.root,self.entries([100,200]))
        other=c.build_content(self.params["raw"],self.params["catalogue_pin"],c.FOCUS,5256000000,c.PATTERN)
        b=p.append(self.root,self.entries([300],a["tip"],other),a["tail_page_sha256"])
        d=p.append(self.root,self.entries([400],b["tip"]),b["tail_page_sha256"])
        self.assertEqual(len(list((self.root/"content").glob("*.json"))),2)
        self.assertEqual(d["tip"]["content_sha256"],a["tip"]["content_sha256"])
        self.assertNotEqual(d["tip"]["passport_sha256"],a["tip"]["passport_sha256"])
        self.assertEqual(p.verify(self.root,d["tail_page_sha256"])["passports"],4)

    def test_tamper_missing_and_retry(self):
        entries=self.entries([100])
        a=p.append(self.root,entries)
        self.assertEqual(p.append(self.root,entries),a)
        b=p.append(self.root,self.entries([200],a["tip"]),a["tail_page_sha256"])
        path=self.root/"pages"/(a["tail_page_sha256"]+".json")
        original=path.read_bytes()
        path.write_bytes(original+b"\n")
        with self.assertRaises(ValueError):
            p.verify(self.root,b["tail_page_sha256"])
        path.unlink()
        with self.assertRaises(ValueError):
            p.verify(self.root,b["tail_page_sha256"])
        path.write_bytes(original)
        self.assertEqual(p.verify(self.root,b["tail_page_sha256"])["passports"],2)
        blob=self.root/"content"/(self.h+".json")
        blob.unlink()
        with self.assertRaises(ValueError):
            p.verify(self.root,b["tail_page_sha256"])
        self.assertFalse(blob.exists())

    def test_forgery_and_bounds(self):
        a=p.append(self.root,self.entries([100]))
        bad=deepcopy(self.content)
        bad["flower_report"]["orbit_size"]=99
        with self.assertRaises(ValueError):
            p.append(self.root,self.entries([200],a["tip"],bad),a["tail_page_sha256"])
        with self.assertRaises(ValueError):
            p.append(self.root,self.entries([200]),a["tail_page_sha256"])
        with self.assertRaises(ValueError):
            p.append(self.root,self.entries(range(100,13000,100)))
        with self.assertRaises(ValueError):
            p.verify(self.root,"0"*64)


if __name__=="__main__":
    unittest.main()
