package replay

import (
 "bytes"
 "errors"
 money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

// CompactRootProofKey returns a copy of the exact committed head key.
func CompactRootProofKey()[]byte{return bytes.Clone(compactRootKey)}

// VerifyCompactRootMembership authenticates the head against a separately
// authenticated AppHash and independently selected mounted store, root
// and count. It does not prove availability of all children, provenance
// of the roster, signed headers or a production registration.
func VerifyCompactRootMembership(appHash []byte,store string,expected Hash,count uint64,row money.MonetaryStateValue)error{
 if err:=money.VerifyReviewMembership(appHash,store,compactRootKey,row);err!=nil{return err}
 _,n,root,err:=decodeCompactHead(row.Value)
 if err!=nil||n!=count||root!=expected{return errors.New("committed compact head mismatch")}
 return nil
}
