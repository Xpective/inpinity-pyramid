"""Regular protobuf Msg settlement in the guarded native network fixture.
No external home, operator key or live endpoint accepted."""
import base64
import hashlib
import json
from pathlib import Path
import subprocess as sp
import time
from urllib.parse import urlencode

from block_evidence import block_record,number,require
from recovery_checkpoint import capture,validators
from p0_sdk_overlay import CHAIN,replace_once

UNIT=10**18
DENOM="uinpi"

def stage_service(folder,files,network,authority):
    require(network.startswith("inpinity-native-") and authority.startswith("inpi1"),"fixture service identity")
    sp.run(["go","run","github.com/bufbuild/buf/cmd/buf@v1.50.0","generate","proto",
            "--template","proto/buf.gen.gogo.yaml","--path","proto/inpinity/monetary/v1/tx.proto",
            "--output",str(folder)],cwd=CHAIN,check=True,timeout=240)
    source=folder/"inpinity/monetary/v1/tx.pb.go"
    require(source.is_file(),"missing generated service")
    target=CHAIN/"x/monetary/msgserver/tx.pb.go"
    require(not target.exists() or target.read_bytes()==source.read_bytes(),"generated service conflict")
    files[str(target)]=str(source)
    app=folder/"app.go";text=app.read_text()
    text=replace_once(text,'"encoding/base64"','p0msg "github.com/xpective/inpinity-pyramid/chain/x/monetary/msgserver"')
    text=replace_once(text,'"strings"','')
    start=text.index("    app.SetPostHandler(func")
    end=text.index("    if err := app.Load(loadLatest); err != nil {",start)
    text=text[:start]+'''    app.SetPostHandler(recorder.Post)
    authority,err:=sdk.AccAddressFromBech32('''+json.dumps(authority)+''')
    if err!=nil{panic(err)}
    service,err:=p0msg.NewServer(p0msg.Config{
        Authority:authority,
        Keeper:func(c sdk.Context)(p0money.Keeper,error){
            if c.ChainID()!= '''+json.dumps(network)+'''{return p0money.Keeper{},fmt.Errorf("fixture chain required")}
            return p0money.New(p0Key,app.BankKeeper,p0money.Config{ChainID:c.ChainID(),Denom:"uinpi",Root:p0money.GenesisRoot,StartHeight:2})
        },
        Terms:func(c sdk.Context,slot uint64)(p0msg.Terms,error){
            if slot!=108{return p0msg.Terms{},fmt.Errorf("fixture slot")}
            o,err:=p0receipt.ReadObserved(c,p0Key,109,0);if err!=nil{return p0msg.Terms{},err}
            return p0msg.Terms{Fund:o.Receipt.Fund,Minimum:p0math.NewInt(10000000000000000),
                Budget:p0math.NewInt(2000000000000000000),Expiry:1000},nil
        },
        Score:func(c sdk.Context,f p0receipt.Fund)(uint32,error){
            snapshot,err:=app.PyramidKeeper.ReadSlotSnapshot(c);if err!=nil{return 0,err}
            if _,err=snapshot.Descriptor();err!=nil{return 0,err}
            if f.Root!=hex.EncodeToString(snapshot.Root[:])||f.Slot!=108{return 0,fmt.Errorf("fixture root or slot")}
            dna,err:=p0rarity.AnalyzeV1(f.Slot-1,snapshot.Pi,snapshot.Phi);return dna.Score,err
        },
    })
    if err!=nil{panic(err)}
    p0msg.RegisterInterfaces(app.InterfaceRegistry())
    p0msg.RegisterMsgServer(app.MsgServiceRouter(),service)
'''+text[end:]
    app.write_text(text)
    root=folder/"root.go";text=root.read_text()
    text=replace_once(text,'"github.com/xpective/inpinity-pyramid/chain/x/monetary/eligibility"',
        '"github.com/xpective/inpinity-pyramid/chain/x/monetary/eligibility"\n p0msg "github.com/xpective/inpinity-pyramid/chain/x/monetary/msgserver"')
    text=replace_once(text,'initRootCmd(rootCmd, clientCtx.TxConfig, moduleBasicManager)',
        'p0msg.RegisterInterfaces(clientCtx.InterfaceRegistry)\n initRootCmd(rootCmd, clientCtx.TxConfig, moduleBasicManager)')
    # Existing receipt signing helper is broadened ONLY to the two exact
    # fixture homes, each with its own local ephemeral key.
    first=str(folder.parent/"nodes/validator0");second=str(folder.parent/"nodes/validator1")
    text=replace_once(text,"if err!=nil||home!="+json.dumps(first),
        "if err!=nil||(home!="+json.dumps(first)+"&&home!="+json.dumps(second)+")")
    text=replace_once(text,'||receipt.TxIndex!=0','||receipt.TxIndex>1')
    text=replace_once(text,'sig,pub,err:=kr.Sign("validator0",msg,signing.SignMode_SIGN_MODE_DIRECT)',
        'name:="validator0";if home=='+json.dumps(second)+'{name="validator1"}\n sig,pub,err:=kr.Sign(name,msg,signing.SignMode_SIGN_MODE_DIRECT)')
    root.write_text(text)

