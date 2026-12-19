"""Synthetic TRP1 interoperability cases, independent of browser and user files."""
from hashlib import sha256
from pathlib import Path
import struct
import tempfile
import unittest

from knowledge.tripixel import inspect


def sample(red=255):
    header = struct.pack("<4sII", b"TRP1", 1, 1)
    body = struct.pack("<hhhB", red, -255, -1, 37)
    return header + sha256(b"\0"+header+bytes(4)+body).digest() + body


class ImageChecks(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.path = Path(folder.name)/"test.itri"

    def test_roundtrip(self):
        self.path.write_bytes(sample())
        report = inspect(self.path, sample()[12:44].hex())
        self.assertTrue(report["expected_root_checked"])
        self.assertEqual(report["rgba_sha256"], sha256(bytes([255, 0, 127, 37])).hexdigest())
        self.assertFalse(report["learning_mutated"])
        with self.assertRaises(ValueError):
            inspect(self.path, "0"*64)

    def test_invalid(self):
        for raw in (b"", sample(-257), sample(0), sample(257), sample()[:-1], sample()+b"!",
                    sample()[:-1]+b"!", b"TRP1"+bytes(8), b"TRP1"+b"\xff"*8):
            with self.subTest(raw=raw), self.assertRaises(ValueError):
                self.path.write_bytes(raw)
                inspect(self.path)

    def test_three_blocks(self):
        header = struct.pack("<4sII", b"TRP1", 257, 129)
        body = sample()[44:] * (257*129)
        step = 16384*7
        a, b, c = [sha256(b"\0"+header+struct.pack("<I", i)+body[i*step:(i+1)*step]).digest()
                   for i in range(3)]
        left = sha256(b"\1"+a+b).digest()
        right = sha256(b"\1"+c+c).digest()
        self.path.write_bytes(header+sha256(b"\1"+left+right).digest()+body)
        self.assertEqual(inspect(self.path)["blocks"], 3)
