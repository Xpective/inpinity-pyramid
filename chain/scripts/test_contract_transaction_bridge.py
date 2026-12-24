import copy
import unittest
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey, Ed25519PublicKey
from cryptography.hazmat.primitives.serialization import Encoding, PublicFormat
from cryptography.exceptions import InvalidSignature
from contract_harmony import digest
from contract_transaction_bridge import review_transaction, checkpoint_body, verify_checkpoint, CHECKPOINT, BASE58


def b58(raw):
    n=int.from_bytes(raw,'big'); out=''
    while n: n,r=divmod(n,58);out=BASE58[r]+out
    return '1'*(len(raw)-len(raw.lstrip(b'\0')))+out


def verify(key,message,signature):
    try: Ed25519PublicKey.from_public_bytes(key).verify(signature,message);return True
    except InvalidSignature: return False


class TransactionBridgeTest(unittest.TestCase):
    def fixture(self,family='evm'):
        scope={'family':family,'reference':'8453','genesis':'a'*64}
        tx,target='0x'+'b'*64,'0x'+'c'*40
        if family=='cosmos': scope['reference']='fixture-1';tx,target='b'*64,'tokenfactory'
        if family=='solana': scope['reference']=b58(bytes.fromhex(scope['genesis']));tx,target=b58(b'x'*64),b58(b'y'*32)
        p=dict(id='1'*64,product='2'*64,network=scope,tx=tx,target=target,target_fingerprint='3'*64,call_pin='4'*64,effect_pin='5'*64,fee_asset='6'*64,fee_limit=10)
        r={k:copy.deepcopy(p[k]) for k in ('network','tx','target','target_fingerprint','call_pin','effect_pin','fee_asset')};r.update(fee=3,block='7'*64,status='success')
        return p,r

    def test_three_networks(self):
        for family in ('evm','cosmos','solana'):
            with self.subTest(family=family):
                p,r=self.fixture(family); got=review_transaction(p,digest(p),r,digest(r));self.assertEqual(got['unused_reservation'],7);self.assertFalse(got['settlement_authorized'])

    def test_receipt_mismatches(self):
        p,r=self.fixture()
        for field,value in [('tx','0x'+'e'*64),('target','0x'+'e'*40),('target_fingerprint','e'*64),('call_pin','e'*64),('effect_pin','e'*64),('fee_asset','e'*64),('fee',11),('status','unknown'),('network',dict(r['network'],reference='1'))]:
            with self.subTest(field=field):
                x=dict(r,**{field:value});self.assertRaises(ValueError,review_transaction,p,digest(p),x,digest(x))
        self.assertRaises(ValueError,review_transaction,p,digest(p),r,'f'*64)

    def test_failed_fee_and_invalid_network_identity(self):
        p,r=self.fixture();r.update(status='failed',effect_pin='');self.assertEqual(review_transaction(p,digest(p),r,digest(r))['fee'],3)
        r['effect_pin']=p['effect_pin'];self.assertRaises(ValueError,review_transaction,p,digest(p),r,digest(r))
        p,r=self.fixture('solana');p['network']['reference']=b58(b'z'*32);r['network']=p['network'];self.assertRaises(ValueError,review_transaction,p,digest(p),r,digest(r))

    def test_signed_checkpoint_chain(self):
        keys={f'node{i}':Ed25519PrivateKey.generate() for i in range(4)}
        members={k:v.public_key().public_bytes(Encoding.Raw,PublicFormat.Raw).hex() for k,v in keys.items()}
        def sign(body):
            msg=bytes.fromhex(digest([CHECKPOINT,body,members,3]));return {k:keys[k].sign(msg).hex() for k in list(keys)[:3]}
        a=checkpoint_body('1'*64,1,'','2'*64);sa=sign(a);head=verify_checkpoint(a,sa,members,3,None,'2'*64,verify)
        b=checkpoint_body('1'*64,2,head['head'],'3'*64);sb=sign(b);next_head=verify_checkpoint(b,sb,members,3,head,'3'*64,verify);self.assertEqual(next_head['sequence'],2)
        for doc,sigs,threshold,prior,ledger in [(a,sa,3,head,'2'*64),(b,sb,3,head,'2'*64),(b,dict(list(sb.items())[:2]),3,head,'3'*64),(b,sb,2,head,'3'*64),(b,dict(sb,node0='0'*128),3,head,'3'*64),(dict(b,previous='9'*64),sb,3,head,'3'*64)]:
            with self.subTest(case=(doc['sequence'],threshold,ledger[:1])): self.assertRaises(ValueError,verify_checkpoint,doc,sigs,members,threshold,prior,ledger,verify)
        # A duplicated key cannot count as two witnesses.
        self.assertRaises(ValueError,verify_checkpoint,b,sb,dict(members,node3=members['node0']),3,head,'3'*64,verify)

if __name__=='__main__': unittest.main()
