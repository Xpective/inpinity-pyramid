"""Ten calendar years from a family's authenticated first publication.
Host must authenticate the root, chain time and reuse evidence independently.
No on-chain timestamp verification, transfer or reward entitlement here.
"""
from datetime import datetime, timezone
from contract_community_intelligence import _dna, _revision
from contract_community_library import _int
from contract_harmony import digest, pin, require

SCHEMA = 'inpinity.bundle-reward-term.study.v1'
REUSE = ('public-reuse', 'unique-reuse')
MAX_TIME = 253086767999  # leave room for calendar arithmetic; overflow rejected


def expires_at(start):
    require(_int(start, 1) and start <= MAX_TIME, 'first publication time')
    try:
        t = datetime.fromtimestamp(start, timezone.utc)
        try:
            end = t.replace(year=t.year + 10)
        except ValueError:
            end = t.replace(year=t.year + 10, day=28)
        return int(end.timestamp())
    except (ValueError, OverflowError, OSError) as exc:
        raise ValueError('unsupported publication time') from exc


def review_terms(c, prior, claims, attestation, expected):
    """New claims only: expired historical settlements remain historical.
    Caller runs inside the existing settlement SQL transaction. Root/date
    consistency is checked across all earlier synthetic claims. Private root
    and time bindings are host-authenticated opaque references.
    """
    require(type(attestation) is dict and set(attestation)=={'schema','as_of','time_evidence','terms'} and attestation['schema']==SCHEMA and pin(expected) and digest(attestation)==expected and pin(attestation['time_evidence']), 'independent term attestation')
    now=attestation['as_of'];require(_int(now,1) and now<=MAX_TIME,'settlement time')
    terms=attestation['terms'];reuse={q['work']:q for q in claims if q['channel'] in REUSE}
    require(type(terms) is dict and set(terms)==set(reuse),'exact reuse term coverage')
    roots={}
    for entry in prior:
        require(entry['as_of']<=now,'settlement clock rollback')
        t=entry['term']
        if t is not None:
            identity=(t['first_published'],t['root_evidence'],entry['claim']['channel'])
            require(roots.setdefault(t['root'],identity)==identity,'historical root conflict')
    for work,t in terms.items():
        q=reuse[work]
        require(type(t) is dict and set(t)=={'root','publication','first_published','used_at','root_evidence','reuse_evidence'} and all(pin(t[k]) for k in ('root','publication','root_evidence','reuse_evidence')) and t['reuse_evidence']==q['evidence'],'reuse term binding')
        start=t['first_published'];used=t['used_at'];end=expires_at(start)
        require(_int(used,1) and start<=used<=now<end,'reuse outside ten-year reward window')
        identity=(start,t['root_evidence'],q['channel'])
        require(roots.setdefault(t['root'],identity)==identity,'reward family clock cannot reset')
        if q['channel']=='public-reuse':
            _revision(c,t['publication'],True)
            require(_dna(c,t['publication'])['root']==t['root'],'public family mismatch')
    return now,terms
