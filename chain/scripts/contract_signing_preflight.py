"""Unsigned EVM fixture preflight. No wallet access, signature or broadcast.
Only single static raw uint256, zero-value EIP-1559 envelopes on explicitly
trusted fee-model contexts. No rollup/L1 fee, proxy resolution or live RPC.
External pins must not be derived from an untrusted request in production.
"""
import re
from contract_harmony import digest, require, pin
from contract_dispatch_outbox import SCHEMA as DRAFT_SCHEMA, _typed, _target
from contract_transaction_bridge import _scope
from contract_product_guardian import _amount

SCHEMA='inpinity.signing-preflight.study.v1'


def _pinned(value, expected):
    require(pin(expected) and digest(value)==expected,'trusted pin mismatch')


def preflight(draft,draft_pin,method,method_pin,context,context_pin,tx):
    _pinned(draft,draft_pin);_pinned(method,method_pin);_pinned(context,context_pin)
    require(type(draft) is dict and draft.get('execution_authorized') is False and draft.get('proof_verified') is False,'unsigned draft only')
    t,o=draft['template'],draft['output'];_typed(o)
    require(_scope(t['network'])=='evm' and t['network']['reference']=='31337','disposable EVM fixture only')
    _target(t['network'],t['target'])
    require(type(method) is dict and set(method)=={'selector','input_type','mutability','target_fingerprint'},'method fields')
    require(type(method['selector']) is str and re.fullmatch(r'0x[0-9a-f]{8}',method['selector']) and method['input_type']=='uint256' and method['mutability']=='nonpayable','unsupported method')
    require(method['target_fingerprint']==t['target_fingerprint'] and method_pin==t['function'] and t['input_type']==o['type']=='uint256','method or type mismatch')
    require(draft['template_pin']==digest(t) and draft['call_pin']==digest([DRAFT_SCHEMA,'call',t['function'],o]),'call pin mismatch')
    require(type(context) is dict and set(context)=={'network','from','nonce','fee_asset','fee_model','target_fingerprint','draft_pin'},'context fields')
    require(context['network']==t['network'] and context['draft_pin']==draft_pin and context['fee_asset']==t['fee_asset'] and context['target_fingerprint']==t['target_fingerprint'] and context['fee_model']=='eip1559-only-fixture','context mismatch')
    _target(t['network'],context['from'])
    require(_amount(context['nonce']) and _amount(t['fee_limit']),'nonce or budget')
    require(type(tx) is dict and set(tx)=={'type','chain_id','from','to','nonce','value','data','gas_limit','max_fee_per_gas','max_priority_fee_per_gas','access_list'},'unsigned transaction fields')
    require(type(tx['type']) is int and tx['type']==2 and tx['chain_id']==t['network']['reference'] and tx['from']==context['from'] and tx['to']==t['target'] and type(tx['nonce']) is int and tx['nonce']==context['nonce'],'transaction scope')
    data=method['selector']+format(o['value'],'064x')
    require(type(tx['value']) is int and tx['value']==0 and tx['access_list']==[] and tx['data']==data,'calldata, value or access list mismatch')
    gas,cap,tip=(tx[k] for k in ('gas_limit','max_fee_per_gas','max_priority_fee_per_gas'))
    require(all(_amount(x) for x in (gas,cap,tip)) and gas>=21000 and cap>0 and tip<=cap and gas*cap<=t['fee_limit'],'fee limit')
    body={'schema':SCHEMA,'draft_pin':draft_pin,'method_pin':method_pin,'context_pin':context_pin,
          'unsigned_tx_pin':digest(tx),'maximum_fee':gas*cap,'calldata':data,'declarations_match':True,
          'selector_independently_verified':False,'simulation_verified':False,'signing_authorized':False,'broadcast_authorized':False}
    return {'body':body,'report_sha256':digest(body)}
