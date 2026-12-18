import unittest
from curriculum.semantic import examine
from curriculum.consolidation import consolidate

class ConsolidationTests(unittest.TestCase):
    def test_resolution_and_relapse(self):
        c={"schema":1,"tasks":[{"id":"a","answer":"word"}]}
        bad=examine(c,{"a":"wrong"})
        good=examine(c,{"a":"word"})
        r=consolidate(c,[("one",bad),("two",bad),("three",good),("four",bad)])
        self.assertEqual(r["resolved_errors"],2)
        self.assertEqual(r["open_errors"],1)
        self.assertEqual(r["tasks"]["a"]["corrections"][0]["resolution"]["cycle"],3)
    def test_missing_and_replay(self):
        c={"schema":1,"tasks":[{"id":"a","answer":"word"}]}
        bad=examine(c,{"a":"wrong"})
        r=consolidate(c,[("one",bad),("one",bad),("two",examine(c,{}))])
        self.assertEqual(r["open_errors"],1)
        self.assertEqual(r["resolved_errors"],0)
        self.assertEqual(r["unique_attempts"],2)
