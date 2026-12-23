import hashlib
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch
import native_local_tools as n

class NativeLocalToolsTests(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.user=Path(self.tmp.name)
        self.home,self.tools=n.home_paths(self.user)
        self.home.mkdir(mode=0o700);self.tools.mkdir(mode=0o700)
        (self.home/"config").mkdir()
        network="inpinity-local-"+"a"*24
        raw=json.dumps({"chain_id":network}).encode()
        (self.home/"config/genesis.json").write_bytes(raw)
        self.pin=hashlib.sha256(raw).hexdigest()
        self.sha=hashlib.sha256(b"old binary").hexdigest()
        self.binary=self.tools/("nativenode-"+self.sha)
        self.binary.write_bytes(b"old binary");self.binary.chmod(0o700)
        self.identity={"Schema":"inpinity.local-native-home.v1","Network":network,
                       "GenesisSHA256":self.pin,"AppStateSHA256":"b"*64,"BinarySHA256":self.sha,
                       "ValidatorAddress":"c"*40,"NodeID":"d"*40}
        self.marker=self.home/"identity.json"
        self.marker.write_text(json.dumps(self.identity))

    def test_existing_never_builds(self):
        with patch.object(n,"checked_revision",side_effect=AssertionError("unexpected build")):
            result=n.prepare(self.user)
        self.assertFalse(result["build_performed"])
        self.assertEqual(result["binary"],str(self.binary))
        self.assertEqual(result["genesis_pin"],self.pin)
        self.binary.write_bytes(b"changed")
        with self.assertRaises(ValueError):n.prepare(self.user)

    def test_candidate_review_never_mutates(self):
        candidate=self.user/"next";candidate.write_bytes(b"candidate")
        pin=hashlib.sha256(b"candidate").hexdigest()
        before=self.marker.read_bytes()
        result=n.review(self.user,self.pin,candidate,pin)
        self.assertEqual(result["body"]["source_binary_sha256"],self.sha)
        self.assertFalse(result["body"]["upgrade_authorized"])
        self.assertEqual(result,n.review(self.user,self.pin,candidate,pin))
        self.assertEqual(self.marker.read_bytes(),before)
        self.assertEqual(self.binary.read_bytes(),b"old binary")
        for path,wrong in ((candidate,"0"*64),(self.binary,self.sha)):
            with self.assertRaises(ValueError):n.review(self.user,self.pin,path,wrong)
        with self.assertRaises(ValueError):n.review(self.user,"0"*64,candidate,pin)

    def test_changed_genesis_and_symlink(self):
        g=self.home/"config/genesis.json"
        raw=g.read_bytes();g.write_bytes(raw+b" ")
        with self.assertRaises(ValueError):n.prepare(self.user)
        g.write_bytes(raw)
        self.binary.unlink()
        other=self.user/"other";other.write_bytes(b"old binary");other.chmod(0o700)
        self.binary.symlink_to(other)
        with self.assertRaises(ValueError):n.prepare(self.user)

if __name__=="__main__":unittest.main()
