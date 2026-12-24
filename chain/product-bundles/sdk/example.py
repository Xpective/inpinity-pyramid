"""Edit the bundle file and rerun. No wallet access or deployment."""
import json
from pathlib import Path
import sys
HERE = Path(__file__).resolve().parent
sys.path.insert(0,str(HERE.parent.parent / 'scripts'))
from contract_bundle_sdk import review, simulate
from contract_event_reader import load_json
bundle = load_json(Path(sys.argv[1]) if len(sys.argv)>1 else HERE.parent / 'examples' / 'game-crafting.json')
result=review(bundle)
print(json.dumps({'product':result['body']['product'],'review':result['report_sha256'],'simulation':simulate(bundle)},indent=2))
