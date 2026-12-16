from pathlib import Path
import unittest


ROOT = Path(__file__).resolve().parents[1]


class DocumentationConsistencyTests(unittest.TestCase):
    def read(self, relative_path: str) -> str:
        return (ROOT / relative_path).read_text(encoding="utf-8")

    def test_native_denomination_is_consistent(self):
        readme = self.read("README.md")
        config = self.read("docs/CHAIN_CONFIGURATION.md")
        master = self.read("MASTER_CONCEPT.md")

        for document in (readme, config, master):
            self.assertIn("uinpi", document)
            self.assertIn("18", document)

        self.assertIn("10^18", readme)
        self.assertIn("10^18", master)
        self.assertIn("1.000.000.000.000.000.000 uinpi", config)
        self.assertIn("10^29 uinpi", config)

    def test_docs_separate_design_from_implementation(self):
        readme = self.read("README.md")
        config = self.read("docs/CHAIN_CONFIGURATION.md")
        self.assertIn("nicht implementiert", readme)
        self.assertIn("Noch nicht entschieden", config)
        self.assertIn("Start-Gate", config)

    def test_pyramid_spec_has_mirror_involution(self):
        spec = self.read("docs/02_SPEC_PYRAMID.md")
        self.assertIn("mirror(n, mirror(n,p)) = p", spec)
        self.assertIn("Hash-Domain", spec)

    def test_security_policy_forbids_reuse_of_exposed_secrets(self):
        security = self.read("docs/04_SECURITY.md")
        self.assertIn("dauerhaft als kompromittiert", security)
        self.assertIn("niemals erneut verwendet", security)

    def test_architecture_and_roadmap_are_linked(self):
        readme = self.read("README.md")
        self.assertIn("docs/ARCHITECTURE.md", readme)
        self.assertIn("docs/PROTOCOL_ROADMAP.md", readme)
        self.assertTrue((ROOT / "docs/ARCHITECTURE.md").is_file())
        self.assertTrue((ROOT / "docs/PROTOCOL_ROADMAP.md").is_file())


if __name__ == "__main__":
    unittest.main()
