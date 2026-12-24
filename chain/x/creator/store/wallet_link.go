package store

import (
 "crypto/ed25519"
 "encoding/hex"
 "encoding/json"
 "fmt"

 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 access "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
)

const WalletLinkDomain="inpinity.creator.wallet-link.fixture.v1"

// WalletLinkChallenge is a scoped, expiring, detached proof of two keys.
// Target Solana genesis and public key use canonical 32-byte hex here,
// not display base58. Network identity must be independently pinned.
// Only association is proposed, not account equivalence or authority.
type WalletLinkChallenge struct {
 Domain string
 Origin access.LaunchOrigin
 TargetFamily,TargetGenesis,TargetAccount,Nonce string
 IssuedHeight,ExpiresHeight uint64
}

func (c WalletLinkChallenge) SignBytes()([]byte,error){
 if _,e:=access.LaunchOriginPin(c.Origin);e!=nil{return nil,e}
 if c.Domain!=WalletLinkDomain||c.TargetFamily!="solana"||
  !validLaunchEvidenceDigest(c.TargetGenesis)||!validLaunchEvidenceDigest(c.TargetAccount)||
  !validLaunchEvidenceDigest(c.Nonce)||c.IssuedHeight<c.Origin.Height||
  c.ExpiresHeight<c.IssuedHeight||c.ExpiresHeight-c.IssuedHeight>1000{
  return nil,fmt.Errorf("invalid wallet link challenge")
 }
 return json.Marshal(c)
}

// ReviewSolanaWalletLink verifies native SDK secp256k1 and Solana
// Ed25519 signatures over identical exact challenge bytes. Expected must
// be reconstructed from authenticated origin and host-issued challenge,
// not the candidate. A repeat read is not nonce consumption. No link is
// stored, no EVM signature scheme is accepted, and no wallet rights,
// funding, Citizen, mint or deployment permissions are granted.
func ReviewSolanaWalletLink(expected,candidate WalletLinkChallenge,height uint64,nativeKey,nativeSignature,externalSignature []byte)error{
 if expected!=candidate||height<candidate.IssuedHeight||height>candidate.ExpiresHeight{
  return fmt.Errorf("wallet link mismatch or expired")
 }
 raw,e:=candidate.SignBytes();if e!=nil{return e}
 if len(nativeKey)!=33||(nativeKey[0]!=2&&nativeKey[0]!=3)||len(nativeSignature)!=64||len(externalSignature)!=ed25519.SignatureSize{
  return fmt.Errorf("invalid wallet signature encoding")
 }
 native:=&secp256k1.PubKey{Key:nativeKey}
 if hex.EncodeToString(native.Address())!=candidate.Origin.Owner||!native.VerifySignature(raw,nativeSignature){
  return fmt.Errorf("native owner signature mismatch")
 }
 target,e:=hex.DecodeString(candidate.TargetAccount);if e!=nil||len(target)!=ed25519.PublicKeySize{
  return fmt.Errorf("invalid external public key")
 }
 if !ed25519.Verify(ed25519.PublicKey(target),raw,externalSignature){return fmt.Errorf("external wallet signature mismatch")}
 return nil
}
