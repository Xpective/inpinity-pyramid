"""Seed a NEW local catalogue with five explicitly synthetic examples. No payouts."""
import argparse
from pathlib import Path
from contract_bundle_sdk import starter, review
from contract_product_studio import TEMPLATES
from contract_community_library import SCHEMA, create, publish, discover
from contract_harmony import digest
import json


def main():
    p=argparse.ArgumentParser(description=__doc__);p.add_argument('database',type=Path);a=p.parse_args()
    create(a.database)
    for i,template in enumerate(sorted(TEMPLATES)):
        bundle=starter(template)
        doc={'listing':template,'revision':1,'publisher':'fixture-author','previous':'','fork':'','title':template,'description':'Synthetic editable '+template+' bundle; not audited live code.','tags':['fixture',template],'license':'MIT','visibility':'public','bundle':bundle,'scripts':{'example.py':f'# synthetic {template} example {i}\nTEMPLATE = {template!r}\n'}}
        evidence={'publication_pin':digest([SCHEMA,'publication',doc]),'bundle_review_pin':review(bundle)['report_sha256'],'publisher':'fixture-author','reviewer':'fixture-reviewer','approved':True}
        publish(a.database,doc,evidence)
    print(json.dumps(discover(a.database),indent=2))


if __name__=='__main__':main()
