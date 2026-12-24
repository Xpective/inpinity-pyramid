import copy
import os
from pathlib import Path
import tempfile
import unittest
from contract_community_library import create,publish,withdraw
from contract_community_intelligence import upgrade
from contract_code_genome import archive_fragments,open_fragments,seal_private,open_private,function_graph,CHUNK,fragment_proof,verify_fragment,store_private,recover_private,function_context
from contract_harmony import digest
from test_contract_community_library import doc,approval


class GenomeTest(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory();self.addCleanup(self.tmp.cleanup);r=Path(self.tmp.name)
        self.db=r/'db';create(self.db);upgrade(self.db)
        self.roots=[r/'a',r/'b'];[p.mkdir() for p in self.roots]
        self.d=doc(1);self.source='x'*CHUNK+'Grüße\r\n';self.d['scripts']={'a.md':self.source,'b.md':'x'*CHUNK+'other','craft.py':'def helper(x): return x+1\ndef compute(x): return helper(x)\n'}
        self.p=publish(self.db,self.d,approval(self.d));self.scope=dict(owner='alice',project='game',revision=1);self.key=os.urandom(32)

    def test_fragment_dedup_and_recovery(self):
        m=archive_fragments(self.db,self.p,self.roots);rows=m['body']['files'];self.assertEqual(rows[0]['chunks'][0],rows[1]['chunks'][0])
        self.assertEqual(len(list(self.roots[0].iterdir())),4)
        (self.roots[0]/rows[0]['chunks'][0]['sha256']).write_bytes(b'bad')
        (self.roots[1]/rows[0]['chunks'][1]['sha256']).unlink()
        self.assertEqual(open_fragments(self.db,m,m['manifest_pin'],'a.md',self.roots),self.source)
        (self.roots[1]/rows[0]['chunks'][0]['sha256']).unlink()
        with self.assertRaises(ValueError):open_fragments(self.db,m,m['manifest_pin'],'a.md',self.roots)

    def test_fragment_manifest_and_withdrawal(self):
        m=archive_fragments(self.db,self.p,self.roots);bad=copy.deepcopy(m);bad['body']['files'][0]['chunks'].reverse();bad['manifest_pin']=digest(bad['body'])
        with self.assertRaises(ValueError):open_fragments(self.db,bad,bad['manifest_pin'],'a.md',self.roots)
        withdraw(self.db,self.d['listing'],self.d['publisher'])
        with self.assertRaises(ValueError):open_fragments(self.db,m,m['manifest_pin'],'a.md',self.roots)

    def test_private_envelope(self):
        a=seal_private(self.source,self.scope,self.key);b=seal_private(self.source,self.scope,self.key)
        self.assertNotEqual(a,b);self.assertEqual(open_private(a,a['envelope_pin'],self.scope,self.key),self.source)
        self.assertNotIn(self.source,a['body']['ciphertext'])
        with self.assertRaises(ValueError):open_private(a,a['envelope_pin'],self.scope,os.urandom(32))
        with self.assertRaises(ValueError):open_private(a,a['envelope_pin'],dict(self.scope,revision=2),self.key)
        a['body']['ciphertext']=format(int(a['body']['ciphertext'][:2],16)^1,'02x')+a['body']['ciphertext'][2:];a['envelope_pin']=digest(a['body'])
        with self.assertRaises(ValueError):open_private(a,a['envelope_pin'],self.scope,self.key)

    def test_private_scope_rebinding(self):
        a=seal_private('secret',self.scope,self.key);a['body']['scope']['owner']='mallory';a['envelope_pin']=digest(a['body'])
        with self.assertRaises(ValueError):open_private(a,a['envelope_pin'],a['body']['scope'],self.key)

    def test_fragment_proof(self):
        m=archive_fragments(self.db,self.p,self.roots);w=fragment_proof(m,m['manifest_pin'],'a.md',0)
        self.assertTrue(verify_fragment(m,m['manifest_pin'],w,b'x'*CHUNK))
        with self.assertRaises(ValueError):verify_fragment(m,m['manifest_pin'],dict(w,siblings=['1'*64]),b'x'*CHUNK)
        with self.assertRaises(ValueError):verify_fragment(m,m['manifest_pin'],w,b'z'*CHUNK)

    def test_persistent_private_vault(self):
        root=self.roots[0];root.chmod(0o700)
        ref=store_private(root,self.source,self.scope,self.key)
        self.assertEqual(recover_private(root,ref,ref['object_pin'],ref['envelope_pin'],self.scope,self.key),self.source)
        raw=(root/ref['object_pin']).read_bytes();self.assertNotIn(self.source.encode(),raw)
        with self.assertRaises(ValueError):recover_private(root,ref,ref['object_pin'],ref['envelope_pin'],self.scope,os.urandom(32))
        root.chmod(0o755)
        with self.assertRaises(ValueError):recover_private(root,ref,ref['object_pin'],ref['envelope_pin'],self.scope,self.key)

    def test_function_graph(self):
        g=function_graph(self.db,self.p);b=g['body'];nodes={r['name']:r['id'] for r in b['nodes']}
        self.assertEqual(b['edges'],[dict(source=nodes['compute'],target=nodes['helper'],kind='syntactic-name-reference')]);self.assertEqual(b['skipped'],['a.md','b.md']);self.assertFalse(b['execution_authorized']);self.assertEqual(g['graph_pin'],digest(b))
        self.assertEqual(function_context(self.db,self.p,g['graph_pin'],nodes['compute'])['source'],'def compute(x): return helper(x)\n')
        with self.assertRaises(ValueError):function_context(self.db,self.p,digest('wrong'),nodes['compute'])
        withdraw(self.db,self.d['listing'],self.d['publisher'])
        with self.assertRaises(ValueError):function_graph(self.db,self.p)

if __name__=='__main__':unittest.main()
