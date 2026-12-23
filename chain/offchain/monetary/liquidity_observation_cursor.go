package monetary

import "fmt"

// AdvanceLiquidityObservation is a pure admission candidate. The owner must
// atomically persist the returned context with any risk-controller update.
// A nil cursor is only valid for a freshly initialized, trusted route.
// Gaps fail closed; an authorized resynchronization is not implemented.
func AdvanceLiquidityObservation(previous *LiquidityObservationContext,
    o LiquidityObservation, signatures []LiquidityObservationSignature,
    roster LiquidityObservationRoster, pin string,
    expected LiquidityObservationContext) (LiquidityObservationContext,error) {
    var empty LiquidityObservationContext
    if previous==nil {
        if expected.EndOrdinal!=100 {return empty,fmt.Errorf("initial window mismatch")}
    } else {
        stable:=*previous
        stable.EndOrdinal=expected.EndOrdinal
        stable.SnapshotHash=expected.SnapshotHash
        if stable!=expected || expected.EndOrdinal<=previous.EndOrdinal ||
            expected.EndOrdinal-previous.EndOrdinal!=100 {
            return empty,fmt.Errorf("observation gap, replay or identity change")
        }
    }
    if err:=VerifyLiquidityObservation(o,signatures,roster,pin,expected);err!=nil {
        return empty,err
    }
    return expected,nil
}
