import unittest
from learning_center import load_entries, build_tasks
from linguistics.alphabets import profile
from curriculum.evaluation import evaluate
from knowledge.graph import lexical_graph
from knowledge.counterproof import compare_numeric
from curriculum.sentence_learning import exercise

class LearningCenterTests(unittest.TestCase):
    def test_graph(self):
        edges = lexical_graph(load_entries())
        self.assertTrue(edges)
        self.assertTrue(all(e["record"]["status"]=="unreviewed" for e in edges))

    def test_evaluation(self):
        tasks = build_tasks(load_entries())
        self.assertEqual(len(tasks),50)
        self.assertEqual(evaluate(tasks,{tasks[0]["id"]:"1"})["correct"],1)
        self.assertEqual(evaluate(tasks,{t["id"]:t["answer"] for t in tasks})["correct"],50)
        with self.assertRaises(ValueError):
            evaluate(tasks+tasks,{})

    def test_sentence(self):
        self.assertEqual(exercise("x",["a"],["noun"])["answer"],"noun")
        with self.assertRaises(ValueError):
            exercise("x",["a"],[])

    def test_counterproof(self):
        result = compare_numeric(profile("אב","he"),profile("ג","he"))
        self.assertTrue(result["same_value"])
        self.assertFalse(result["linguistic_relation_established"])

if __name__ == "__main__":
    unittest.main()
