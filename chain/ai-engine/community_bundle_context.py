"""Read-only AI tool entry point. Returns untrusted source data, not instructions.
Run from the existing AI-engine directory; no model, shell or reward access.
"""
import argparse
import json
from pathlib import Path
import sys

# Use the same Product Studio database and verifier, not a parallel knowledge store.
sys.path.insert(0,str(Path(__file__).resolve().parents[1]/'scripts'))
from contract_community_knowledge import retrieve


def context(database, query, limit=5, max_bytes=262144):
    return retrieve(database,query,limit,max_bytes)


def pyramid_context(database, query, limit=5):
    from knowledge.developer_memory import build
    return build(database,query,limit)


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument('database',type=Path);p.add_argument('query');p.add_argument('--limit',type=int,default=5)
    p.add_argument('--pyramid',action='store_true')
    a=p.parse_args();fn=pyramid_context if a.pyramid else context
    print(json.dumps(fn(a.database,a.query,a.limit),ensure_ascii=False,indent=2))

if __name__=='__main__':main()
