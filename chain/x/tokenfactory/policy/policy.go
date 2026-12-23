// Package policy is an isolated tokenfactory transition model, NOT an SDK keeper.
// Inputs are synthetic trusted snapshots; plans neither authorize nor execute transactions.
package policy

import (
	"fmt"
	"math/big"
	"regexp"
)

const Version = "inpinity.tokenfactory-policy.draft1"

var (
	accountPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)
	namePattern = regexp.MustCompile(`^[a-z][a-z0-9]{2,31}$`)
	amountPattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,77})$`)
)

// Record holds immutable strings, avoiding mutable big.Int aliasing.
// BankSupply is deliberately not stored here; bank remains its future owner.
type Record struct {
	Denom string
	Creator string
	Subdenom string
	Decimals uint8
	Cap string
	GrossMinted string
	Burned string
	MintClosed bool
}

// CreatorView is a hypothetical upstream registration snapshot, not claim proof.
type CreatorView struct {
	ClaimOwner string
	ActiveDenom string
	DenomExists bool
}

// Plan describes a hypothetical atomic bank operation and resulting metadata.
// Applying or replaying a plan is NOT supported by this package.
type Plan struct {
	Action string
	Account string
	Amount string
	ExpectedSupplyBefore string
	ExpectedSupplyAfter string
	Next Record
}

func amount(s string) (*big.Int, error) {
	if !amountPattern.MatchString(s) {
		return nil, fmt.Errorf("noncanonical amount")
	}
	n, ok := new(big.Int).SetString(s, 10)
	if !ok || n.BitLen() > 256 {
		return nil, fmt.Errorf("amount exceeds candidate bound")
	}
	return n, nil
}

// Denom is a draft namespace with synthetic 20-byte hex account identifiers,
// not the eventual SDK Bech32 address encoding.
func Denom(creator, name string) (string, error) {
	if !accountPattern.MatchString(creator) || !namePattern.MatchString(name) {
		return "", fmt.Errorf("invalid creator or subdenom")
	}
	switch name {
	case "inpi", "uinpi", "ainpi", "usdc", "btc", "eth":
		return "", fmt.Errorf("reserved subdenom")
	}
	return "factory/" + creator + "/" + name, nil
}

func Create(caller, name, cap string, decimals uint8, view CreatorView) (Record, error) {
	if caller != view.ClaimOwner || view.ActiveDenom != "" || view.DenomExists {
		return Record{}, fmt.Errorf("creator fixture not eligible")
	}
	denom, err := Denom(caller, name)
	if err != nil {
		return Record{}, err
	}
	n, err := amount(cap)
	if err != nil || n.Sign() == 0 || decimals > 18 {
		return Record{}, fmt.Errorf("invalid cap or precision")
	}
	return Record{Denom: denom, Creator: caller, Subdenom: name,
		Decimals: decimals, Cap: cap, GrossMinted: "0", Burned: "0"}, nil
}

// checked verifies record invariants against a supplied bank-supply snapshot.
func checked(r Record, bankSupply string) (cap, gross, burned, supply *big.Int, err error) {
	d, e := Denom(r.Creator, r.Subdenom)
	if e != nil || d != r.Denom || r.Decimals > 18 {
		err = fmt.Errorf("invalid record namespace")
		return
	}
	fields := []string{r.Cap, r.GrossMinted, r.Burned, bankSupply}
	nums := make([]*big.Int, len(fields))
	for i, field := range fields {
		nums[i], err = amount(field)
		if err != nil {
			return
		}
	}
	cap, gross, burned, supply = nums[0], nums[1], nums[2], nums[3]
	if cap.Sign() == 0 || gross.Cmp(cap) > 0 || burned.Cmp(gross) > 0 ||
		new(big.Int).Sub(gross, burned).Cmp(supply) != 0 {
		err = fmt.Errorf("cap or bank supply invariant")
	}
	return
}

// Mint is an admin-only draft plan; issuance initially goes to that admin.
// The future SDK bank keeper, not this function, must actually mint/send.
func Mint(r Record, caller, units, bankSupply string) (Plan, error) {
	cap, gross, _, supply, err := checked(r, bankSupply)
	if err != nil {
		return Plan{}, err
	}
	if caller != r.Creator || r.MintClosed {
		return Plan{}, fmt.Errorf("mint not permitted")
	}
	n, err := amount(units)
	if err != nil || n.Sign() == 0 {
		return Plan{}, fmt.Errorf("invalid mint amount")
	}
	nextGross := new(big.Int).Add(gross, n)
	if nextGross.Cmp(cap) > 0 {
		return Plan{}, fmt.Errorf("gross cap exceeded")
	}
	r.GrossMinted = nextGross.String()
	return Plan{Action: "mint", Account: caller, Amount: units,
		ExpectedSupplyBefore: bankSupply,
		ExpectedSupplyAfter: new(big.Int).Add(supply, n).String(), Next: r}, nil
}

// Burn models a holder burning their OWN spendable balance. No admin clawback.
// Caller and balance are synthetic fixtures, not a signature or actual bank read.
func Burn(r Record, caller, units, bankSupply, ownSpendable string) (Plan, error) {
	_, _, burned, supply, err := checked(r, bankSupply)
	if err != nil {
		return Plan{}, err
	}
	if !accountPattern.MatchString(caller) {
		return Plan{}, fmt.Errorf("invalid holder")
	}
	n, err := amount(units)
	if err != nil || n.Sign() == 0 {
		return Plan{}, fmt.Errorf("invalid burn amount")
	}
	balance, err := amount(ownSpendable)
	if err != nil || balance.Cmp(supply) > 0 || n.Cmp(balance) > 0 {
		return Plan{}, fmt.Errorf("insufficient or invalid spendable balance")
	}
	r.Burned = new(big.Int).Add(burned, n).String()
	return Plan{Action: "burn", Account: caller, Amount: units,
		ExpectedSupplyBefore: bankSupply,
		ExpectedSupplyAfter: new(big.Int).Sub(supply, n).String(), Next: r}, nil
}

// CloseMint irreversibly disables further issuance in this draft.
// No reopen, admin transfer, cap increase, or denom reuse transition exists.
func CloseMint(r Record, caller, bankSupply string) (Record, error) {
	if _, _, _, _, err := checked(r, bankSupply); err != nil {
		return Record{}, err
	}
	if caller != r.Creator || r.MintClosed {
		return Record{}, fmt.Errorf("close not permitted")
	}
	r.MintClosed = true
	return r, nil
}

// ValidateRecord reuses the charter and supply invariants for an SDK adapter.
// BankSupply must come from the authoritative bank, not a user request.
func ValidateRecord(r Record, bankSupply string) error {
 _,_,_,_,err:=checked(r,bankSupply)
 return err
}
