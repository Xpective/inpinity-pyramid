#!/usr/bin/env python3
"""Four-node native monetary network rehearsal with a disposable Go overlay.
No operator home, RPC, key, persistent binary or production flags accepted."""
import base64
import hashlib
from contextlib import ExitStack
from http.client import HTTPConnection
import json
import os
from pathlib import Path
import secrets
import socket
import subprocess as sp
import sys
import tempfile
import time
import tomllib

from block_evidence import ROOT,block_record,digest,require,number,rpc_client
from node_restore import CHAIN,configure
from p0_sdk_overlay import replace_once, PRIVATE_APP_CONSTRUCTOR_ANCHOR, prepend_app_config
from recovery_checkpoint import capture,verify_headers,validators
import canonical_digits
import math
from state_sync_drill import update
from validator_drill import ready,identities,participation,stop
from validator_profile import integer
import supply_check
import native_row_economy as economy

DENOM="uinpi"
UNIT=10**18
WEIGHTS=(100,100,100,100)
BUCKETS=("chain_creator","community","humanity","rarity","token_creator","validators")

def build(tmp,network,service_authority=None):
    overlay_dir=tmp/("overlay-msg" if service_authority else "overlay");overlay_dir.mkdir()
    config=CHAIN/"app/app_config.go"
    app=CHAIN/"app/app.go"
    sdk_config=CHAIN/"app/config.go"
    root_cmd=CHAIN/"cmd/chaind/cmd/root.go"
    names=["inpinity_monetary"]+["inpinity_monetary_"+v for v in BUCKETS]
    text=config.read_text()
    text=replace_once(text,'{Account: minttypes.ModuleName, Permissions: []string{authtypes.Minter}},',
                      '{Account: minttypes.ModuleName},\n\t\t'+
                      '\n\t\t'.join('{Account: "'+n+'"'+(', Permissions: []string{authtypes.Minter, authtypes.Burner}' if i==0 else '')+'},' for i,n in enumerate(names)))
    text=replace_once(text,'blockAccAddrs = []string{','blockAccAddrs = []string{\n\t\t'+'\n\t\t'.join('"'+n+'",' for n in names))
    # The Monetary lifecycle is registered as a real SDK module, not
    # another emission callback. EndBlock must run after every other module.
    text=replace_once(text,'BeginBlockers: []string{\n\t\t\t\t\t\tminttypes.ModuleName,',
                      'BeginBlockers: []string{\n\t\t\t\t\t\tminttypes.ModuleName,\n\t\t\t\t\t\t"inpinity_monetary",')
    text=replace_once(text,'feegrant.ModuleName,\n\t\t\t\t\t\t// chain modules\n\t\t\t\t\t\tchainmoduletypes.ModuleName},',
                      'feegrant.ModuleName,\n\t\t\t\t\t\t// chain modules\n\t\t\t\t\t\tchainmoduletypes.ModuleName, "inpinity_monetary"},')
    (overlay_dir/"app_config.go").write_text(text)
    text=sdk_config.read_text()
    text=replace_once(text,'import sdk "github.com/cosmos/cosmos-sdk/types"','import sdk "github.com/cosmos/cosmos-sdk/types"\nimport sdkmath "cosmossdk.io/math"')
    text=replace_once(text,'sdk.DefaultBondDenom = "stake"','sdk.DefaultBondDenom = "uinpi"\n\tsdk.DefaultPowerReduction = sdkmath.NewInt(1000000000000000000)')
    (overlay_dir/"config.go").write_text(text)
    # Compute and cross-check actual extension bytes before constructing the
    # fixture. No synthetic range replaces the canonical range.
    registry=tmp/"canonical.sqlite";vectors=tmp/"range.json"
    if not vectors.exists():
        report=canonical_digits.build(registry,1002)
        canonical_digits.export_vectors(registry,report,vectors)
    segment=json.loads(vectors.read_text())["Segment"]
    text=app.read_text()
    text=replace_once(text,'"context"','"context"\n\t"fmt"\n\t"path/filepath"\n\tp0money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"\n\tp0range "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rangestore"\n\tp0receipt "github.com/xpective/inpinity-pyramid/chain/x/monetary/eligibility"\n\tp0rarity "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rarity"\n\tp0math "cosmossdk.io/math"\n\t"encoding/base64"\n\t"encoding/hex"\n\t"strings"')
    # Only the four exact generated homes are accepted by the replacement
    # App constructor. The binary and overlay are destroyed on exit.
    homes=[str(tmp/"nodes"/f"validator{i}") for i in range(4)]
    guard=PRIVATE_APP_CONSTRUCTOR_ANCHOR
    require(text.count(guard)==1,"app constructor anchor")
    allowed=" || ".join("clean == "+json.dumps(h) for h in homes)
    text=replace_once(text,guard,guard+'''
    rawHome, ok := appOpts.Get("home").(string)
    clean, err := filepath.Abs(rawHome)
    if !ok || err != nil || !('''+allowed+''') { panic("isolated native drill home required") }
    p0Key := storetypes.NewKVStoreKey("p0_native_network_fixture")
    p0Range := storetypes.NewKVStoreKey("p0_range_network_fixture")
    baseAppOptions = append(baseAppOptions, func(b *baseapp.BaseApp){b.MountStores(p0Key,p0Range)})
''')
    hook='''appOpts, // supply app options
                mintkeeper.MintFn(func(ctx sdk.Context, _ *mintkeeper.Keeper) error {
                    if ctx.ChainID() != '''+json.dumps(network)+''' {return fmt.Errorf("isolated native drill chain required")}
                    // Legacy mint is disabled. This fixture-only callback
                    // initializes the canonical extension, not money.
                    if ctx.BlockHeight() == 1 {
                        rk,err:=p0range.New(p0Range,ctx.ChainID());if err!=nil{return err}
                        pi,phi:='''+json.dumps(segment["Pi"])+''','''+json.dumps(segment["Phi"])+'''
                        m,err:=p0range.Build(1000001,1004004,pi,phi,p0range.Root,'''+json.dumps(segment["Manifest"]["source_sha256"])+''')
                        if err!=nil{return err}
                        return rk.Append(ctx,p0range.Root,'''+json.dumps(segment["Pin"])+''',p0range.Segment{Manifest:m,Pi:pi,Phi:phi,Pin:'''+json.dumps(segment["Pin"])+'''})
                    }
                    return nil
                }),'''
    text=replace_once(text,'appOpts, // supply app options',hook)
    if service_authority:
        text=prepend_app_config(text,'''p0money.NativeBurnDI(p0money.NativeBurnBindings{
            Key:p0Key,Config:p0money.Config{ChainID: '''+json.dumps(network)+''',
                Denom:"uinpi",Root:p0money.GenesisRoot,StartHeight:2},
        })''')
    text=replace_once(text,'if err := app.Load(loadLatest); err != nil {','''if err:=app.registerNativeMonetaryCandidate(p0Key, '''+json.dumps(network)+''');err!=nil{panic(err)}
    recorder,err:=p0receipt.NewRecorder(p0Key,app.BankKeeper,p0money.GenesisRoot,"uinpi",2)
    if err!=nil{panic(err)}
    app.SetAnteHandler(recorder.Ante(app.AnteHandler()))
    app.SetPostHandler(func(ctx sdk.Context,tx sdk.Tx,simulate,success bool)(sdk.Context,error){
        out,err:=recorder.Post(ctx,tx,simulate,success)
        if err!=nil||simulate||!success||ctx.ExecMode()!=sdk.ExecModeFinalize{return out,err}
        memo,ok:=tx.(sdk.TxWithMemo)
        if !ok||!strings.HasPrefix(memo.GetMemo(),"p0claim:"){return out,nil}
        // ONLY the temporary network's preselected singleton fixture.
        // No general first-come fund allocation and no production route.
        if ctx.ChainID()!= '''+json.dumps(network)+''' || ctx.BlockHeight()<=109{return out,fmt.Errorf("fixture claim context")}
        raw,err:=base64.StdEncoding.Strict().DecodeString(strings.TrimPrefix(memo.GetMemo(),"p0claim:"))
        if err!=nil||len(raw)!=97{return out,fmt.Errorf("fixture claim encoding")}
        fund,err:=p0receipt.ReadObserved(out,p0Key,109,0);if err!=nil{return out,err}
        // The carrier itself must be a successful authenticated bank send
        // by the same participant. A third party cannot create a fund.
        carrier,err:=p0receipt.ReadObserved(out,p0Key,uint64(ctx.BlockHeight()),uint64(ctx.TxIndex()))
        if err!=nil||carrier.Receipt.Owner!=fund.Receipt.Owner{return out,fmt.Errorf("fixture claim owner")}
        score:=func(c sdk.Context,f p0receipt.Fund)(uint32,error){
            if f.Height!=109||f.Slot!=108||f.Ordinal!=108{return 0,fmt.Errorf("fixture fund slot")}
            snapshot,err:=app.PyramidKeeper.ReadSlotSnapshot(c);if err!=nil{return 0,err}
            if _,err=snapshot.Descriptor();err!=nil{return 0,err}
            if f.Root!=hex.EncodeToString(snapshot.Root[:])||f.Slot>snapshot.Count{return 0,fmt.Errorf("fixture root mismatch")}
            dna,err:=p0rarity.AnalyzeV1(f.Slot-1,snapshot.Pi,snapshot.Phi);return dna.Score,err
        }
        k,err:=p0money.New(p0Key,app.BankKeeper,p0money.Config{ChainID:ctx.ChainID(),Denom:"uinpi",Root:p0money.GenesisRoot,StartHeight:2})
        if err!=nil{return out,err}
        cache,write:=out.CacheContext()
        // Candidate test budget 2 INPI, min fee 0.01, fixed expiry.
        budget:=p0math.NewInt(2000000000000000000)
        min:=p0math.NewInt(10000000000000000)
        claim:=p0receipt.Signed{Receipt:fund.Receipt,PublicKey:raw[:33],Signature:raw[33:]}
        if err=k.ReserveCompleteRarity(cache,score,fund.Receipt.Fund,min,budget,1000,[]p0receipt.Signed{claim});err!=nil{return out,err}
        if err=k.ClaimRarity(cache,108,fund.Receipt.Owner);err!=nil{return out,err}
        write();return out,nil
    })
    if err := app.Load(loadLatest); err != nil {''')
    (overlay_dir/"app.go").write_text(text)
    # A fixture-only signing command uses the existing temporary keyring.
    # No secret key is exported and the ordinary chaind CLI is unchanged.
    root=root_cmd.read_text()
    root=replace_once(root,'"os"','"os"\n "io"\n "fmt"\n "encoding/json"\n "encoding/base64"\n "encoding/hex"\n "path/filepath"\n sdk "github.com/cosmos/cosmos-sdk/types"\n "github.com/cosmos/cosmos-sdk/crypto/keyring"\n "github.com/cosmos/cosmos-sdk/types/tx/signing"\n "github.com/xpective/inpinity-pyramid/chain/x/monetary/eligibility"')
    root=replace_once(root,'rootCmd.AddCommand(releaseProfileCmd(), architectureProfileCmd())','''rootCmd.AddCommand(releaseProfileCmd(), architectureProfileCmd())
    rootCmd.AddCommand(&cobra.Command{Use:"p0-sign-receipt",Args:cobra.NoArgs,RunE:func(cmd *cobra.Command,args []string)error{
        cc:=client.GetClientContextFromCmd(cmd)
        home,err:=filepath.Abs(cc.HomeDir)
        if err!=nil||home!='''+json.dumps(homes[0])+'''{return fmt.Errorf("fixture signing home required")}
        raw,err:=io.ReadAll(io.LimitReader(cmd.InOrStdin(),4097))
        if err!=nil||len(raw)>4096{return fmt.Errorf("receipt size")}
        var receipt eligibility.Receipt
        if err=json.Unmarshal(raw,&receipt);err!=nil{return err}
        if receipt.Fund.Chain!='''+json.dumps(network)+'''||receipt.Fund.Height!=109||receipt.Fund.Ordinal!=108||receipt.Fund.Slot!=108||receipt.TxIndex!=0{return fmt.Errorf("fixture receipt identity")}
        msg,err:=receipt.SignBytes();if err!=nil{return err}
        kr,err:=keyring.New(sdk.KeyringServiceName(),keyring.BackendTest,home,cmd.InOrStdin(),cc.Codec)
        if err!=nil{return err}
        sig,pub,err:=kr.Sign("validator0",msg,signing.SignMode_SIGN_MODE_DIRECT)
        if err!=nil{return err}
        if len(sig)!=64||len(pub.Bytes())!=33||hex.EncodeToString(pub.Address())!=receipt.Owner{return fmt.Errorf("fixture signer mismatch")}
        _,err=fmt.Fprintln(cmd.OutOrStdout(),base64.StdEncoding.EncodeToString(append(pub.Bytes(),sig...)));return err
    }})''')
    (overlay_dir/"root.go").write_text(root)
    spec=overlay_dir/"overlay.json"
    files={str(x):str(overlay_dir/x.name) for x in (config,app,sdk_config,root_cmd)}
    tags=[]
    if service_authority:
        from native_network_msg import stage_service
        stage_service(overlay_dir,files,network,service_authority)
        tags=["-tags=rarity_service"]
    spec.write_text(json.dumps({"Replace":files}))
    binary=tmp/("chaind-native-msg-fixture" if service_authority else "chaind-native-fixture")
    sp.run(["go","build","-mod=readonly",*tags,"-overlay="+str(spec),"-o",binary,"./cmd/chaind"],
           cwd=CHAIN,env=dict(os.environ,GOMAXPROCS="2"),check=True,timeout=180)
    return binary

