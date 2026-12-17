package pyramid

import (
	"testing"

	"cosmossdk.io/core/appmodule"
)

func TestAppModuleDoesNotRegisterEmptyBlockHooks(t *testing.T) {
	var module any = AppModule{}

	if _, ok := module.(appmodule.HasBeginBlocker); ok {
		t.Fatal("Pyramid AppModule must not implement HasBeginBlocker while it has no begin-block work")
	}
	if _, ok := module.(appmodule.HasEndBlocker); ok {
		t.Fatal("Pyramid AppModule must not implement HasEndBlocker while it has no end-block work")
	}
}
