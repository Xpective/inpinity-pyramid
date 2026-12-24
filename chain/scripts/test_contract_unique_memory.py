import os
import unittest
import test_contract_unique_gateway as fixture
from contract_unique_memory import memory_context,reuse_review,make_keyring,rotate_keyring,SCHEMA,_unwrap
from contract_harmony import digest


class UniqueMemoryTest(unittest.TestCase):
    def setUp(self):
        self.f=fixture.GatewayTest();self.f.setUp();self.addCleanup(self.f.doCleanups)
        self.a=self.f.login(self.f.key);self.b=self.f.login(self.f.other)
        self.r=self.f.service.share(self.a,self.f.doc)
        self.ref={k:self.r[k] for k in ('item','envelope_pin')}

    def test_context_and_revocation(self):
        f=self.f
        report=memory_context(f.service,self.b,[self.ref],'citizen-ai-context')
        self.assertEqual(report['layers']['raw_sources'][0]['document'],f.doc)
        self.assertFalse(report['training_authorized'])
        for refs,dest in [([self.ref],'public-index'),([self.ref,self.ref],'citizen-ai-context')]:
            with self.assertRaises(ValueError):memory_context(f.service,self.b,refs,dest)
        f.eligible=False
        with self.assertRaises(ValueError):memory_context(f.service,self.b,[self.ref],'citizen-ai-context')

    def test_private_reuse_and_replay(self):
        f=self.f;author=f.sessions.resolve(self.a)['owner'];consumer=f.sessions.resolve(self.b)['owner']
        e=dict(self.ref,product='c'*64,integration='d'*64,consumer=consumer,reviewer='f'*40)
        groups={author:'A',consumer:'B',e['reviewer']:'C'}
        with self.assertRaises(ValueError):reuse_review(f.service,self.a,e,digest(e),groups,digest(groups))
        out=reuse_review(f.service,self.b,e,digest(e),groups,digest(groups))
        self.assertEqual(out['contributors'],[author]);self.assertFalse(out['reward_reserved'])
        with self.assertRaises(ValueError):reuse_review(f.service,self.b,dict(e,integration='e'*64),digest(dict(e,integration='e'*64)),groups,digest(groups))

    def test_related_reviewer_rejected(self):
        f=self.f;author=f.sessions.resolve(self.a)['owner'];consumer=f.sessions.resolve(self.b)['owner']
        e=dict(self.ref,product='c'*64,integration='d'*64,consumer=consumer,reviewer='f'*40)
        groups={author:'A',consumer:'B',e['reviewer']:'A'}
        with self.assertRaises(ValueError):reuse_review(f.service,self.b,e,digest(e),groups,digest(groups))

    def test_rotation_and_recovery(self):
        f=self.f;p,r,p2,r2,p3,r3=(os.urandom(32) for _ in range(6))
        scope=digest([SCHEMA,f.service.chain_id,f.service.genesis_hash,f.sessions.audience])
        old,op=make_keyring(f.service._key,p,r,scope)
        challenge=f.challenge(f.key)
        new,np=rotate_keyring(f.service,f.sessions,old,op,p,p2,r2)
        for action in (lambda:f.sessions.resolve(self.a),lambda:f.sessions.login(challenge['nonce'],f.signature(f.key,challenge)),lambda:_unwrap(new,np,p,'primary')):
            with self.assertRaises(ValueError):action()
        self.assertEqual(_unwrap(new,np,p2,'primary'),f.service._key)
        with self.assertRaises(ValueError):rotate_keyring(f.service,f.sessions,old,op,p,p3,r3)
        new2,np2=rotate_keyring(f.service,f.sessions,new,np,r2,p3,r3,True)
        self.assertEqual(_unwrap(new2,np2,p3,'primary'),f.service._key)
        a=f.login(f.key);self.assertEqual(f.service.context(a,**dict(item=self.ref['item'],expected=self.ref['envelope_pin']))['document'],f.doc)

if __name__=='__main__':unittest.main()
