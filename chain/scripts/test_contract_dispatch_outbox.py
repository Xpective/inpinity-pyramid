import copy
import sqlite3
import tempfile
import unittest
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey
from cryptography.hazmat.primitives.serialization import Encoding, PublicFormat
from contract_harmony import digest
from contract_transaction_bridge import CHECKPOINT, verify_checkpoint
from contract_dispatch_outbox import (build_draft,create_dispatch,reserve_draft,
                                      publication_pending,acknowledge_publication,reserve_saga_continuation)
from contract_saga_store import create_saga, update_saga
from contract_recovery_witness import create_witness, witness_vote
import test_contract_transaction_bridge as bridge_test
from test_contract_transaction_bridge import verify


class DispatchOutboxTest(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory();self.addCleanup(self.tmp.cleanup)
        self.path=Path(self.tmp.name)/'dispatch.db';self.scope='8'*64
        self.keys={f'node{i}':Ed25519PrivateKey.generate() for i in range(4)}
        self.members={k:v.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw).hex() for k,v in self.keys.items()}
        create_dispatch(self.path,self.scope,self.members,3)

    def inputs(self, family='evm', cross=False):
        s,r=bridge_test.TransactionBridgeTest().fixture(family)
        out={'type':'uint256','unit':'raw','decimals':0,'asset':'','value':42}
        s['effect_pin']=r['effect_pin']=digest(out)
        dest,_=bridge_test.TransactionBridgeTest().fixture('solana' if cross else family)
        t={k:copy.deepcopy(dest[k]) for k in ('product','network','target','target_fingerprint','fee_asset','fee_limit')}
        t.update(function='d'*64,input_type='uint256')
        p={k:copy.deepcopy(t[k]) for k in ('product','network','target','target_fingerprint','fee_asset')}
        p.update(functions=[t['function']],fee_cap=10,enabled=True)
        b={'source_receipt':digest(r),'target_template':digest(t),'proof_pin':'e'*64} if cross else None
        return dict(source=s,source_pin=digest(s),receipt=r,receipt_pin=digest(r),output=out,
                    template=t,template_pin=digest(t),policy=p,policy_pin=digest(p),boundary=b,boundary_pin=digest(b) if b else '')

    def reserve(self,inputs,head=None):
        return reserve_draft(self.path,self.scope,self.members,3,head,verify,**inputs)

    def cert(self,body,prior=None):
        msg=bytes.fromhex(digest([CHECKPOINT,body,self.members,3]))
        sigs={k:self.keys[k].sign(msg).hex() for k in list(self.keys)[:3]}
        return verify_checkpoint(body,sigs,self.members,3,prior,body['ledger_pin'],verify),sigs

    def ack(self,head,sigs):
        return acknowledge_publication(self.path,self.scope,self.members,3,head,sigs,verify)

    def pending(self,head=None):
        return publication_pending(self.path,self.scope,self.members,3,head,verify)

    def test_dynamic_three_profiles(self):
        for family in ('evm','cosmos','solana'):
            with self.subTest(family=family):
                d=build_draft(**self.inputs(family));self.assertEqual(d['output']['value'],42)
                self.assertNotIn('tx',d);self.assertFalse(d['execution_authorized'])
        d=build_draft(**self.inputs('cosmos',True));self.assertFalse(d['proof_verified'])

    def test_reject_unbound_and_wrong_types(self):
        for case in ('output','overflow','asset','input','function','fee','boundary','failure'):
            with self.subTest(case=case):
                x=self.inputs('cosmos',True)
                if case=='output':x['output']['value']=43
                elif case=='overflow':x['output']['value']=2**256
                elif case=='asset':x['output']['asset']='token'
                elif case=='input':x['template']['input_type']='bool';x['template_pin']=digest(x['template'])
                elif case=='function':x['policy']['functions']=['f'*64];x['policy_pin']=digest(x['policy'])
                elif case=='fee':x['policy']['fee_cap']=9;x['policy_pin']=digest(x['policy'])
                elif case=='boundary':x['boundary']['source_receipt']='f'*64;x['boundary_pin']=digest(x['boundary'])
                else:x['receipt'].update(status='failed',effect_pin='');x['receipt_pin']=digest(x['receipt'])
                self.assertRaises(ValueError,build_draft,**x)

    def test_pending_restart_and_external_ack(self):
        v=self.reserve(self.inputs());body=v['checkpoint'];h,s=self.cert(body)
        self.assertEqual(self.pending()['pending'],body)
        self.assertEqual(self.pending()['draft'],v['draft'])
        self.assertTrue(self.pending(h)['external_matches_pending'])
        self.assertRaises(ValueError,self.ack,None,s)
        self.assertRaises(ValueError,self.ack,h,dict(s,node0='0'*128))
        self.assertEqual(self.ack(h,s),h)
        self.assertIsNone(self.pending(h)['pending'])
        self.assertRaises(ValueError,self.pending,None)

    def test_replay_survives_product_and_version_changes(self):
        x=self.inputs();v=self.reserve(x);h,s=self.cert(v['checkpoint']);self.ack(h,s)
        y=self.inputs();y['source']['id']='9'*64;y['source']['product']='7'*64;y['source_pin']=digest(y['source'])
        y['template']['product']=y['policy']['product']='7'*64
        y['template']['target_fingerprint']=y['policy']['target_fingerprint']='9'*64
        y['template_pin']=digest(y['template']);y['policy_pin']=digest(y['policy'])
        self.assertEqual(build_draft(**x)['replay_key'],build_draft(**y)['replay_key'])
        self.assertRaisesRegex(ValueError,'replay',self.reserve,y,h)
        self.assertIsNone(self.pending(h)['pending'])

    def test_concurrent_reservations(self):
        def attempt(_):
            try:return self.reserve(self.inputs())
            except ValueError:return None
        with ThreadPoolExecutor(max_workers=4) as pool: rows=list(pool.map(attempt,range(8)))
        self.assertEqual(sum(r is not None for r in rows),1)

    def test_write_failure_and_rollback(self):
        with sqlite3.connect(self.path) as db:
            db.execute("CREATE TRIGGER stop BEFORE INSERT ON outbox BEGIN SELECT RAISE(ABORT,'test failure'); END")
        self.assertRaises(sqlite3.IntegrityError,self.reserve,self.inputs())
        self.assertIsNone(self.pending()['pending'])
        with sqlite3.connect(self.path) as db:db.execute('DROP TRIGGER stop')
        old=self.path.read_bytes();v=self.reserve(self.inputs());h,s=self.cert(v['checkpoint']);self.ack(h,s)
        self.path.write_bytes(old)
        self.assertRaises(ValueError,self.pending,h)
        self.assertRaises(ValueError,self.reserve,self.inputs(),h)

    def test_second_checkpoint_and_tampering(self):
        v=self.reserve(self.inputs());h,s=self.cert(v['checkpoint']);self.ack(h,s)
        w=self.reserve(self.inputs('cosmos'),h);h2,s2=self.cert(w['checkpoint'],h);self.ack(h2,s2)
        self.assertEqual(h2['sequence'],2)
        with sqlite3.connect(self.path) as db: db.execute("UPDATE outbox SET replay=? WHERE seq=1",('f'*64,))
        self.assertRaises(ValueError,self.pending,h2)

    def test_missing_database_no_create(self):
        self.path.unlink();self.assertRaises(sqlite3.OperationalError,self.pending)
        self.assertFalse(self.path.exists())

    def test_persisted_saga_continuation_and_witness_publication(self):
        x=self.inputs();source=x.pop('source');x.pop('source_pin');receipt=x.pop('receipt');rp=x.pop('receipt_pin')
        w={'product':source['product'],'steps':[{'id':'step0','plan':source,'deadline':100,'bridge_pin':'','compensation':None}]}
        p={k:copy.deepcopy(source[k]) for k in ('product','network','target','target_fingerprint','fee_asset')}
        p.update(calls=[source['call_pin']],fee_cap=10,enabled=True)
        policies={'step0':p};path=Path(self.tmp.name)/'saga.db';initial=create_saga(path,w,policies,1)
        def reserve(head):
            return reserve_saga_continuation(self.path,self.scope,self.members,3,None,verify,path,w,policies,head,**x)
        self.assertRaises(ValueError,reserve,initial)
        snapshot={'now':2,'observations':{'step0':{'state':'resolved','receipt':receipt,'receipt_pin':rp,'bridge_pin':''}},'bridges':{},'trusted_receipts':{'step0':rp},'trusted_bridges':{}}
        head=update_saga(path,w,policies,initial,snapshot)
        result=reserve(head);body=result['checkpoint'];sigs={}
        for member in list(self.keys)[:3]:
            witness=Path(self.tmp.name)/(member+'.db')
            create_witness(witness,self.scope,member,self.members,3)
            sigs[member]=witness_vote(witness,body,member,self.members,3,None,body['ledger_pin'],self.keys[member].sign,verify)
        published=verify_checkpoint(body,sigs,self.members,3,None,body['ledger_pin'],verify)
        self.assertEqual(self.ack(published,sigs),published)
        self.assertEqual(result['draft']['receipt_pin'],rp)
        self.assertIsNone(self.pending(published)['pending'])

if __name__=='__main__':unittest.main()
