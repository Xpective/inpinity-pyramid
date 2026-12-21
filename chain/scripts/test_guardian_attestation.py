import unittest
from unittest.mock import patch
import guardian_attestation as g

class GuardianAdapterTest(unittest.TestCase):
    def test_exact_target_and_pin(self):
        target={"network":"test","height":1000,"checkpoint_sha256":"a"*64}
        bundle={"target":dict(target),"votes":[]}
        with patch.object(g,"go",return_value={"attested":False}) as call:
            self.assertFalse(g.verify_attestation(bundle,target,"b"*64)["attested"])
            call.assert_called_once_with(["verify","b"*64,"a"*64],bundle)
            bundle["target"]["height"]=2000
            with self.assertRaises(ValueError):g.verify_attestation(bundle,target,"b"*64)
            bundle["target"]=target
            with self.assertRaises(ValueError):g.verify_attestation(bundle,target,"untrusted")
            self.assertEqual(call.call_count,1)
