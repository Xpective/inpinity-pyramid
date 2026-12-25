#!/usr/bin/env python3
"""Build a temporary test-only overlay; never changes the checkout or a node home."""
import json
import hashlib
import os
from pathlib import Path
import subprocess
import tempfile

CHAIN=Path(__file__).resolve().parents[1]
def replace_once(text,old,new):
    if text.count(old)!=1:raise ValueError("unexpected SDK app integration anchor: "+old)
    return text.replace(old,new)

# Exact anchors for the private constructor body. The ordinary New
# wrapper must not receive the overlay's private store variables.
PRIVATE_APP_CONSTRUCTOR_ANCHOR = "config depinject.Config,baseAppOptions ...func(*baseapp.BaseApp)) *App {"
APP_CONFIG_ANCHOR = "\n\t\t\tconfig,\n\t\t\tdepinject.Supply("
def insert_private_app_guard(text, body):
    """Insert a test-only guard at the private constructor, never the public wrapper."""
    private = "func newAppWithConfig("
    if text.count(private) != 1 or text.count(PRIVATE_APP_CONSTRUCTOR_ANCHOR) != 1:
        raise ValueError("unexpected SDK app integration anchor: private constructor")
    if text.index(PRIVATE_APP_CONSTRUCTOR_ANCHOR) < text.index(private):
        raise ValueError("SDK app integration anchor outside private constructor")
    return replace_once(text, PRIVATE_APP_CONSTRUCTOR_ANCHOR,
                        PRIVATE_APP_CONSTRUCTOR_ANCHOR + body)

def prepend_app_config(text, provider):
    return replace_once(text, APP_CONFIG_ANCHOR,
                        "\n\t\t\t"+provider+",\n\t\t\tconfig,\n\t\t\tdepinject.Supply(")

def run(rarity_service=False,burn_runtime=False,migration_binaries=False,evm_executable=False):
    if evm_executable and not migration_binaries:raise ValueError("EVM execution requires isolated migration binaries")
    if sum((rarity_service,burn_runtime,migration_binaries))>1:raise ValueError("choose one isolated overlay")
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
        text=replace_once(text,'"context"','"context"\n\t"fmt"\n\tp0money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"\n\tp0receipt "github.com/xpective/inpinity-pyramid/chain/x/monetary/eligibility"')
        # This callback is present only in the temporary test overlay. It
        # deliberately replaces legacy x/mint issuance, not app consensus.
        hook='''appOpts, // supply app options
                mintkeeper.MintFn(func(ctx sdk.Context, _ *mintkeeper.Keeper) error {
                    key, ok := appOpts.Get("p0-monetary-key").(*storetypes.KVStoreKey)
                    if !ok || key == nil { return fmt.Errorf("missing isolated monetary store") }
                    if ctx.BlockHeight() == 1 { return nil }
                    k, err := p0money.New(key, app.BankKeeper, p0money.Config{
                        ChainID: ctx.ChainID(), Denom: "uinpi", Root: p0money.GenesisRoot, StartHeight: 2,
                    })
                    if err != nil { return err }
                    return k.EmitBlock(ctx)
                }), // isolated overlay only'''
        text=replace_once(text,'appOpts, // supply app options',hook)
        text=replace_once(text,'if err := app.Load(loadLatest); err != nil {','''key,ok:=appOpts.Get("p0-monetary-key").(*storetypes.KVStoreKey)
    if !ok||key==nil{panic("missing test receipt key")}
    recorder,err:=p0receipt.NewRecorder(key,app.BankKeeper,p0money.GenesisRoot,"uinpi",2)
    if err!=nil{panic(err)}
    app.SetAnteHandler(recorder.Ante(app.AnteHandler()))
    app.SetPostHandler(recorder.Post)
    if err := app.Load(loadLatest); err != nil {''')
        if burn_runtime:
            text=prepend_app_config(text,'''p0money.NativeBurnDI(p0money.NativeBurnBindings{
                Key:appOpts.Get("p0-monetary-key").(*storetypes.KVStoreKey),
                Config:p0money.Config{ChainID:appOpts.Get("p0-burn-chain").(string),
                    Denom:"uinpi",Root:p0money.GenesisRoot,StartHeight:2},
            })''')
        (tmp/"app.go").write_text(text)
        overlay=tmp/"overlay.json"
        files={str(config):str(tmp/"app_config.go"),str(app):str(tmp/"app.go")}
        tags="p0_integration"
        selection="^TestP0NativeIntegratedBank$"
        if burn_runtime:
            tags+=",burn_runtime"
            selection="^TestP0NativeBurnRuntime$"
            # Guard only the transfer consumer in this isolated app.
            # Ordinary daemon wiring and other bank consumers stay intact.
            ibc=CHAIN/"app/ibc.go"
            ibc_text=replace_once(ibc.read_text(),'// Create IBC transfer keeper',
                'transferBankPort,err:=nativeMoney.NewIBCTransferBank(app.BankKeeper)\n if err!=nil{return err}\n // Create IBC transfer keeper')
            (tmp/"ibc.go").write_text(ibc_text)
            files[str(ibc)]=str(tmp/"ibc.go")
        if rarity_service:
            from rarity_service_overlay import prepare
            prepare(tmp,files)
            tags+=",rarity_service"
        overlay.write_text(json.dumps({"Replace":files}))
        if migration_binaries:
            hashes={}
            for role,extra in (("source-v1",""),("successor-v2",",migration_successor")):
                binary=tmp/role
                subprocess.run(["go","test","-c","-mod=readonly","-overlay="+str(overlay),
                                "-tags=p0_integration,migration_binary"+extra+(",inpinity_evm_candidate" if evm_executable else ""),"-o",str(binary),"./app"],cwd=CHAIN,check=True)
                with binary.open("rb") as stream:hashes[role]=hashlib.file_digest(stream,"sha256").hexdigest()
            if len(set(hashes.values()))!=2:raise ValueError("migration binaries identical")
            for phase,role in (("prepare","source-v1"),("upgrade","successor-v2"),("reopen","successor-v2")):
                subprocess.run([str(tmp/role),"-test.run=^TestP0MigrationBinaryBoundary$","-test.v","-test.count=1"],
                               cwd=CHAIN,env=dict(os.environ,INPINITY_MIGRATION_PHASE=phase,
                                                  INPINITY_MIGRATION_FIXTURE_DIR=str(tmp)),check=True)
            result={"schema":"inpinity.sdk-migration-binary-study.v1","binary_sha256":hashes,
                    "snapshots":{name:json.loads((tmp/(name+".json")).read_bytes()) for name in ("pre","post","reopened")},
                    "separate_processes":True,"actual_sdk_bank_and_upgrade":True,"actual_evm_execution":evm_executable,"comet_network_verified":False,
                    "production_authorized":False}
            print(json.dumps(result,sort_keys=True),flush=True)
        else:
            subprocess.run(["go","test","-mod=readonly","-overlay="+str(overlay),"-tags="+tags,"-run",selection,"-count=1","-v","./app"],cwd=CHAIN,check=True)
if __name__=="__main__":
    import argparse
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--rarity-service",action="store_true")
    parser.add_argument("--burn-runtime",action="store_true")
    parser.add_argument("--migration-binaries",action="store_true")
    parser.add_argument("--evm-executable",action="store_true")
    args=parser.parse_args()
    run(args.rarity_service,args.burn_runtime,args.migration_binaries,args.evm_executable)
