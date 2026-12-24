import copy
from contextlib import closing
import os
from pathlib import Path
import tempfile
import unittest
from cryptography.hazmat.primitives import hashes,serialization
from cryptography.hazmat.primitives.asymmetric import ec
from cryptography.hazmat.primitives.asymmetric.utils import decode_dss_signature,encode_dss_signature
from contract_community_library import create as public_create,_json,discover
from contract_unique_citizen import create,UniqueService,YEAR,DEPOSIT
from contract_unique_gateway import Sessions,KnowledgeFirewall,ORDER

class GatewayTest(unittest.TestCase):
    def setUp(self):
        tmp=tempfile.TemporaryDirectory();self.addCleanup(tmp.cleanup);root=Path(tmp.name)
        self.db=root/'unique.sqlite';create(self.db);self.pub=root/'public.sqlite';public_create(self.pub)
        self.now=YEAR+100;self.head=dict(chain_id='inpinity-test',genesis_hash='a'*64,height=10,app_hash='b'*64,block_time=self.now)
        self.eligible=True;self.stale=False
        def view(owner,head):
            v=dict(head,owner=owner,lock_since=100,vault_units=str(DEPOSIT),denom='uinpi',eligible=self.eligible)
            if self.stale:v['height']-=1
            return v
        self.sessions=Sessions('inpinity-test','a'*64,'unique-local',lambda:self.now,lambda:copy.deepcopy(self.head),view)
        self.service=UniqueService(self.db,os.urandom(32),'inpinity-test','a'*64,self.sessions.resolve)
        self.fire=KnowledgeFirewall(self.pub,self.service)
        self.key=ec.generate_private_key(ec.SECP256K1());self.other=ec.generate_private_key(ec.SECP256K1())
        self.doc=dict(kind='prompt',title='Secret',source='Citizen-only source',visibility='unique',share_consent=True)
    def challenge(self,key):return self.sessions.challenge(key.public_key().public_bytes(serialization.Encoding.X962,serialization.PublicFormat.CompressedPoint))
    def signature(self,key,body):
        r,s=decode_dss_signature(key.sign(_json(body).encode('ascii'),ec.ECDSA(hashes.SHA256())))
        return encode_dss_signature(r,min(s,ORDER-s))
    def login(self,key):
        b=self.challenge(key);return self.sessions.login(b['nonce'],self.signature(key,b))
    def test_signed_challenge_and_replay(self):
        b=self.challenge(self.key);sig=self.signature(self.key,b);token=self.sessions.login(b['nonce'],sig)
        self.assertEqual(self.sessions.resolve(token)['owner'],b['owner'])
        with self.assertRaises(ValueError):self.sessions.login(b['nonce'],sig)
        b=self.challenge(self.key)
        with self.assertRaises(ValueError):self.sessions.login(b['nonce'],self.signature(self.other,b))
        b=self.challenge(self.key);altered=dict(b,audience='other')
        with self.assertRaises(ValueError):self.sessions.login(b['nonce'],self.signature(self.key,altered))
    def test_expiry_revoke_and_freshness(self):
        token=self.login(self.key);self.sessions.resolve(token);self.now+=61
        with self.assertRaises(ValueError):self.sessions.resolve(token)
        self.head.update(height=11,block_time=self.now,app_hash='c'*64);self.sessions.resolve(token)
        self.sessions.revoke(token)
        with self.assertRaises(ValueError):self.sessions.resolve(token)
        b=self.challenge(self.key);self.now+=61
        with self.assertRaises(ValueError):self.sessions.login(b['nonce'],self.signature(self.key,b))
        self.head.update(height=12,block_time=self.now,app_hash='d'*64);token=self.login(self.key);self.now+=301
        with self.assertRaises(ValueError):self.sessions.resolve(token)
    def test_clock_rollback(self):
        t=self.login(self.key);self.sessions.resolve(t);self.now-=1
        with self.assertRaises(ValueError):self.sessions.resolve(t)

    def test_head_mismatch_and_rollback(self):
        t=self.login(self.key);self.sessions.resolve(t)
        self.stale=True
        with self.assertRaises(ValueError):self.sessions.resolve(t)
        self.stale=False;self.head['height']=9
        with self.assertRaises(ValueError):self.sessions.resolve(t)
        self.head['height']=10;self.head['app_hash']='e'*64
        with self.assertRaises(ValueError):self.sessions.resolve(t)
    def test_firewall_and_revoked_eligibility(self):
        a=self.login(self.key);b=self.login(self.other);r=self.service.share(a,self.doc)
        for dest in ('public-index','training','explorer','public-cache','export'):
            with self.assertRaises(ValueError):self.fire.unique_context(b,r['item'],r['envelope_pin'],dest)
        ctx=self.fire.unique_context(b,r['item'],r['envelope_pin'],'citizen-ai-context');self.assertEqual(ctx['document'],self.doc);self.assertFalse(ctx['cache_authorized'])
        self.assertFalse(discover(self.pub)['items'])
        with self.assertRaises(ValueError):self.fire.public_context(r['envelope_pin'])
        self.eligible=False
        with self.assertRaises(ValueError):self.fire.unique_context(b,r['item'],r['envelope_pin'],'citizen-editor')
    def test_fork_lineage_and_revision(self):
        a=self.login(self.key);b=self.login(self.other);r=self.service.share(a,self.doc)
        f=self.fire.share_derived(b,dict(self.doc,source='improved'),r['item'],r['envelope_pin'])
        d=self.service.dna(a,f['item'],f['envelope_pin']);self.assertEqual(d['fork']['envelope_pin'],r['envelope_pin']);self.assertNotEqual(d['owner'],self.service.dna(a,r['item'],r['envelope_pin'])['owner'])
        s=self.service.share(b,dict(self.doc,source='improved 2'),f['item'],f['envelope_pin']);d2=self.service.dna(a,s['item'],s['envelope_pin']);self.assertEqual(d2['fork'],d['fork']);self.assertEqual(len(d2['history']),2)
        with self.assertRaises(ValueError):self.fire.share_derived(b,dict(self.doc,visibility='public'),r['item'],r['envelope_pin'])
        self.service.withdraw(a,r['item'],r['envelope_pin'])
        with self.assertRaises(ValueError):self.fire.share_derived(b,self.doc,r['item'],r['envelope_pin'])
        self.assertEqual(self.service.dna(b,s['item'],s['envelope_pin'])['fork'],d['fork'])
        self.eligible=False
        with self.assertRaises(ValueError):self.service.dna(b,s['item'],s['envelope_pin'])
    def test_backward_compatible_record(self):
        from contract_code_genome import seal_private
        from contract_unique_citizen import SCHEMA
        import sqlite3
        a=self.login(self.key);owner=self.sessions.resolve(a)['owner'];item='e'*64
        env=seal_private(_json(dict(schema=SCHEMA,previous='',document=self.doc)),dict(owner=owner,project=item,revision=1),self.service._key)
        with closing(sqlite3.connect(self.db)) as c:
            c.execute('INSERT INTO unique_revisions VALUES(?,?,?,?,?,?)',(item,1,owner,'',env['envelope_pin'],_json(env)))
            c.execute('INSERT INTO unique_heads VALUES(?,?,1)',(item,1))
            c.commit()
        self.assertIsNone(self.service.dna(a,item,env['envelope_pin'])['fork']);self.assertEqual(self.service.context(a,item,env['envelope_pin'])['document'],self.doc)

if __name__=='__main__':unittest.main()
