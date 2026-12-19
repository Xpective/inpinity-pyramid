import unittest
from reward_sim import Vault, demo, question_id, OPERATOR, REVIEWER, HUMAN, DAY


def open_task(v, i=0, at=1, expires=None):
    expires = at + 2*DAY if expires is None else expires
    q, rubric = f"Question {i}", "Explain with evidence"
    uid = question_id(q, rubric, expires)
    v.apply(dict(op="open", actor=OPERATOR, at=at, id=uid,
                 question=q, rubric=rubric, expires=expires))
    return uid


def act(v, uid, op, actor, at, **extra):
    return v.apply(dict(op=op, actor=actor, id=uid, at=at, **extra))


def approve(v, uid, i=0, at=2):
    act(v, uid, "submit", HUMAN, at, answer=f"Answer {i}")
    act(v, uid, "review", REVIEWER, at, decision="approved", note="Reviewed fixture")


class RewardTests(unittest.TestCase):
    def test_demo_and_replay(self):
        d = demo()
        self.assertEqual((d["available"], d["reserved"], d["paid"]), (99, 0, 1))
        self.assertTrue(d["replay_verified"])
        self.assertFalse(d["real_payment"])
        self.assertFalse(d["learning_mutated"])

    def test_reserve_and_cancel(self):
        v = Vault()
        uid = open_task(v)
        self.assertEqual(v.report()["reserved"], 1)
        act(v, uid, "cancel", OPERATOR, 2)
        self.assertEqual(v.report()["available"], 100)
        self.assertEqual(Vault(v.events).report(), v.report())

    def test_review_and_duplicate_settlement(self):
        v = Vault()
        uid = open_task(v)
        with self.assertRaisesRegex(ValueError, "approval"):
            act(v, uid, "settle", OPERATOR, 2)
        approve(v, uid)
        act(v, uid, "settle", OPERATOR, 3)
        before = v.report()
        with self.assertRaisesRegex(ValueError, "terminal"):
            act(v, uid, "settle", OPERATOR, 4)
        self.assertEqual(v.report(), before)

    def test_wrong_role_and_duplicate_contribution(self):
        v = Vault()
        uid, other = open_task(v, 1), open_task(v, 2)
        act(v, uid, "submit", HUMAN, 2, answer="A valid answer")
        with self.assertRaisesRegex(ValueError, "role"):
            act(v, uid, "review", HUMAN, 2, decision="approved", note="Self review")
        with self.assertRaisesRegex(ValueError, "duplicate contribution"):
            act(v, other, "submit", HUMAN, 2, answer=" A VALID  answer ")
        with self.assertRaisesRegex(ValueError, "role"):
            act(v, uid, "settle", "fixture-ai", 3)

    def test_expiry_and_rejection(self):
        v = Vault()
        uid = open_task(v, 1, expires=10)
        other = open_task(v, 2, expires=10)
        act(v, other, "submit", HUMAN, 2, answer="Not adequate")
        act(v, other, "review", REVIEWER, 3, decision="rejected", note="Missing evidence")
        with self.assertRaisesRegex(ValueError, "expired"):
            act(v, uid, "submit", HUMAN, 10, answer="Too late")
        act(v, uid, "expire", OPERATOR, 10)
        self.assertEqual(v.report()["available"], 100)

    def test_clarification(self):
        v = Vault()
        uid = open_task(v)
        act(v, uid, "submit", HUMAN, 2, answer="First version")
        act(v, uid, "review", REVIEWER, 3, decision="clarification", note="More context")
        self.assertEqual(v.report()["reserved"], 1)
        approve(v, uid, 1, 4)
        act(v, uid, "settle", OPERATOR, 5)
        self.assertEqual(v.report()["paid"], 1)

    def test_daily_limit_and_next_day(self):
        v = Vault()
        for i in range(11):
            uid = open_task(v, i, 1)
            approve(v, uid, i, 1)
            if i < 10:
                act(v, uid, "settle", OPERATOR, 1)
        before = v.report()
        with self.assertRaisesRegex(ValueError, "daily limit"):
            act(v, uid, "settle", OPERATOR, 2)
        self.assertEqual(v.report(), before)
        act(v, uid, "settle", OPERATOR, DAY)
        self.assertEqual(v.report()["paid"], 11)

    def test_insufficient_and_replay(self):
        v = Vault()
        for i in range(100):
            open_task(v, i)
        with self.assertRaisesRegex(ValueError, "insufficient"):
            open_task(v, 100)
        self.assertEqual(Vault(v.events).report(), v.report())

    def test_invalid_id_and_time(self):
        v = Vault()
        uid = open_task(v)
        with self.assertRaisesRegex(ValueError, "time"):
            act(v, uid, "cancel", OPERATOR, 0)
        e = v.events[0]
        e["id"] = "0"*64
        with self.assertRaisesRegex(ValueError, "ID mismatch"):
            Vault([e])


if __name__ == "__main__":
    unittest.main()
