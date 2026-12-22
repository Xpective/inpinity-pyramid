package main
import(
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "io"

 "github.com/cometbft/cometbft/types"
)
type singleTxEvidence struct{
 Headers evidence
 Tx []byte
}
func runSingleTx(in io.Reader,out io.Writer,expected string)error{
 raw,err:=io.ReadAll(io.LimitReader(in,limit+1))
 if err!=nil||len(raw)>limit{return fmt.Errorf("transaction evidence size")}
 var e singleTxEvidence
 if err=json.Unmarshal(raw,&e);err!=nil{return err}
 if len(e.Tx)==0||len(e.Tx)>1024*1024{return fmt.Errorf("transaction size")}
 v,err:=verify(e.Headers);if err!=nil{return err}
 if v.FollowingBlock!=expected||len(v.Rows)!=1||len(v.Rows[0].Codes)!=1||
 hx(types.Txs{types.Tx(e.Tx)}.Hash())!=v.Rows[0].DataHash{return fmt.Errorf("single transaction inclusion mismatch")}
 hash:=sha256.Sum256(e.Tx)
 return json.NewEncoder(out).Encode(map[string]any{"schema":"inpinity.single-tx-receipt.study.v1",
 "network":v.Network,"height":v.Height,"block_hash":v.Block,"following_block":v.FollowingBlock,
 "tx_hash":hx(hash[:]),"tx_index":0,"code":v.Rows[0].Codes[0],
 "inclusion_and_code_verified_relative_to_anchor":true,"independent_chain_trust":false,
 "paid_fee_verified":false,"rarity_admission_authorized":false})
}