def settle(binary,homes,env,rpc,port,api,network,proposal_id):
    from native_network_drill import sdk_reader
    from validator_profile import integer
    import supply_check
    fee=UNIT//100
    def cli(i,*args):
        return sp.check_output([binary,*args,"--home",homes[i],"--keyring-backend","test"],env=env,cwd=homes[i],
            stderr=sp.DEVNULL,text=True,timeout=40).strip()
    owners=[cli(i,"keys","show",f"validator{i}","-a") for i in range(2)]
    require(owners[0]!=owners[1],"distinct fixture accounts")
    def signed(i,msg=None):
        unsigned=homes[i]/"msg-unsigned.json";out=homes[i]/"msg-signed.json"
        template=json.loads(cli(i,"tx","bank","send",f"validator{i}",owners[1-i],str(UNIT)+DENOM,
            "--chain-id",network,"--node",f"tcp://127.0.0.1:{port}","--fees",str(fee)+DENOM,
            "--gas","30000000" if msg else "500000","--generate-only","--output","json"))
        if msg is not None:template["body"]["messages"]=[msg]
        unsigned.write_text(json.dumps(template))
        out.write_text(cli(i,"tx","sign",unsigned,"--from",f"validator{i}","--chain-id",network,
            "--node",f"tcp://127.0.0.1:{port}","--sign-mode","direct","--output","json"))
        return base64.b64decode(cli(i,"tx","encode",out),validate=True)
    def broadcast(raw):
        result=rpc("broadcast_tx_sync",tx="0x"+raw.hex())
        require(number(result.get("code",0))==0,"fixture CheckTx")
        h=hashlib.sha256(raw).hexdigest();require(result["hash"].lower()==h,"broadcast identity")
        return h
    def included(txid):
        deadline=time.monotonic()+40
        while True:
            try:result=rpc("tx",hash="0x"+txid,prove="true");break
            except (OSError,ValueError):
                require(time.monotonic()<deadline,"transaction inclusion timeout");time.sleep(.1)
        h=number(result["height"])
        while number(rpc("status")["sync_info"]["latest_block_height"])<=h+1:
            require(time.monotonic()<deadline,"successor timeout");time.sleep(.1)
        return result,h
    def verify(mode,doc,anchor,check=True):
        return sp.run(["go","run","-mod=readonly","./cmd/checkpointverify",mode,anchor],cwd=CHAIN,
            input=json.dumps(doc).encode(),stdout=sp.PIPE,stderr=sp.PIPE,check=check,timeout=120)
    def state(key,h,store="p0_native_network_fixture"):
        raw=key.encode() if isinstance(key,str) else key
        require(store in ("p0_native_network_fixture","bank"),"fixture proof store")
        response=rpc("abci_query",path=json.dumps(f"/store/{store}/key"),
            data="0x"+raw.hex(),height=h,prove="true")["response"]
        require(number(response.get("code",0))==0 and number(response["height"])==h,"state query")
        require(base64.b64decode(response["key"],validate=True)==raw,"state key")
        return {"Key":response["key"],"Value":response["value"],"Proof":response["proofOps"]}
    def balance(i,h):
        read=sdk_reader(api,h)
        return integer(read(supply_check.BANK+"/balances/"+owners[i]+"/by_denom?"+urlencode({"denom":DENOM}))["balance"]["amount"])
    txs=[signed(i) for i in range(2)]
    deadline=time.monotonic()+360
    print("Native Msg network: waiting for two signed fund transactions at height 109",flush=True)
    while True:
        height=number(rpc("status")["sync_info"]["latest_block_height"])
        require(height<=108 and time.monotonic()<deadline,"missed fund height")
        if height==108:break
        time.sleep(.025)
    ids=[broadcast(raw) for raw in txs]
    for txid in ids:
        result,h=included(txid)
        require(h==109 and number(result["tx_result"]["code"])==0,"two-transaction fund must execute at 109")
    h=109;block=rpc("block",height=h)["block"]
    txlist=block["data"]["txs"]
    require(len(txlist)==2 and {hashlib.sha256(base64.b64decode(x,validate=True)).hexdigest() for x in txlist}==set(ids),"complete fund block")
    for i in range(2):require(balance(i,h-1)-balance(i,h)==fee,"two opposite sends aggregate fee balance")
    receipts=[state(f"observed/v1/{h:020d}/{i:020d}",h) for i in range(2)]
    anchor=block_record(rpc,h+1,network=network)["block_hash"]
    doc={"Headers":capture(rpc,network,[block_record(rpc,h,network=network)]),"Txs":txlist,"Receipts":receipts}
    roster=json.loads(verify("--fund-roster",doc,anchor).stdout)
    require(len(roster["roster"])==2 and roster["all_transactions_and_receipts_verified_relative_to_anchor"],"roster proof")
    require(verify("--fund-roster",dict(doc,Txs=txlist[:1],Receipts=receipts[:1]),anchor,False).returncode!=0,"omitted transaction accepted")
    require(verify("--fund-roster",dict(doc,Receipts=receipts[::-1]),anchor,False).returncode!=0,"swapped receipt accepted")
    require(verify("--fund-roster",doc,"0"*64,False).returncode!=0,"wrong roster anchor accepted")
    signatures=[]
    for receipt in roster["roster"]:
        i=ids.index(receipt["TxHash"])
        raw=base64.b64decode(sp.check_output([binary,"p0-sign-receipt","--home",homes[i]],env=env,cwd=homes[i],
                    input=json.dumps(receipt),text=True,stderr=sp.DEVNULL,timeout=30).strip(),validate=True)
        require(len(raw)==97,"receipt signature length")
        signatures.append({"tx_index":str(receipt["TxIndex"]),"public_key":base64.b64encode(raw[:33]).decode(),
                           "signature":base64.b64encode(raw[33:]).decode()})
    def register(i,rows):
        return {"@type":"/inpinity.monetary.v1.MsgRegisterRarityFund","authority":owners[i],"slot":"108","receipts":rows}
    def claim(i):
        return {"@type":"/inpinity.monetary.v1.MsgClaimRarity","owner":owners[i],"slot":"108"}
    def execute(i,msg,ok):
        txid=broadcast(signed(i,msg));res,height=included(txid)
        code=number(res["tx_result"]["code"])
        require((code==0)==ok and number(res["index"])==0,"regular SDK Msg result")
        require(rpc("block",height=height)["block"]["data"]["txs"]==[res["tx"]],"sole settlement transaction")
        proof=json.loads(verify("--single-tx",{"Headers":capture(rpc,network,[block_record(rpc,height,network=network)]),
                "Tx":res["tx"]},block_record(rpc,height+1,network=network)["block_hash"]).stdout)
        require(proof["code"]==code and proof["tx_hash"]==txid,"signed settlement proof")
        return height,proof
    print("Native Msg network: omission, unauthorized registration, complete registration and claims",flush=True)
    omitted,omission=execute(0,register(0,signatures[:1]),False)
    require(balance(0,omitted-1)-balance(0,omitted)==fee,"omission fee only")
    denied,unauthorized=execute(1,register(1,signatures),False)
    require(balance(1,denied-1)-balance(1,denied)==fee,"unauthorized fee only")
    _,registration=execute(0,register(0,signatures[::-1]),True)
    claims=[]
    for i in (1,0):
        height,receipt=execute(i,claim(i),True)
        require(balance(i,height)-balance(i,height-1)==UNIT-fee,"actual per-owner claim delta")
        claims.append(receipt)
    replay,replay_proof=execute(0,claim(0),False)
    require(balance(0,replay-1)-balance(0,replay)==fee,"replay fee only")
    fund_doc={"Network":network,"StateHeight":replay,"Slot":108,
        "FollowingCommit":rpc("commit",height=replay+1),"FollowingValidators":validators(rpc,replay+1),
        "FundProof":state("rarity-fund/v1/00000000000000000108",replay)}
    anchor=block_record(rpc,replay+1,network=network)["block_hash"]
    fund=json.loads(verify("--rarity-fund",fund_doc,anchor).stdout)
    require(fund["fund"]["Fund"]==roster["fund"] and [c["Owner"] for c in fund["fund"]["Claims"]]==[r["Owner"] for r in roster["roster"]],"settled complete roster")
    # Same guarded network, actual SDK governance, no fixture memo burn.
    # Run after the fixed-height Rarity proof so it remains unchanged.
    read=sdk_reader(api,replay)
    gov=[a["base_account"]["address"] for a in read("/cosmos/auth/v1beta1/module_accounts")["accounts"] if a["name"]=="gov"]
    require(len(gov)==1 and proposal_id>0,"governance module identity")
    action={"@type":"/cosmos.bank.v1beta1.MsgUpdateParams","authority":gov[0],
            "params":read(supply_check.BANK+"/params")["params"]}
    proposal={"@type":"/cosmos.gov.v1.MsgSubmitProposal","messages":[action],
              "initial_deposit":[{"denom":DENOM,"amount":str(2*UNIT)}],
              "proposer":owners[0],"metadata":"","title":"Disposable native burn",
              "summary":"Signed cancellation accounting rehearsal","expedited":False}
    def cancel(i):
        return {"@type":"/cosmos.gov.v1.MsgCancelProposal","proposal_id":str(proposal_id),"proposer":owners[i]}
    def gov_balance(h):
        return integer(sdk_reader(api,h)(supply_check.BANK+"/balances/"+gov[0]+"/by_denom?"+urlencode({"denom":DENOM}))["balance"]["amount"])
    submitted,submit_proof=execute(0,proposal,True)
    require(balance(0,submitted-1)-balance(0,submitted)==2*UNIT+fee
            and gov_balance(submitted)==2*UNIT,"signed governance deposit")
    denied_height,denied_proof=execute(1,cancel(1),False)
    require(balance(1,denied_height-1)-balance(1,denied_height)==fee
            and gov_balance(denied_height)==2*UNIT,"unauthorized cancellation changed deposit")
    canceled,cancel_proof=execute(0,cancel(0),True)
    require(balance(0,canceled)-balance(0,canceled-1)==UNIT-fee
            and gov_balance(canceled)==0,"governance refund or burn mismatch")
    before=supply_check.snapshot(sdk_reader(api,canceled-1))
    after=supply_check.snapshot(sdk_reader(api,canceled))
    require(after["supply"]-before["supply"]==89*UNIT,"native gross/net burn delta")
    sequence=state("bank-burn-sequence/v1",canceled)
    require(base64.b64decode(sequence["Value"],validate=True)==b"1","governance burn sequence")
    # Exact Go struct JSON field order, all fixture strings ASCII.
    identity={"Domain":"inpinity.native-bank-burn.v1","Chain":network,
              "Root":roster["fund"]["Root"],"Module":"gov","Denom":DENOM,
              "Amount":str(UNIT),"Height":canceled,"Ordinal":canceled-1,"Sequence":1}
    operation=hashlib.sha256(json.dumps(identity,separators=(",",":")).encode()).hexdigest()
    tx=rpc("block",height=canceled)["block"]["data"]["txs"]
    require(len(tx)==1,"single cancellation transaction")
    # Pinned SDK SupplyKey prefix 0 + terminal StringKey denomination.
    supply_key=b"\x00"+DENOM.encode()
    burn_doc={"Headers":capture(rpc,network,[block_record(rpc,canceled,network=network)]),
              "Tx":tx[0],"LedgerBefore":state("state/v1",canceled-1),
              "LedgerAfter":state("state/v1",canceled),
              "SupplyBefore":state(supply_key,canceled-1,"bank"),
              "SupplyAfter":state(supply_key,canceled,"bank"),
              "Passport":state("external-burn/v1/"+operation,canceled),"Sequence":sequence}
    burn_anchor=block_record(rpc,canceled+1,network=network)["block_hash"]
    burn_proof=json.loads(verify("--governance-burn",burn_doc,burn_anchor).stdout)
    require(burn_proof["six_state_memberships_verified"] and burn_proof["operation_id"]==operation
            and burn_proof["tx_hash"]==cancel_proof["tx_hash"]
            and burn_proof["proposal_id"]==proposal_id,"verified governance burn passport")
    require(verify("--governance-burn",dict(burn_doc,LedgerBefore=burn_doc["LedgerAfter"]),burn_anchor,False).returncode!=0,
            "wrong-height ledger proof accepted")
    require(verify("--governance-burn",dict(burn_doc,Passport=sequence),burn_anchor,False).returncode!=0,
            "wrong passport key accepted")
    require(verify("--governance-burn",burn_doc,"0"*64,False).returncode!=0,"wrong burn anchor accepted")
    repeated,repeat_proof=execute(0,cancel(0),False)
    require(balance(0,repeated-1)-balance(0,repeated)==fee and gov_balance(repeated)==0
            and base64.b64decode(state("bank-burn-sequence/v1",repeated)["Value"],validate=True)==b"1",
            "repeated cancellation changed deposit or sequence")
    return {"governance_burn":{"proposal_id":proposal_id,"submitted":submit_proof,
                "unauthorized":denied_proof,"canceled":cancel_proof,"replay":repeat_proof,
                "external_burn_units":str(UNIT),"observed_sequence":1,
                "sequence_proof_independently_verified":True,"signed_burn_membership":burn_proof},
            "rarity_payout_in_this_network":True,"rarity_paid_units":str(2*UNIT),"regular_sdk_messages":True,
            "fund_roster":roster,"omitted_registration":omission,"unauthorized_registration":unauthorized,
            "registration":registration,"claims":claims,"replay_claim":replay_proof,"rarity_fund":fund}
