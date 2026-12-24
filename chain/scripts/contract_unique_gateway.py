"""Local wallet challenge and restricted context gateway. No RPC or native proof verification.
Trusted host must supply an independently verified current committed head and matching view.
Custom secp256k1 challenge format; not ADR-036 or a native signed transaction.
"""
import hashlib
import json
import os
import threading
from cryptography.hazmat.primitives.asymmetric import ec
from cryptography.hazmat.primitives import hashes
from cryptography.hazmat.primitives.asymmetric.utils import decode_dss_signature
from cryptography.exceptions import InvalidSignature
from contract_harmony import require,pin
from contract_community_library import _id,_json,ai_context
from contract_unique_citizen import UniqueService

SCHEMA='inpinity.unique-session.study.v1'
ORDER=0xFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFEBAAEDCE6AF48A03BBFD25E8CD0364141

class Sessions:
    def __init__(self,chain,genesis,audience,clock,head,view):
        require(_id(chain) and pin(genesis) and _id(audience) and all(callable(x) for x in (clock,head,view)),'session host configuration')
        self.chain,self.genesis,self.audience=chain,genesis,audience
        self.clock,self.head,self.view=clock,head,view
        self.pending={}; self.active={}; self.mutex=threading.RLock(); self.last=None; self.last_time=0

    def _now(self):
        t=self.clock();require(type(t) is int and t>0 and t>=self.last_time,'host time rollback');self.last_time=t;return t

    def _prune(self,now):
        for table in (self.pending,self.active):
            for k,v in list(table.items()):
                if v['expires']<=now:del table[k]

    def challenge(self,pubkey):
        require(type(pubkey) is bytes and len(pubkey)==33 and pubkey[0] in (2,3),'compressed wallet key required')
        ec.EllipticCurvePublicKey.from_encoded_point(ec.SECP256K1(),pubkey)
        owner=hashlib.new('ripemd160',hashlib.sha256(pubkey).digest()).hexdigest()
        with self.mutex:
            now=self._now();self._prune(now);require(len(self.pending)<1024,'challenge capacity')
            nonce=os.urandom(32).hex()
            body=dict(schema=SCHEMA,chain_id=self.chain,genesis_hash=self.genesis,audience=self.audience,owner=owner,pubkey=pubkey.hex(),nonce=nonce,expires=now+60)
            self.pending[nonce]=body.copy()
            return body

    def login(self,nonce,signature):
        require(pin(nonce) and type(signature) is bytes and 8<=len(signature)<=72,'wallet proof format')
        with self.mutex:
            now=self._now();self._prune(now);body=self.pending.pop(nonce,None)
            require(body is not None,'expired or consumed challenge')
            try:
                r,s=decode_dss_signature(signature)
                require(0<r<ORDER and 0<s<=ORDER//2,'noncanonical signature')
                pk=ec.EllipticCurvePublicKey.from_encoded_point(ec.SECP256K1(),bytes.fromhex(body['pubkey']))
                pk.verify(signature,_json(body).encode('ascii'),ec.ECDSA(hashes.SHA256()))
            except InvalidSignature as exc:raise ValueError('invalid wallet proof') from exc
            require(len(self.active)<1024,'session capacity')
            token=os.urandom(32).hex();self.active[token]=dict(owner=body['owner'],expires=now+300)
            return token

    def revoke(self,token):
        with self.mutex:self.active.pop(token,None)

    def resolve(self,token):
        require(pin(token),'authenticated session required')
        with self.mutex:
            now=self._now();self._prune(now);entry=self.active.get(token)
            require(entry is not None,'authenticated session required')
            head=self.head()
            require(type(head) is dict and set(head)=={'chain_id','genesis_hash','height','app_hash','block_time'} and head['chain_id']==self.chain and head['genesis_hash']==self.genesis and pin(head['app_hash']) and type(head['height']) is int and head['height']>0 and type(head['block_time']) is int and 0<=now-head['block_time']<=60,'fresh committed head required')
            if self.last is not None:
                require(head['height']>=self.last['height'] and head['block_time']>=self.last['block_time'] and (head['height']!=self.last['height'] or head==self.last),'committed head rollback or equivocation')
            v=self.view(entry['owner'],dict(head))
            require(type(v) is dict and v.get('owner')==entry['owner'] and all(v.get(k)==val for k,val in head.items()),'view does not match trusted head')
            self.last=dict(head)
            return dict(v)


class KnowledgeFirewall:
    """Narrow trusted-service boundary; not a whole-model DLP or OS boundary."""
    def __init__(self,public_db,unique):
        require(isinstance(unique,UniqueService),'Unique service required');self.public_db=public_db;self.unique=unique

    def public_context(self,publication):
        return ai_context(self.public_db,publication)

    def unique_context(self,session,item,expected,destination):
        require(destination in ('citizen-editor','citizen-ai-context'),'restricted context destination required')
        result=self.unique.context(session,item,expected)
        return dict(result,destination=destination,cache_authorized=False,export_authorized=False,derived_visibility='unique')

    def share_derived(self,session,document,item,expected):
        # Explicit restricted fork; never converts restricted content to public.
        require(type(document) is dict and document.get('visibility')=='unique','no public promotion of Unique derivation')
        return self.unique.share(session,document,fork=dict(item=item,envelope_pin=expected))
