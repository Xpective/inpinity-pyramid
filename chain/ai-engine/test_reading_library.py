from pathlib import Path
import tempfile
import unittest
from unittest.mock import Mock, patch

import reading_library as library


class ReadingLibraryTests(unittest.TestCase):
    def test_neural_readings(self):
        with tempfile.TemporaryDirectory() as root:
            with patch("sys.argv", ["reading_library.py", "--home", root, "--topics", "ki"]), patch.object(
                    library, "fetch", return_value=[dict(title="Perzeptron", lastrevid=7,
                    extract="Ein Perzeptron ist ein Modell.")]) as fetch:
                library.main()
            titles = fetch.call_args.args[0]
            self.assertEqual(len(set(titles)), 10)
            self.assertIn("Sprachsynthese", titles)
            self.assertIn("Backpropagation", titles)
            self.assertIn("Perzeptron", library.coach.reading(Path(root),"de","Modell")["books"][0]["source"])

    def test_import_and_read(self):
        with tempfile.TemporaryDirectory() as root:
            home = Path(root)
            page = dict(title="Aquarell", lastrevid=123, extract="Das Aquarell zeigt einen Stern.")
            self.assertTrue(library.install(home, page)["added"])
            self.assertFalse(library.install(home, page)["added"])
            with self.assertRaises(ValueError):
                library.install(home, dict(page, extract="Geändert"))
            found = library.coach.reading(home,"de","Stern")["books"][0]
            self.assertEqual(found["text"],page["extract"])
            self.assertEqual(set(found["fields"]), {"Astronomie","Kunst"})
            self.assertIn("oldid=123", (home/"reading/de/123.json").read_text())
            self.assertFalse((home/"learning-core").exists())


class TransportTests(unittest.TestCase):
    def failure(self, code):
        exc = library.ssl.SSLCertVerificationError("test")
        exc.verify_code = code
        return library.URLError(exc)

    def test_expired_or_wrong_host_never_switches(self):
        for code in (10, 62):
            with patch.object(library, "python_read", side_effect=self.failure(code)), \
                 patch.object(library, "mac_read") as mac:
                with self.assertRaises(library.URLError):
                    library.fetch(["Kreis"])
                mac.assert_not_called()

    def test_verified_bundle_reused(self):
        with patch.dict("sys.modules", certifi=Mock(where=lambda: "test.pem")), \
             patch.object(library.ssl, "create_default_context") as ctx, \
             patch.object(library, "python_read", side_effect=[self.failure(20), b"ok", b"next"]) as read:
            reader = library.Reader()
            self.assertEqual(reader("first"), b"ok")
            self.assertEqual(reader("second"), b"next")
            ctx.assert_called_once_with(cafile="test.pem")
            read.assert_called_with("second", ctx.return_value)

    def test_mac_fallback(self):
        with patch.dict("sys.modules", certifi=None), patch.object(library.sys, "platform", "darwin"), \
             patch.object(Path, "is_file", return_value=True), \
             patch.object(library, "python_read", side_effect=self.failure(20)), \
             patch.object(library.subprocess, "run") as run:
            run.return_value = Mock(returncode=0, stdout=b'{"query":{"pages":[]}}')
            self.assertEqual(library.fetch(["Grün & Blau"]), [])
            cmd = run.call_args.args[0]
            self.assertEqual(cmd[:4], ["/usr/bin/curl", "--disable", "--proto", "=https"])
            self.assertNotIn("--insecure", cmd)
            self.assertIn("Gr%C3%BCn+%26+Blau", cmd[-1])
            run.return_value = Mock(returncode=60)
            with self.assertRaises(library.TrustError):
                library.fetch(["Kreis"])

    def test_no_trust_and_response_limit(self):
        with patch.dict("sys.modules", certifi=None), patch.object(library.sys, "platform", "linux"), \
             patch.object(library, "python_read", side_effect=self.failure(20)):
            with self.assertRaises(library.TrustError):
                library.fetch(["Mond"])
        with self.assertRaisesRegex(ValueError, "zu groß"):
            library.fetch(["Mond"], lambda req: b"x"*(library.LIMIT+1))
