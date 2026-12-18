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

    def add_class_edges(self, triples):
        for a, predicate, b in triples:
            self.graph.append(links.edge("en", a, predicate, "en", b, "test", "example"))

    def test_direct_conclusion_not_a_premise(self):
        self.add_class_edges([("A", "instance_of", "B"), ("B", "subclass_of", "C")])
        self.graph.append(links.edge("en", "A", "instance_of", "en", "C", "other", "direct"))
        case, = reasoning.build(self.core, self.graph, "A")["cases"]
        self.assertEqual(case["value"], "C")
        self.assertEqual(set(case["premise_versions"]), {2, 3})
        self.assertEqual(case["direct_versions"], [4])
        self.assertEqual(case["status"], "recorded")
        self.assertTrue(set(case["premise_versions"]).isdisjoint(case["direct_versions"]))

    def test_multiple_class_targets_keep_matching_premises(self):
        self.add_class_edges([("A", "instance_of", "B"), ("A", "instance_of", "C"),
                              ("B", "subclass_of", "D"), ("C", "subclass_of", "E")])
        cases = {c["value"]: set(c["premise_versions"])
                 for c in reasoning.build(self.core, self.graph, "A")["cases"]}
        self.assertEqual(cases, {"D": {2, 4}, "E": {3, 5}})

    def test_denial_only_relation_cannot_borrow_support(self):
        self.graph.append(links.edge("en", "A", "instance_of", "en", "B",
                                     "test", "example", stance="denies"))
        self.add_class_edges([("A", "instance_of", "D"), ("B", "subclass_of", "C")])
        self.assertEqual(reasoning.build(self.core, self.graph, "A")["cases"], [])

    def test_multiple_reference_targets_keep_matching_premises(self):
        graph = links.Graph()
        for a, predicate, b in [("A", "refers_to", "B"), ("A", "refers_to", "C"),
                                ("B", "ist", "D"), ("C", "ist", "E")]:
            graph.append(links.edge("en", a, predicate, "en", b, "test", "example",
                                    sentence="shared scope"))
        cases = {c["value"]: set(c["premise_versions"])
                 for c in reasoning.build(self.core, graph, "A")["cases"]}
        self.assertEqual(cases, {"D": {1, 3}, "E": {2, 4}})

    def test_valid_alternative_derivations_still_merge(self):
        self.add_class_edges([("A", "instance_of", "B"), ("B", "subclass_of", "D"),
                              ("A", "instance_of", "C"), ("C", "subclass_of", "D")])
        self.graph.append(links.edge("en", "A", "instance_of", "en", "B", "other", "support"))
        self.graph.append(links.edge("en", "A", "instance_of", "en", "D", "other", "direct"))
        case, = reasoning.build(self.core, self.graph, "A")["cases"]
        self.assertEqual(case["value"], "D")
        self.assertEqual(set(case["premise_versions"]), {2, 3, 4, 5, 6})
        self.assertEqual(case["direct_versions"], [7])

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
