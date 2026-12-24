package policy

import "testing"

func TestLaunchAccessFirstAndAdditional(t *testing.T){
 for _,x:=range []struct{v LaunchAccessView;allow bool}{
  {LaunchAccessView{0,false,true,true},true},
  {LaunchAccessView{0,true,true,true},true},
  {LaunchAccessView{1,false,true,true},false},
  {LaunchAccessView{1,true,true,true},true},
  {LaunchAccessView{12,true,true,true},true},
  {LaunchAccessView{2,false,true,true},false},
  {LaunchAccessView{0,false,false,true},false},
  {LaunchAccessView{1,true,true,false},false},
  {LaunchAccessView{^uint64(0),true,true,true},false},
 }{if (ReviewLaunchAccess(x.v)==nil)!=x.allow{t.Fatal("launch access",x)}}
}
