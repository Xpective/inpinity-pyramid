package policy

import "fmt"

// LaunchAccessView is a candidate review of independently authenticated
// wallet-level launch history and CURRENT qualification, not user inputs.
// A first self-funded launch does not require Citizen qualification.
// Additional launches require qualified Citizen status. A draft is not
// a launch. Retired projects remain counted until an approved policy
// defines an alternative. No numerical Citizen ceiling is set here.
// This is not bank, mint, claim, subsidy or credit authorization.
type LaunchAccessView struct{
 PriorLaunches uint64
 CitizenQualified, OwnFundingVerified, ProjectApproved bool
}

func ReviewLaunchAccess(v LaunchAccessView)error{
 if !v.ProjectApproved||!v.OwnFundingVerified{return fmt.Errorf("project approval or funding missing")}
 if v.PriorLaunches>0&&!v.CitizenQualified{return fmt.Errorf("additional launch requires qualified citizen")}
 if v.PriorLaunches==^uint64(0){return fmt.Errorf("launch count exhausted")}
 return nil
}
