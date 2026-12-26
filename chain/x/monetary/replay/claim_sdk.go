package replay

import (
 "encoding/hex"
 "errors"

 "github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
)

func parseSourceHash(s string)(Hash,error){
 var out Hash
 raw,err:=hex.DecodeString(s)
 if err!=nil||len(raw)!=32||hex.EncodeToString(raw)!=s{return out,errors.New("source hash encoding")}
 copy(out[:],raw)
 if out==(Hash{}){return out,errors.New("zero source hash")}
 return out,nil
}

// VerifyClosureSource reconstructs a full disposition from the existing
// checkpoint, registry and journal verifiers. No partial settlement is
// admitted. The independently authenticated opening link, keeper cycle,
// roots and bank/claim inventories are supplied by the host. This method
// is not an entitlement owner, remote finality proof or payout authority.
func VerifyClosureSource(before,after monetary.NativeCheckpointReview,beforePin,afterPin string,registry monetary.NativeEconomicRegistryReview,registryPin string,keeper,journal map[string]string,entry monetary.NativeInvariantEntry)([2]Record,error){
 var empty [2]Record
 closed,pin,err:=monetary.ReviewNativeClaimClosure(before,after,beforePin,afterPin,registry,registryPin,keeper,journal,entry)
 if err!=nil{return empty,err}
 if closed.Opening.Claim.Module!="citizen"&&closed.Opening.Claim.Module!="rarity"{return empty,errors.New("closure source module")}
 genesis,err:=parseSourceHash(closed.Closing.GenesisHash);if err!=nil{return empty,err}
 root,err:=parseSourceHash(closed.Closing.AppHash);if err!=nil{return empty,err}
 k,err:=parseSourceHash(closed.Opening.KeeperCycle);if err!=nil{return empty,err}
 j,err:=parseSourceHash(closed.Opening.JournalCycle);if err!=nil{return empty,err}
 receipt,err:=parseSourceHash(pin);if err!=nil{return empty,err}
 return sourceClosure(SourceCheckpoint{closed.Closing.ChainID,genesis,root,closed.Closing.StateHeight},k,j,receipt)
}
