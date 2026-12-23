package monetary

import (
    "crypto/ed25519"
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "regexp"
)

const liquidityObservationDomain = "inpinity.liquidity.observation.review.v1\x00"
const liquidityRosterDomain = "inpinity.liquidity.roster.review.v1\x00"

var liquidityID = regexp.MustCompile("^[A-Za-z0-9._:/-]{1,128}$")
var liquidityHash = regexp.MustCompile("^[0-9a-f]{64}$")
var liquidityAmount = regexp.MustCompile("^(0|[1-9][0-9]{0,77})$")

// ReviewContext must be independently selected by the caller, not copied
// from a received envelope. Snapshot and evidence are opaque commitments,
// not a membership proof or a demonstration of price accuracy.
type LiquidityObservationContext struct {
    ChainID, GenesisHash, PolicyHash, PoolID, BaseDenom, QuoteDenom string
    SnapshotHash, RosterHash string
    EndOrdinal uint64
}

type LiquidityObservation struct {
    Context LiquidityObservationContext
    EvidenceHash string
    QuoteReserve, TradeNotional string // canonical base-unit integers
    DeviationBPS, DepegBPS, VolatilityBPS uint32
    ActivityOK, OwnershipOK bool
}

type LiquidityObservationSignature struct {
    PublicKey string
    Signature string
}

type LiquidityObservationRoster struct {
    Keys []string
    Threshold int
}

func liquidityBytes(domain string, v any) ([]byte,error) {
    raw,err:=json.Marshal(v)
    if err!=nil {return nil,err}
    return append([]byte(domain),raw...),nil
}

// LiquidityRosterPin enforces a small, sorted, unique Ed25519 roster.
// A 2/3-style minimum quorum is an illustrative review policy, not BFT.
func LiquidityRosterPin(r LiquidityObservationRoster) (string,error) {
    if len(r.Keys)<3 || len(r.Keys)>8 || r.Threshold< (2*len(r.Keys)+2)/3 || r.Threshold>len(r.Keys) {
        return "",fmt.Errorf("invalid observation roster")
    }
    for i,k:=range r.Keys {
        if !liquidityHash.MatchString(k) || (i>0 && r.Keys[i-1]>=k) {
            return "",fmt.Errorf("noncanonical or duplicate key")
        }
    }
    raw,err:=liquidityBytes(liquidityRosterDomain,r)
    if err!=nil {return "",err}
    sum:=sha256.Sum256(raw)
    return hex.EncodeToString(sum[:]),nil
}

func liquidityObservationBytes(o LiquidityObservation) ([]byte,error) {
    c:=o.Context
    if !liquidityID.MatchString(c.ChainID)||!liquidityID.MatchString(c.PoolID)||
       !liquidityID.MatchString(c.BaseDenom)||!liquidityID.MatchString(c.QuoteDenom)||
       c.BaseDenom==c.QuoteDenom||c.EndOrdinal==0||c.EndOrdinal%100!=0||
       !liquidityHash.MatchString(c.GenesisHash)||!liquidityHash.MatchString(c.PolicyHash)||
       !liquidityHash.MatchString(c.SnapshotHash)||!liquidityHash.MatchString(c.RosterHash)||!liquidityHash.MatchString(o.EvidenceHash)||
       !liquidityAmount.MatchString(o.QuoteReserve)||!liquidityAmount.MatchString(o.TradeNotional)||
       o.TradeNotional=="0"||o.DeviationBPS>1000000||o.DepegBPS>10000||o.VolatilityBPS>1000000 {
        return nil,fmt.Errorf("invalid observation body")
    }
    // Decimal syntax alone permits values larger than uint256.
    // Validate before signature admission and before risk arithmetic.
    for _,value:=range []string{o.QuoteReserve,o.TradeNotional}{
        if _,err:=budgetInt(value);err!=nil{return nil,err}
    }
    return liquidityBytes(liquidityObservationDomain,o)
}

// VerifyLiquidityObservation authenticates a bounded signed statement
// relative to an external roster pin and expected context. The caller must
// independently authenticate the snapshot/market inputs and persist the
// ordinal cursor. This function neither admits an observation to consensus
// nor authorizes spending. Re-verification alone is not replay prevention.
func VerifyLiquidityObservation(o LiquidityObservation, signatures []LiquidityObservationSignature,
    roster LiquidityObservationRoster, expectedPin string, expected LiquidityObservationContext) error {
    pin,err:=LiquidityRosterPin(roster)
    if err!=nil {return err}
    if !liquidityHash.MatchString(expectedPin)||pin!=expectedPin||o.Context.RosterHash!=pin||o.Context!=expected {
        return fmt.Errorf("observation trust or context mismatch")
    }
    raw,err:=liquidityObservationBytes(o)
    if err!=nil {return err}
    if len(signatures)<roster.Threshold||len(signatures)>len(roster.Keys) {
        return fmt.Errorf("insufficient or excessive signatures")
    }
    allowed:=map[string]bool{}
    for _,k:=range roster.Keys {allowed[k]=true}
    for _,s:=range signatures {
        if !allowed[s.PublicKey] {return fmt.Errorf("unknown or duplicate signer")}
        delete(allowed,s.PublicKey)
        key,_:=hex.DecodeString(s.PublicKey)
        sig,err:=hex.DecodeString(s.Signature)
        if err!=nil||len(sig)!=ed25519.SignatureSize||hex.EncodeToString(sig)!=s.Signature||
           !ed25519.Verify(ed25519.PublicKey(key),raw,sig) {
            return fmt.Errorf("invalid observation signature")
        }
    }
    return nil
}
