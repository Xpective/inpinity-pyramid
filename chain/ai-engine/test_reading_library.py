from pathlib import Path
import tempfile
import unittest

import reading_library as library


class ReadingLibraryTests(unittest.TestCase):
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
