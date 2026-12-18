import json
import sqlite3
import unittest

from knowledge.word_dna import build, verify
from pyramid_language import commitment


class DnaTests(unittest.TestCase):
    def setUp(self):
        db = sqlite3.connect(":memory:")
        self.addCleanup(db.close)
        db.execute("CREATE TABLE dictionary_sources(id,digest,language,attribution)")
        db.execute("CREATE TABLE dictionary_entries(source,line,normalized,payload)")
        db.execute("INSERT INTO dictionary_sources VALUES('s','digest','de','credit')")
        entry = {"word": "Bank", "pos": "noun", "forms": [{"form": "Bänke"}],
                 "etymology_text": "text", "sounds": [{"ipa": "baŋk"}],
                 "senses": [{"examples": [{"text": t}]} for t in ("im Park", "Geld einzahlen")]}
        db.execute("INSERT INTO dictionary_entries VALUES('s',1,'bank',?)", (json.dumps(entry),))
        self.args = (db, "Bank", "de", ["en"])

    def test_replay(self):
        r = build(*self.args)
        verify(r, *self.args)
        layers = r["layers"]
        self.assertEqual(layers["morphology"]["sense_graph_sha256"], commitment(layers["senses"]))
        self.assertEqual(len(layers["inventory"]["sense_ids"]), 2)
        self.assertEqual(layers["review"]["claims"], [])
        layers["roots"]["entries"][0]["origin"]["line"] = 9
        r["layer_sha256"]["roots"] = commitment(layers["roots"])
        with self.assertRaises(ValueError):
            verify(r, *self.args)

    def test_form_context(self):
        c = build(*self.args, sentence="Bänke im Park", surface="Bänke")["layers"]["context"]
        self.assertEqual(c["suggestion"], c["candidates"][0]["sense"])
        self.assertEqual(len(c["form_nodes"]), 1)

    def test_abstain(self):
        for sentence in ("Bank", "Bank Park Geld", "Bank Bank Park"):
            self.assertIsNone(build(*self.args, sentence=sentence)["layers"]["context"]["suggestion"])

    def test_leakage_and_bounds(self):
        for sentence in ("im Park", "Bank" * 2000):
            with self.assertRaises(ValueError):
                build(*self.args, sentence=sentence)
        with self.assertRaisesRegex(ValueError, "repeats"):
            self.repeat()

    def repeat(self):
        self.args[0].execute("UPDATE dictionary_entries SET payload=replace(payload,'im Park','Bank im Park')")
        build(*self.args, sentence="Bank im Park!")

    def test_missing(self):
        with self.assertRaises(ValueError):
            build(self.args[0], "Liebe", "de", ["en"])

    def test_cli_and_observed_commitments(self):
        import subprocess
        import sys
        import tempfile
        from pathlib import Path
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "fixture.sqlite"
            db = sqlite3.connect(path)
            db.execute("CREATE TABLE dictionary_sources(id,digest,language,attribution)")
            db.execute("CREATE TABLE dictionary_entries(source,line,normalized,payload)")
            probes = [
                ("Liebe", "de", 3, ["en","el","grc","he","ru"],
                 "60c65a89b6c707357c45f8ca9fb770fa48ae2052fd5318f8b8620fa96a49b4f0"),
                ("λόγος", "grc", 1, ["en","de"],
                 "7217da06c0487b92d759028623f046f1c5e261f65d125eae75df740f1165f927"),
                ("שלום", "he", 4, ["en","de"],
                 "96617f61916a433a33ec2c4670ca54855ccdf26a7a20dd28110bbe62345bd932")]
            for word, lang, count, _, _ in probes:
                db.execute("INSERT INTO dictionary_sources VALUES(?,?,?,?)", (lang, "d", lang, "fixture"))
                for i in range(count):
                    db.execute("INSERT INTO dictionary_entries VALUES(?,?,?,?)",
                               (lang, i, word.casefold(), json.dumps({"word": word})))
            db.commit()
            db.close()
            original = path.read_bytes()
            for word, lang, count, targets, expected in probes:
                args = ["--db", str(path), "--output", tmp, "--word", word, "--language", lang]
                for t in targets:
                    args.extend(["--target", t])

                def run(script, *extra):
                    cmd = [sys.executable, "-B", str(Path(__file__).with_name(script)), *args, *extra]
                    return subprocess.run(cmd, check=True, capture_output=True, text=True)

                rel = run("word_relations_lab.py", "--diagnose")
                self.assertEqual(len(json.loads(rel.stderr)["entries"]), count)
                self.assertEqual(json.loads(rel.stdout)["sha256"], expected)
                dna = json.loads(run("word_dna_lab.py").stdout)
                self.assertEqual(dna["layer_sha256"]["relations"], expected)
                self.assertIsNone(dna["conflicts"])
                artifact = Path(tmp) / (dna["sha256"] + ".json")
                replay = run("word_dna_lab.py", "--verify", str(artifact))
                self.assertTrue(json.loads(replay.stdout)["verified"])
            self.assertEqual(original, path.read_bytes())

    def test_external_cases(self):
        from knowledge.word_dna import evaluate
        report = build(*self.args)
        sid = report["layers"]["context"]["candidates"][0]["sense"]
        case = dict(source="external", locator="1", sentence="Bank im Park", surface="Bank", expected=sid)
        result = evaluate(report, [case, dict(case, sentence="Bank Geld"), dict(case, sentence="Bank")])
        self.assertEqual(result["counts"], {"correct": 1, "incorrect": 1, "abstain": 1})
        for cases in ([case, case], [dict(case, source="s")], [dict(case, expected="wrong")],
                      [dict(case, sentence="im Park")]):
            with self.assertRaises(ValueError):
                evaluate(report, cases)