def ports():
    with ExitStack() as stack:
        sockets=[stack.enter_context(socket.socket()) for _ in range(16)]
        for sock in sockets:sock.bind(("127.0.0.1",0))
        return [sock.getsockname()[1] for sock in sockets]

def sdk_reader(port,height):
    def read(path):
        c=HTTPConnection("127.0.0.1",port,timeout=10)
        try:
            c.request("GET",path,headers={"x-cosmos-block-height":str(height)})
            response=c.getresponse();raw=response.read(4*1024*1024+1)
            require(response.status==200 and response.getheader("x-cosmos-block-height")==str(height) and len(raw)<=4*1024*1024,
                    "historical SDK read unavailable")
            return json.loads(raw)
        finally:c.close()
    return read

def range_state(rpc,network,height):
    store="p0_range_network_fixture";slot=1002499
    row=math.isqrt(slot-1)+1
    def read(key):
        response=rpc("abci_query",path=json.dumps("/store/"+store+"/key"),data="0x"+key.encode().hex(),
                     height=height,prove="true")["response"]
        require(number(response.get("code",0))==0 and number(response["height"])==height,"state query failed")
        require(base64.b64decode(response["key"],validate=True)==key.encode(),"state key mismatch")
        return {"Key":response["key"],"Value":response["value"],"Proof":response["proofOps"]}
    index=read(f"row/{row:020d}")
    key=base64.b64decode(index["Value"],validate=True).decode("ascii")
    require(key=="segment/00000000000001000001","unexpected segment key")
    value=read(key)
    anchor=block_record(rpc,height+1,network=network)["block_hash"]
    doc={"Network":network,"StateHeight":height,"Slot":slot,"Store":store,
         "FollowingCommit":rpc("commit",height=height+1),"FollowingValidators":validators(rpc,height+1),
         "Index":index,"Segment":value}
    def verify(expected,check=True):
        return sp.run(["go","run","-mod=readonly","./cmd/checkpointverify","--range",expected],
            cwd=CHAIN,input=json.dumps(doc).encode(),stdout=sp.PIPE,stderr=sp.PIPE,check=check,timeout=120)
    report=json.loads(verify(anchor).stdout)
    require(report["result"]["Slot"]==slot and report["result"]["Score"]>190 and report["state_and_score_verified_relative_to_anchor"],"range state proof")
    require(verify("0"*64,False).returncode!=0,"wrong anchor accepted")
    raw=base64.b64decode(value["Value"],validate=True);value["Value"]=base64.b64encode(raw+b" ").decode()
    require(verify(anchor,False).returncode!=0,"changed state bytes accepted")
    return report

