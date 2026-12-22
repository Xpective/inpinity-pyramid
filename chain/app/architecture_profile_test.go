package app

import (
 "testing"
 "github.com/stretchr/testify/require"
)

func TestCompiledArchitectureProfile(t *testing.T){
 a,_:=newPyramidGenesisTestApp(t)
 p,err:=a.InspectArchitecture()
 require.NoError(t,err)
 require.Equal(t,"inpi",p.Prefix)
 require.Equal(t,uint32(118),p.CoinType)
 for _,name:=range []string{"auth","bank","staking","mint","distribution","gov","upgrade","pyramid","chain","ibc","transfer","interchainaccounts"}{
  require.Contains(t,p.Modules,name)
  require.Contains(t,p.Genesis,name)
 }
 for _,name:=range []string{"ai","citizen","creator","tokenfactory","recovery","guardian","evolution","poc","subbatch","evm"}{
  require.NotContains(t,p.Modules,name)
 }
 require.Equal(t,uint64(1),p.Versions["pyramid"])
 require.Equal(t,uint64(1),p.Versions["chain"])
 require.Contains(t,p.StoreProbes,"chain")
 require.Contains(t,p.AccountPermissions["mint"],"minter")
 require.ElementsMatch(t,[]string{"minter","burner"},p.AccountPermissions["transfer"])
 require.NotContains(t,p.AccountPermissions,"creator")
 require.NotContains(t,p.Modules,"inpinity_monetary")
 require.NotContains(t,p.AccountPermissions,"inpinity_monetary")
 t.Logf("Compiled modules: %v; stores probed: %v",p.Modules,p.StoreProbes)
}
