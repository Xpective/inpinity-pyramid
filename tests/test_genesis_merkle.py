#!/usr/bin/env python3
"""Tests for the draft Genesis Merkle reference implementation."""
import gzip
import hashlib
import json
import tempfile
import unittest
from pathlib import Path

from scripts.genesis_merkle import (
    GenesisValidationError,
    compute_genesis_root,
    load_genesis_artifacts,
    merkle_root,
    slot_leaf_hash,
    internal_hash,
    PADDING_HASH,
)


class GenesisMerkleTests(unittest.TestCase):
    def test_slot_leaf_hash_matches_draft_byte_vector(self):
        self.assertEqual(
            slot_leaf_hash(2, 2, 4, 1).hex(),
            "3cf10e7704647f50ff13ebf496f7cf19445b9eae0e63005149bbb128e460d393",
        )

    def test_merkle_root_matches_padding_vector(self):
        leaves = [hashlib.sha256(value).digest() for value in (b"a", b"b", b"c")]
        self.assertEqual(
            merkle_root(leaves).hex(),
            "8ddeb09d101dd3f6a12e8dd7711f0fe9cbe6fd34fea2d24d95fe526833ce2cf3",
        )

    def test_merkle_requires_expected_real_leaf_count(self):
        leaves = [hashlib.sha256(b"one").digest()]
        with self.assertRaises(GenesisValidationError):
            merkle_root(leaves, expected_leaf_count=2)

    def test_merkle_rejects_non_32_byte_leaf(self):
        with self.assertRaises(GenesisValidationError):
            merkle_root([b"short"])

    def test_slot_leaf_rejects_invalid_coordinates_and_digits(self):
        for args in (
            (0, 1, 3, 1),
            (1, 2, 3, 1),
            (2, 4, 3, 1),
            (2, 1, 10, 1),
            (2, 1, 3, -1),
        ):
            with self.subTest(args=args), self.assertRaises(GenesisValidationError):
                slot_leaf_hash(*args)

    def _write_fixture(self, directory: Path, pi: bytes = b"14159265", phi: bytes = b"61803398", declared_n: int | None = None):
        pi_gz = gzip.compress(pi, compresslevel=9, mtime=0)
        phi_gz = gzip.compress(phi, compresslevel=9, mtime=0)
        (directory / "pi_int.txt").write_text("3\n", encoding="ascii")
        (directory / "phi_int.txt").write_text("1\n", encoding="ascii")
        (directory / "pi_dec.bin.gz").write_bytes(pi_gz)
        (directory / "phi_dec.bin.gz").write_bytes(phi_gz)
        manifest = {
            "schema_version": 1,
            "N": len(pi) if declared_n is None else declared_n,
            "genesis_complete_rows": 3,
            "genesis_slot_count": 9,
            "genesis_slot": {"n": 1, "p": 1, "pi_digit": 3, "phi_digit": 1},
            "pi_int": "3",
            "phi_int": "1",
            "pi_dec_first_10": pi.decode("ascii"),
            "phi_dec_first_10": phi.decode("ascii"),
            "pi_dec_sha256": hashlib.sha256(pi).hexdigest(),
            "phi_dec_sha256": hashlib.sha256(phi).hexdigest(),
            "pi_dec_size_gz": len(pi_gz),
            "phi_dec_size_gz": len(phi_gz),
            "row2": {
                "pi": [value - 48 for value in pi[:3]],
                "phi": [value - 48 for value in phi[:3]],
            },
        }
        (directory / "manifest.json").write_text(
            json.dumps(manifest), encoding="utf-8"
        )
        return manifest

    def test_small_genesis_artifacts_produce_known_root(self):
        with tempfile.TemporaryDirectory() as temp_dir:
            directory = Path(temp_dir)
            self._write_fixture(directory)
            artifacts = load_genesis_artifacts(directory)
            self.assertEqual(
                compute_genesis_root(artifacts).hex(),
                "58ae11d5a6e6832a76328726ea6f299f3e141898a09775be350b61d7f2b0b3ac",
            )

    def test_loader_rejects_noncanonical_genesis_slot(self):
        with tempfile.TemporaryDirectory() as temp_dir:
            directory = Path(temp_dir)
            manifest = self._write_fixture(directory)
            manifest["genesis_slot"]["pi_digit"] = 2
            (directory / "manifest.json").write_text(json.dumps(manifest), encoding="utf-8")
            with self.assertRaisesRegex(GenesisValidationError, "Genesis slot"):
                load_genesis_artifacts(directory)

    def test_loader_rejects_manifest_hash_mismatch(self):
        with tempfile.TemporaryDirectory() as temp_dir:
            directory = Path(temp_dir)
            manifest = self._write_fixture(directory)
            manifest["pi_dec_sha256"] = "0" * 64
            (directory / "manifest.json").write_text(json.dumps(manifest), encoding="utf-8")
            with self.assertRaisesRegex(GenesisValidationError, "SHA-256"):
                load_genesis_artifacts(directory)

    def test_loader_rejects_non_decimal_payload(self):
        with tempfile.TemporaryDirectory() as temp_dir:
            directory = Path(temp_dir)
            self._write_fixture(directory, pi=b"14x59265")
            with self.assertRaisesRegex(GenesisValidationError, "non-ASCII decimal digit"):
                load_genesis_artifacts(directory)

    def test_loader_rejects_payload_larger_than_declared_length(self):
        with tempfile.TemporaryDirectory() as temp_dir:
            directory = Path(temp_dir)
            self._write_fixture(directory, pi=b"141592650", declared_n=8)
            with self.assertRaisesRegex(GenesisValidationError, "inconsistent with N|exceeds declared length"):
                load_genesis_artifacts(directory)

    def test_padding_hash_shared_draft_vector(self):
        self.assertEqual(
            PADDING_HASH.hex(),
            "fcb22d99aa5649921473be2b1046ecac6540a47e9e9f80113ba9aff6499c2864",
        )

    def test_internal_hash_shared_draft_vector_is_order_sensitive(self):
        left = bytes(range(32))
        right = bytes(range(32, 64))
        self.assertEqual(
            internal_hash(left, right).hex(),
            "b9831511ce2fc577a5492edd77de55fc78762f84fd7d457cfa237960bfecbf2e",
        )
        self.assertNotEqual(internal_hash(right, left), internal_hash(left, right))

    def test_three_genesis_leaf_root_matches_go_draft_vector(self):
        leaves = [
            slot_leaf_hash(1, 1, 3, 1),
            slot_leaf_hash(2, 1, 1, 6),
            slot_leaf_hash(2, 2, 4, 1),
        ]
        self.assertEqual(
            merkle_root(leaves, expected_leaf_count=3).hex(),
            "3b0de0e9d4329457a107a9d7a53dfc6bf4898961604a9fc9a6aaf1e2b46755b1",
        )


if __name__ == "__main__":
    unittest.main(verbosity=2)
