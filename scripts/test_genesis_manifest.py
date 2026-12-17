import json
import shutil
import tempfile
import unittest
from pathlib import Path

from scripts.genesis_merkle import GenesisValidationError, load_genesis_artifacts


ROOT = Path(__file__).resolve().parent.parent
SOURCE = ROOT / "artifacts" / "genesis"


class GenesisManifestVerificationTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.genesis = Path(self.temp.name) / "genesis"
        shutil.copytree(SOURCE, self.genesis)

    def tearDown(self):
        self.temp.cleanup()

    def read_manifest(self):
        return json.loads((self.genesis / "manifest.json").read_text(encoding="utf-8"))

    def write_manifest(self, manifest):
        (self.genesis / "manifest.json").write_text(
            json.dumps(manifest, indent=2) + "\n", encoding="utf-8"
        )

    def test_committed_production_artifacts_pass(self):
        artifacts = load_genesis_artifacts(self.genesis)
        self.assertEqual(artifacts.manifest["genesis_slot_count"], 1_000_000)
        self.assertEqual(len(artifacts.pi_digits), 1_000_000)
        self.assertEqual(len(artifacts.phi_digits), 1_000_000)

    def test_manifest_size_mutation_fails(self):
        manifest = self.read_manifest()
        manifest["pi_dec_size_gz"] += 1
        self.write_manifest(manifest)
        with self.assertRaises(GenesisValidationError):
            load_genesis_artifacts(self.genesis)

    def test_manifest_digest_mutation_fails(self):
        manifest = self.read_manifest()
        manifest["pi_dec_sha256"] = "0" * 64
        self.write_manifest(manifest)
        with self.assertRaises(GenesisValidationError):
            load_genesis_artifacts(self.genesis)

    def test_compressed_artifact_mutation_fails(self):
        path = self.genesis / "phi_dec.bin.gz"
        content = bytearray(path.read_bytes())
        content[-1] ^= 1
        path.write_bytes(content)
        with self.assertRaises(GenesisValidationError):
            load_genesis_artifacts(self.genesis)

    def test_schema_mutation_fails(self):
        manifest = self.read_manifest()
        manifest["schema_version"] = 2
        self.write_manifest(manifest)
        with self.assertRaises(GenesisValidationError):
            load_genesis_artifacts(self.genesis)


    def test_integer_part_mutation_fails(self):
        manifest = self.read_manifest()
        manifest["pi_int"] = "4"
        self.write_manifest(manifest)
        with self.assertRaises(GenesisValidationError):
            load_genesis_artifacts(self.genesis)

    def test_first_ten_digits_mutation_fails(self):
        manifest = self.read_manifest()
        manifest["pi_dec_first_10"] = "0000000000"
        self.write_manifest(manifest)
        with self.assertRaises(GenesisValidationError):
            load_genesis_artifacts(self.genesis)

    def test_row_two_mutation_fails(self):
        manifest = self.read_manifest()
        manifest["row2"]["pi"] = [9, 9, 9]
        self.write_manifest(manifest)
        with self.assertRaises(GenesisValidationError):
            load_genesis_artifacts(self.genesis)

    def test_geometry_mutation_fails(self):
        manifest = self.read_manifest()
        manifest["genesis_complete_rows"] += 1
        self.write_manifest(manifest)
        with self.assertRaises(GenesisValidationError):
            load_genesis_artifacts(self.genesis)


if __name__ == "__main__":
    unittest.main()
