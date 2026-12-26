package app

import (
	"encoding/hex"
	"fmt"

	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

// NativeFlowBurnProofs supplies membership proofs at the externally
// authenticated ending root, in gateway order. No peer chooses a store.
type NativeFlowBurnProofs struct {
	Ledger money.MonetaryStateProof
	Passports []money.MonetaryStateValue
}

func verifyFlowBurns(segment monetary.NativeFlowSegment, before, after money.BlockSettlement,
	proofs NativeFlowBurnProofs) error {
	id := segment.End
	root, err := hex.DecodeString(id.AppHash)
	if err != nil || len(root) != 32 || len(segment.Burns) == 0 || len(segment.Burns) > 64 ||
		len(segment.Burns) != len(proofs.Passports) || after.Height != id.StateHeight {
		return fmt.Errorf("bank flow burn proof scope")
	}
	cfg := money.Config{ChainID: id.ChainID, Denom: "uinpi", Root: money.GenesisRoot, StartHeight: 2}
	cursor := before.ExternalBurned
	for i, burn := range segment.Burns {
		p, err := money.VerifyBurnPassportMembership(root, money.ModuleName, cfg, id.StateHeight,
			1, proofs.Ledger, burn.OperationID, proofs.Passports[i])
		if err != nil {
			return fmt.Errorf("bank flow passport %d: %w", i, err)
		}
		if err := money.VerifyGatewayBurnSource(cfg, p, burn.Module, burn.Sequence); err != nil {
			return err
		}
		if p.Height != id.StateHeight || p.Ordinal != after.Ordinal || !p.Gross.Equal(after.Gross) ||
			p.Amount.String() != burn.Units || !p.ExternalBefore.Equal(cursor) ||
			(i > 0 && burn.Sequence != segment.Burns[i-1].Sequence+1) {
			return fmt.Errorf("bank flow burn interval")
		}
		cursor = p.ExternalAfter
		if i == len(segment.Burns)-1 && !p.SupplyAfter.Equal(after.ActualSupply) {
			return fmt.Errorf("bank flow terminal burn supply")
		}
	}
	if !cursor.Equal(after.ExternalBurned) {
		return fmt.Errorf("incomplete bank flow burns")
	}
	return nil
}

// ArchiveNativeFlowWithBurns requires all external burns to originate
// from the scoped gateway. Other burn paths remain unsupported.
func ArchiveNativeFlowWithBurns(dir string, segment monetary.NativeFlowSegment, before, after money.BlockSettlement,
	old, current map[string]string, proofs NativeFlowBurnProofs) (monetary.NativeFlowAnchor, error) {
	if err := verifyFlowBurns(segment, before, after, proofs); err != nil {
		return monetary.NativeFlowAnchor{}, err
	}
	return archiveCheckedFlow(dir, segment, before, after, old, current)
}
