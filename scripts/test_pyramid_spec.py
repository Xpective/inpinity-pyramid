#!/usr/bin/env python3
"""Dependency-free reference tests for the documented pyramid geometry."""
import unittest

def row_width(n):
    if n < 1:
        raise ValueError("row number must be >= 1")
    return 2 * n - 1

def decimal_position_1_based(n, p):
    """1-based decimal position; row 1 uses the integer digit."""
    if n < 2:
        raise ValueError("row 1 uses the integer digit")
    if p < 1 or p > row_width(n):
        raise ValueError("position outside row")
    return (n - 1) ** 2 + p - 1

def mirror_position(n, p):
    if p < 1 or p > row_width(n):
        raise ValueError("position outside row")
    return 2 * n - p

class PyramidSpecTests(unittest.TestCase):
    def test_row_widths(self):
        self.assertEqual([row_width(n) for n in range(1, 5)], [1, 3, 5, 7])

    def test_center_position(self):
        for n in range(1, 20):
            self.assertEqual(mirror_position(n, n), n)

    def test_mirror_is_involution(self):
        for n in range(1, 20):
            for p in range(1, row_width(n) + 1):
                self.assertEqual(mirror_position(n, mirror_position(n, p)), p)

    def test_decimal_positions_are_contiguous(self):
        positions = []
        for n in range(2, 8):
            positions.extend(decimal_position_1_based(n, p) for p in range(1, row_width(n) + 1))
        self.assertEqual(positions, list(range(1, len(positions) + 1)))

    def test_row_two_digits_match_genesis_constants(self):
        pi, phi = "1415926535", "6180339887"
        pi_row2 = [int(pi[decimal_position_1_based(2, p) - 1]) for p in range(1, 4)]
        phi_row2 = [int(phi[decimal_position_1_based(2, p) - 1]) for p in range(1, 4)]
        self.assertEqual(pi_row2, [1, 4, 1])
        self.assertEqual(phi_row2, [6, 1, 8])

if __name__ == "__main__":
    unittest.main(verbosity=2)
