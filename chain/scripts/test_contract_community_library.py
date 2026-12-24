import copy
from contextlib import closing
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
import sqlite3
import tempfile
import unittest

from contract_bundle_sdk import starter, review
from contract_community_library import (SCHEMA, create, publish, discover, ai_context, withdraw, set_epoch, propose_reward)
from contract_harmony import digest


def doc(i, author='alice', template='game-crafting'):
    return dict(listing=f'bundle-{i:04}',revision=1,publisher=author,previous='',fork='',title=f'Crafting bundle {i}',description='Resource inventory and NFT',tags=['game','forge'],license='MIT',visibility='public',bundle=starter(template),scripts={'craft.py':f'# community example {i}\namount = {i}\n'})


def approval(d):
    return dict(publication_pin=digest([SCHEMA,'publication',d]),bundle_review_pin=review(d['bundle'])['report_sha256'],publisher=d['publisher'],reviewer='independent-reviewer',approved=True)


class LibraryTest(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory();self.addCleanup(self.tmp.cleanup)
        self.path=Path(self.tmp.name)/'library.sqlite';create(self.path)

    def add(self,i,author='alice'):
        d=doc(i,author);return publish(self.path,d,approval(d))

    def policy(self,budget=30,per_author=20):
        p=dict(epoch='epoch-1',source='community-pool-proposal',denom='uinpi',budget=budget,per_use=10,per_author=per_author)
        set_epoch(self.path,p,digest(p));return p

    def use(self,pin,i,consumer='bob'):
        return dict(use_id=digest(['use',i]),publication_pin=pin,consumer=consumer,product=digest(['product',i]),epoch='epoch-1',outcome='verified-integration',evidence_pin=digest(['evidence',i]))

    def claim(self,u):return propose_reward(self.path,u,digest(u))

    def test_dynamic_catalog_beyond_examples(self):
        for i in range(120):self.add(i)
        after=''; seen=[]
        while True:
            page=discover(self.path,'',after,17);seen.extend(x['listing'] for x in page['items']);self.assertEqual(page['public_catalog_size'],120)
            if page['next_after'] is None:break
            after=page['next_after']
        self.assertEqual(len(set(seen)),120)
        found=discover(self.path,'example 119')['items'];self.assertEqual(len(found),1)
        ctx=ai_context(self.path,found[0]['publication_pin']);self.assertIn('amount = 119',ctx['document']['scripts']['craft.py']);self.assertFalse(ctx['execution_authorized'])
        self.assertEqual(discover(self.path,'notpresent')['items'],[])

    def test_private_and_unreviewed_not_indexed(self):
        d=doc(1);a=approval(d)
        for field,value in [('visibility','private'),('license','all-rights-reserved')]:
            x=dict(d,**{field:value})
            with self.assertRaises(ValueError):publish(self.path,x,approval(x))
        for changed in [dict(a,reviewer='alice'),dict(a,approved=False),dict(a,publication_pin='a'*64)]:
            with self.assertRaises(ValueError):publish(self.path,d,changed)
        self.assertEqual(discover(self.path)['public_catalog_size'],0)
        with self.assertRaises(FileExistsError):create(self.path)

    def test_revision_and_withdraw(self):
        d=doc(1);p=publish(self.path,d,approval(d));v=copy.deepcopy(d);v.update(revision=2,previous=p);v['scripts']['craft.py']='# newkeyword\namount=2\n'
        with self.assertRaises(ValueError):publish(self.path,dict(v,publisher='mallory'),approval(dict(v,publisher='mallory')))
        new=publish(self.path,v,approval(v));self.assertNotEqual(p,new);self.assertEqual(discover(self.path,'newkeyword')['items'][0]['revision'],2)
        self.assertEqual(discover(self.path,'example')['items'],[])
        with self.assertRaises(ValueError):ai_context(self.path,p)
        with self.assertRaises(ValueError):withdraw(self.path,d['listing'],'mallory')
        withdraw(self.path,d['listing'],'alice');self.assertEqual(discover(self.path)['items'],[])
        with self.assertRaises(ValueError):ai_context(self.path,new)

    def test_reward_caps_and_dedup(self):
        p=self.add(1);q=self.add(2,'carol');self.policy()
        u=self.use(p,1);out=self.claim(u);self.assertEqual(out['amount_base_units'],10);self.assertFalse(out['payment_authorized'])
        for changed in [u,dict(u,use_id=digest('other')),dict(self.use(p,5),consumer='alice'),dict(self.use(p,6),outcome='download')]:
            with self.assertRaises(ValueError):self.claim(changed)
        self.claim(self.use(p,2))
        with self.assertRaises(ValueError):self.claim(self.use(p,3))
        self.claim(self.use(q,4))
        with self.assertRaises(ValueError):self.claim(self.use(q,5))

    def test_fork_lineage_and_duplicate(self):
        d=doc(1);p=publish(self.path,d,approval(d));same=dict(d,listing='duplicate',publisher='carol')
        with self.assertRaises(ValueError):publish(self.path,same,approval(same))
        fork=doc(2,'carol');fork['fork']=p;q=publish(self.path,fork,approval(fork));self.policy()
        self.claim(self.use(p,1))
        with self.assertRaises(ValueError):self.claim(dict(self.use(q,2),product=self.use(p,1)['product']))
        with self.assertRaises(ValueError):self.claim(self.use(q,3,'alice'))

    def test_concurrent_budget(self):
        p=self.add(1);self.policy(10,10)
        def attempt(i):
            try:self.claim(self.use(p,i));return 1
            except ValueError:return 0
        with ThreadPoolExecutor(max_workers=4) as ex:self.assertEqual(sum(ex.map(attempt,range(8))),1)
        with closing(sqlite3.connect(self.path)) as c:self.assertEqual(c.execute('select sum(amount) from rewards').fetchone()[0],10)

    def test_integrity_and_missing_db(self):
        p=self.add(1)
        with closing(sqlite3.connect(self.path)) as c, c:
            raw=c.execute('select doc from revisions where pin=?',(p,)).fetchone()[0];c.execute('update revisions set doc=? where pin=?',(raw.replace('amount = 1','amount = 9'),p))
        with self.assertRaises(ValueError):ai_context(self.path,p)
        missing=self.path.with_name('missing.sqlite')
        with self.assertRaises(sqlite3.OperationalError):discover(missing)
        self.assertFalse(missing.exists())

if __name__=='__main__':unittest.main()
