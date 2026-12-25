package monetary

import "fmt"

// EVMBlockGas is a bounded block-budget observation, not a consensus meter.
// A transaction must fit its declared limit before execution; only actual
// consumed gas is recorded on accepted success or explicit revert.
type EVMBlockGas struct {
	Height      int64
	Limit, Used uint64
}

func (b EVMBlockGas) Admit(height int64, limit uint64) error {
	if height < 1 || b.Height != height || b.Limit < 2 || b.Limit%2 != 0 || b.Used > b.Limit || limit == 0 || limit > b.Limit-b.Used {
		return fmt.Errorf("EVM block gas budget")
	}
	return nil
}

func (b EVMBlockGas) Record(height int64, limit, used uint64) (EVMBlockGas, error) {
	if err := b.Admit(height, limit); err != nil {
		return EVMBlockGas{}, err
	}
	if used == 0 || used > limit {
		return EVMBlockGas{}, fmt.Errorf("EVM measured gas bound")
	}
	b.Used += used
	return b, nil
}

// AdmitCombined checks declared VM gas against both the existing
// block budget and the remaining SDK transaction gas. SDK storage
// operations still consume their own gas and final settlement rechecks
// the measured VM amount. Not a complete consensus resource meter.
func (b EVMBlockGas) AdmitCombined(height int64, limit, sdkRemaining uint64) error {
 if err:=b.Admit(height,limit);err!=nil{return err}
 if limit>sdkRemaining{return fmt.Errorf("EVM SDK gas admission budget")}
 return nil
}
