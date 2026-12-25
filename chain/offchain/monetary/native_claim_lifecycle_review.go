package monetary

import (
	"fmt"
	"math/big"
	"strings"
)

// ApplyClaimFunding reviews one new claim backed by an exact transfer from
// its owner to its custody account. It is an in-memory diagnostic, not a
// keeper, claim authorizer, historical ID registry or consensus write path.
// The caller must independently authenticate the claim and observations.
func (x *NativeCustodyReviewIndex) ApplyClaimFunding(supply string, claim NativeCustodyClaim, observed map[string]string) error {
	if x == nil || x.claims == nil || x.owed == nil || len(x.claims) >= 100000 {
		return fmt.Errorf("claim funding scope")
	}
	if _, exists := x.claims[claim.ID]; exists {
		return fmt.Errorf("claim already open")
	}
	n, err := nativeCustodyClaimAmount(claim)
	if err != nil {
		return err
	}
	owed := new(big.Int).Set(n)
	if prior := x.owed[claim.Custody]; prior != nil {
		owed.Add(owed, prior)
	}
	if owed.BitLen() > 256 {
		return fmt.Errorf("claim obligation bound")
	}
	move := EVMNativeTransfer{From: claim.Owner, To: claim.Custody, Amount: claim.Units}
	if err := x.applyClaimTransfer(supply, claim.Custody, owed, move, observed); err != nil {
		return err
	}
	x.claims[claim.ID] = claim
	return nil
}

// ApplyClaimSettlement reviews an exact partial or full return to the
// existing owner. The prior claim must match in every field. Decreasing
// the obligation and paying it are one diagnostic operation. Fees and
// other movements remain separately reviewed; this method cannot authorize
// a withdrawal or establish historical uniqueness of a closed claim ID.
func (x *NativeCustodyReviewIndex) ApplyClaimSettlement(supply string, prior NativeCustodyClaim, units string, observed map[string]string) error {
	if x == nil || x.claims == nil || x.owed == nil {
		return fmt.Errorf("claim settlement scope")
	}
	current, exists := x.claims[prior.ID]
	if !exists || current != prior {
		return fmt.Errorf("stale or different claim")
	}
	total, err := nativeCustodyClaimAmount(current)
	if err != nil {
		return err
	}
	n, err := evmNativeInt(units)
	if err != nil || n.Sign() == 0 || n.Cmp(total) > 0 {
		return fmt.Errorf("invalid claim settlement amount")
	}
	held := x.owed[current.Custody]
	if held == nil || held.Cmp(total) < 0 {
		return fmt.Errorf("claim obligation mismatch")
	}
	owed := new(big.Int).Sub(held, n)
	move := EVMNativeTransfer{From: current.Custody, To: current.Owner, Amount: units}
	if err := x.applyClaimTransfer(supply, current.Custody, owed, move, observed); err != nil {
		return err
	}
	total.Sub(total, n)
	if total.Sign() == 0 {
		delete(x.claims, current.ID)
	} else {
		current.Units = total.String()
		x.claims[current.ID] = current
	}
	return nil
}

// Temporarily install the staged obligation so ApplyTransfers enforces the
// correct shared coverage. It publishes balances only on success. Restore
// the exact old obligation on failure; callers publish the claim last.
// Like the existing index, this is strictly single-threaded.
func (x *NativeCustodyReviewIndex) applyClaimTransfer(supply, custody string, owed *big.Int, move EVMNativeTransfer, observed map[string]string) error {
	old, had := x.owed[custody]
	x.owed[custody] = owed
	if err := x.ApplyTransfers(supply, []EVMNativeTransfer{move}, observed); err != nil {
		if had {
			x.owed[custody] = old
		} else {
			delete(x.owed, custody)
		}
		return err
	}
	if owed.Sign() == 0 {
		delete(x.owed, custody)
	}
	return nil
}

// ApplyRarityReservation and ApplyRarityExpiry review an exact full
// Rarity entitlement change against coins already held in the existing
// custody account. No bank transfer, supply change, payout or new coin
// is implied. Keeper authorization and historical slot uniqueness must
// be verified separately; these functions only check observed economics.
func (x *NativeCustodyReviewIndex) ApplyRarityReservation(supply string, claim NativeCustodyClaim, observed map[string]string) error {
 return x.applyRarityEntitlement(supply,claim,observed,false)
}

func (x *NativeCustodyReviewIndex) ApplyRarityExpiry(supply string, claim NativeCustodyClaim, observed map[string]string) error {
 return x.applyRarityEntitlement(supply,claim,observed,true)
}

func (x *NativeCustodyReviewIndex) applyRarityEntitlement(supply string, claim NativeCustodyClaim, observed map[string]string, expire bool) error {
 if x==nil||x.claims==nil||x.owed==nil||supply!=x.supply||claim.Module!="rarity"||!strings.HasPrefix(claim.ID,"rarity/")||len(claim.ID)==len("rarity/")||len(observed)!=1 {
  return fmt.Errorf("Rarity entitlement scope")
 }
 n,err:=nativeCustodyClaimAmount(claim);if err!=nil{return err}
 current,exists:=x.claims[claim.ID]
 if expire {
  if !exists||current!=claim{return fmt.Errorf("stale Rarity entitlement")}
 }else if exists||len(x.claims)>=100000{return fmt.Errorf("duplicate Rarity entitlement")}
 balance:=new(big.Int)
 if old:=x.balances[claim.Custody];old!=nil{balance.Set(old)}
 actual,err:=evmNativeInt(observed[claim.Custody]);if err!=nil||actual.Cmp(balance)!=0{return fmt.Errorf("Rarity custody observation mismatch")}
 owed:=new(big.Int)
 if old:=x.owed[claim.Custody];old!=nil{owed.Set(old)}
 if expire{owed.Sub(owed,n)}else{owed.Add(owed,n)}
 if owed.Sign()<0||owed.Cmp(balance)>0{return fmt.Errorf("Rarity entitlement coverage")}
 if owed.Sign()==0{delete(x.owed,claim.Custody)}else{x.owed[claim.Custody]=owed}
 if expire{delete(x.claims,claim.ID)}else{x.claims[claim.ID]=claim}
 return nil
}
