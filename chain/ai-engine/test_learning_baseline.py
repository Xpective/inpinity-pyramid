import unittest
from learning_baseline import split_words, Bigram, train_report

class BaselineTests(unittest.TestCase):
    def test_split(self):
        a,b=split_words(["word"+str(i) for i in range(100)])
        self.assertTrue(a and b)
        self.assertFalse(set(a)&set(b))
        self.assertEqual((a,b),split_words(list(reversed(a+b))))
    def test_training(self):
        words=["word"+str(i) for i in range(100)]
        r=train_report(words)
        self.assertEqual(r["train_words"]+r["test_words"],100)
        self.assertGreater(r["evaluation"]["perplexity"],0)
        self.assertEqual(Bigram().fit(words).artifact(),Bigram().fit(words[::-1]).artifact())
