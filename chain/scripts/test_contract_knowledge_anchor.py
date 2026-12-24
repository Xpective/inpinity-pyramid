import unittest
import tempfile
from pathlib import Path
from contract_community_library import create,publish,withdraw
from contract_code_merkle import _body,_rows
from contract_knowledge_anchor import prepare
from contract_harmony import digest
from test_contract_community_library import doc,approval

class AnchorTest(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory();self.addCleanup(self.tmp.cleanup)
        self.path=Path(self.tmp.name)/'catalogue.sqlite';create(self.path);self.d=doc(1);self.p=publish(self.path,self.d,approval(self.d));self.body=_body(self.p,self.d);self.pin=digest(self.body);self.m=dict(body=self.body,manifest_pin=self.pin,files=_rows(self.d))
    def test_exact_public_manifest(self):
        out=prepare(self.path,self.p,self.m,self.pin);self.assertEqual(out['candidate']['root'],self.body['root']);self.assertFalse(out['stored_on_chain']);self.assertEqual(out['candidate_pin'],digest(out['candidate']))
    def test_wrong_publication_or_withdrawal(self):
        with self.assertRaises(ValueError):prepare(self.path,'e'*64,self.m,self.pin)
        withdraw(self.path,self.d['listing'],self.d['publisher'])
        with self.assertRaises(ValueError):prepare(self.path,self.p,self.m,self.pin)
    def test_valid_but_foreign_root(self):
        d=dict(self.d,scripts={'a.py':'def f():\n    return 7\n'});b=_body(self.p,d);p=digest(b);m=dict(body=b,manifest_pin=p,files=_rows(d))
        with self.assertRaises(ValueError):prepare(self.path,self.p,m,p)

if __name__=='__main__':unittest.main()
