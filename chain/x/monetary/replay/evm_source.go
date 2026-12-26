package replay

import (
 "crypto/sha256"
 "encoding/hex"
 "fmt"

 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

// EVMReceiptRecord describes a historical receipt, never an execution
// authorization. The private fixture admits it only after successful
// delivery of a verified SDK message; remote readers must independently
// authenticate the receipt, its envelope and the committed root.
func EVMReceiptRecord(chain,genesis string,raw []byte)(Record,error){
 if len(chain)==0||len(chain)>128||len(raw)==0||len(raw)>4096{return Record{},fmt.Errorf("EVM replay scope")}
 g,err:=parseSourceHash(genesis);if err!=nil{return Record{},err}
 r,err:=monetary.DecodeEVMReceipt(raw);if err!=nil{return Record{},err}
 if r.ChainID!=chain{return Record{},fmt.Errorf("EVM replay chain")}
 tx,err:=parseSourceHash(r.TxHash);if err!=nil{return Record{},err}
 // The namespace binds the stable signed transaction, NOT the receipt's
 // changing evidence. Existing burn/Creator/claim keys remain untouched.
 record:=Record{Kind:"evm-receipt",ID:digest(8,[]byte(chain),g[:],tx[:]),Evidence:sha256.Sum256(raw)}
 if _,err=key(record);err!=nil{return Record{},err}
 return record,nil
}

func EVMReceiptIDHex(r Record)string{return hex.EncodeToString(r.ID[:])}
