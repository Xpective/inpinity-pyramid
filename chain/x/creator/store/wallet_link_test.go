package store

import (
 "crypto/ed25519"
 "crypto/rand"
 "encoding/hex"
 "strings"
 "testing"

 "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
 "github.com/stretchr/testify/require"
 access "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
)

func TestSolanaWalletLinkChallengeScope(t *testing.T){
 native:=secp256k1.GenPrivKey()
 public,private,e:=ed25519.GenerateKey(rand.Reader);require.NoError(t,e)
 o:=access.LaunchOrigin{Kind:access.OriginPublic,ChainID:"fixture-1",GenesisHash:strings.Repeat("a",64),Owner:hex.EncodeToString(native.PubKey().Address()),Project:"atlas",At:10,Height:2}
 c:=WalletLinkChallenge{Domain:WalletLinkDomain,Origin:o,TargetFamily:"solana",TargetGenesis:strings.Repeat("b",64),TargetAccount:hex.EncodeToString(public),Nonce:strings.Repeat("c",64),IssuedHeight:3,ExpiresHeight:10}
 raw,e:=c.SignBytes();require.NoError(t,e)
 sig,e:=native.Sign(raw);require.NoError(t,e)
 ext:=ed25519.Sign(private,raw)
 for _,height:=range []uint64{3,5,10}{require.NoError(t,ReviewSolanaWalletLink(c,c,height,native.PubKey().Bytes(),sig,ext))}
 for _,height:=range []uint64{2,11}{require.Error(t,ReviewSolanaWalletLink(c,c,height,native.PubKey().Bytes(),sig,ext))}
 for _,edit:=range []func(*WalletLinkChallenge){
  func(x *WalletLinkChallenge){x.Origin.Project="nova"},
  func(x *WalletLinkChallenge){x.Origin.GenesisHash=strings.Repeat("d",64)},
  func(x *WalletLinkChallenge){x.TargetGenesis=strings.Repeat("e",64)},
  func(x *WalletLinkChallenge){x.TargetAccount=strings.Repeat("f",64)},
  func(x *WalletLinkChallenge){x.Nonce=strings.Repeat("1",64)},
  func(x *WalletLinkChallenge){x.TargetFamily="evm"},
  func(x *WalletLinkChallenge){x.ExpiresHeight++},
 }{
  bad:=c;edit(&bad)
  require.Error(t,ReviewSolanaWalletLink(c,bad,5,native.PubKey().Bytes(),sig,ext))
  require.Error(t,ReviewSolanaWalletLink(bad,bad,5,native.PubKey().Bytes(),sig,ext))
 }
 wrong:=secp256k1.GenPrivKey()
 require.Error(t,ReviewSolanaWalletLink(c,c,5,wrong.PubKey().Bytes(),sig,ext))
 _,other,e:=ed25519.GenerateKey(rand.Reader);require.NoError(t,e)
 require.Error(t,ReviewSolanaWalletLink(c,c,5,native.PubKey().Bytes(),sig,ed25519.Sign(other,raw)))
 bad:=c;bad.ExpiresHeight=1004
 _,e=bad.SignBytes();require.Error(t,e)
 // Detached proof is deliberately repeatable, not persistent nonce use.
 require.NoError(t,ReviewSolanaWalletLink(c,c,5,native.PubKey().Bytes(),sig,ext))
}
