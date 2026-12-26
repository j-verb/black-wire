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

func TestGlobeBounds(t *testing.T) {
	for _, dimensions:=range [][2]int{{12,4},{16,6},{32,12},{80,24},{120,30},{240,60}} {
		for _, only:=range []bool{false,true}{
			s:=renderGlobe(demo(0),dimensions[0],dimensions[1],1,123,456,"SIMULATED","DEMO-NODE",themes["green"],false,only)
			lines:=strings.Split(s,"\n")
			if len(lines)>dimensions[1]{t.Errorf("too many rows: %v",dimensions)}
			for _,line:=range lines{
				if len([]rune(line))>dimensions[0]{t.Errorf("line exceeds terminal width: %v",dimensions)}
			}
		}
	}
}
func TestGlobeRotation(t *testing.T){
	a:=strings.Join(globeDrawing(40,20,0,demo(0).Peers,themes["green"],false),"\n")
	b:=strings.Join(globeDrawing(40,20,1,demo(0).Peers,themes["green"],false),"\n")
	if a==b{t.Fatal("globe did not rotate")}
	found:=false
	for _,r:=range a{if r>0x2800&&r<=0x28ff{found=true;break}}
	if !found{t.Fatal("missing Braille detail")}
}
