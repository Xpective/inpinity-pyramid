import shutil
import sqlite3
import tempfile
import unittest
from pathlib import Path
from contextlib import closing
from concurrent.futures import ThreadPoolExecutor
from contract_harmony import digest
from contract_automation_ledger import reserve
from contract_automation_lifecycle import initialize_v2, inspect, reserve_v2, advance
import test_contract_product_guardian as guardian_tests


class LifecycleTest(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory();self.addCleanup(tmp.cleanup)
        self.path=Path(tmp.name)/'ledger.sqlite'
        self.p,self.e,self.v,_,self.o=guardian_tests.GuardianTest().fixture()
        self.c={k:self.p[k] for k in ('product','chain','genesis','budget')};self.c['denom']='uinpi'
        self.cp=digest(self.c)
        self.d=dict(product=self.p['product'],policy_pin=digest(self.p),delegate='operator',not_before=1,expires=20,denom='uinpi',max_batch_fee=10,rules={'craft':'c'*64},revoked=False)
        self.initial=initialize_v2(self.path,self.c,self.cp)['checkpoint']
        self.anchor=self.initial

    def args(self):
        return (self.p,digest(self.p),self.e,digest(self.e),self.v,digest(self.v),self.o,digest(self.o),self.d,digest(self.d),'operator',5)

    def reserve(self):
        r=reserve_v2(self.path,self.c,self.cp,self.anchor,*self.args());self.anchor=r['checkpoint'];return r

    def evidence(self,kind,tx='',fee=0):
        return dict(id=self.key,kind=kind,tx=tx,fee=fee,reference='e'*64,**{k:self.c[k] for k in ('product','chain','genesis','denom')})

    def move(self,kind,tx='',fee=0,**kwargs):
        e=self.evidence(kind,tx,fee);r=advance(self.path,self.c,self.cp,self.anchor,e,digest(e),**kwargs);self.anchor=r['checkpoint'];return r

    def start(self):
        r=self.reserve();self.key=r['ledger']['consumed'][0];return r

    def test_success_and_partial_fee_recovery(self):
        r=self.start();self.assertEqual((r['held'],r['paid'],r['available']),(6,0,4))
        self.move('approved');self.move('submitted','a'*64)
        r=self.move('confirmed','a'*64,2);self.assertEqual((r['held'],r['paid']),(6,0))
        r=self.move('settled','a'*64,2);self.assertEqual((r['held'],r['paid'],r['available']),(0,2,8))
        self.assertEqual(self.reserve()['new_proposals'],0)
        self.assertEqual(inspect(self.path,self.c,self.cp,self.anchor)['states'][self.key]['status'],'settled')

    def test_unknown_holds_budget_then_failed_fee(self):
        self.start();self.move('approved');self.move('submitted','a'*64)
        r=self.move('unknown','a'*64);self.assertEqual(r['held'],6)
        with self.assertRaises(ValueError):self.move('cancelled')
        with self.assertRaises(ValueError):self.move('failed','b'*64,1)
        r=self.move('failed','a'*64,1);self.assertEqual((r['held'],r['paid'],r['available']),(0,1,9))
        with self.assertRaises(ValueError):self.move('failed','a'*64,0)

    def test_cancel_and_reuse_budget_not_event(self):
        self.start();r=self.move('cancelled');self.assertEqual(r['available'],10)
        self.assertEqual(self.reserve()['new_proposals'],0)
        e=self.e[0];e['transaction_hash']='0x'+'d'*64
        e['event_id']=digest([e['schema'],e['chain_id'],e['genesis_hash'],e['transaction_hash'],e['receipt_log_index']])
        e['content_sha256']=digest({k:v for k,v in e.items() if k!='content_sha256'});self.v={e['event_id']:guardian_tests.trust(e)}
        r=self.reserve();self.assertEqual((r['new_proposals'],r['available'],len(r['states'])),(1,4,2))

    def test_stale_restore_and_legacy_bypass(self):
        old=self.path.with_suffix('.backup');shutil.copyfile(self.path,old)
        self.start();self.move('approved')
        with self.assertRaises(ValueError):reserve(self.path,self.c,self.cp,*self.args())
        shutil.copyfile(old,self.path)
        with self.assertRaises(ValueError):self.reserve()
        # An obsolete *external* anchor is not detectable locally: documented trust boundary.
        self.assertEqual(inspect(self.path,self.c,self.cp,self.initial)['states'],{})

    def test_rollback_and_invalid_fee(self):
        self.start();self.move('approved');self.move('submitted','a'*64)
        before=self.anchor
        with self.assertRaises(RuntimeError):self.move('confirmed','a'*64,2,_test_fail=True)
        self.assertEqual(inspect(self.path,self.c,self.cp,before)['states'][self.key]['status'],'submitted')
        with self.assertRaises(ValueError):self.move('confirmed','a'*64,7)
        self.move('confirmed','a'*64,2)
        with self.assertRaises(ValueError):self.move('settled','a'*64,1)
        self.move('settled','a'*64,2)

    def test_concurrent_stale_anchor(self):
        def attempt(_):
            try:return reserve_v2(self.path,self.c,self.cp,self.initial,*self.args())['new_proposals']
            except ValueError:return 0
        with ThreadPoolExecutor(max_workers=4) as pool:self.assertEqual(sum(pool.map(attempt,range(8))),1)

    def test_rehashed_tampering(self):
        self.start();self.move('approved')
        ev=self.evidence('cancelled')
        import json
        with closing(sqlite3.connect(self.path)) as db:
            with db:db.execute('UPDATE journal SET body=?,body_pin=? WHERE seq=1',(json.dumps(ev),digest(ev)))
        with self.assertRaises(ValueError):inspect(self.path,self.c,self.cp,self.anchor)

    def test_evidence_scope(self):
        self.start();e=self.evidence('approved');e['chain']='2'
        with self.assertRaises(ValueError):advance(self.path,self.c,self.cp,self.anchor,e,digest(e))
        e=self.evidence('approved')
        with self.assertRaises(ValueError):advance(self.path,self.c,self.cp,self.anchor,e,'b'*64)
        self.move('approved')

if __name__=='__main__':unittest.main()
