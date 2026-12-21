package analysis

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"
)

// RowObservation is descriptive, not a reward or rarity score.
type RowObservation struct {
	Row uint64 `json:"row"`
	Pi string `json:"pi"`
	Phi string `json:"phi"`
	PiMirrorLeft []uint64 `json:"pi_mirror_left"`
	PhiMirrorLeft []uint64 `json:"phi_mirror_left"`
	PiPhiMatches []uint64 `json:"pi_phi_matches"`
	Fingerprint string `json:"fingerprint"`
}

// ObserveRow reuses the established symmetry analysis, excluding self-mirrors.
func ObserveRow(row uint64, pi, phi []byte) (RowObservation, error) {
	if row == 0 || row > 1000 {
		return RowObservation{}, ErrAnalysisLimit
	}
	result, err := AnalyzeRow(row, pi, phi)
	if err != nil {
		return RowObservation{}, err
	}
	bounds, err := geometry.DescribeRow(row)
	if err != nil {
		return RowObservation{}, err
	}
	p, f := "3", "1"
	if row > 1 {
		p = string(pi[bounds.FirstIndex-1:bounds.LastIndex])
		f = string(phi[bounds.FirstIndex-1:bounds.LastIndex])
	}
	out := RowObservation{Row: row, Pi: p, Phi: f,
		PiMirrorLeft: make([]uint64,0), PhiMirrorLeft: make([]uint64,0),
		PiPhiMatches: result.PiPhiEqualPositions}
	for _, pair := range result.PiMirrorEqualPairs {
		out.PiMirrorLeft = append(out.PiMirrorLeft, pair.LeftPosition)
	}
	for _, pair := range result.PhiMirrorEqualPairs {
		out.PhiMirrorLeft = append(out.PhiMirrorLeft, pair.LeftPosition)
	}
	// Unambiguous versioned encoding: row and ASCII streams delimited by LF.
	sum := sha256.Sum256([]byte(fmt.Sprintf("inpinity.symmetry.row.v1\n%d\n%s\n%s", row,p,f)))
	out.Fingerprint = hex.EncodeToString(sum[:])
	return out,nil
}

type Census struct {
	Rows uint64 `json:"rows"`
	Slots uint64 `json:"slots"`
	MirrorPairs uint64 `json:"mirror_pairs"`
	PiMirrorMatches uint64 `json:"pi_mirror_matches"`
	PhiMirrorMatches uint64 `json:"phi_mirror_matches"`
	PiPhiMatches uint64 `json:"pi_phi_matches"`
	PiPalindromes uint64 `json:"pi_palindromes"`
	PhiPalindromes uint64 `json:"phi_palindromes"`
	Fingerprint string `json:"fingerprint"`
}

// CountGenesis traverses each real row once; mirror pairs are counted once,
// axes count in same-slot matches but never mirror pairs or singleton palindromes.
func CountGenesis(rows uint64, pi, phi []byte) (Census,error) {
	if rows == 0 || rows > 1000 || uint64(len(pi)) != rows*rows-1 || uint64(len(phi)) != rows*rows-1 {
		return Census{},ErrAnalysisLimit
	}
	out:=Census{Rows:rows,Slots:rows*rows}
	hash:=sha256.New()
	hash.Write([]byte("inpinity.symmetry.census.v1\n"))
	for row:=uint64(1);row<=rows;row++ {
		r,err:=ObserveRow(row,pi,phi)
		if err!=nil {return Census{},err}
		out.MirrorPairs+=row-1
		out.PiMirrorMatches+=uint64(len(r.PiMirrorLeft))
		out.PhiMirrorMatches+=uint64(len(r.PhiMirrorLeft))
		out.PiPhiMatches+=uint64(len(r.PiPhiMatches))
		if row>1 && uint64(len(r.PiMirrorLeft))==row-1 {out.PiPalindromes++}
		if row>1 && uint64(len(r.PhiMirrorLeft))==row-1 {out.PhiPalindromes++}
		hash.Write([]byte(r.Fingerprint+"\n"))
	}
	out.Fingerprint=hex.EncodeToString(hash.Sum(nil))
	return out,nil
}
