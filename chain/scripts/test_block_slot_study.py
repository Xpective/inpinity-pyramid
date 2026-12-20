import unittest

import block_slot_study as s


class BlockSlotStudyTest(unittest.TestCase):
    def test_geometry_and_mirror(self):
        for index, row, pos, mirror in ((1,1,1,1), (2,2,1,3),
                                         (3,2,2,2), (4,2,3,1),
                                         (5,3,1,5), (1_000_000,1000,1999,1)):
            with self.subTest(index=index):
                slot = s.coordinate(index)
                self.assertEqual((slot["row"], slot["position"], slot["mirror_position"]),
                                 (row,pos,mirror))
                self.assertEqual(slot["axis"], row == pos)

    def test_explicit_start(self):
        self.assertEqual(s.reference_range(4,5,7,1)["status"], "before_chain")
        self.assertEqual(s.reference_range(6,5,7,1)["status"], "before_reference_start")
        self.assertEqual(s.reference_range(7,5,7,1)["first"]["slot_index"], 1)
        self.assertEqual(s.reference_range(10,5,7,1)["last"]["slot_index"], 4)

    def test_no_wrap(self):
        last = s.reference_range(1_000_000,1,1,1)
        self.assertEqual(last["last"]["slot_index"], 1_000_000)
        for h in (1_000_001, s.MAX_HEIGHT):
            self.assertEqual(s.reference_range(h,1,1,1)["status"], "capacity_exhausted")
        self.assertEqual(s.reference_range(s.MAX_HEIGHT,1,s.MAX_HEIGHT,1)["count"], 1)

    def test_partial_batch(self):
        last = s.reference_range(333_334,1,1,3)
        self.assertEqual(last["status"], "partial_range")
        self.assertEqual(last["count"], 1)
        self.assertEqual(last["first"]["slot_index"], 1_000_000)
        self.assertEqual(s.reference_range(333_335,1,1,3)["count"], 0)

    def test_invalid_inputs(self):
        for args in ((0,1,1,1),(1,0,1,1),(1,2,1,1),(1,1,1,0),
                     (s.MAX_HEIGHT+1,1,1,1),(True,1,1,1),(1,1,1,1_000_001)):
            with self.subTest(args=args), self.assertRaises(ValueError):
                s.reference_range(*args)
        for index in (0, 1_000_001, True):
            with self.assertRaises(ValueError):
                s.coordinate(index)

    def test_replay_and_comparison(self):
        heights = [1,2,3,4,333_334,1_000_000,1_000_001]
        a = s.study(1,1,3,heights)
        self.assertEqual(a, s.study(1,1,3,heights))
        self.assertEqual(a["status"], "HYPOTHETICAL_NOT_APPROVED")
        self.assertEqual(a["rows"][1]["model_b"]["first"]["slot_index"], 4)
        self.assertEqual(a["rows"][1]["model_a"]["first"]["slot_index"], 2)

    def test_study_bounds(self):
        for width, heights in ((1,[1]), (3,[]), (3,[1,1]), (3,list(range(1,66)))):
            with self.assertRaises(ValueError):
                s.study(1,1,width,heights)


if __name__ == "__main__":
    unittest.main()
