import tempfile
import unittest
from pathlib import Path
from concurrent.futures import ThreadPoolExecutor
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.serialization import Encoding, PublicFormat
from contract_harmony import digest
from contract_transaction_bridge import checkpoint_body, verify_checkpoint
from contract_recovery_witness import create_witness,witness_vote,review_rotation,ROTATION
from test_contract_transaction_bridge import verify

class WitnessTest(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.addCleanup(self.temp.cleanup)
        self.keys={f'node{i}':Ed25519PrivateKey.generate() for i in range(4)}
        self.members={k:v.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw).hex() for k,v in self.keys.items()}
        self.product='1'*64;self.paths={k:Path(self.temp.name)/k for k in self.keys}
        for k,path in self.paths.items():create_witness(path,self.product,k,self.members,3)

    def vote(self,k,body,prior=None,sign=None):
        return witness_vote(self.paths[k],body,k,self.members,3,prior,body['ledger_pin'],sign or self.keys[k].sign,verify)

    def test_quorum_restart_and_conflict(self):
        a=checkpoint_body(self.product,1,'','2'*64)
        sigs={k:self.vote(k,a) for k in list(self.keys)[:3]}
        prior=verify_checkpoint(a,sigs,self.members,3,None,a['ledger_pin'],verify)
        self.assertEqual(self.vote('node0',a),sigs['node0'])
        self.assertRaises(ValueError,self.vote,'node0',checkpoint_body(self.product,1,'','3'*64))
        b=checkpoint_body(self.product,2,prior['head'],'3'*64)
        sigs={k:self.vote(k,b,prior) for k in list(self.keys)[:3]}
        self.assertEqual(verify_checkpoint(b,sigs,self.members,3,prior,b['ledger_pin'],verify)['sequence'],2)
        self.assertRaises(ValueError,self.vote,'node0',a)
        self.assertRaises(ValueError,self.vote,'node3',b,prior)

    def test_concurrent_conflicting_vote(self):
        bodies=[checkpoint_body(self.product,1,'',x*64) for x in ('2','3')]
        def attempt(body):
            try:return self.vote('node0',body)
            except ValueError:return None
        with ThreadPoolExecutor(max_workers=2) as pool:results=list(pool.map(attempt,bodies))
        self.assertEqual(sum(r is not None for r in results),1)

    def test_signing_failure_persists_reservation(self):
        a=checkpoint_body(self.product,1,'','2'*64)
        def fail(_):raise RuntimeError('injected signer outage')
        self.assertRaises(RuntimeError,self.vote,'node0',a,None,fail)
        self.assertRaises(ValueError,self.vote,'node0',checkpoint_body(self.product,1,'','3'*64))
        self.assertTrue(self.vote('node0',a))
        self.paths['node1'].unlink();self.assertRaises(Exception,self.vote,'node1',a)
        self.assertFalse(self.paths['node1'].exists())

    def test_rotation_dual_quorum(self):
        head={'product':self.product,'sequence':1,'head':'2'*64}
        new_keys=dict(self.keys,node3=Ed25519PrivateKey.generate());new_members={k:v.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw).hex() for k,v in new_keys.items()}
        proposal=digest([ROTATION,self.product,head,self.members,3,new_members,3])
        def signatures(role,keys):return {k:v.sign(bytes.fromhex(digest([ROTATION,role,proposal]))).hex() for k,v in list(keys.items())[1:]}
        old,new=signatures('old',self.keys),signatures('new',new_keys)
        args=(self.product,head,self.members,3,new_members,3)
        result=review_rotation(*args,old,new,verify);self.assertTrue(result['dual_quorum_verified']);self.assertFalse(result['activation_authorized'])
        self.assertRaises(ValueError,review_rotation,*args,old,dict(list(new.items())[:2]),verify)
        self.assertRaises(ValueError,review_rotation,*args,old,old,verify)

if __name__=='__main__':unittest.main()
