"""Bounded hypotheses over freshly replayed certified mathematical evidence.

A negative witness refutes the exact question, never a broader theorem.
No arbitrary expression evaluator, AI-generated proof or guessing.
"""
from fractions import Fraction
from math import isqrt
from knowledge import mathematical_graph as graph

def evaluate(g,request,pin):
    p=graph._scripts();require=p.require
    require(type(request) is dict and p.digest(request)==pin,"hypothesis pin")
    body=g["body"];require(g["graph_sha256"]==p.digest(body),"graph pin")
    kind=request.get("kind");nodes=body["nodes"]
    def result(task,k):
        matches=[n for n in nodes if n["task_sha256"]==task and n["kind"]==k]
        require(len(matches)==1,"required certified node missing")
        return matches[0]
    verdict="inconclusive";witness={};used=[]
    if kind=="constant-less-than-v1":
        require(set(request)=={"kind","left","right"} and request["left"]!=request["right"]
                and all(request[k] in ("pi","phi","e","sqrt2") for k in ("left","right")),"constant order question")
        def bounds(subject):
            return [(n,Fraction(*map(int,n["value"]["lower"])),Fraction(*map(int,n["value"]["upper"])))
                    for n in nodes if n["kind"]=="strict-interval" and n["value"]["subject"]==subject]
        a,b=bounds(request["left"]),bounds(request["right"])
        require(a and b,"both certified bounds required")
        for l,ll,lh in a:
            for r,rl,rh in b:
                if lh<=rl or rh<=ll:
                    verdict="established" if lh<=rl else "refuted"
                    witness={"left":l["value"],"right":r["value"]};used=[l["id"],r["id"]];break
            if used:break
    elif kind=="fibonacci-prime-v1":
        require(set(request)=={"kind","fibonacci_task","prime_task"},"Fibonacci primality question")
        f=result(request["fibonacci_task"],"fibonacci-v1");q=result(request["prime_task"],"prime-list-v1")
        n=int(f["value"]["value"]);used=[f["id"],q["id"]]
        if n<2:verdict="refuted";witness={"value":str(n),"reason":"below-two"}
        else:
            divisor=next((x for x in q["value"]["primes"] if x<n and n%x==0),None)
            if divisor is not None:verdict="refuted";witness={"value":str(n),"divisor":str(divisor),"quotient":str(n//divisor)}
            elif isqrt(n)<=q["value"]["limit"]:verdict="established";witness={"value":str(n),"trial_division_through":str(isqrt(n))}
            else:witness={"value":str(n),"tested_prime_limit":q["value"]["limit"],"reason":"insufficient-prime-coverage"}
    elif kind=="fibonacci-divisible-v1":
        require(set(request)=={"kind","fibonacci_task","divisor"} and type(request["divisor"]) is int
                and 2<=request["divisor"]<=10000,"Fibonacci divisibility question")
        f=result(request["fibonacci_task"],"fibonacci-v1")
        value=int(f["value"]["value"]);divisor=request["divisor"]
        remainder=value%divisor
        verdict="established" if remainder==0 else "refuted"
        witness={"value":str(value),"divisor":str(divisor),"remainder":str(remainder)};used=[f["id"]]
    elif kind=="all-listed-primes-odd-v1":
        require(set(request)=={"kind","prime_task"},"prime parity question")
        q=result(request["prime_task"],"prime-list-v1")
        counter=next((x for x in q["value"]["primes"] if x%2==0),None)
        verdict="refuted" if counter is not None else "established"
        witness={"counterexample":counter,"checked_count":q["value"]["count"],"limit":q["value"]["limit"]};used=[q["id"]]
    else:raise ValueError("unsupported hypothesis")
    out={"schema":"inpinity.mathematical-hypothesis.review.v1","graph_sha256":g["graph_sha256"],"request_sha256":pin,
         "request":request,"verdict":verdict,"witness":witness,"evidence_nodes":used,
         "bounded_question_only":True,"automatic_learning":False,"economic_rights":False,"production_authorized":False}
    return {"body":out,"report_sha256":p.digest(out)}

def run(home,selection,selection_pin,request,request_pin,report=None,report_pin=None):
    p=graph._scripts()
    rebuilt=evaluate(graph.run(home,selection,selection_pin),p.w.read(request,65536),request_pin)
    if report is not None or report_pin is not None:
        p.require(report is not None and p.c.hexkey(report_pin),"detached hypothesis report pin required")
        p.require(rebuilt["report_sha256"]==report_pin and p.w.read(report,512*1024)==rebuilt,"hypothesis report replay mismatch")
    return rebuilt
