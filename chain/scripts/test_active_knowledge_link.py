import unittest
from unittest.mock import patch

import active_knowledge_link as link
from knowledge import active_snapshot as s, learning_core as lc


class LinkTests(unittest.TestCase):
    def test_explicit_local_association(self):
        core=lc.Core()
        private=s.build([],core.head)
        public={"mock":"vault boundary"}
        report={"network":"study","records":[{"window_end":"100","included_height":105,
                   "record_sha256":"a"*64,"passport_sha256":"b"*64}]}
        with patch.object(link.vault,"verify",return_value=report) as verify:
            args=(private,private["snapshot_sha256"],core.head,public,"c"*64,"d"*64,"100")
            a=link.bind(*args,"e"*64)
            self.assertEqual(a,link.bind(*args,"e"*64))
            self.assertNotEqual(a["link_sha256"],link.bind(*args,"f"*64)["link_sha256"])
            self.assertFalse(a["historical_learning_existence_verified"])
            self.assertFalse(a["stored_on_chain"])
            self.assertFalse(a["live_activation"])
            verify.assert_called_with(public,"c"*64,"d"*64)
            with self.assertRaises(ValueError):
                link.bind(*args[:-1],"200","e"*64)
            with self.assertRaises(ValueError):
                link.bind(*args,"invalid")


if __name__=="__main__":
    unittest.main()
