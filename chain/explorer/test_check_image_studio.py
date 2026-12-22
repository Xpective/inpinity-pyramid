import json
import unittest
from check_image_studio import ROOT,check


class ImageStudioCheckTests(unittest.TestCase):
    def get(self,path):
        if path=="/api/v1/ai/studio":
            return json.dumps(dict(coach=True,visual=False,research=True,inbox=True)).encode()
        return (ROOT/path.lstrip("/")).read_bytes()

    def test_exact_bytes_and_capabilities(self):
        report=check(self.get)
        self.assertTrue(report["all_files_match"])
        self.assertFalse(report["server_flags"]["visual"])
        self.assertFalse(report["browser_examples_checked"])
        self.assertFalse(report["writes_performed"])

    def test_old_module(self):
        result=check(lambda path:b"old" if path.endswith("/inpimage.js") else self.get(path))
        self.assertFalse(result["all_files_match"])
        self.assertFalse(result["files"]["explorer/modules/inpimage.js"]["matches_checkout"])

    def test_invalid_flags(self):
        with self.assertRaises(ValueError):
            check(lambda path:b"{}" if path=="/api/v1/ai/studio" else self.get(path))


if __name__=="__main__":
    unittest.main()
