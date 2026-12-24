"""Derived local product health report, not an RPC monitor or risk certificate."""
from collections import Counter
from contract_harmony import digest
from contract_saga_store import read_saga


def product_health(path, workflow, policies, trusted_head):
    snapshot, report, bridge = read_saga(path, workflow, policies, trusted_head)
    counts = dict(sorted(Counter(row['status'] for row in report['results']).items()))
    if counts.get('FAILED_MATCH'):
        status = 'FAILURE_REVIEW_REQUIRED'
    elif counts.get('UNKNOWN_HOLD'):
        status = 'UNKNOWN_HOLD'
    elif counts.get('DEADLINE_EXCEEDED_AWAITING_EVIDENCE'):
        status = 'OVERDUE_EVIDENCE'
    elif counts.get('AWAITING_EVIDENCE'):
        status = 'WAITING_EVIDENCE'
    else:
        status = 'RECEIPTS_MATCHED'
    # Fee assets are never aggregated across different networks.
    totals = {}
    for step in workflow['steps']:
        plan = step['plan']
        key = (digest(plan['network']), plan['fee_asset'])
        row = totals.setdefault(key, {'network':key[0],'fee_asset':key[1],'planned_limit':0,'observed_fee':0})
        row['planned_limit'] += plan['fee_limit']
        obs = snapshot['observations'].get(step['id'])
        if obs is not None and obs['state'] == 'resolved':
            row['observed_fee'] += obs['receipt']['fee']
    return {'product':workflow['product'],'head':trusted_head,'as_of':snapshot['now'],'status':status,
            'counts':counts,'steps':report['results'],'fee_observations':[totals[k] for k in sorted(totals)],
            'matched_boundaries':bridge['matched_boundaries'],'compensation_review_pins':report['compensation_review_pins'],
            'network_live_verified':False,'budget_balance_verified':False,'finality_verified':False,'execution_authorized':False}
