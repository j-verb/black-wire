package main

import (
	"strings"
	"testing"
)

func TestDecodeEndpoint(t *testing.T) {
	for _,c:=range []struct{in,ip string;port int;ok bool}{
		{"0100007F:01BB","127.0.0.1",443,true},
		{"00000000000000000000000001000000:0016","::1",22,true},
		{"00000000:0000","",0,false},
		{"bad","",0,false},
	}{
		ip,p,ok:=decodeEndpoint(c.in)
		if ip!=c.ip||p!=c.port||ok!=c.ok{t.Errorf("%s: got %q %d %v",c.in,ip,p,ok)}
	}
}
func TestRenderWidth(t *testing.T) {
	for _,w:=range []int{48,65,80,120}{
		for _,line:=range strings.Split(render(demo(1),w,26,2,123,456,"SIMULATED","DEMO-NODE",themes["green"],false,false),"\n"){
			if len(line)>w{t.Errorf("line exceeds width %d: %q",w,line)}
		}
	}
}
func TestCounterReset(t *testing.T){if delta(5,10,1)!=0{t.Fatal("counter reset produced a rate")}}