def paid_transfer(binary,home,env,rpc,port,api,network,recipient):
    def cli(*args):
        return sp.check_output([binary,*args,"--home",home,"--keyring-backend","test"],
                               env=env,cwd=home,stderr=sp.DEVNULL,timeout=30,text=True).strip()
    sender=cli("keys","show","validator0","-a")
    require(sender!=recipient,"transfer destination")
    fee=UNIT//100;amount=UNIT
    # Pre-sign while the network progresses normally, then submit at the
    # start of the target block's proposal interval. No proposal filter,
    # synthetic ordinal jump, timestamp manipulation or key injection.
    unsigned=home/"p0-fund-unsigned.json";signed=home/"p0-fund-signed.json"
    unsigned.write_text(cli("tx","bank","send","validator0",recipient,str(amount)+DENOM,
                            "--chain-id",network,"--node",f"tcp://127.0.0.1:{port}",
                            "--fees",str(fee)+DENOM,"--gas","500000","--generate-only","--output","json"))
    signed.write_text(cli("tx","sign",unsigned,"--from","validator0","--chain-id",network,
                          "--node",f"tcp://127.0.0.1:{port}","--sign-mode","direct","--output","json"))
    encoded=cli("tx","encode",signed)
    raw=base64.b64decode(encoded,validate=True)
    print("Native network: pre-signed transfer awaiting canonical fund height 109",file=sys.stderr,flush=True)
    deadline=time.monotonic()+240
    while True:
        height=number(rpc("status")["sync_info"]["latest_block_height"])
        require(height<=108 and time.monotonic()<deadline,"missed canonical rarity fund block")
        if height==108:break
        time.sleep(.025)
    tx=rpc("broadcast_tx_sync",tx="0x"+raw.hex())
    tx["txhash"]=tx["hash"]
    require(number(tx.get("code",0))==0,"native transfer CheckTx")
    txid=tx["txhash"].lower()
    deadline=time.monotonic()+30
    while True:
        try:included=rpc("tx",hash="0x"+txid,prove="true");break
        except (OSError,ValueError):
            require(time.monotonic()<deadline,"native transfer inclusion timeout");time.sleep(.1)
    h=number(included["height"])
    require(h==109,"fund transaction must be at actual ordinal 108")
    print("Native network: fund height 109 confirmed; verify paid state proofs",file=sys.stderr,flush=True)
    require(number(included["tx_result"]["code"])==0 and number(included["index"])==0,"native transfer execution")
    deadline=time.monotonic()+30
    while number(rpc("status")["sync_info"]["latest_block_height"])<=h+1:
        require(time.monotonic()<deadline,"native receipt successor timeout");time.sleep(.1)
    block=rpc("block",height=h)["block"]
    require(block["data"]["txs"]==[included["tx"]],"expected sole native transfer")
    headers=capture(rpc,network,[block_record(rpc,h,network=network)])
    anchor=block_record(rpc,h+1,network=network)["block_hash"]
    proof=sp.run(["go","run","-mod=readonly","./cmd/checkpointverify","--single-tx",anchor],
                 cwd=CHAIN,input=json.dumps({"Headers":headers,"Tx":included["tx"]}).encode(),stdout=sp.PIPE,check=True,timeout=120)
    report=json.loads(proof.stdout)
    require(report["tx_hash"]==txid and report["code"]==0 and report["inclusion_and_code_verified_relative_to_anchor"],"native receipt verification")
    from urllib.parse import urlencode
    def balance(addr,height):
        read=sdk_reader(api,height)
        return integer(read(supply_check.BANK+"/balances/"+addr+"/by_denom?"+urlencode({"denom":DENOM}))["balance"]["amount"])
    require(balance(sender,h-1)-balance(sender,h)==amount+fee and balance(recipient,h)-balance(recipient,h-1)==amount,"native paid fee balance mismatch")
    # Derive exact bank KV keys with the pinned SDK collections codec.
    def key(address):
        return sp.check_output(["go","run","-mod=readonly","./cmd/checkpointverify","--bank-key",address],
                               cwd=CHAIN,text=True,timeout=120).strip()
    def state(key,height,store="bank"):
        response=rpc("abci_query",path=json.dumps("/store/"+store+"/key"),data="0x"+key,height=height,prove="true")["response"]
        require(number(response.get("code",0))==0 and number(response["height"])==height,"bank proof query")
        require(base64.b64decode(response["key"],validate=True).hex()==key,"bank proof key")
        return {"Key":response["key"],"Value":response["value"],"Proof":response["proofOps"]}
    sk,rk=key(sender),key(recipient)
    evidence={"Headers":headers,"Tx":included["tx"],"SenderBefore":state(sk,h-1),"SenderAfter":state(sk,h),
              "RecipientBefore":state(rk,h-1),"RecipientAfter":state(rk,h),
              "ExecutionReceipt":state(f"observed/v1/{h:020d}/{0:020d}".encode().hex(),h,"p0_native_network_fixture")}
    def verify_bank(anchor,check=True):
        return sp.run(["go","run","-mod=readonly","./cmd/checkpointverify","--paid-bank",anchor],
                      cwd=CHAIN,input=json.dumps(evidence).encode(),stdout=sp.PIPE,stderr=sp.PIPE,check=check,timeout=120)
    verified=json.loads(verify_bank(anchor).stdout)
    require(verified["four_bank_memberships_verified"] and verified["execution_receipt_verified"] and verified["tx_hash"]==txid and
            verified["fee_units"]==str(fee) and verified["amount_units"]==str(amount),"paid bank proof mismatch")
    require(verify_bank("0"*64,False).returncode!=0,"foreign anchor accepted")
    evidence["SenderAfter"]=evidence["SenderBefore"]
    require(verify_bank(anchor,False).returncode!=0,"stale sender balance proof accepted")
    report.update(observed_fee_units=str(fee),sender_and_recipient_historical_rpc_balances_reconciled=True,
                  fee_balance_state_proofs_verified=True,paid_bank_proof=verified)
    receipt=json.loads(base64.b64decode(evidence["ExecutionReceipt"]["Value"],validate=True))["Receipt"]
    signature=sp.check_output([binary,"p0-sign-receipt","--home",home],env=env,cwd=home,
                  input=json.dumps(receipt),text=True,stderr=sp.DEVNULL,timeout=30).strip()
    require(len(base64.b64decode(signature,validate=True))==97,"detached claim signature")
    def claim(memo,success):
        tx=json.loads(cli("tx","bank","send","validator0",recipient,"1"+DENOM,"--note",memo,
                         "--chain-id",network,"--node",f"tcp://127.0.0.1:{port}","--fees",str(fee)+DENOM,
                         "--gas","30000000","--broadcast-mode","sync","--yes","--output","json"))
        require(number(tx.get("code",0))==0,"claim CheckTx")
        txid=tx["txhash"].lower();deadline=time.monotonic()+40
        while True:
            try:result=rpc("tx",hash="0x"+txid,prove="true");break
            except (OSError,ValueError):
                require(time.monotonic()<deadline,"claim inclusion timeout");time.sleep(.1)
        ch=number(result["height"])
        code=number(result["tx_result"]["code"])
        require((code==0)==success and number(result["index"])==0,"claim execution result")
        while number(rpc("status")["sync_info"]["latest_block_height"])<=ch+1:
            require(time.monotonic()<deadline,"claim successor timeout");time.sleep(.1)
        require(rpc("block",height=ch)["block"]["data"]["txs"]==[result["tx"]],"sole claim carrier")
        proof=json.loads(sp.run(["go","run","-mod=readonly","./cmd/checkpointverify","--single-tx",
                block_record(rpc,ch+1,network=network)["block_hash"]],
                cwd=CHAIN,input=json.dumps({"Headers":capture(rpc,network,[block_record(rpc,ch,network=network)]),
                "Tx":result["tx"]}).encode(),stdout=sp.PIPE,check=True,timeout=120).stdout)
        require(proof["code"]==code and proof["tx_hash"]==txid,"claim receipt mismatch")
        return ch,proof
    print("Native network: verify invalid signature, actual payout and replay",file=sys.stderr,flush=True)
    # Invalid detached signature, then actual payout, then replay. Failed
    # carriers retain only their ordinary ante fee; no vault side effect.
    bad=bytearray(base64.b64decode(signature));bad[-1]^=1
    rejected,bad_proof=claim("p0claim:"+base64.b64encode(bad).decode(),False)
    require(balance(sender,rejected)-balance(sender,rejected-1)==-fee and
            balance(recipient,rejected)==balance(recipient,rejected-1),"invalid claim changed balances")
    ch,claim_proof=claim("p0claim:"+signature,True)
    require(balance(sender,ch)-balance(sender,ch-1)==2*UNIT-fee-1 and
            balance(recipient,ch)-balance(recipient,ch-1)==1,"actual rarity payout delta")
    replay,replay_proof=claim("p0claim:"+signature,False)
    require(balance(sender,replay)-balance(sender,replay-1)==-fee and
            balance(recipient,replay)==balance(recipient,replay-1),"claim replay changed balances")
    fund_key=f"rarity-fund/v1/{108:020d}".encode().hex()
    fund_value=state(fund_key,replay,"p0_native_network_fixture")
    fund_doc={"Network":network,"StateHeight":replay,"Slot":108,"FollowingCommit":rpc("commit",height=replay+1),
              "FollowingValidators":validators(rpc,replay+1),"FundProof":fund_value}
    anchor=block_record(rpc,replay+1,network=network)["block_hash"]
    def verify_fund(expected,check=True):
        return sp.run(["go","run","-mod=readonly","./cmd/checkpointverify","--rarity-fund",expected],
            cwd=CHAIN,input=json.dumps(fund_doc).encode(),stdout=sp.PIPE,stderr=sp.PIPE,check=check,timeout=120)
    fund=json.loads(verify_fund(anchor).stdout)
    require(fund["fund"]["Fund"]==receipt["Fund"] and fund["fund"]["Claims"][0]["Owner"]==receipt["Owner"],"rarity fund identity")
    require(verify_fund("0"*64,False).returncode!=0,"wrong rarity anchor accepted")
    report.update(rarity_payout_in_this_network=True,rarity_paid_units=str(2*UNIT),rarity_claim=claim_proof,
                  invalid_claim=bad_proof,replay_claim=replay_proof,rarity_fund=fund)
    return report

