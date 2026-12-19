"""Exercise local silhouette matching in the existing Explorer CI job."""
from pathlib import Path
import shutil
import subprocess
import unittest


class VisionRuntimeTests(unittest.TestCase):
    @unittest.skipUnless(shutil.which("node"), "Node.js is required for the image workspace")
    def test_silhouettes(self):
        subprocess.run(["node", str(Path(__file__).with_name("test_vision.js"))],
                       check=True, timeout=30, stdout=subprocess.PIPE)
