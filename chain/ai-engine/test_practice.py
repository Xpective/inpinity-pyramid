"""Synthetic regressions for bounded, explicitly reviewed practice."""
import json
from contextlib import redirect_stdout
from io import StringIO
from pathlib import Path
import tempfile
import sqlite3
import unittest
from unittest.mock import patch

import ai_core
from knowledge import learning_core, practice


class PracticeTests(unittest.TestCase):
    def setUp(self):
        self.packet, self.lookup = practice.fixtures()
        work = tempfile.TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.root = Path(work.name)
        self.path = self.root / "lessons.sqlite"

    def plan(self, lookup=None):
        return practice.prepare(learning_core.transact(self.path)[0], self.packet,
                                lookup or self.lookup)

    def review(self, *answers, number=1, plan=None, pin=None, lookup=None):
        plan = self.plan() if plan is None else plan
        replies = iter(answers)
        return practice.review(self.path, lookup or self.lookup, plan, number,
                               plan["plan_sha256"] if pin is None else pin,
                               "reviewer", lambda _: next(replies), lambda _: None)

    def test_preview_no_write(self):
        a = self.plan()
        self.assertEqual(a, self.plan())
        self.assertEqual(a["counts"]["ready_for_review"], 2)
        self.assertEqual(list(self.root.iterdir()), [])
        self.assertFalse(a["automatic_learning"])

    def test_confirmed_learning(self):
        r = self.review("1", "ja")
        self.assertEqual(r["lesson_version_after"], 1)
        core = learning_core.transact(self.path)[0]
        self.assertEqual(core.predict("sense", "de", "Bank", "Auf der Bank sitzen wir")["answer"], "Sitzplatz")
        self.assertEqual(self.plan()["counts"]["already_labeled"], 1)

    def test_skip_and_decline(self):
        self.review("")
        self.review("1", "nein")
        self.assertFalse(self.path.exists())

    def test_stale_plan_pin(self):
        with self.assertRaisesRegex(ValueError, "plan changed"):
            self.review(pin="0"*64)
        self.assertFalse(self.path.exists())

    def test_stale_ledger(self):
        p = self.plan()
        self.review("1", "ja")
        with self.assertRaises(ValueError):
            self.review(plan=p, number=2)
        self.assertEqual(len(learning_core.transact(self.path)[0].events), 1)

    def test_dictionary_changed_before_dialog(self):
        p = self.plan()
        def changed(*args):
            return dict(self.lookup(*args), dna_sha256="b"*64)
        with self.assertRaisesRegex(ValueError, "dictionary changed"):
            self.review(plan=p, lookup=changed)
        self.assertFalse(self.path.exists())

    def test_dictionary_changed_after_selection(self):
        p = self.plan()
        args = ("de", "Bank", "Auf der Bank sitzen wir")
        reports = iter([self.lookup(*args), dict(self.lookup(*args), dna_sha256="b"*64)])
        with self.assertRaisesRegex(ValueError, "dictionary changed"):
            self.review("1", "ja", plan=p, lookup=lambda *_: next(reports))
        self.assertFalse(self.path.exists())

    def test_known_not_overwritten(self):
        self.review("1", "ja")
        with self.assertRaisesRegex(ValueError, "not eligible"):
            self.review()
        self.assertEqual(len(learning_core.transact(self.path)[0].events), 1)

    def test_conflict_not_overwritten(self):
        self.review("1", "ja")
        core = learning_core.transact(self.path)[0]
        lesson = next(iter(core.events.values()))
        learning_core.transact(self.path, [dict(lesson, id="other", source="other", label="other")])
        self.assertEqual(self.plan()["counts"]["lesson_conflict"], 1)
        with self.assertRaisesRegex(ValueError, "not eligible"):
            self.review()

    def test_no_candidates(self):
        p = self.plan(lambda *_: {"candidates": []})
        self.assertEqual(p["counts"]["no_candidates"], 2)
        with self.assertRaisesRegex(ValueError, "not eligible"):
            self.review(plan=p)

    def test_invalid_packet(self):
        self.packet["contexts"][0]["label"] = "answer"
        with self.assertRaises(ValueError):
            self.plan()
        del self.packet["contexts"][0]["label"]
        self.packet["contexts"].append(dict(self.packet["contexts"][0], id="duplicate"))
        with self.assertRaisesRegex(ValueError, "duplicate"):
            self.plan()

    def test_invalid_number(self):
        for n in (0, 3, True):
            with self.assertRaises(ValueError):
                self.review(number=n)

    def test_file_preview_and_required_review_pin(self):
        f = self.root / "packet.json"
        f.write_text(json.dumps(self.packet), encoding="utf-8")
        self.assertEqual(practice.run(self.path, self.lookup, f), self.plan())
        with self.assertRaisesRegex(ValueError, "pin and source"):
            practice.run(self.path, self.lookup, f, number=1)
        self.assertEqual(set(self.root.iterdir()), {f})

    def test_word_dna_rejections_and_unexpected_failure(self):
        for message, code in (("missing lexical evidence", "missing_lexical_evidence"),
                              ("unknown surface", "unknown_surface"),
                              ("context repeats a source example", "source_example_overlap")):
            def lookup(*args):
                if args[2] == self.packet["contexts"][0]["sentence"]:
                    raise ValueError(message)
                return self.lookup(*args)
            p = self.plan(lookup)
            self.assertEqual(p["counts"]["no_candidates"], 1)
            self.assertEqual(p["counts"]["ready_for_review"], 1)
            self.assertEqual(p["contexts"][0]["dictionary_issue"], code)
        def unexpected(*args):
            raise ValueError("unexpected failure")
        with self.assertRaisesRegex(ValueError, "unexpected failure"):
            self.plan(unexpected)

    def test_real_dictionary_read_only(self):
        dbpath = self.root / "dictionaries.sqlite"
        db = sqlite3.connect(dbpath)
        with db:
            db.execute("CREATE TABLE dictionary_sources(id,digest,language,attribution)")
            db.execute("CREATE TABLE dictionary_entries(source,line,normalized,payload)")
            db.execute("INSERT INTO dictionary_sources VALUES('s','digest','de','synthetic credit')")
            data = dict(word="Bank", pos="noun", senses=[dict(glosses=["Sitzplatz"]),
                                                        dict(glosses=["Geldinstitut"])])
            db.execute("INSERT INTO dictionary_entries VALUES('s',1,?,?)",
                       ("bank", json.dumps(data)))
        db.close()
        raw = dbpath.read_bytes()
        def lookup(*args):
            return ai_core.dictionary(dbpath, *args)
        p = self.plan(lookup)
        self.assertEqual(p["counts"]["ready_for_review"], 2)
        args = ("de", "Bank", "Auf der Bank sitzen wir")
        expected = lookup(*args)["candidates"][0]["sense"]
        r = self.review("1", "ja", plan=p, lookup=lookup)
        self.assertEqual(r["lesson_version_after"], 1)
        core = learning_core.transact(self.path)[0]
        self.assertEqual(core.predict("sense", *args)["answer"], expected)
        self.assertEqual(dbpath.read_bytes(), raw)

    def test_public_training_packet(self):
        packet = json.loads((ai_core.DATA / "practice_de_v1.json").read_text(encoding="utf-8"))
        self.assertEqual(len(practice.contexts(packet)), 12)

    def test_demo_learning_and_transfer(self):
        r = practice.demo()
        self.assertEqual(r["lesson_version"], 2)
        self.assertEqual(r["counts"]["already_labeled"], 2)
        self.assertEqual(r["example_predictions"], ["Sitzplatz", "Geldinstitut"])
        self.assertEqual(r["competence_attestation"], "not_performed")

    def test_cli_demo_isolated(self):
        out = StringIO()
        with patch("sys.argv", ["ai_core.py", "--home", str(self.root), "practice", "--demo"]), redirect_stdout(out):
            ai_core.main()
        self.assertEqual(json.loads(out.getvalue()), practice.demo())
        self.assertEqual(list(self.root.iterdir()), [])
