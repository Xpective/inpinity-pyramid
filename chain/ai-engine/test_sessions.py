import unittest
from knowledge_memory import Memory
from curriculum.sessions import record_session
from curriculum.semantic import examine
from curriculum.adaptive import plan

class SessionTests(unittest.TestCase):
    def test_replay_and_conflict(self):
        m=Memory(":memory:")
        self.addCleanup(m.close)
        c={"schema":1,"tasks":[{"id":"a","answer":"word"}]}
        r=examine(c,{"a":"word"})
        first=record_session(m,"cycle-1",r)
        self.assertEqual(first,record_session(m,"cycle-1",r))
        with self.assertRaises(ValueError):
            record_session(m,"cycle-1",examine(c,{"a":"wrong"}))
        self.assertNotEqual(first,record_session(m,"cycle-2",r))
        self.assertEqual(m.checkpoint()["count"],2)
        result=plan(c,[("cycle-1",r),("cycle-1",r),("cycle-2",r)])
        self.assertEqual(result["unique_attempts"],2)
        self.assertEqual(result["state"]["a"]["streak"],2)

    def test_invalid_id(self):
        m=Memory(":memory:")
        self.addCleanup(m.close)
        with self.assertRaises(ValueError):
            record_session(m,"../bad",{})
