package cmd

import (
	"errors"
	"io"
	"testing"

	"github.com/spf13/cobra"
)

func TestInPlaceTestnetDisabled(t *testing.T) {
	root := NewRootCmd()
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	root.SilenceUsage = true
	root.PersistentPreRunE = func(*cobra.Command, []string) error {
		t.Fatal("disabled command reached the inherited initialization hook")
		return nil
	}
	root.SetArgs([]string{"in-place-testnet", "disposable-test"})
	if err := root.Execute(); !errors.Is(err, errInPlaceTestnetDisabled) {
		t.Fatalf("expected explicit refusal, got %v", err)
	}

	// Direct use cannot bypass the command hook. The old funding flag
	// is not exposed and there is no SDK creator attached to this command.
	cmd := NewInPlaceTestnetCmd()
	if cmd.Flags().Lookup("accounts-to-fund") != nil {
		t.Fatal("legacy funding flag present")
	}
	if err := cmd.RunE(cmd, []string{"any-network"}); !errors.Is(err, errInPlaceTestnetDisabled) {
		t.Fatalf("direct invocation did not refuse: %v", err)
	}
}
