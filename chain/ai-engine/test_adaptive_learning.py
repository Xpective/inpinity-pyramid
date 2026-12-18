import unittest
from curriculum.adaptive import plan
from curriculum.semantic import examine

class AdaptiveTests(unittest.TestCase):
    def setUp(self):
        self.c={"schema":1,"tasks":[{"id":"a","answer":"word"},{"id":"b","answer":"ratio"}]}
    def test_errors_and_missing(self):
        r=examine(self.c,{"a":"wrong"})
        s=plan(self.c,[r])
        self.assertEqual(s["state"]["a"]["errors"],1)
        self.assertEqual(s["state"]["b"]["attempts"],0)
        self.assertEqual(s["due_tasks"][0]["id"],"a")
    def test_spacing_and_dedup(self):
        r=examine(self.c,{"a":"word"})
        q=examine(self.c,{"a":"word","b":"ratio"})
        s=plan(self.c,[r,r,q])
        self.assertEqual(s["unique_attempts"],2)
        self.assertEqual(s["state"]["a"]["streak"],2)
        self.assertEqual([t["id"] for t in s["due_tasks"]],["b"])
    def test_tamper(self):
        r=examine(self.c,{"a":"word"})
        r["correct"]=99
        with self.assertRaises(ValueError):
            plan(self.c,[r])
