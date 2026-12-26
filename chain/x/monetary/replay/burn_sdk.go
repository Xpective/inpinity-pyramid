package replay

import(
 "crypto/sha256"
 "errors"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

// VerifyBurnSource binds an already booked positive burn passport to its
// authenticated checkpoint. The host chooses the mounted owning store and
// config, and verifies the genesis/header separately. Never burns again.
func VerifyBurnSource(c SourceCheckpoint,store string,cfg money.Config,version uint64,ledger money.MonetaryStateProof,operationID string,row money.MonetaryStateValue)(Record,error){
 if !c.valid()||c.Chain!=cfg.ChainID{return Record{},errors.New("burn source checkpoint")}
 id,err:=parseSourceHash(operationID);if err!=nil{return Record{},err}
 if _,err=money.VerifyBurnPassportMembership(c.AppHash[:],store,cfg,c.Height,version,ledger,operationID,row);err!=nil{return Record{},err}
 return sourceRecord(c,"burn",id,sha256.Sum256(row.Value))
}
