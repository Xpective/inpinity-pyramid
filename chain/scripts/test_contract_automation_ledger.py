import copy
from contextlib import closing
import concurrent.futures
import sqlite3
import tempfile
import unittest
from pathlib import Path
from contract_harmony import digest
from contract_automation_ledger import initialize, reserve
import test_contract_product_guardian as guardian_tests


class LedgerTest(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory();self.addCleanup(self.tmp.cleanup)
        self.path=Path(self.tmp.name)/'ledger.sqlite'
        self.p,self.e,self.v,_,self.o=guardian_tests.GuardianTest().fixture()
        self.c={k:self.p[k] for k in ('product','chain','genesis','budget')};self.c['denom']='uinpi'
        self.d=dict(product=self.p['product'],policy_pin=digest(self.p),delegate='operator',not_before=1,expires=20,denom='uinpi',max_batch_fee=10,rules={'craft':'c'*64},revoked=False)
        initialize(self.path,self.c,digest(self.c))

    def run_reserve(self,**kwargs):
        return reserve(self.path,self.c,digest(self.c),self.p,digest(self.p),self.e,digest(self.e),self.v,digest(self.v),self.o,digest(self.o),self.d,digest(self.d),kwargs.pop('delegate','operator'),kwargs.pop('now',5),**kwargs)

    def test_restart_and_replay(self):
        a=self.run_reserve();self.assertEqual((a['new_proposals'],a['available']),(1,4));self.assertFalse(a['execution_authorized'])
        b=self.run_reserve();self.assertEqual((b['new_proposals'],b['available']),(0,4));self.assertEqual(a['ledger'],b['ledger'])
        with self.assertRaises(FileExistsError):initialize(self.path,self.c,digest(self.c))

    def test_rollback(self):
        with self.assertRaises(RuntimeError):self.run_reserve(_test_fail_after=1)
        self.assertEqual(self.run_reserve()['new_proposals'],1)

    def test_concurrency(self):
        with concurrent.futures.ThreadPoolExecutor(max_workers=4) as pool:
            results=list(pool.map(lambda _:self.run_reserve(),range(8)))
        self.assertEqual(sum(r['new_proposals'] for r in results),1)
        self.assertTrue(all(r['available']==4 for r in results))

    def test_delegation_scope(self):
        original=copy.deepcopy(self.d)
        for key,value in [('revoked',True),('denom','other'),('expires',5),('max_batch_fee',5),('rules',{'craft':'f'*64}),('policy_pin','f'*64)]:
            with self.subTest(key=key):
                self.d=dict(original,**{key:value})
                with self.assertRaises(ValueError):self.run_reserve()
        self.d=original
        with self.assertRaises(ValueError):self.run_reserve(delegate='other')
        self.assertEqual(self.run_reserve()['new_proposals'],1)

    def test_guardian_block(self):
        self.o['paused']=True
        r=self.run_reserve();self.assertEqual((r['status'],r['available']),('BLOCKED',10))
        self.o['paused']=False;self.assertEqual(self.run_reserve()['new_proposals'],1)

    def test_stored_tampering(self):
        self.run_reserve()
        with closing(sqlite3.connect(self.path)) as db:
            with db:
                db.execute("UPDATE intents SET body_pin = ?", ('f'*64,))
        with self.assertRaises(ValueError):self.run_reserve()

    def test_persistent_budget(self):
        self.run_reserve()
        e=self.e[0];e['transaction_hash']='0x'+'d'*64
        e['event_id']=digest([e['schema'],e['chain_id'],e['genesis_hash'],e['transaction_hash'],e['receipt_log_index']])
        e['content_sha256']=digest({k:v for k,v in e.items() if k!='content_sha256'})
        self.v={e['event_id']:guardian_tests.trust(e)}
        result=self.run_reserve()
        self.assertEqual((result['status'],result['available'],result['new_proposals']),('BLOCKED',4,0))
        self.assertIn('BUDGET_EXCEEDED',result['reasons'])

    def test_missing_and_config_change(self):
        self.c['budget']=11
        with self.assertRaises(ValueError):self.run_reserve()
        self.c['budget']=10;self.path.unlink()
        with self.assertRaises(ValueError):self.run_reserve()
        self.assertFalse(self.path.exists())

if __name__=='__main__':unittest.main()
