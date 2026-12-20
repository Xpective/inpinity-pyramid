import json
from pathlib import Path
import sqlite3
import tempfile
import unittest
from contextlib import closing

from knowledge import coach_workers, learning_core, project_review, skill_tree, word_coach
from pyramid_language import commitment


class ReviewTests(unittest.TestCase):
    def test_cross_check_two_memories_and_lexicon(self):
        with tempfile.TemporaryDirectory() as root:
            home = Path(root)
            with closing(sqlite3.connect(home/"dictionaries.sqlite")) as db, db:
                db.execute("CREATE TABLE dictionary_sources(id,digest,language,attribution)")
                db.execute("CREATE TABLE dictionary_entries(source,line,normalized,payload)")
                db.execute("INSERT INTO dictionary_sources VALUES('s','digest','de','credit')")
                data = dict(word="Maus", senses=[dict(glosses=["Tier"]), dict(glosses=["Eingabegerät"])])
                db.execute("INSERT INTO dictionary_entries VALUES('s',1,'maus',?)", (json.dumps(data),))
            path = home/"test.txt"
            path.write_text("Die Maus ist ein Tier.", encoding="utf-8")
            word_coach.index_book(home, path, "Test")
            def ask(sentence):
                return word_coach.explain(home, "de", "Maus", sentence)
            wrong = ask("Maus")["options"][1]["id"]
            r = ask("Die Maus ist ein Tier.")
            word_coach.explain(home, "de", "Maus", r["sentence"], pin=r["preview"], choice=wrong)
            report = ask("Maus")
            self.assertEqual(report["review"]["focus"], 0)
            self.assertEqual(report["review"]["decision"], "Abweichendes Buchbeispiel prüfen")
            self.assertFalse(report["learning_mutated"])
            self.assertEqual(report["experience_count"], 1)
            self.assertEqual(ask("Maus")["review"], report["review"])

    def test_remove_context_without_relearning(self):
        with tempfile.TemporaryDirectory() as root:
            home = Path(root)
            args = (home, "de", "Maus", "Die Maus frisst.")
            r = word_coach.explain(*args)
            word_coach.explain(*args, pin=r["preview"], experience="Tier")
            check = word_coach.explain(home, "de", "Maus", "Die Maus frisst Käse.")
            self.assertEqual(check["review"]["probes"], [
                dict(worker="Persönliche Erfahrung", cue="frisst", outcome="keine Zuordnung")])
            self.assertEqual(check["experience_count"], 1)
            self.assertFalse(check["learning_mutated"])
            self.assertFalse(word_coach.explain(*args)["review"]["probes"])

    def test_notes_are_not_votes(self):
        result = coach_workers.compare(dict(sense_id="a", ambiguous=False),
                                       dict(answer=None, reason="unknown"),
                                       dict(answer="note:b", reason="context"), {"a","b"})
        self.assertEqual(result, "Vermutung aus ähnlichem Kontext")

    def test_demo_cannot_authorize(self):
        skills = skill_tree.demo()["skill_tree"]
        r = project_review.review(skills, "dialog", "de", demo=True)
        self.assertEqual(r["requirements"][0]["counts"]["correct_answer"], 1)
        self.assertEqual(r["decision"], "blocked")
        self.assertEqual(r["mode"], "synthetic")
        self.assertEqual(r.pop("report_sha256"), commitment(r))
        other = project_review.review(skills, "dialog", "he", demo=True)
        self.assertIsNone(other["requirements"][0]["counts"])

    def test_prerequisite_order(self):
        skills = skill_tree.build(learning_core.Core())
        for project in project_review.PROJECTS:
            r = project_review.review(skills, project, "de")
            seen = set()
            for item in r["requirements"]:
                self.assertTrue(set(item["prerequisites"]) <= seen)
                self.assertNotIn(item["skill"], seen)
                seen.add(item["skill"])
            self.assertIn("guardian.integrity_review", seen)
            self.assertEqual(r["authorization"], "none")
            self.assertFalse(r["executed"])
        for request in [("other","de"), ("dialog","unknown")]:
            with self.assertRaises(ValueError):
                project_review.review(skills, *request)

    def test_project_cli_keeps_demo_separate(self):
        from contextlib import redirect_stdout
        from io import StringIO
        from unittest.mock import patch
        import ai_core
        with tempfile.TemporaryDirectory() as work:
            for args in (["--demo"], []):
                out = StringIO()
                command = ["ai_core.py", "--home", work, "project-review", "--project", "dialog", *args]
                with patch("sys.argv", command), redirect_stdout(out):
                    ai_core.main()
                result = json.loads(out.getvalue())
                self.assertEqual(result["mode"], "synthetic" if args else "local")
                self.assertEqual(result["decision"], "blocked")
            self.assertFalse(list(Path(work).iterdir()))
