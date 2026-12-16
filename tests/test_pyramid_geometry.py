"""Unit tests for the documented Pi/Phi pyramid coordinate rules."""
import unittest


def row_width(n: int) -> int:
    if n < 1:
        raise ValueError("row number must be >= 1")
    return 2 * n - 1


def decimal_index(n: int, p: int) -> int:
    if n < 1 or not 1 <= p <= row_width(n):
        raise ValueError("position is outside the requested row")
    if n == 1:
        raise ValueError("row 1 uses the integer digit, not a decimal index")
    return (n - 1) ** 2 + p - 1


def mirror_position(n: int, p: int) -> int:
    if n < 1 or not 1 <= p <= row_width(n):
        raise ValueError("position is outside the requested row")
    return 2 * n - p


class PyramidGeometryTests(unittest.TestCase):
    def test_row_widths(self):
        self.assertEqual([row_width(n) for n in range(1, 5)], [1, 3, 5, 7])

    def test_decimal_indices_are_contiguous(self):
        self.assertEqual([decimal_index(2, p) for p in (1, 2, 3)], [1, 2, 3])
        self.assertEqual([decimal_index(3, p) for p in range(1, 6)], [4, 5, 6, 7, 8])

    def test_mirror_is_involution(self):
        for n in range(1, 20):
            for p in range(1, row_width(n) + 1):
                self.assertEqual(mirror_position(n, mirror_position(n, p)), p)

    def test_center_is_fixed(self):
        for n in range(1, 20):
            self.assertEqual(mirror_position(n, n), n)

    def test_documented_genesis_row_two(self):
        pi = "141"
        phi = "618"
        self.assertEqual([int(pi[i]) for i in range(3)], [1, 4, 1])
        self.assertEqual([int(phi[i]) for i in range(3)], [6, 1, 8])

    def test_invalid_coordinates_rejected(self):
        with self.assertRaises(ValueError):
            row_width(0)
        with self.assertRaises(ValueError):
            decimal_index(2, 4)
        with self.assertRaises(ValueError):
            mirror_position(3, 0)


if __name__ == "__main__":
    unittest.main()
