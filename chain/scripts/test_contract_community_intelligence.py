from contextlib import closing
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
import sqlite3
import tempfile
import unittest
from contract_community_library import create,publish,withdraw,discover,set_epoch,propose_reward
from contract_community_intelligence import (upgrade,semantic_search,dna,set_dependencies,record_lesson,knowledge_context,prove_contribution,configure_epoch,propose_royalty,retrieve)
from test_contract_community_library import doc,approval
from contract_harmony import digest

class IntelligenceTest(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory();self.addCleanup(self.tmp.cleanup)
        self.path=Path(self.tmp.name)/'library.sqlite';create(self.path);upgrade(self.path)
    def add(self,i,author='alice',fork='',source=None):
        d=doc(i,author);d['fork']=fork
        if source is not None:d['scripts']['craft.py']=source
        return publish(self.path,d,approval(d)),d
    def deps(self,p,dependencies=()):
        d=dict(publication=p,dependencies=list(dependencies),review_evidence=digest(['dependency review',p]));set_dependencies(self.path,d,digest(d))
    def proof(self,p,reviewer='reviewer'):
        d=dict(publication=p,reviewer=reviewer,test_evidence=digest(['tests',p]),quality_evidence=digest(['quality',p]),outcome='substantive-reviewed');prove_contribution(self.path,d,digest(d))
    def epoch(self,budget=100,author=50,consumer=3):
        p=dict(epoch='epoch-1',source='community-pool-proposal',denom='uinpi',budget=budget,per_use=10,per_author=author);set_epoch(self.path,p,digest(p))
        q=dict(epoch=p['epoch'],identities={'alice':'a','alice-alt':'a','bob':'b','bob-alt':'b','carol':'c','dave':'d','reviewer':'r','reviewer-alt':'a'},max_consumer_uses=consumer,root_bps=4000,identity_evidence=digest('host identity fixture'));configure_epoch(self.path,q,digest(q))
    def use(self,p,i,consumer='bob',controller=None):
        return dict(use_id=digest(['use',i]),publication_pin=p,consumer=consumer,product=digest(['product',i]),product_controller=controller or consumer,epoch='epoch-1',outcome='verified-integration',evidence_pin=digest(['evidence',i]))
    def claim(self,u):return propose_royalty(self.path,u,digest(u))
    def test_semantic_dynamic_catalog(self):
        for i in range(120):last,_=self.add(i)
        result=semantic_search(self.path,'Schmiede',100)
        self.assertEqual(result['scanned'],120);self.assertEqual(result['matched'],120);self.assertEqual(len(result['items']),100);self.assertFalse(result['embedding_model'])
        self.assertEqual(semantic_search(self.path,'example 119',1)['items'][0]['publication_pin'],last)
        withdraw(self.path,'bundle-0119','alice');self.assertEqual(semantic_search(self.path,'Schmiede')['scanned'],119)
    def test_bundle_dna_and_revision(self):
        root,_=self.add(1);fork,d=self.add(2,'carol',root)
        d.update(revision=2,previous=fork);d['scripts']['craft.py']='amount = 999\n';head=publish(self.path,d,approval(d))
        result=dna(self.path,head);self.assertEqual(result['root'],root);self.assertEqual([x['publication_pin'] for x in result['chain']],[head,fork,root]);self.assertEqual(result,dna(self.path,head))
        with closing(sqlite3.connect(self.path)) as c,c:c.execute('UPDATE revisions SET root=? WHERE pin=?',(head,fork))
        with self.assertRaises(ValueError):dna(self.path,head)
    def test_dependency_genome_stale(self):
        a,ad=self.add(1);b,_=self.add(2)
        with self.assertRaises(ValueError):self.deps(b,[a])
        self.deps(a);self.deps(b,[a]);self.assertTrue(knowledge_context(self.path,b)['dependency_genome']['complete'])
        ad.update(revision=2,previous=a);ad['scripts']['craft.py']='amount=44\n';v2=publish(self.path,ad,approval(ad));self.deps(v2)
        out=knowledge_context(self.path,b)['dependency_genome'];self.assertFalse(out['complete']);self.assertEqual(out['stale'],[a])
        with self.assertRaises(ValueError):self.deps(b,[v2])
    def test_journal_and_ai_context(self):
        a,_=self.add(1);self.deps(a)
        lesson=dict(publication=a,author='alice',reviewer='reviewer',finding='Use typed uint256 amount',test_evidence=digest('test'),outcome='verified-pattern')
        record_lesson(self.path,lesson,digest(lesson));out=knowledge_context(self.path,a)
        self.assertEqual(out['lessons'][0]['lesson'],lesson);self.assertFalse(out['model_trained']);self.assertFalse(out['execution_authorized'])
        for changed in [lesson,dict(lesson,reviewer='alice'),dict(lesson,outcome='unreviewed')]:
            with self.assertRaises(ValueError):record_lesson(self.path,changed,digest(changed))
        withdraw(self.path,'bundle-0001','alice')
        with self.assertRaises(ValueError):knowledge_context(self.path,a)
    def test_contribution_cosmetic_and_substantive(self):
        root,_=self.add(1,source='amount=1\n');cosmetic,_=self.add(2,'carol',root,'# new comment\namount = 1\n');substantive,_=self.add(3,'carol',root,'amount = 2\n')
        self.proof(root)
        with self.assertRaises(ValueError):self.proof(cosmetic)
        with self.assertRaises(ValueError):self.proof(substantive,'carol')
        self.proof(substantive)
        with self.assertRaises(ValueError):self.proof(substantive)
    def test_royalty_tree_conservation(self):
        root,_=self.add(1);mid,_=self.add(2,'carol',root);last,_=self.add(3,'dave',mid)
        for p in (root,mid,last):self.proof(p);self.deps(p)
        self.epoch();out=self.claim(self.use(last,1))
        self.assertEqual({s['publisher']:s['amount_base_units'] for s in out['splits']},{'alice':4,'carol':3,'dave':3});self.assertEqual(sum(s['amount_base_units'] for s in out['splits']),10);self.assertFalse(out['payment_authorized'])
        with self.assertRaises(ValueError):self.claim(self.use(last,1))
        with self.assertRaises(ValueError):self.claim(dict(self.use(mid,2),product=self.use(last,1)['product']))
    def test_sybil_alias_and_controller(self):
        a,_=self.add(1);self.deps(a);self.proof(a);self.epoch(100,50,1)
        for u in [self.use(a,1,'alice-alt'),self.use(a,2,'unknown'),self.use(a,3,'bob','carol')]:
            with self.assertRaises(ValueError):self.claim(u)
        self.claim(self.use(a,4,'bob'))
        with self.assertRaises(ValueError):self.claim(self.use(a,5,'bob-alt'))
    def test_related_reviewer_and_missing_proof(self):
        a,_=self.add(1);self.deps(a);self.epoch()
        with self.assertRaises(ValueError):self.claim(self.use(a,1))
        self.proof(a,'reviewer-alt')
        with self.assertRaises(ValueError):self.claim(self.use(a,2))
    def test_budget_and_parallel_atomicity(self):
        a,_=self.add(1);self.deps(a);self.proof(a);self.epoch(10,10,10)
        def attempt(i):
            try:self.claim(self.use(a,i));return 1
            except ValueError:return 0
        with ThreadPoolExecutor(max_workers=4) as ex:self.assertEqual(sum(ex.map(attempt,range(8))),1)
        with closing(sqlite3.connect(self.path)) as c:
            self.assertEqual(c.execute('SELECT sum(amount) FROM rewards').fetchone()[0],10);self.assertEqual(c.execute('SELECT sum(amount) FROM royalty_splits').fetchone()[0],10);self.assertEqual(c.execute('SELECT count(*) FROM reuse_groups').fetchone()[0],1)
    def test_upgrade_preserves_and_blocks_legacy(self):
        a,_=self.add(1);self.deps(a);self.proof(a);self.epoch()
        legacy=self.use(a,1);del legacy['product_controller']
        with self.assertRaises(ValueError):propose_reward(self.path,legacy,digest(legacy))
        with closing(sqlite3.connect(self.path)) as c,c:
            with self.assertRaises(sqlite3.IntegrityError):c.execute('INSERT INTO rewards VALUES(?,?,?,?,?,?,?,?,?)',(legacy['use_id'],a,legacy['product'],'bob','alice',legacy['evidence_pin'],'epoch-1',10,'{}'))
        with self.assertRaises(ValueError):upgrade(self.path)
        self.assertEqual(discover(self.path)['public_catalog_size'],1);self.assertEqual(self.claim(self.use(a,2))['amount_base_units'],10)
    def test_legacy_rows_preserved_on_upgrade(self):
        old=self.path.with_name('old.sqlite');create(old);d=doc(1);p=publish(old,d,approval(d))
        policy=dict(epoch='epoch-1',source='community-pool-proposal',denom='uinpi',budget=10,per_use=10,per_author=10);set_epoch(old,policy,digest(policy))
        legacy=self.use(p,1);del legacy['product_controller'];propose_reward(old,legacy,digest(legacy));upgrade(old)
        with closing(sqlite3.connect(old)) as c:self.assertEqual(c.execute('SELECT sum(amount) FROM rewards').fetchone()[0],10)
        q=dict(epoch='epoch-1',identities={'alice':'a','bob':'b'},max_consumer_uses=1,root_bps=4000,identity_evidence=digest('host'))
        with self.assertRaises(ValueError):configure_epoch(old,q,digest(q))
    def test_copy_across_bundle_roots(self):
        a,_=self.add(1,source='amount=1\n');b,_=self.add(2,'carol',source='# copied\namount = 1\n');self.proof(a)
        with self.assertRaises(ValueError):self.proof(b)
    def test_retrieval_source_budget(self):
        a,_=self.add(1);b,_=self.add(2);self.deps(a);self.deps(b)
        out=retrieve(self.path,'Schmiede',2,1048576)
        self.assertEqual({x['publication_pin'] for x in out['contexts']},{a,b});self.assertFalse(out['model_trained'])
        limited=retrieve(self.path,'Schmiede',2,1024);self.assertEqual(len(limited['omitted_for_budget']),2);self.assertEqual(limited['contexts'],[])
        with self.assertRaises(ValueError):retrieve(self.path,'Schmiede',11)
    def test_independent_roots_same_product(self):
        a,_=self.add(1);b,_=self.add(2,'carol')
        for p in (a,b):self.deps(p);self.proof(p)
        self.epoch(100,50,5);u=self.use(a,1);self.claim(u);self.claim(dict(self.use(b,2),product=u['product']))
    def test_group_author_cap(self):
        a,_=self.add(1);b,_=self.add(2,'alice-alt')
        for p in (a,b):self.deps(p);self.proof(p)
        self.epoch(100,10,5);self.claim(self.use(a,1))
        with self.assertRaises(ValueError):self.claim(self.use(b,2))
    def test_missing_dependency_no_reward(self):
        a,_=self.add(1);self.proof(a);self.epoch()
        with self.assertRaises(ValueError):self.claim(self.use(a,1))
        self.deps(a);self.assertEqual(self.claim(self.use(a,1))['amount_base_units'],10)

if __name__=='__main__':unittest.main()
