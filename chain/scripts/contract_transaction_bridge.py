"""Detached transaction/receipt review and signed checkpoint quorum.
No signing or broadcasting. Host must authenticate chain receipts, trust roots,
latest external checkpoint and the adapter's normalized execution evidence.
The V2 ledger remains EVM-only; this module does not activate other runtimes.
"""
import re
from contract_harmony import digest, require, pin, name
from contract_product_guardian import _amount

SCHEMA = 'inpinity.transaction-review.study.v1'
CHECKPOINT = 'inpinity.distributed-checkpoint.study.v1'
BASE58 = '123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz'


def _base58(value, size):
    require(type(value) is str and 0 < len(value) <= size*2 and all(c in BASE58 for c in value), 'base58 identity')
    n = 0
    for c in value:
        n = n*58+BASE58.index(c)
    raw = b'\0'*(len(value)-len(value.lstrip('1'))) + n.to_bytes((n.bit_length()+7)//8, 'big')
    require(len(raw)==size and any(raw), 'base58 length or zero identity')


def _scope(network):
    require(type(network) is dict and set(network)=={'family','reference','genesis'}, 'network fields')
    family, ref = network['family'], network['reference']
    require(pin(network['genesis']) and type(ref) is str, 'network identity')
    if family=='evm':
        require(re.fullmatch(r'[1-9][0-9]{0,77}',ref) and int(ref)<2**256, 'EVM chain ID')
    elif family=='cosmos':
        require(re.fullmatch(r'[A-Za-z0-9][A-Za-z0-9._-]{0,127}',ref), 'Cosmos chain ID')
    elif family=='solana':
        _base58(ref,32)
        n=0
        for c in ref: n=n*58+BASE58.index(c)
        require(n.to_bytes(32,'big').hex()==network['genesis'],'Solana genesis mismatch')
    else:
        raise ValueError('unsupported runtime')
    return family


def _identity(family, tx, target):
    if family=='solana':
        _base58(tx,64); _base58(target,32)
    elif family=='evm':
        require(type(tx) is str and re.fullmatch(r'0x[0-9a-f]{64}',tx) and pin(tx[2:]) and type(target) is str and re.fullmatch(r'0x[0-9a-f]{40}',target) and target!='0x'+'0'*40, 'EVM identity')
    else:
        require(pin(tx) and name(target),'Cosmos transaction or module identity')


def review_transaction(plan, plan_pin, receipt, trusted_receipt_pin):
    """trusted_receipt_pin MUST originate from independent proof verification.
    Hash equality alone is not receipt inclusion, execution or finality proof.
    Receipt fields are normalized semantic observations, not raw RPC fields.
    """
    require(type(plan) is dict and set(plan)=={'id','product','network','tx','target','target_fingerprint','call_pin','effect_pin','fee_asset','fee_limit'}, 'transaction plan fields')
    require(pin(plan_pin) and digest(plan)==plan_pin and all(pin(plan[k]) for k in ('id','product','target_fingerprint','call_pin','effect_pin','fee_asset')) and _amount(plan['fee_limit']), 'plan identity')
    family=_scope(plan['network']); _identity(family,plan['tx'],plan['target'])
    require(type(receipt) is dict and set(receipt)=={'network','tx','target','target_fingerprint','call_pin','effect_pin','fee_asset','fee','block','status'}, 'receipt fields')
    require(pin(trusted_receipt_pin) and digest(receipt)==trusted_receipt_pin,'trusted receipt mismatch')
    require(all(receipt[k]==plan[k] for k in ('network','tx','target','target_fingerprint','call_pin','fee_asset')), 'receipt scope mismatch')
    require(pin(receipt['block']) and _amount(receipt['fee']) and receipt['fee']<=plan['fee_limit'], 'receipt fee or block mismatch')
    status=receipt['status']; require(status in ('success','failed'),'unresolved receipt')
    require(receipt['effect_pin']==(plan['effect_pin'] if status=='success' else ''), 'unexpected execution effect')
    return {'schema':SCHEMA,'id':plan['id'],'product':plan['product'],'plan_pin':plan_pin,'receipt_pin':trusted_receipt_pin,'family':family,'status':status,'fee':receipt['fee'],'unused_reservation':plan['fee_limit']-receipt['fee'],'proof_verified':False,'settlement_authorized':False}


def checkpoint_body(product, sequence, previous, ledger_pin):
    require(pin(product) and type(sequence) is int and 1<=sequence<2**64 and pin(ledger_pin), 'checkpoint identity')
    require(previous=='' if sequence==1 else pin(previous),'checkpoint predecessor')
    return {'schema':CHECKPOINT,'product':product,'sequence':sequence,'previous':previous,'ledger_pin':ledger_pin}


def verify_checkpoint(body, signatures, members, threshold, prior, expected_ledger_pin, verify_signature):
    """Verify distinct quorum signatures via a trusted cryptographic verifier.
    Members are independently pinned public keys (not supplied by a peer).
    Prior must be the latest externally trusted head, or None for genesis.
    No distributed transport, anti-equivocation signer or freshness service.
    """
    require(type(body) is dict and set(body)=={'schema','product','sequence','previous','ledger_pin'},'checkpoint fields')
    require(body==checkpoint_body(body['product'],body['sequence'],body['previous'],body['ledger_pin']) and body['ledger_pin']==expected_ledger_pin,'checkpoint body or ledger mismatch')
    require(type(members) is dict and 3<=len(members)<=64 and all(name(k) and pin(v) for k,v in members.items()) and len(set(members.values()))==len(members),'member keys')
    require(type(threshold) is int and 2*len(members)//3+1<=threshold<=len(members),'unsafe quorum')
    if prior is None:
        require(body['sequence']==1,'missing prior checkpoint')
    else:
        require(type(prior) is dict and set(prior)=={'product','sequence','head'} and prior['product']==body['product'] and type(prior['sequence']) is int and prior['sequence']+1==body['sequence'] and pin(prior['head']) and body['previous']==prior['head'],'checkpoint rollback or fork')
    require(type(signatures) is dict and threshold<=len(signatures)<=len(members),'insufficient signatures')
    # Bind the signer set and threshold to the message, not just ledger data.
    head=digest([CHECKPOINT,body,members,threshold]); message=bytes.fromhex(head)
    for member,signature in signatures.items():
        require(member in members and type(signature) is str and re.fullmatch(r'[0-9a-f]{128}',signature),'signature identity')
        require(verify_signature(bytes.fromhex(members[member]),message,bytes.fromhex(signature)) is True,'invalid checkpoint signature')
    return {'product':body['product'],'sequence':body['sequence'],'head':head}
