package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	abci "github.com/cometbft/cometbft/abci/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	"github.com/stretchr/testify/require"
	"github.com/xpective/inpinity-pyramid/chain/offchain/monetary"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/escrow"
	"github.com/xpective/inpinity-pyramid/chain/x/citizen/lock"
	money "github.com/xpective/inpinity-pyramid/chain/x/monetary/keeper"
)

// Keep the local commit anchors and account names separately. Query all
// values and their proofs afresh, including after the database restore.
type principalWindowFixture struct {
	anchors []money.PrincipalAnchor
	accounts [][]string
}

func (w *principalWindowFixture) capture(point monetary.NativeCheckpointReview, pin string, unix int64) {
	w.anchors = append(w.anchors, money.PrincipalAnchor{Identity: point.BankIdentity, Unix: unix, Pin: pin})
	var names []string
	for address := range point.State.Bank.Balances {
		names = append(names, address)
	}
	w.accounts = append(w.accounts, names)
}

func (w principalWindowFixture) verify(t *testing.T, a *App, owner, other sdk.AccAddress) {
	t.Helper()
	require.Len(t, w.anchors, 8)
	profile, history, binding, _, _, err := escrow.UniqueProofKeys(owner)
	require.NoError(t, err)
	_, supply, _, err := money.NativeMonetaryProofKeys()
	require.NoError(t, err)
	frames := make([]money.PrincipalEvidence, len(w.anchors))
	for i, anchor := range w.anchors {
		height := anchor.Identity.StateHeight
		require.Equal(t, int64(25+i), height)
		read := func(store string, key []byte) money.MonetaryStateValue {
			t.Helper()
			r, e := a.Query(context.Background(), &abci.RequestQuery{Path: "/store/"+store+"/key", Height: height, Data: key, Prove: true})
			require.NoError(t, e)
			require.Zero(t, r.Code, r.Log)
			require.Equal(t, height, r.Height)
			return money.MonetaryStateValue{Key: r.Key, Value: r.Value, Proof: r.ProofOps}
		}
		bank := money.NativeBankEvidence{Identity: anchor.Identity, Supply: read(banktypes.StoreKey, supply), Accounts: map[string]money.MonetaryStateValue{}}
		for _, address := range w.accounts[i] {
			key, e := money.NativeCustodyBankKey(address)
			require.NoError(t, e)
			bank.Accounts[address] = read(banktypes.StoreKey, key)
		}
		frames[i] = money.PrincipalEvidence{Bank: bank, Profile: read(escrow.NativeFixtureStore, profile),
			History: read(escrow.NativeFixtureStore, history), Binding: read(escrow.NativeFixtureStore, binding)}
	}
	cycles, err := money.VerifyPrincipalCycleWindow(owner, w.anchors, frames)
	require.NoError(t, err)
	require.Len(t, cycles, 8)
	require.NotEmpty(t, cycles[0])
	for i := 1; i < 4; i++ {
		require.Equal(t, cycles[0], cycles[i])
	}
	require.Empty(t, cycles[4])
	require.Empty(t, cycles[5])
	require.NotEmpty(t, cycles[6])
	require.NotEqual(t, cycles[0], cycles[6])
	require.Equal(t, cycles[6], cycles[7])
	verifyPrincipalCycleSegments(t,owner,w.anchors,frames,cycles)
	require.Error(t, money.VerifyPrincipalWindow(other, w.anchors, frames))
	require.Error(t, money.VerifyPrincipalWindow(owner, w.anchors, frames[:7]))
	skipped := append([]money.PrincipalAnchor(nil), w.anchors...)
	skipped[4] = skipped[5]
	require.Error(t, money.VerifyPrincipalWindow(owner, skipped, frames))
	wrongTime := append([]money.PrincipalAnchor(nil), w.anchors...)
	wrongTime[4].Unix++
	require.ErrorContains(t, money.VerifyPrincipalWindow(owner, wrongTime, frames), "event time")
	bad := append([]money.PrincipalEvidence(nil), frames...)
	bad[4].History = frames[3].History
	partial, err := money.VerifyPrincipalCycleWindow(owner, w.anchors, bad)
	require.Error(t, err)
	require.Nil(t, partial)
	bad[4] = frames[4]
	bad[6].Binding.Value = other
	require.Error(t, money.VerifyPrincipalWindow(owner, w.anchors, bad))
	require.NoError(t, money.VerifyPrincipalWindow(owner, w.anchors, frames))
	t.Log("Citizen H25-H32 bank and escrow proofs: lock, rejected refund, release, relock verified")
}

