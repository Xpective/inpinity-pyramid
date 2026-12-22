#!/usr/bin/env python3
"""Build a temporary test-only overlay; never changes the checkout or a node home."""
import json
from pathlib import Path
import subprocess
import tempfile

CHAIN=Path(__file__).resolve().parents[1]
def replace_once(text,old,new):
    if text.count(old)!=1:raise ValueError("unexpected SDK app integration anchor: "+old)
    return text.replace(old,new)

def run():
    config=CHAIN/"app/app_config.go"
    app=CHAIN/"app/app.go"
    with tempfile.TemporaryDirectory(prefix="inpinity-p0-overlay-") as tmp:
        tmp=Path(tmp)
        # Match the permission plan: central account alone can mint/burn;
        # reserves cannot be used as ordinary transfer recipients.
        text=config.read_text()
        names=["inpinity_monetary"]+["inpinity_monetary_"+v for v in ("chain_creator","community","humanity","rarity","token_creator","validators")]
        text=replace_once(text,'{Account: minttypes.ModuleName, Permissions: []string{authtypes.Minter}},',
                          '{Account: minttypes.ModuleName},\n\t\t'+
                          '\n\t\t'.join('{Account: "'+n+'"'+(', Permissions: []string{authtypes.Minter, authtypes.Burner}' if i==0 else '')+'},' for i,n in enumerate(names)))
        text=replace_once(text,'blockAccAddrs = []string{','blockAccAddrs = []string{\n\t\t'+'\n\t\t'.join('"'+n+'",' for n in names))
        (tmp/"app_config.go").write_text(text)
        text=app.read_text()
        text=replace_once(text,'"github.com/cosmos/cosmos-sdk/baseapp"','"github.com/cosmos/cosmos-sdk/baseapp"\n\tp0mint "github.com/cosmos/cosmos-sdk/x/mint/keeper"')
        text=replace_once(text,'appOpts, // supply app options','appOpts, // supply app options\n\t\t\t\tp0mint.MintFn(func(ctx sdk.Context, _ *p0mint.Keeper) error { return nil }), // isolated overlay only')
        (tmp/"app.go").write_text(text)
        overlay=tmp/"overlay.json"
        overlay.write_text(json.dumps({"Replace":{str(config):str(tmp/"app_config.go"),str(app):str(tmp/"app.go")}}))
        subprocess.run(["go","test","-mod=readonly","-overlay="+str(overlay),"-tags=p0_integration","-run","^TestP0Native","-count=1","-v","./app"],cwd=CHAIN,check=True)
if __name__=="__main__":run()
