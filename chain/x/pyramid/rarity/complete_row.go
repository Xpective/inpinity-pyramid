package rarity

import "github.com/xpective/inpinity-pyramid/chain/x/pyramid/geometry"

// AnalyzeCompleteRowV1 uses the existing same-row feature functions without
// allocating an artificial prefix as the global Pyramid grows. Input bytes
// must come from a separately verified complete-row commitment.
func AnalyzeCompleteRowV1(row,position uint64,pi,phi []byte)(SlotRarity,error){
 width,err:=geometry.PositionCount(row)
 if err!=nil{return SlotRarity{},err}
 if width>MaxAnalyzedPositions{return SlotRarity{},ErrAnalysisLimit}
 if position==0||position>width||uint64(len(pi))!=width||len(pi)!=len(phi){return SlotRarity{},ErrInsufficientDigits}
 for i:=range pi{if pi[i]<'0'||pi[i]>'9'||phi[i]<'0'||phi[i]>'9'{return SlotRarity{},ErrInvalidDigit}}
 i:=position-1;j:=width-1-i
 n:=Neighbors{CenterPresent:true,CenterPi:pi[i]-'0',CenterPhi:phi[i]-'0'}
 if i>0{n.LeftPresent=true;n.LeftPi=pi[i-1]-'0';n.LeftPhi=phi[i-1]-'0'}
 if i+1<width{n.RightPresent=true;n.RightPi=pi[i+1]-'0';n.RightPhi=phi[i+1]-'0'}
 f:=SlotFeatures{AxisAnchor:i==j,EdgeSlot:row>1&&(i==0||i+1==width),PiPhiMatch:n.CenterPi==n.CenterPhi,
 PiMirror:i!=j&&pi[i]==pi[j],PhiMirror:i!=j&&phi[i]==phi[j],
 KnownPattern:matchesKnownPattern(n),ConsecutiveMatch:hasConsecutiveMatch(n),CrossConstantRun:hasCrossConstantRun(n)}
 out,_:=ScoreV1(f);return out,nil
}
