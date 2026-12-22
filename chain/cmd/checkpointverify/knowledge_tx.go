package main

// Strict direct-account single-message fixture profile. Consensus success
// supplies ante authentication; this is not independent signature replay.
import (
 "bytes"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "io"

 "github.com/cometbft/cometbft/types"
 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 txtypes "github.com/cosmos/cosmos-sdk/types/tx"
 signing "github.com/cosmos/cosmos-sdk/types/tx/signing"
 "google.golang.org/protobuf/encoding/protowire"
)

type knowledgeTxEvidence struct{
 Headers evidence
 Tx []byte
 Authority string
 Window uint64
 Previous string
 Index string
 Witness json.RawMessage
}

func knowledgeMessage(e knowledgeTxEvidence)[]byte{
 var b []byte
 str:=func(n protowire.Number,s string){
  if s!=""{b=protowire.AppendTag(b,n,protowire.BytesType);b=protowire.AppendString(b,s)}
 }
 str(1,e.Authority)
 b=protowire.AppendTag(b,2,protowire.VarintType);b=protowire.AppendVarint(b,e.Window)
 str(3,e.Previous);str(4,e.Index)
 b=protowire.AppendTag(b,5,protowire.BytesType);b=protowire.AppendBytes(b,e.Witness)
 return b
}

func matchKnowledgeTx(e knowledgeTxEvidence)error{
 fail:=func()error{return fmt.Errorf("unsupported or mismatched direct knowledge message")}
 if e.Window==0||e.Window%100!=0||!knowledgeHash(e.Index)||
  (e.Previous!=""&&!knowledgeHash(e.Previous))||len(e.Witness)==0||len(e.Witness)>65536||
  len(e.Tx)==0||len(e.Tx)>1024*1024{return fail()}
 owner,err:=bankAddress(e.Authority);if err!=nil{return fail()}
 var tx txtypes.TxRaw
 if tx.Unmarshal(e.Tx)!=nil||len(tx.Signatures)!=1||len(tx.Signatures[0])!=64{return fail()}
 var body txtypes.TxBody
 var auth txtypes.AuthInfo
 if body.Unmarshal(tx.BodyBytes)!=nil||auth.Unmarshal(tx.AuthInfoBytes)!=nil||
  len(body.Messages)!=1||body.Messages[0]==nil||
  body.Messages[0].TypeUrl!="/inpinity.ai.v1.MsgSubmitKnowledgeCheckpoint"||
  !bytes.Equal(body.Messages[0].Value,knowledgeMessage(e))||
  body.Unordered||len(body.ExtensionOptions)!=0||len(body.NonCriticalExtensionOptions)!=0||
  len(auth.SignerInfos)!=1||auth.SignerInfos[0]==nil||auth.Fee==nil||auth.Tip!=nil{return fail()}
 signer:=auth.SignerInfos[0]
 if signer.ModeInfo==nil||signer.ModeInfo.GetSingle()==nil||
  signer.ModeInfo.GetSingle().Mode!=signing.SignMode_SIGN_MODE_DIRECT||
  signer.PublicKey==nil||signer.PublicKey.TypeUrl!="/cosmos.crypto.secp256k1.PubKey"{return fail()}
 var pub secp256k1.PubKey
 if pub.Unmarshal(signer.PublicKey.Value)!=nil||len(pub.Key)!=33||
  (pub.Key[0]!=2&&pub.Key[0]!=3)||!bytes.Equal(owner,pub.Address()){return fail()}
 return nil
}

func runKnowledgeTx(in io.Reader,out io.Writer,expected string)error{
 raw,err:=io.ReadAll(io.LimitReader(in,limit+1))
 if err!=nil||len(raw)>limit||!knowledgeHash(expected){return fmt.Errorf("knowledge transaction evidence budget or pin")}
 var e knowledgeTxEvidence
 d:=json.NewDecoder(bytes.NewReader(raw));d.DisallowUnknownFields()
 if err=d.Decode(&e);err!=nil{return err}
 var extra any
 if err=d.Decode(&extra);err!=io.EOF{return fmt.Errorf("trailing evidence")}
 if err=matchKnowledgeTx(e);err!=nil{return err}
 v,err:=verify(e.Headers);if err!=nil{return err}
 if v.FollowingBlock!=expected||len(v.Rows)!=1||len(v.Rows[0].Codes)!=1||
  v.Rows[0].Codes[0]!=0||uint64(v.Height)<=e.Window||
  hx(types.Txs{types.Tx(e.Tx)}.Hash())!=v.Rows[0].DataHash{return fmt.Errorf("successful single knowledge transaction required")}
 h:=sha256.Sum256(e.Tx);w:=sha256.Sum256(e.Witness)
 return json.NewEncoder(out).Encode(map[string]any{
  "schema":"inpinity.knowledge-tx-receipt.study.v1","network":v.Network,"height":v.Height,
  "block_hash":v.Block,"following_block":v.FollowingBlock,"app_hash":v.AppHash,
  "tx_hash":hx(h[:]),"code":0,"authority":e.Authority,"window":e.Window,"previous":e.Previous,
  "index":e.Index,"witness_sha256":hx(w[:]),
  "exact_message_verified":true,"inclusion_and_code_verified_relative_to_anchor":true,
  "independent_signature_replay":false,"paid_fee_verified":false,"independent_chain_trust":false})
}
