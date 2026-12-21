"""Fully funded, collateralized single-loan arithmetic. No oracle or execution."""
from economy_distribution import amount,check
BPS=10000

def evaluate(*,pool,principal,collateral_units,price_num,price_den,stress_bps,liquidation_cost_bps,reputation):
    for n in (pool,principal,collateral_units,price_num,price_den):amount(n,1)
    for n in (stress_bps,liquidation_cost_bps):check(type(n) is int and 0<=n<=BPS,"invalid shock")
    check(type(reputation) is int and 0<=reputation<=100,"invalid reputation")
    value=collateral_units*price_num//price_den
    # Candidate 150% minimum collateral and 125% liquidation threshold.
    eligible=principal<=pool and value*BPS>=principal*15000
    shocked=value*(BPS-stress_bps)//BPS
    proceeds=shocked*(BPS-liquidation_cost_bps)//BPS
    liquidate=shocked*BPS<principal*12500
    recovered=min(principal,proceeds) if liquidate else None
    return {"status":"SYNTHETIC_OFFLINE_ONLY","eligible_candidate":eligible,"pool_remaining_if_funded":str(pool-principal) if eligible else None,
            "collateral_value":str(value),"stressed_value":str(shocked),"liquidation_candidate":liquidate,
            "recovered_if_liquidated":None if recovered is None else str(recovered),
            "shortfall_if_liquidated":None if recovered is None else str(principal-recovered),
            "reputation":reputation,"reputation_changes_collateral":False,"oracle_authenticated":False,"execution_enabled":False}

def demo():
    return evaluate(pool=1000,principal=100,collateral_units=150,price_num=1,price_den=1,stress_bps=4000,liquidation_cost_bps=500,reputation=90)
