package app

import (
	"testing"
	"github.com/stretchr/testify/require"
	money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

func TestNativeCandidatePermissionPreflight(t *testing.T) {
	makePlan := func() (map[string][]string, map[string]bool) {
		p := money.PermissionPlan()
		p["mint"] = nil
		p["transfer"] = []string{"minter", "burner"}
		b := map[string]bool{"mint":true}
		for name := range money.PermissionPlan() { b[name] = true }
		return p,b
	}
	p,b := makePlan()
	require.NoError(t,validateNativeCandidatePermissions(p,b))
	for _, mutate := range []func(map[string][]string,map[string]bool){
		func(p map[string][]string,b map[string]bool){ delete(p,"mint") },
		func(p map[string][]string,b map[string]bool){ p["mint"]=[]string{"minter"} },
		func(p map[string][]string,b map[string]bool){ delete(p,money.ModuleName+"_rarity") },
		func(p map[string][]string,b map[string]bool){ b[money.ModuleName+"_rarity"]=false },
		func(p map[string][]string,b map[string]bool){ p[money.ModuleName+"_rarity"]=[]string{"burner"} },
		func(p map[string][]string,b map[string]bool){ p[money.ModuleName]=[]string{"minter","burner","minter"} },
		func(p map[string][]string,b map[string]bool){ p["unexpected"]=[]string{"minter"} },
		func(p map[string][]string,b map[string]bool){ p["unexpected"]=[]string{"burner"} },
		func(p map[string][]string,b map[string]bool){ p["transfer"]=[]string{"minter"} },
	} {
		p,b:=makePlan(); mutate(p,b)
		require.Error(t,validateNativeCandidatePermissions(p,b))
	}
	require.Equal(t,[]string{"minter","burner"},p["transfer"],"validation must not mutate input")
}

func TestNativeCandidateRegistrationRejectsOrdinaryProfile(t *testing.T) {
	a,_:=newPyramidGenesisTestApp(t)
	require.Error(t,a.registerNativeMonetaryCandidate(nil,"inpinity-native-0123456789ab"))
	require.NotContains(t,a.ModuleManager.Modules,money.ModuleName)
	require.False(t,nativeCandidateNetwork.MatchString("inpinity-pyramid-1"))
	require.True(t,nativeCandidateNetwork.MatchString("inpinity-native-0123456789ab"))
}
