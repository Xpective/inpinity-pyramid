from copy import deepcopy
import unittest

from knowledge import private_genome_commitment as g


class PrivateGenomeOpeningTests(unittest.TestCase):
    def test_cross_language_vector_and_public_allowlist(self):
        fields=[g.SCHEMA,"private-study",g.GENESIS,"inpi1fixture","100","","a"*64,"b"*64,"c"*64,"d"*64]
        expected="da28eaec365c2117d7ad2240e570e0ebe1886dac7dbd67e5bd0d74bb699381d9"
        self.assertEqual(g.commitment(fields),expected)
        opening={"schema":g.SCHEMA,"fields":fields,"commitment_sha256":expected}
        request=g.public_request(opening,expected)
        self.assertEqual(set(request),{"schema","chain_id","genesis_root","authority","window_end",
                    "expected_previous_record_sha256","commitment_sha256","transaction_prepared","stored_on_chain"})
        self.assertFalse(request["stored_on_chain"])
        self.assertFalse(request["transaction_prepared"])
        for i in range(1,10):
            bad=deepcopy(opening)
            bad["fields"][i]={1:"other",3:"inpi1other",4:"200"}.get(i,"e"*64)
            self.assertNotEqual(g.commitment(bad["fields"]),expected)
            with self.assertRaises(ValueError):g.public_request(bad,expected)
        for window in ("0","99","0100","-100","9223372036854775900"):
            bad=fields.copy();bad[4]=window
            with self.assertRaises(ValueError):g.commitment(bad)


if __name__=="__main__":
    unittest.main()
