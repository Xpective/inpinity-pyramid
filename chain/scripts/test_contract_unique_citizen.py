import copy
import os
from pathlib import Path
import tempfile
import unittest
from contract_unique_citizen import create,UniqueService,YEAR,DEPOSIT
from contract_community_library import discover,create as public_create,publish
from contract_harmony import digest


class UniqueCitizenTest(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory(); self.addCleanup(self.tmp.cleanup)
        self.root=Path(self.tmp.name);self.db=self.root/'unique.sqlite'; create(self.db)
        self.public=self.root/'public.sqlite';public_create(self.public)
        self.key=os.urandom(32); self.now=YEAR+100
        self.views={x:dict(owner=i*40,chain_id='inpinity-test',genesis_hash='a'*64,height=5,app_hash='b'*64,
                    block_time=self.now,lock_since=100,vault_units=str(DEPOSIT),denom='uinpi',eligible=True)
                    for x,i in [('alice','1'),('bob','2')]}
        self.service=UniqueService(self.db,self.key,'inpinity-test','a'*64,lambda session: copy.deepcopy(self.views.get(session)))
        self.doc=dict(kind='prompt',title='Restricted title',source='Private citizen prompt: Grüße\r\n',visibility='unique',share_consent=True)

    def test_exact_boundary_and_sharing(self):
        self.views['alice']['block_time']-=1
        with self.assertRaises(ValueError):self.service.share('alice',self.doc)
        self.views['alice']['block_time']+=1
        r=self.service.share('alice',self.doc)
        self.assertEqual(self.service.list('bob')['items'][0]['title'],self.doc['title'])
        self.assertEqual(self.service.context('bob',r['item'],r['envelope_pin'])['document'],self.doc)
        self.assertEqual(discover(self.public)['items'],[])
        self.assertNotIn(self.doc['source'].encode(),self.db.read_bytes())
        self.assertNotIn(self.doc['title'].encode(),self.db.read_bytes())

    def test_refund_relock_and_underfunding(self):
        r=self.service.share('alice',self.doc)
        for patch in [dict(vault_units=str(DEPOSIT-1)),dict(eligible=False),dict(lock_since=self.now),dict(denom='inpi'),dict(genesis_hash='c'*64)]:
            old=self.views['bob'];self.views['bob']=dict(old,**patch)
            with self.assertRaises(ValueError):self.service.list('bob')
            with self.assertRaises(ValueError):self.service.context('bob',r['item'],r['envelope_pin'])
            self.views['bob']=old
        self.views['bob']['lock_since']=self.now;self.views['bob']['block_time']=self.now+YEAR
        self.assertEqual(len(self.service.list('bob')['items']),1)

    def test_session_and_explicit_consent(self):
        for doc in (dict(self.doc,visibility='public'),dict(self.doc,share_consent=False)):
            with self.assertRaises(ValueError):self.service.share('alice',doc)
        with self.assertRaises(ValueError):self.service.list('unknown')
        with self.assertRaises(ValueError):self.service.context('unknown','f'*64,'e'*64)

    def test_revision_and_withdraw_after_expiry(self):
        r=self.service.share('alice',self.doc)
        with self.assertRaises(ValueError):self.service.share('bob',self.doc,r['item'],r['envelope_pin'])
        s=self.service.share('alice',dict(self.doc,source='new'),r['item'],r['envelope_pin'])
        self.assertEqual(s['revision'],2)
        with self.assertRaises(ValueError):self.service.context('bob',r['item'],r['envelope_pin'])
        with self.assertRaises(ValueError):self.service.withdraw('bob',s['item'],s['envelope_pin'])
        self.views['alice']['eligible']=False
        self.service.withdraw('alice',s['item'],s['envelope_pin'])
        self.assertEqual(self.service.list('bob')['items'],[])
        with self.assertRaises(ValueError):self.service.context('bob',s['item'],s['envelope_pin'])

    def test_wrong_key_and_tamper(self):
        r=self.service.share('alice',self.doc)
        bad=UniqueService(self.db,os.urandom(32),'inpinity-test','a'*64,lambda s:self.views[s])
        with self.assertRaises(ValueError):bad.context('bob',r['item'],r['envelope_pin'])
        import sqlite3
        with sqlite3.connect(self.db) as c:c.execute("UPDATE unique_revisions SET previous=?",('f'*64,))
        with self.assertRaises(ValueError):self.service.context('bob',r['item'],r['envelope_pin'])

    def test_eligibility_lost_during_write(self):
        checks=[self.views['alice'],dict(self.views['alice'],eligible=False)]
        service=UniqueService(self.db,self.key,'inpinity-test','a'*64,lambda _: checks.pop(0))
        with self.assertRaises(ValueError):service.share('alice',self.doc)
        self.assertEqual(self.service.list('bob')['items'],[])

    def test_nonpublic_bundle_and_script(self):
        for kind in ('bundle','script'):
            r=self.service.share('alice',dict(self.doc,kind=kind))
            c=self.service.context('bob',r['item'],r['envelope_pin'])
            self.assertFalse(c['public_index_authorized']);self.assertFalse(c['training_authorized']);self.assertFalse(c['execution_authorized'])
        self.assertEqual(discover(self.public)['public_catalog_size'],0)

if __name__=='__main__':unittest.main()