def drill(tmp,rarity_msgs=False):
    network="inpinity-native-"+secrets.token_hex(6)
    print("Native network: build guarded fixture and canonical ranges",file=sys.stderr,flush=True)
    binary=build(tmp,network)
    env=dict(PATH=os.environ["PATH"],HOME=str(tmp),TMPDIR=str(tmp),GOMAXPROCS="2")
    ps=ports();homes=[tmp/"nodes"/f"validator{i}" for i in range(4)]
    with ExitStack() as stack:
        private=stack.enter_context(tempfile.TemporaryFile(dir=tmp))
        sp.run([binary,"multi-node","--v","4","--chain-id",network,"--output-dir",tmp/"nodes",
                "--validators-stake-amount",",".join(str(w*UNIT) for w in WEIGHTS),
                "--starting-ip-address","127.0.0.1","--home",tmp/"bootstrap",
                "--list-ports",",".join(map(str,ps[:4]))],env=env,cwd=tmp,
               stdout=private,stderr=private,check=True,timeout=90)
        if rarity_msgs:
            authority=sp.check_output([binary,"keys","show","validator0","-a","--home",homes[0],"--keyring-backend","test"],
                env=env,cwd=homes[0],stderr=private,text=True,timeout=30).strip()
            binary=build(tmp,network,authority)
        draft=tmp/"production.json"
        sp.run([sys.executable,"-B",CHAIN.parent/"scripts/build_production_genesis.py",
                "--input",homes[0]/"config/genesis.json","--output",draft],
               check=True,stdout=private,stderr=private,timeout=60)
        doc=json.loads(draft.read_bytes());state=doc["app_state"]
        require(doc["chain_id"]==network and base64.b64decode(state["pyramid"]["genesis_slot_root"]).hex()==ROOT,"genesis identity")
        require(state["staking"]["params"]["bond_denom"]==DENOM,"native staking genesis")
        state["mint"]["params"]["mint_denom"]=DENOM
        state["bank"]["denom_metadata"]=[{"description":"Disposable native network fixture",
          "denom_units":[{"denom":DENOM,"exponent":0,"aliases":[]},{"denom":"inpi","exponent":18,"aliases":[]}],
          "base":DENOM,"display":"inpi","name":"Inpinity fixture","symbol":"INPI","uri":"","uri_hash":""}]
        state["gov"]["params"]["min_deposit"]=[{"denom":DENOM,"amount":str(UNIT)}]
        state["gov"]["params"]["expedited_min_deposit"]=[{"denom":DENOM,"amount":str(2*UNIT)}]
        if rarity_msgs:
            # Explicit disposable governance policy, not production parameters.
            state["gov"]["params"].update(min_initial_deposit_ratio="0",min_deposit_ratio="0",
                                          proposal_cancel_ratio="0.5",proposal_cancel_dest="")
        genesis=sum(integer(c["amount"]) for row in state["bank"]["balances"] for c in row["coins"] if c["denom"]==DENOM)
        require(genesis==2000*UNIT,"unexpected native allocation")
        raw=json.dumps(doc,sort_keys=True).encode()
        # Bind the actual selected binary (including the regular Msg variant)
        # and the exact Genesis bytes written to all four fixture homes.
        with binary.open("rb") as stream:
            binary_sha256=hashlib.file_digest(stream,"sha256").hexdigest()
        candidate_identity={"schema":"inpinity.native-release-evidence.v1",
                            "network":network,"genesis_root":ROOT,
                            "binary_sha256":binary_sha256,
                            "genesis_sha256":hashlib.sha256(raw).hexdigest(),
                            "denom":DENOM,"power_reduction":str(UNIT),
                            "first_emission_height":2,
                            "regular_rarity_msg_fixture":rarity_msgs,
                            "production_authorized":False}
        ids=[p.split("@")[0] for p in tomllib.loads((homes[0]/"config/config.toml").read_text())["p2p"]["persistent_peers"].split(",")]
        require(len(ids)==len(set(ids))==4,"peer identity")
        for home in homes:
            (home/"config/genesis.json").write_bytes(raw)
            configure(home)
            update(home/"config/config.toml","consensus",{"timeout_commit":'"2s"' if rarity_msgs else '"1s"', "skip_timeout_commit":"false"})
            update(home/"config/config.toml","p2p",{"allow_duplicate_ip":"true"})
            update(home/"config/config.toml","instrumentation",{"prometheus":"false"})
        def start(i):
            home=homes[i];log=stack.enter_context(tempfile.TemporaryFile(dir=tmp))
            peers=",".join(f"{key}@127.0.0.1:{ps[j+4]}" for j,key in enumerate(ids) if i!=j)
            proc=sp.Popen([binary,"start","--home",home,"--minimum-gas-prices","0"+DENOM,
                "--rpc.laddr",f"tcp://127.0.0.1:{ps[i]}","--p2p.laddr",f"tcp://127.0.0.1:{ps[i+4]}",
                "--p2p.persistent_peers",peers,"--api.enable=true","--api.address",f"tcp://127.0.0.1:{ps[i+8]}",
                "--grpc.enable=true","--grpc.address",f"127.0.0.1:{ps[i+12]}"],
                env=env,cwd=home,stdout=log,stderr=log)
            stack.callback(stop,proc)
            return home,proc,log,rpc_client(ps[i])
        print("Native network: start four disposable validators",file=sys.stderr,flush=True)
        nodes=[start(i) for i in range(4)]
        statuses=ready(nodes,network,15);power=identities(statuses,WEIGHTS)
        require([s["node_info"]["id"] for s in statuses]==ids,"native peer identity")
        h=10;primary=nodes[0][-1]
        def compare_at(height,rarity_paid=0,external_burned=0):
            snapshots=[supply_check.snapshot(sdk_reader(ps[i+8],height)) for i in range(4)]
            require(all(x==snapshots[0] for x in snapshots),"native bank state divergence")
            expected=economy.project(height-1,genesis)
            s=snapshots[0];require(s["denom"]==DENOM and s["supply"]==expected["net"]-external_burned,"native supply mismatch")
            require(s["module_balances"]["bonded_tokens_pool"]==sum(WEIGHTS)*UNIT,"native bond mismatch")
            for name in BUCKETS:
                want=0 if name=="validators" else expected["buckets"][name]-(rarity_paid if name=="rarity" else 0)
                require(s["module_balances"]["inpinity_monetary_"+name]==want,"reserve mismatch "+name)
            require(s["module_balances"]["distribution"]>=expected["buckets"]["validators"],"unfunded F1 allocation")
            # Actual F1 liabilities for all validators, not only bank transfer.
            # The module must be present in the actual persisted x/upgrade
            # version map, not only called by an application callback.
            versions=[]
            for i,node in enumerate(nodes):
                read=sdk_reader(ps[i+8],height)
                vm=read("/cosmos/upgrade/v1beta1/module_versions")["module_versions"]
                found=[v for v in vm if v["name"]=="inpinity_monetary"]
                require(len(found)==1 and number(found[0]["version"])==1,"native module version map")
                versions.append(found[0]["version"])
                results=node[-1]("block_results",height=height)
                events=[v for v in results["finalize_block_events"] if v["type"]=="inpinity_monetary_settlement"]
                require(len(events)==1,"missing or duplicate native end-block settlement")
                attrs={v["key"]:v["value"] for v in events[0]["attributes"]}
                require(len(attrs)==len(events[0]["attributes"]),"duplicate settlement attribute")
                require(attrs=={"mode":"EndBlock","height":str(height),"ordinal":str(height-1),"gross":str(expected["gross"]),
                    "net":str(expected["net"]-external_burned),"external_burned":str(external_burned),"regular_burned":str(expected["burned"]),
                    "rarity_held":"0"},"native end-block settlement observation mismatch")
            read=sdk_reader(ps[0+8],height)
            vals=read("/cosmos/staking/v1beta1/validators")["validators"]
            require(len(vals)==4,"validator count")
            from fractions import Fraction
            rewards={}
            for val in vals:
                op=val["operator_address"]
                data=read("/cosmos/distribution/v1beta1/validators/"+op+"/outstanding_rewards")["rewards"]["rewards"]
                rewards[op]=sum((Fraction(c["amount"]) for c in data if c["denom"]==DENOM),Fraction(0))
            require(sum(rewards.values())>=expected["buckets"]["validators"] and all(v>0 for v in rewards.values()),"F1 reward mismatch")
            require(sum(rewards.values())<=s["module_balances"]["distribution"],"F1 liability exceeds bank reserve")
            rows=[block_record(n[-1],height+1,network=network) for n in nodes]
            require(all(x==rows[0] for x in rows),"native committed header divergence")
            return {"height":height,"gross":str(expected["gross"]),"burned":str(expected["burned"]),
                    "net":str(expected["net"]-external_burned),"external_burned":str(external_burned),"app_hash":rows[0]["prior_app_hash"],
                    "validator_outstanding":{k:str(v) for k,v in sorted(rewards.items())},
                    "native_module_version":1,"end_block_observation_reconciled":True,
                    "event_attributes_independently_authenticated":False}
        print("Native network: initial historical supply and range proofs",file=sys.stderr,flush=True)
        first=compare_at(h)
        range_before=range_state(primary,network,h)
        recipient=sp.check_output([binary,"keys","show","validator1","-a","--home",homes[1],"--keyring-backend","test"],
                                  env=env,cwd=homes[1],stderr=sp.DEVNULL,text=True,timeout=30).strip()
        if rarity_msgs:
            from native_network_msg import settle
            transfer=settle(binary,homes,env,primary,ps[0],ps[8],network,
                            proposal_id=number(state["gov"]["starting_proposal_id"]))
        else:
            transfer=paid_transfer(binary,homes[0],env,primary,ps[0],ps[8],network,recipient)
        # One validator offline with >2/3 surviving power; then restart and
        # compare new state and signing identities across all four.
        print("Native network: outage and restart",file=sys.stderr,flush=True)
        stop(nodes[3][1])
        begin=number(primary("status")["sync_info"]["latest_block_height"])+2
        ready(nodes[:3],network,begin+5)
        votes=participation(primary,power,begin,begin+3)
        require(votes[statuses[3]["validator_info"]["address"].upper()]==0 and sum(votes.values())==12,"native outage voting")
        nodes[3]=start(3)
        final=ready(nodes,network,begin+10)
        require(identities(final,WEIGHTS)==power,"native power drift")
        height=min(number(x["sync_info"]["latest_block_height"]) for x in final)-2
        external=UNIT if rarity_msgs else 0
        second=compare_at(height,2*UNIT,external)
        if rarity_msgs:
            # Independent node stores, including the restarted validator.
            for node in nodes:
                response=node[-1]("abci_query",path=json.dumps("/store/p0_native_network_fixture/key"),
                    data="0x"+"bank-burn-sequence/v1".encode().hex(),height=height,prove="false")["response"]
                require(number(response.get("code",0))==0 and number(response["height"])==height
                        and base64.b64decode(response["value"],validate=True)==b"1",
                        "governance burn sequence divergence after restart")

        range_after=range_state(nodes[3][-1],network,height)
        require(range_before["result"]==range_after["result"],"restored range state differs")
        # Every validator must retain the identical closed fund after
        # restart. Compare the exact historical committed KV bytes.
        fund_key="rarity-fund/v1/00000000000000000108"
        funds=[]
        for node in nodes:
            response=node[-1]("abci_query",path=json.dumps("/store/p0_native_network_fixture/key"),
                              data="0x"+fund_key.encode().hex(),height=height,prove="false")["response"]
            require(number(response.get("code",0))==0 and number(response["height"])==height,"fund peer query")
            funds.append(json.loads(base64.b64decode(response["value"],validate=True)))
        require(all(f==transfer["rarity_fund"]["fund"] for f in funds),"rarity fund divergence after restart")
        # Compare 100 contiguous historical headers including the payout
        # and restart window, using each validator's own block database.
        print("Native network: compare 100 historical blocks",file=sys.stderr,flush=True)
        start_height=height-99
        require(start_height>=2,"historical native window too short")
        rows=[block_record(primary,h,network=network) for h in range(start_height,height+1)]
        for node in nodes[1:]:
            require([block_record(node[-1],h,network=network) for h in range(start_height,height+1)]==rows,
                    "historical native validator state divergence")
        evidence=verify_headers(capture(primary,network,rows))
        require(len(evidence["rows"])==100,"signed native historical window")
        history_report={"first_height":start_height,"last_height":height,"matched_blocks":100,
                        "four_local_validator_databases":True,"history_sha256":digest(rows),
                        "following_block":evidence["following_block"],"independent_operator_test":False}
        require(evidence["app_hash_after_h"]==second["app_hash"] and evidence["total_power"]==400 and evidence["signed_power"]>266,"native signed checkpoint")
        with binary.open("rb") as stream:
            require(hashlib.file_digest(stream,"sha256").hexdigest()==binary_sha256,"fixture binary drift")
        require(all((home/"config/genesis.json").read_bytes()==raw for home in homes),"fixture Genesis drift")
        body={"schema":"inpinity.native-network.study.v1","network":network,"genesis_root":ROOT,"denom":DENOM,
              "power_reduction":str(UNIT),"validators":4,"power":400,"checkpoints":[first,second],
              "actual_bank_supply_and_reserves_checked":True,"one_validator_restart_checked":True,
              "range_state_proofs":[range_before,range_after],"paid_transfer":transfer,"historical_comparison":history_report,
              "regular_rarity_msg_fixture":rarity_msgs,"native_module_registered":True,
              "native_end_block_guard":True,"legacy_mint_callback_emits_money":False,
              "scoped_runtime_burn_di":rarity_msgs,"external_burn_units":str(external),
              "automatic_f1_distribution":True,"f1_policy":"current ordinal reward weighted by previous decided commit signers",
              "signed_power":evidence["signed_power"],"production_authorized":False,"existing_chain_mutated":False,
              "candidate_identity":candidate_identity,"candidate_identity_sha256":digest(candidate_identity)}
        return {"body":body,"report_sha256":digest(body)}

if __name__=="__main__":
    import argparse
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--rarity-msgs",action="store_true")
    args=parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="inpinity-native-network-") as directory:
        print(json.dumps(drill(Path(directory).resolve(),args.rarity_msgs),indent=2,sort_keys=True),flush=True)
