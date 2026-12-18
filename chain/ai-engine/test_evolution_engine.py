import unittest
from evolution_engine import evolve,NGram
from learning_baseline import train_report,split_words,Bigram
from pyramid_language import commitment
from knowledge.repetition import review

class EvolutionTests(unittest.TestCase):
    def test_comparable(self):
        words=["word"+str(i) for i in range(100)]
        baseline=train_report(words)
        baseline.update(language="en",words_sha256=commitment(words),model_sha256=commitment(baseline["artifact"]))
        result=evolve(words,baseline,3)
        self.assertEqual(result["reference"]["tokens"],result["evaluation"]["tokens"])
        self.assertEqual(result["parent_report"],commitment(baseline))
        with self.assertRaises(ValueError):
            evolve(words+["extra"],baseline,3)
    def test_order_two(self):
        train,test=split_words(["word"+str(i) for i in range(100)])
        self.assertEqual(NGram(2).fit(train).score(test),Bigram().fit(train).score(test))
    def test_review(self):
        a=review(None,True,10)
        b=review(a,True,12)
        self.assertEqual(b["due_day"],16)
        self.assertEqual(review(b,False,16)["streak"],0)
        with self.assertRaises(ValueError):
            review(b,True,11)
