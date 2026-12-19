import json
import subprocess
import sys
import unittest

import test_role_alignment as fixtures
from ai_core import DATA
from knowledge import role_definitions as rd
from pyramid_language import commitment


class DefinitionTests(unittest.TestCase):
    def setUp(self):
        self.f = fixtures.AlignmentTests()
        self.addCleanup(self.f.doCleanups)
        self.f.setUp()
        self.db = self.f.f.db
        self.add = self.f.f.add

    def result(self):
        probes = self.f.reports()
        self.db.execute("PRAGMA query_only=ON")
        return rd.build(self.db, self.f.review, probes)

    def mouse(self):
        return next(r for r in self.result()["rows"] if r["term"] == "mouse")

    def test_phrase(self):
        self.assertEqual(rd.phrase("Any mammal of the many rodent families."), "mammal")
        self.assertEqual(rd.phrase("A person who takes photographs."), "person")
        self.assertEqual(rd.phrase("A cable for an input device."), "cable")

    def test_skip(self):
        for text in ("Synonym of double bogey.", "A synonym of mouse.", "Not an animal.",
                     "The plural of cat.", "A form of mouse.", None):
            self.assertIsNone(rd.phrase(text))

    def test_unlinked(self):
        self.add(senses=[{}]*12 + [dict(glosses=["An input device used to move a pointer."])])
        item = self.mouse()["candidates"][0]
        self.assertEqual(item["references"], [[12,0]])
        self.assertEqual(item["qualifier_overlaps"], [
            dict(word="maus", position=2, previous="no_visible_requested_link")])

    def test_duplicates(self):
        self.add(senses=[dict(glosses=["An animal."])]*4)
        groups = self.mouse()["candidates"]
        self.assertEqual(len(groups), 1)
        self.assertEqual(len(groups[0]["references"]), 4)

    def test_case(self):
        self.add(word="MOUSE", senses=[dict(glosses=["An animal."])])
        self.assertEqual(self.mouse()["scanned_senses"], 0)

    def test_bounds(self):
        self.add(senses=[{}]*64 + [dict(glosses=["An animal."])])
        row = self.mouse()
        self.assertTrue(row["truncated"])
        self.assertEqual(row["candidates"], [])

    def test_exclusions(self):
        self.add(senses=[dict(form_of=[{}], glosses=["An animal."])])
        self.add(2, pos="verb", senses=[dict(glosses=["An animal."])])
        self.assertEqual(self.mouse()["candidates"], [])

    def test_changed(self):
        probes = self.f.reports()
        self.add()
        with self.assertRaises(ValueError):
            rd.build(self.db, self.f.review, probes)

    def test_empty(self):
        result = self.result()
        self.assertEqual(result["candidate_groups"], 0)
        self.assertFalse(result["alignment_verified"] or result["automatic_learning"])

    def test_cli(self):
        exam = self.f.f.exam
        cmd = [sys.executable, "-B", str(DATA.parent / "ai_core.py"), "--home",
               str(self.f.f.f.home), "role-exam", "definitions", "--exam-id", "new",
               "--prediction-sha256", exam.pin]
        report = json.loads(subprocess.check_output(cmd))
        self.assertEqual(report["alignment_sha256"], exam.f.stage("alignment", pin=exam.pin)["report_sha256"])
        self.assertEqual(report.pop("report_sha256"), commitment(report))
