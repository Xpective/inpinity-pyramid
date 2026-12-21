import unittest

from slot_lifecycle_study import Study, compare


class SlotLifecycleStudyTest(unittest.TestCase):
    def test_sparse_reservation_activation_use(self):
        s = Study()
        self.assertEqual(s.snapshot()["free"], 1000000)
        self.assertEqual(s.snapshot()["mutable_slot_records"], 0)
        self.assertIsNone(s.record(1000000))
        s.apply(1, 0, [("reserve", "A")])
        self.assertEqual(s.snapshot()["reservations"], 1)
        self.assertEqual(s.snapshot()["mutable_slot_records"], 0)
        s.apply(1, 1, [("activate", "A")])
        s.apply(2, 0, [("use", "A")])
        self.assertEqual(s.record(1)["stage"], "used")
        self.assertEqual(s.record(1)["used_at"], (2, 0, 0))
        self.assertEqual(s.snapshot()["free"], 999999)
        self.assertEqual(s.snapshot()["mutable_slot_records"], 1)
        for index in (0, 1000001):
            with self.assertRaises(ValueError):
                s.record(index)

    def test_atomic_failure_and_replay(self):
        s = Study(2, "hash_probe")
        before = s.snapshot()
        with self.assertRaises(ValueError):
            s.apply(1, 0, [("reserve", "A"), ("activate", "missing")])
        self.assertEqual(s.snapshot(), before)
        s.apply(1, 0, [("reserve", "A"), ("activate", "A")], failed=True)
        self.assertEqual(s.snapshot()["state_digest"], before["state_digest"])
        self.assertNotEqual(s.snapshot()["audit_head"], before["audit_head"])
        with self.assertRaises(ValueError):
            s.apply(1, 0, [])
        s.apply(1, 1, [("reserve", "A"), ("activate", "A")])
        before = s.snapshot()
        for actions in ([("reserve", "A")], [("activate", "A")],
                        [("use", "A"), ("use", "A")]):
            with self.assertRaises(ValueError):
                s.apply(2, 0, actions)
            self.assertEqual(s.snapshot(), before)

    def test_capacity_and_no_reuse(self):
        for strategy in ("first_free", "hash_probe"):
            s = Study(3, strategy)
            for i in range(9):
                s.apply(i + 1, 0, [("reserve", str(i)), ("activate", str(i)), ("use", str(i))])
            self.assertEqual(s.snapshot()["free"], 0)
            self.assertEqual(s.snapshot()["axis_occupied"], 3)
            self.assertEqual(s.snapshot()["used"], 9)
            self.assertEqual({s.record(i)["slot_id"] for i in range(1, 10)}, set(range(1, 10)))
            before = s.snapshot()
            with self.assertRaisesRegex(ValueError, "exhausted"):
                s.apply(10, 0, [("reserve", "new")])
            self.assertEqual(s.snapshot(), before)

    def test_deterministic_comparison(self):
        a = compare(1000, 1000)
        self.assertEqual(a, compare(1000, 1000))
        for report in a["allocators"]:
            self.assertEqual(report["free"], 999100)
            self.assertEqual(report["mutable_slot_records"], 900)
            self.assertEqual(report["failed_transactions"], 100)
            self.assertEqual(report["active"] + report["used"], 900)
            self.assertFalse(report["economic_rights"])
        self.assertEqual(a["allocators"][0]["collisions"], 0)
        self.assertGreater(a["allocators"][1]["collisions"], 0)
        self.assertEqual(a["reference_only"][-1]["model_a"]["status"], "capacity_exhausted")

    def test_smallest_row_and_axis_neutrality(self):
        for strategy in ("first_free", "hash_probe"):
            s = Study(10, strategy)
            for i in range(25):
                event = s.apply(i + 1, 0, [("reserve", str(i))])[0]
                slot = event["slot_id"]
                # Allocation cannot skip the smallest not-yet-full row.
                from math import isqrt
                self.assertEqual(isqrt(slot - 1), isqrt(i))
            self.assertEqual(s.snapshot()["axis_occupied"], 5)
            self.assertEqual(s.snapshot()["mutable_slot_records"], 0)

    def test_validation(self):
        for rows in (0, 1001, True):
            with self.assertRaises(ValueError):
                Study(rows)
        s = Study()
        for actions in ([("reserve", "")], [("release", "A")], [("reserve", "A")] * 65):
            with self.assertRaises(ValueError):
                s.apply(1, 0, actions)
        self.assertEqual(s.snapshot()["free"], 1000000)


if __name__ == "__main__":
    unittest.main()
