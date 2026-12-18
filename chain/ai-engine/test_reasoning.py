import tempfile
import unittest
from pathlib import Path
from knowledge import links, reasoning
from knowledge.learning_core import Core, transact


class ReasoningTests(unittest.TestCase):
    def setUp(self):
        self.core = Core()
        self.graph = links.Graph()
        self.text = "Anna Meier ist Autorin."
        self.lesson = dict(id="one", source="me", language="de", word="Anna",
                           task="sense", sentence=self.text, label="name")
        self.core.apply(self.lesson)
        self.statement = links.edge("de", "Anna Meier", "ist", "de", "Autorin.", "me", "example",
                                    sentence=self.text, focus="Anna", dna="a"*64)
        self.graph.append(self.statement)
        self.ref = links.edge("de", "Anna", "refers_to", "de", "Anna Meier", "me", "review",
                              sentence=self.text)

    def cases(self):
        return reasoning.build(self.core, self.graph, "Anna")["cases"]

    def test_only_question(self):
        self.assertEqual(len(self.cases()), 1)
        self.assertEqual(self.cases()[0]["lesson_ids"], ["one"])
        self.assertEqual(self.cases()[0]["status"], "hypothesis")

    def test_transfer(self):
        self.graph.append(self.ref)
        question, transfer = self.cases()
        self.assertEqual(question["status"], "recorded")
        self.assertEqual(transfer["value"], "Autorin.")
        self.assertEqual(transfer["premise_versions"], [2, 1])
        self.assertEqual(transfer["status"], "hypothesis")

    def test_deny_and_withdraw(self):
        denial = dict(self.ref, stance="denies")
        self.graph.append(denial)
        self.assertEqual(self.cases()[0]["status"], "blocked")
        self.graph.append(dict(denial, stance="withdraw"))
        self.assertEqual(self.cases()[0]["status"], "hypothesis")

    def test_counter_punctuation(self):
        self.graph.append(self.ref)
        self.graph.append(links.edge("de", "Anna", "ist", "de", "Autorin", "other", "example",
                                     stance="denies", sentence=self.text[:-1]))
        self.assertEqual(self.cases()[1]["counter_versions"], [3])
        self.assertEqual(self.cases()[1]["status"], "blocked")

    def test_premise_conflict(self):
        self.graph.append(self.ref)
        self.graph.append(dict(self.statement, source="other", stance="denies"))
        self.assertEqual([c["status"] for c in self.cases()], ["blocked", "blocked"])

    def test_no_context_leak(self):
        self.graph.append(dict(self.ref, sentence="Anna Meier spricht."))
        self.assertEqual(len(self.cases()), 1)
        self.core.apply(dict(self.lesson, id="two", source="other", label="other"))
        self.assertEqual(self.cases(), [])

    def test_number_never_a_premise(self):
        self.graph.append(links.edge("de", "Anna", "script_form", "grc", "Ἰησοῦς", "me", "sample"))
        self.assertEqual(self.cases()[0]["premise_versions"], [1])
        self.assertEqual(len(self.cases()), 1)

    def test_class_rules(self):
        for a, p, b in [("A", "instance_of", "B"), ("B", "subclass_of", "C"), ("C", "subclass_of", "D")]:
            self.graph.append(links.edge("en", a, p, "en", b, "test", "example"))
        cases = reasoning.build(self.core, self.graph, "A")["cases"]
        self.assertEqual([c["value"] for c in cases], ["C"])

    def test_review(self):
        with tempfile.TemporaryDirectory() as d:
            network = Path(d) / "links.sqlite"
            links.load(network, self.statement)
            lessons = Path(d) / "lessons.sqlite"
            core, _ = transact(lessons, [self.lesson])
            def run(answer):
                return reasoning.run(network, core, "Anna", "me", lambda _: answer, lambda _: None)
            self.assertFalse(run("")["saved"])
            self.assertEqual(run("ja")["version"], 2)
            with self.assertRaises(ValueError):
                run("ja")
            self.assertEqual(len(links.load(network).events), 2)
            self.assertEqual(transact(lessons)[0].head, core.head)

    def test_stale_review(self):
        with tempfile.TemporaryDirectory() as d:
            network = Path(d) / "links.sqlite"
            links.load(network, self.statement)
            core, _ = transact(Path(d) / "lessons.sqlite", [self.lesson])
            def update(_):
                links.load(network, dict(self.statement, stance="withdraw"))
                return "ja"
            with self.assertRaises(ValueError):
                reasoning.run(network, core, "Anna", "me", update, lambda _: None)
