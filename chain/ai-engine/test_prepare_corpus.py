import gzip
import json
import tempfile
import unittest
from pathlib import Path
from prepare_corpus import prepare, LANGUAGES
from importers.split_snapshot import LANGUAGES as BASE

class CorpusTests(unittest.TestCase):
    def test_all_languages(self):
        with tempfile.TemporaryDirectory() as d:
            root=Path(d)
            raw=root/"raw.gz"
            with gzip.open(raw,"wt",encoding="utf-8") as f:
                for lang in LANGUAGES:
                    f.write(json.dumps({"lang_code":lang,"word":"fixture"})+"\n")
            args=(raw,root/"subset",root/"db.sqlite","fixture","synthetic")
            self.assertEqual(prepare(*args),dict.fromkeys(LANGUAGES,1))
            self.assertEqual(prepare(*args),dict.fromkeys(LANGUAGES,1))
            self.assertEqual(len(BASE),5)
