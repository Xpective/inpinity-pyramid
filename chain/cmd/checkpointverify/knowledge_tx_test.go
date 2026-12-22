package main

import(
 "bytes"
 "encoding/hex"
 "strings"
 "testing"

 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 codectypes "github.com/cosmos/cosmos-sdk/codec/types"
 sdk "github.com/cosmos/cosmos-sdk/types"
 txtypes "github.com/cosmos/cosmos-sdk/types/tx"
 signing "github.com/cosmos/cosmos-sdk/types/tx/signing"
)

func TestKnowledgeMessageProfile(t *testing.T){
 key:=secp256k1.GenPrivKey()
 pub:=key.PubKey().(*secp256k1.PubKey)
 actor,err:=sdk.Bech32ifyAddressBytes("inpi",pub.Address());if err!=nil{t.Fatal(err)}
 e:=knowledgeTxEvidence{Authority:actor,Window:100,Index:strings.Repeat("a",64),Witness:[]byte("{}")}
 // Independent golden field layout for window=100 and omitted predecessor.
 expected:="0a"+hex.EncodeToString([]byte{byte(len(actor))})+hex.EncodeToString([]byte(actor))+
  "10642240"+hex.EncodeToString([]byte(e.Index))+"2a027b7d"
 if hex.EncodeToString(knowledgeMessage(e))!=expected{t.Fatal("message layout")}
 public,err:=codectypes.NewAnyWithValue(pub);if err!=nil{t.Fatal(err)}
 body:=txtypes.TxBody{Messages:[]*codectypes.Any{{TypeUrl:"/inpinity.ai.v1.MsgSubmitKnowledgeCheckpoint",Value:knowledgeMessage(e)}}}
 auth:=txtypes.AuthInfo{SignerInfos:[]*txtypes.SignerInfo{{PublicKey:public,
  ModeInfo:&txtypes.ModeInfo{Sum:&txtypes.ModeInfo_Single_{Single:&txtypes.ModeInfo_Single{Mode:signing.SignMode_SIGN_MODE_DIRECT}}}}},
  Fee:&txtypes.Fee{GasLimit:2000000}}
 b,err:=body.Marshal();if err!=nil{t.Fatal(err)}
 a,err:=auth.Marshal();if err!=nil{t.Fatal(err)}
 raw:=txtypes.TxRaw{BodyBytes:b,AuthInfoBytes:a,Signatures:[][]byte{make([]byte,64)}}
 e.Tx,err=raw.Marshal();if err!=nil{t.Fatal(err)}
 if err=matchKnowledgeTx(e);err!=nil{t.Fatal(err)}
 bad:=e;bad.Window=200;if matchKnowledgeTx(bad)==nil{t.Fatal("wrong window")}
 bad=e;bad.Witness=[]byte("[]");if matchKnowledgeTx(bad)==nil{t.Fatal("wrong witness")}
 bad=e;bad.Previous=strings.Repeat("b",64);if matchKnowledgeTx(bad)==nil{t.Fatal("wrong predecessor")}
 bad=e;bad.Tx=bytes.Clone(e.Tx[:len(e.Tx)-1]);if matchKnowledgeTx(bad)==nil{t.Fatal("truncated transaction")}
}