// Start from a keeper-history-derived opening verified by the existing
// proof window, not a local segment re-anchor. New journal openings use
// their own IDs; the independently verified history identifies which
// keeper occurrence they represent. No production authorization.
func verifyPrincipalCycleSegments(t *testing.T, owner sdk.AccAddress, anchors []money.PrincipalAnchor, frames []money.PrincipalEvidence, keeperCycles []string) {
	t.Helper()
	who := hex.EncodeToString(owner)
	claim := monetary.NativeCustodyClaim{ID:"citizen/"+who,Module:"citizen",Owner:who,Custody:hex.EncodeToString(escrow.NativeVault(owner)),Units:lock.NativeDepositUnits}
	points := make([]monetary.NativeCheckpointReview,len(anchors))
	for i,a := range anchors {
		bank,err:=money.VerifyNativeCustodyBank(a.Identity,frames[i].Bank);require.NoError(t,err)
		digest:=sha256.Sum256(frames[i].History.Value)
		state:=monetary.NativePrecompileSnapshot{Bank:bank,ModuleStateHash:hex.EncodeToString(digest[:])}
		if keeperCycles[i]!="" {state.Claims=[]monetary.NativeCustodyClaim{claim}}
		points[i]=monetary.NativeCheckpointReview{BankIdentity:a.Identity,ClaimsIdentity:a.Identity,State:state}
		require.NoError(t,monetary.VerifyNativeCheckpoint(points[i],a.Identity,a.Pin))
	}
	dir:=t.TempDir();require.NoError(t,os.Chmod(dir,0700))
	seed:=map[string]string{claim.ID:keeperCycles[0]}
	active:=seed
	var segments []monetary.NativeSegmentAnchor
	for i:=1;i<len(points);i++ {
		before,after:=points[i-1],points[i]
		startPin,endPin:=anchors[i-1].Pin,anchors[i].Pin
		j:=monetary.NativeInvariantJournal{Initial:before}
		head:=startPin
		if keeperCycles[i-1]!=keeperCycles[i] {
			var kind,cycle string
			from,to:=claim.Owner,claim.Custody
			if keeperCycles[i-1]=="" {
				kind="fund"
				var err error
				cycle,err=monetary.NativeClaimCycleID(startPin,1,claim);require.NoError(t,err)
			} else {
				require.Empty(t,keeperCycles[i])
				kind="settle";cycle=active[claim.ID];from,to=to,from
			}
			observed:=map[string]string{}
			for _,addr:=range []string{from,to}{v:=after.State.Bank.Balances[addr];if v==""{v="0"};observed[addr]=v}
			entry:=monetary.NativeInvariantEntry{Sequence:1,Previous:startPin,Supply:after.State.Bank.Supply,Transfers:[]monetary.EVMNativeTransfer{{From:from,To:to,Amount:claim.Units}},Observed:observed,
				Claim:&monetary.NativeInvariantClaimChange{Kind:kind,Claim:claim,Units:claim.Units,Cycle:cycle}}
			var err error;head,err=monetary.NativeInvariantEntryPin(entry);require.NoError(t,err)
			j.Entries=[]monetary.NativeInvariantEntry{entry}
			if kind=="fund"{
				link,pin,err:=monetary.ReviewNativeClaimOpeningLink(before,after,startPin,endPin,entry,active,keeperCycles[i]);require.NoError(t,err)
				require.Equal(t,keeperCycles[i],link.KeeperCycle);require.Equal(t,cycle,link.JournalCycle)
				require.NoError(t,monetary.VerifyNativeClaimOpeningLink(before,after,startPin,endPin,entry,active,keeperCycles[i],pin,link))
				require.Error(t,monetary.VerifyNativeClaimOpeningLink(before,after,startPin,endPin,entry,active,keeperCycles[0],pin,link))
				altered:=link;altered.JournalCycle=keeperCycles[0]
				require.Error(t,monetary.VerifyNativeClaimOpeningLink(before,after,startPin,endPin,entry,active,keeperCycles[i],pin,altered))
				reg:=monetary.NativeEconomicRegistryReview{CheckpointPin:endPin,Links:map[string]monetary.NativeClaimOccurrenceLink{claim.ID:link}}
				keeperIDs,journalIDs:=map[string]string{claim.ID:keeperCycles[i]},map[string]string{claim.ID:cycle}
				regPin,err:=monetary.NativeEconomicRegistryPin(reg,after,endPin,keeperIDs,journalIDs);require.NoError(t,err)
				regPath:=filepath.Join(dir,"opening-registry.json")
				require.NoError(t,monetary.SaveNativeEconomicRegistry(regPath,reg,after,endPin,regPin,keeperIDs,journalIDs))
				restored,err:=monetary.OpenNativeEconomicRegistry(regPath,after,endPin,regPin,keeperIDs,journalIDs);require.NoError(t,err)
				require.Equal(t,reg,restored)
			}
		}
		path:=filepath.Join(dir,anchors[i].Identity.AppHash+".json")
		next,err:=monetary.SaveNativeInvariantJournalWithCycles(path,j,before.BankIdentity,startPin,head,after.State.Bank,after.State.Claims,active)
		require.NoError(t,err)
		if keeperCycles[i]==""{require.Empty(t,next)}else if keeperCycles[i]==keeperCycles[i-1]{require.Equal(t,active,next)}else{require.NotEmpty(t,next[claim.ID]);require.NotEqual(t,seed[claim.ID],next[claim.ID])}
		active=next
		segments=append(segments,monetary.NativeSegmentAnchor{Path:path,Start:before.BankIdentity,End:after.BankIdentity,StartPin:startPin,Head:head,EndPin:endPin})
	}
	last:=len(points)-1
	index,cycles,err:=monetary.RecoverNativeInvariantSegmentsWithCycles(segments,points[1:],anchors[0].Pin,anchors[last].Pin,seed)
	require.NoError(t,err);require.Equal(t,active,cycles)
	require.NoError(t,index.Reconcile(points[last].State.Bank,points[last].State.Claims))
	wrongSeed:=map[string]string{claim.ID:keeperCycles[last]}
	index,cycles,err=monetary.RecoverNativeInvariantSegmentsWithCycles(segments,points[1:],anchors[0].Pin,anchors[last].Pin,wrongSeed)
	require.Error(t,err);require.Nil(t,index);require.Nil(t,cycles)
	t.Log("Proof-derived Citizen opening retained through seven committed journal segments; stale opening seed rejected")
}
