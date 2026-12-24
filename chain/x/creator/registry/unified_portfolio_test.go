package registry

import (
 "encoding/json"
 "reflect"
 "strings"
 "testing"

 access "github.com/xpective/inpinity-pyramid/chain/x/creator/policy"
 factory "github.com/xpective/inpinity-pyramid/chain/x/tokenfactory/policy"
)

func TestUnifiedPortfolioExplicitOriginAndLegacyPreservation(t *testing.T){
 c,e:=factory.Create(alice,"atlas","100",6,factory.CreatorView{ClaimOwner:alice});if e!=nil{t.Fatal(e)}
 legacy,e:=BuildPortfolioIndex([]PortfolioRow{{Name:"atlas",CreatorHandle:"studio",Controller:alice,Project:Project{1,100,"archived",c},ArchivedAt:200}},500);if e!=nil{t.Fatal(e)}
 before,e:=json.Marshal(legacy);if e!=nil{t.Fatal(e)}
 pin,e:=UnifiedPortfolioSourcePin(legacy,500);if e!=nil{t.Fatal(e)}
 origin:=access.LaunchOrigin{Kind:access.OriginPublic,ChainID:"fixture-1",GenesisHash:strings.Repeat("a",64),Owner:alice,Project:"nova",At:300,Height:2}
 pub:=PublicPortfolioSource{Intent:access.LaunchIntent{Terms:access.LaunchTerms{Origin:origin,Subdenom:"nova",Denom:"factory/"+alice+"/nova",Cap:"1000",Decimals:6,Operation:strings.Repeat("b",64),ValidUntilHeight:20},FundingRef:strings.Repeat("c",64),ApprovalRef:strings.Repeat("d",64)},OpenedAt:400,RegisteredHeight:10,Controller:alice,Status:"active"}
 v,e:=PreviewUnifiedPortfolio(legacy,pin,[]PublicPortfolioSource{pub},500,21);if e!=nil{t.Fatal(e)}
 if v.Version!=4||len(v.Rows)!=2||len(v.ByOwner[alice])!=2||len(v.LiveByOwner[alice])!=1||len(v.BySlot)!=1||len(v.BySlot[1])!=1||len(v.ByOrigin[access.OriginPublic])!=1{t.Fatal(v)}
 a,b:=v.Rows[v.ByDenom[c.Denom]],v.Rows[v.ByDenom[pub.Intent.Terms.Denom]]
 if a.Kind!=access.OriginPyramid||a.Pyramid==nil||a.Public!=nil||*a.Pyramid!=legacy.Rows[0]{t.Fatal("legacy provenance lost")}
 if b.Kind!=access.OriginPublic||b.Pyramid!=nil||b.Public==nil||*b.Public!=pub||b.Charter.GrossMinted!="0"{t.Fatal("public provenance invalid")}
 if e=VerifyUnifiedPortfolio(legacy,pin,[]PublicPortfolioSource{pub},500,21,v);e!=nil{t.Fatal(e)}
 after,e:=json.Marshal(legacy);if e!=nil||!reflect.DeepEqual(before,after){t.Fatal("legacy mutated",e)}
 delete(v.ByName,"atlas")
 if VerifyUnifiedPortfolio(legacy,pin,[]PublicPortfolioSource{pub},500,21,v)==nil{t.Fatal("missing archived name accepted")}
 for _,edit:=range []func(*PublicPortfolioSource){
  func(x *PublicPortfolioSource){x.Intent.Terms.Origin.Project="atlas"},
  func(x *PublicPortfolioSource){x.Intent.Terms.Subdenom="atlas";x.Intent.Terms.Denom=c.Denom},
  func(x *PublicPortfolioSource){x.Intent.Terms.Origin.Slot=1},
  func(x *PublicPortfolioSource){x.Intent.Terms.Origin.Kind=access.OriginPyramid},
  func(x *PublicPortfolioSource){x.RegisteredHeight=21},
  func(x *PublicPortfolioSource){x.RegisteredHeight=1},
  func(x *PublicPortfolioSource){x.OpenedAt=299},
  func(x *PublicPortfolioSource){x.Controller=bob},
  func(x *PublicPortfolioSource){x.Intent.ApprovalRef=x.Intent.FundingRef},
 }{
  bad:=pub;edit(&bad)
  if _,e=PreviewUnifiedPortfolio(legacy,pin,[]PublicPortfolioSource{bad},500,21);e==nil{t.Fatal("invalid public row accepted",bad)}
 }
 other:=pub
 other.Intent.Terms.Origin.Project="other";other.Intent.Terms.Subdenom="other";other.Intent.Terms.Denom="factory/"+alice+"/other"
 other.Intent.Terms.Operation=strings.Repeat("e",64);other.Intent.ApprovalRef=strings.Repeat("f",64)
 if _,e=PreviewUnifiedPortfolio(legacy,pin,[]PublicPortfolioSource{pub,other},500,21);e==nil{t.Fatal("funding reuse accepted")}
 if _,e=PreviewUnifiedPortfolio(legacy,strings.Repeat("0",64),nil,500,21);e==nil{t.Fatal("wrong legacy pin accepted")}
 pub.Status="archived";pub.ArchivedAt=450
 retired,e:=PreviewUnifiedPortfolio(legacy,pin,[]PublicPortfolioSource{pub},500,21);if e!=nil{t.Fatal(e)}
 if len(retired.LiveByOwner[alice])!=0||retired.ByName["nova"]==""||retired.PublicByEvidence[pub.Intent.FundingRef]==""{t.Fatal("retired provenance lost")}
}
