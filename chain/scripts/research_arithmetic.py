"""Exact bounded research algorithms. No dynamic code or floating point truth claims."""
from math import isqrt
from block_evidence import require

def parameters(kind,p):
    if kind=="prime-list-v1":
        require(set(p)=={"limit"} and type(p["limit"]) is int and 2<=p["limit"]<=10000,"prime budget")
    elif kind in ("sqrt2-prefix-v1","e-prefix-v1"):
        require(set(p)=={"digits"} and type(p["digits"]) is int and 1<=p["digits"]<=1000,"constant precision budget")
    else:raise ValueError("unsupported arithmetic task")

def primes(limit):
    sieve=bytearray(b"\x01")*(limit+1);sieve[0]=sieve[1]=0
    for p in range(2,isqrt(limit)+1):
        if sieve[p]:
            for n in range(p*p,limit+1,p):sieve[n]=0
    a=[n for n in range(2,limit+1) if sieve[n]]
    b=[n for n in range(2,limit+1) if all(n%d for d in range(2,isqrt(n)+1))]
    require(a==b,"prime enumeration disagreement")
    return {"limit":limit,"primes":a,"count":len(a)},["eratosthenes-v1","trial-division-v1"]

def sqrt2(digits):
    scale=10**digits;n=2*scale*scale
    x=isqrt(n)
    low,high=scale,2*scale
    while high-low>1:
        mid=(low+high)//2
        if mid*mid<=n:low=mid
        else:high=mid
    require(low==x and x*x<n<(x+1)*(x+1),"sqrt2 exact interval disagreement")
    return {"digits":digits,"scaled_floor":str(x),"scale":str(scale)},["integer-square-root-v1","integer-bisection-v1"]

def euler(digits):
    # Partial sum S_n = numerator / n!. For n>=1,
    # 0 < e-S_n < 1/(n*n!), by a strict geometric tail bound.
    scale=10**digits;n=1;num=2;den=1
    while n<=4096:
        low=num*scale//den
        high=(num*n+1)*scale//(den*n)
        if low==high:break
        n+=1;num=num*n+1;den*=n
    require(n<=4096,"e interval precision not established")
    from mpmath import mp
    with mp.workdps(digits+40):
        check=int(mp.floor(mp.e*scale))
    require(low==check,"Euler constant independent comparison")
    return {"digits":digits,"scaled_floor":str(low),"scale":str(scale),"bound_terms":n+1},["factorial-series-exact-tail-v1","mpmath-v1"]

KINDS=("prime-list-v1","sqrt2-prefix-v1","e-prefix-v1")
def evaluate(kind,p):
    parameters(kind,p)
    if kind==KINDS[0]:return primes(p["limit"])
    if kind==KINDS[1]:return sqrt2(p["digits"])
    return euler(p["digits"])
