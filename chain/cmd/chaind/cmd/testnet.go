package cmd

import (
	"errors"

	"github.com/spf13/cobra"
)

var errInPlaceTestnetDisabled = errors.New("in-place-testnet is disabled: use a separate disposable test network, never rewrite an existing chain")

// Keep the old command name as a refusal only. The former SDK creator
// rewrote consensus/application stores and minted test funding outside the
// native monetary ledger. Neither a flag nor a chain ID can re-enable it.
// Reject before inherited config/startup hooks or opening an application DB.
func NewInPlaceTestnetCmd() *cobra.Command {
	deny := func(*cobra.Command, []string) error { return errInPlaceTestnetDisabled }
	return &cobra.Command{
		Use:               "in-place-testnet",
		Short:             "Disabled: existing-chain testnet rewrite is not supported",
		Args:              cobra.ArbitraryArgs,
		PersistentPreRunE: deny,
		RunE:              deny,
	}
}
