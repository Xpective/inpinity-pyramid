"""Generate and wire the candidate SDK Rarity Msg service outside checkout."""
from pathlib import Path
import subprocess as sp
from p0_sdk_overlay import CHAIN,replace_once

def prepare(tmp,files):
    sp.run(["go","run","github.com/bufbuild/buf/cmd/buf@v1.50.0","generate","proto",
            "--template","proto/buf.gen.gogo.yaml","--path","proto/inpinity/monetary/v1/tx.proto",
            "--output",str(tmp)],cwd=CHAIN,check=True)
    source=tmp/"inpinity/monetary/v1/tx.pb.go"
    target=CHAIN/"x/monetary/msgserver/tx.pb.go"
    if not source.is_file() or target.is_symlink() or (target.exists() and target.read_bytes()!=source.read_bytes()):
        raise ValueError("missing or conflicting generated Rarity bindings")
    files[str(target)]=str(source)
    app=tmp/"app.go"
    text=app.read_text()
    text=replace_once(text,'"context"','"context"\n "encoding/hex"\n p0msg "github.com/xpective/inpinity-pyramid/chain/x/monetary/msgserver"\n p0rarity "github.com/xpective/inpinity-pyramid/chain/x/pyramid/rarity"\n p0math "cosmossdk.io/math"')
    text=replace_once(text,'app.SetPostHandler(recorder.Post)','''app.SetPostHandler(recorder.Post)
    authority,ok:=appOpts.Get("p0-rarity-authority").(sdk.AccAddress)
    if !ok{panic("missing Rarity fixture authority")}
    service,err:=p0msg.NewServer(p0msg.Config{
        Authority:authority,
        Keeper:func(c sdk.Context)(p0money.Keeper,error){
            return p0money.New(key,app.BankKeeper,p0money.Config{ChainID:c.ChainID(),Denom:"uinpi",Root:p0money.GenesisRoot,StartHeight:2})
        },
        Terms:func(c sdk.Context,slot uint64)(p0msg.Terms,error){
            if slot!=108{return p0msg.Terms{},fmt.Errorf("fixture fund slot")}
            receipt,err:=p0receipt.ReadObserved(c,key,109,0);if err!=nil{return p0msg.Terms{},err}
            return p0msg.Terms{Fund:receipt.Receipt.Fund,Minimum:p0math.NewInt(10000000000000000),
                Budget:p0math.NewInt(2000000000000000000),Expiry:200},nil
        },
        Score:func(c sdk.Context,f p0receipt.Fund)(uint32,error){
            snapshot,err:=app.PyramidKeeper.ReadSlotSnapshot(c);if err!=nil{return 0,err}
            if _,err=snapshot.Descriptor();err!=nil{return 0,err}
            if f.Root!=hex.EncodeToString(snapshot.Root[:])||f.Slot==0||f.Slot>snapshot.Count{return 0,fmt.Errorf("fixture root mismatch")}
            dna,err:=p0rarity.AnalyzeV1(f.Slot-1,snapshot.Pi,snapshot.Phi);return dna.Score,err
        },
    })
    if err!=nil{panic(err)}
    p0msg.RegisterInterfaces(app.InterfaceRegistry())
    p0msg.RegisterMsgServer(app.MsgServiceRouter(),service)''')
    app.write_text(text)
    # Reuse the same actual native app and legacy regression fixture. Only
    # substitute the final singleton direct-call settlement with signed
    # SDK protobuf Msgs and a two-participant FundBlock.
    test=CHAIN/"app/p0_native_integration_test.go"
    text=test.read_text()
    text=replace_once(text,'"github.com/xpective/inpinity-pyramid/chain/x/monetary/eligibility"',
        '"github.com/xpective/inpinity-pyramid/chain/x/monetary/eligibility"\n p0msg "github.com/xpective/inpinity-pyramid/chain/x/monetary/msgserver"')
    keys=''' priv:=secp256k1.GenPrivKey();peerKey:=secp256k1.GenPrivKey()
 owner:=sdk.AccAddress(priv.PubKey().Address());peer:=sdk.AccAddress(peerKey.PubKey().Address())
'''
    text=replace_once(text,keys,'')
    text=replace_once(text,' db:=dbm.NewMemDB();defer db.Close()',keys+' db:=dbm.NewMemDB();defer db.Close()')
    for key in ("key","key2","upgradeKey","newKey"):
        text=replace_once(text,'"p0-monetary-key":'+key+'}', '"p0-monetary-key":'+key+',"p0-rarity-authority":owner}')
    text=replace_once(text,'p0Coins(fee),500000,restoreChain','p0Coins(fee),30000000,restoreChain')
    start=text.index(' senderBefore:=a.BankKeeper.GetBalance(ctx,owner,p0Denom).Amount')
    end=text.index(' record,err:=k.RarityFund(view(),slot)',start)
    text=text[:start]+''' tx=sign(priv,fee,banktypes.NewMsgSend(owner,peer,p0Coins(transfer)))
 other:=sign(peerKey,fee,banktypes.NewMsgSend(peer,owner,p0Coins(transfer)))
 hashInput:=append([]byte("inpinity-disposable-multi-fund/v1"),a.LastCommitID().Hash...)
 hashInput=append(hashInput,tx...);hashInput=append(hashInput,other...)
 blockHash:=sha256.Sum256(hashInput)
 fundResult,err:=a.FinalizeBlock(&abci.RequestFinalizeBlock{Height:target,Hash:blockHash[:],Time:start.Add(time.Duration(target)*time.Second),NextValidatorsHash:validators.Hash(),Txs:[][]byte{tx,other}})
 require.NoError(t,err);require.Len(t,fundResult.TxResults,2)
 for _,r:=range fundResult.TxResults{require.Zero(t,r.Code,r.Log)}
 _,err=a.Commit();require.NoError(t,err)
 ctx=view()
 actualFund:=eligibility.Fund{Chain:restoreChain,Root:money.GenesisRoot,BlockHash:hex.EncodeToString(blockHash[:]),Policy:rarity.PolicyV1,Height:uint64(target),Ordinal:slot,Slot:slot}
 signatures:=[]*p0msg.ReceiptSignature{}
 for i,privkey:=range []*secp256k1.PrivKey{priv,peerKey}{
  observed,err:=eligibility.ReadObserved(ctx,key,uint64(target),uint64(i));require.NoError(t,err)
  require.Equal(t,actualFund,observed.Receipt.Fund);require.Equal(t,fee,observed.PaidFee)
  require.Equal(t,hex.EncodeToString(privkey.PubKey().Address()),observed.Receipt.Owner)
  msg,err:=observed.Receipt.SignBytes();require.NoError(t,err)
  sig,err:=privkey.Sign(msg);require.NoError(t,err)
  signatures=append(signatures,&p0msg.ReceiptSignature{TxIndex:uint64(i),PublicKey:privkey.PubKey().Bytes(),Signature:sig})
 }
 register:=func(authority sdk.AccAddress,receipts []*p0msg.ReceiptSignature)sdk.Msg{
  return &p0msg.MsgRegisterRarityFund{Authority:authority.String(),Slot:slot,Receipts:receipts}
 }
 claimMsg:=func(addr sdk.AccAddress)sdk.Msg{return &p0msg.MsgClaimRarity{Owner:addr.String(),Slot:slot}}
 reject:=step(target+1,sign(priv,fee,register(owner,signatures[:1])))
 require.Len(t,reject,1);require.NotZero(t,reject[0].Code)
 _,err=k.RarityFund(view(),slot);require.Error(t,err)
 reject=step(target+2,sign(peerKey,fee,register(peer,signatures)))
 require.Len(t,reject,1);require.NotZero(t,reject[0].Code)
 _,err=k.RarityFund(view(),slot);require.Error(t,err)
 accepted:=step(target+3,sign(priv,fee,register(owner,[]*p0msg.ReceiptSignature{signatures[1],signatures[0]})))
 require.Len(t,accepted,1);require.Zero(t,accepted[0].Code,accepted[0].Log)
 fundState,err:=k.RarityFund(view(),slot);require.NoError(t,err);require.Len(t,fundState.Claims,2)
 require.Equal(t,p0Amount(t,"1"),fundState.Claims[0].Amount)
 require.Equal(t,p0Amount(t,"1"),fundState.Claims[1].Amount)
 require.Equal(t,hex.EncodeToString(owner),fundState.Claims[0].Owner)
 require.Equal(t,hex.EncodeToString(peer),fundState.Claims[1].Owner)
 for i,privkey:=range []*secp256k1.PrivKey{peerKey,priv}{
  addr:=sdk.AccAddress(privkey.PubKey().Address())
  before:=a.BankKeeper.GetBalance(view(),addr,p0Denom).Amount
  paid:=step(target+4+int64(i),sign(privkey,fee,claimMsg(addr)))
  require.Len(t,paid,1);require.Zero(t,paid[0].Code,paid[0].Log)
  require.Equal(t,before.Add(p0Amount(t,"1")).Sub(fee),a.BankKeeper.GetBalance(view(),addr,p0Denom).Amount)
 }
 reject=step(target+6,sign(priv,fee,claimMsg(owner)));require.NotZero(t,reject[0].Code)
 t.Log("PASS two real FundBlock transactions, authorized protobuf registration, omitted and unauthorized batch rejected, both actual signed claims and replay")
'''+text[end:]
    text=replace_once(text,'failedHeight:=target+3','failedHeight:=a.LastBlockHeight()+1')
    text=replace_once(text,'PASS actual SDK bank rarity payout at real Genesis slot 108 / ordinal 108 with committed ante/post receipt; failed send excluded; ABCI block hash fixture',
        'PASS native Rarity SDK Msg lifecycle at slot 108 with committed receipts and failed send exclusion; ABCI block hash fixture')
    staged=tmp/"p0_native_integration_test.go"
    staged.write_text(text)
    files[str(test)]=str(staged)
