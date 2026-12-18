"""Deterministic review scheduling; explicit day input, no background scheduler."""
def review(state,correct,day):
    if type(day) is not int or day<0 or type(correct) is not bool:
        raise ValueError("invalid review")
    if state is not None and day<state["last_day"]:
        raise ValueError("review time regression")
    streak=(state["streak"] if state else 0)+1 if correct else 0
    interval=min(180,2**min(streak,8)) if correct else 1
    return {"streak":streak,"last_day":day,"due_day":day+interval,"reviews":(state["reviews"] if state else 0)+1}
