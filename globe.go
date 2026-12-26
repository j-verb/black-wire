package main

import (
	"fmt"
	"hash/fnv"
	"math"
	"strings"
)

// Each terminal character represents a 2x4 canvas of Braille dots.
// With a typical 1:2 terminal cell aspect ratio the dots are approximately square.
type globeCanvas struct {
	w, h int
	dots []uint8
	level []uint8
	labels []byte
	claimed []bool
}
func newGlobeCanvas(w,h int) *globeCanvas {
	return &globeCanvas{w:w,h:h,dots:make([]uint8,w*h),level:make([]uint8,w*h),labels:make([]byte,w*h),claimed:make([]bool,w*h)}
}
var brailleBits = [4][2]uint8{{1,8},{2,16},{4,32},{64,128}}
func (c *globeCanvas) dot(x,y int,l uint8) {
	if x<0||x>=2*c.w||y<0||y>=4*c.h{return}
	i:=(y/4)*c.w+x/2
	c.dots[i] |= brailleBits[y%4][x%2]
	if l>c.level[i]{c.level[i]=l}
}
func (c *globeCanvas) line(x0,y0,x1,y1 int,l uint8) {
	dx,dy:=int(math.Abs(float64(x1-x0))),-int(math.Abs(float64(y1-y0)))
	sx,sy:=-1,-1
	if x0<x1{sx=1};if y0<y1{sy=1}
	err:=dx+dy
	for {
		c.dot(x0,y0,l)
		if x0==x1&&y0==y1{break}
		e:=2*err
		if e>=dy{err+=dy;x0+=sx}
		if e<=dx{err+=dx;y0+=sy}
	}
}
// Labels overlay only wireframe cells, never a marker or another label.
// Keep each IP on the same row as its marker; try both sides before omitting it.
func (c *globeCanvas) labelMarker(q projected, ip string) bool {
	if !q.visible||q.x<0||q.y<0||q.x>=2*c.w||q.y>=4*c.h||ip==""{return false}
	y,left,right:=q.y/4,q.x/2,(q.x+1)/2
	if right>=c.w{right=c.w-1}
	anchor:=y*c.w+left
	if c.claimed[anchor]{return false}
	type placement struct{x int;text string}
	options:=[]placement{{right+1,"-"+ip},{left-len(ip)-1,ip+"-"}}
	// Prefer labels pointing away from the center to leave the globe readable.
	if left<c.w/2{options[0],options[1]=options[1],options[0]}
	for _,option:=range options{
		if option.x<0||option.x+len(option.text)>c.w{continue}
		ok:=true
		for x:=option.x;x<option.x+len(option.text);x++{
			i:=y*c.w+x
			if c.level[i]>=3||c.labels[i]!=0{ok=false;break}
		}
		if option.x>0&&c.labels[y*c.w+option.x-1]!=0{ok=false}
		end:=option.x+len(option.text)
		if end<c.w&&c.labels[y*c.w+end]!=0{ok=false}
		if !ok{continue}
		copy(c.labels[y*c.w+option.x:],[]byte(option.text))
		c.claimed[anchor]=true
		return true
	}
	return false
}
func (c *globeCanvas) rows(p palette,color bool) []string {
	out:=make([]string,c.h)
	for y:=0;y<c.h;y++{
		var b strings.Builder
		for x:=0;x<c.w;x++{
			i:=y*c.w+x
			if c.labels[i]!=0{b.WriteString(paint(string(c.labels[i]),p.accent,color));continue}
			if c.dots[i]==0{b.WriteByte(' ');continue}
			ch:=string(rune(0x2800)+rune(c.dots[i]))
			code:=p.dim
			if c.level[i]==2{code=p.bright};if c.level[i]>=3{code=p.accent}
			b.WriteString(paint(ch,code,color))
		}
		out[y]=b.String()
	}
	return out
}
type geo struct{lat,lon float64}
type projected struct{x,y int;visible bool}
type projection struct{cx,cy,r,angle float64}
func radians(d float64)float64{return d*math.Pi/180}
func (p projection) point(g geo) projected{
	lat,lon:=radians(g.lat),radians(g.lon)+p.angle
	x,y,z:=math.Cos(lat)*math.Sin(lon),math.Sin(lat),math.Cos(lat)*math.Cos(lon)
	tilt:=radians(13)
	yy,zz:=y*math.Cos(tilt)-z*math.Sin(tilt),y*math.Sin(tilt)+z*math.Cos(tilt)
	return projected{int(math.Round(p.cx+p.r*x)),int(math.Round(p.cy-p.r*yy)),zz>=0}
}
func (c *globeCanvas) path(p projection,points []geo,l uint8){
	for i:=1;i<len(points);i++{
		a,b:=points[i-1],points[i]
		// Sample each segment to clip it at the horizon.
		steps:=int(math.Ceil(math.Max(math.Abs(a.lat-b.lat),math.Abs(a.lon-b.lon))/2))
		if steps<1{steps=1}
		prev:=p.point(a)
		for k:=1;k<=steps;k++{
			t:=float64(k)/float64(steps)
			cur:=p.point(geo{a.lat+(b.lat-a.lat)*t,a.lon+(b.lon-a.lon)*t})
			if cur.visible&&prev.visible{c.line(prev.x,prev.y,cur.x,cur.y,l)}else if cur.visible{c.dot(cur.x,cur.y,l)}
			prev=cur
		}
	}
}
// Original, deliberately simplified continental silhouettes, not a navigation map.
var continents=[][]geo{
	{{70,-165},{72,-125},{76,-95},{64,-75},{48,-55},{44,-68},{36,-76},{25,-80},{19,-98},{8,-78},{17,-105},{28,-115},{49,-125},{58,-140},{70,-165}},
	{{12,-78},{8,-60},{-5,-35},{-22,-42},{-36,-58},{-55,-68},{-45,-75},{-20,-69},{-5,-81},{12,-78}},
	{{60,-48},{82,-58},{83,-28},{70,-20},{60,-48}},
	{{36,-10},{43,-8},{51,-4},{60,8},{71,28},{69,60},{74,100},{65,145},{58,170},{47,140},{33,130},{22,108},{8,104},{20,88},{8,78},{25,67},{29,48},{41,35},{43,15},{36,-10}},
	{{36,-10},{37,10},{31,32},{12,43},{-9,40},{-34,20},{-22,12},{-5,8},{5,-15},{22,-17},{36,-10}},
	{{-12,130},{-11,143},{-25,153},{-39,146},{-35,116},{-22,114},{-12,130}},
	{{-13,49},{-25,46},{-18,44},{-13,49}},
	{{-71,-180},{-75,-120},{-70,-60},{-76,0},{-70,60},{-74,120},{-71,180}},
}
// Stable schematic positions; IP addresses alone do not identify geography.
func peerPosition(ip string)geo{
	h:=fnv.New64a()
	_,_=h.Write([]byte(ip))
	n:=h.Sum64()
	return geo{float64(n%121)-60,float64((n>>16)%360)-180}
}
func globeDrawing(w,h int,angle float64,peers []peer,p palette,color,labels bool)[]string{
	c:=newGlobeCanvas(w,h)
	r:=math.Min(float64(2*w-3),float64(4*h-3))/2
	pr:=projection{float64(2*w-1)/2,float64(4*h-1)/2,r,angle}
	// Circular outline.
	for i:=0;i<360;i++{
		a,b:=radians(float64(i)),radians(float64(i+1))
		c.line(int(math.Round(pr.cx+r*math.Cos(a))),int(math.Round(pr.cy+r*math.Sin(a))),int(math.Round(pr.cx+r*math.Cos(b))),int(math.Round(pr.cy+r*math.Sin(b))),1)
	}
	for lat:=-60;lat<=60;lat+=30{
		c.path(pr,[]geo{{float64(lat),-180},{float64(lat),180}},1)
	}
	for lon:=-180;lon<180;lon+=30{
		c.path(pr,[]geo{{-90,float64(lon)},{90,float64(lon)}},1)
	}
	for _,shape:=range continents{c.path(pr,shape,2)}
	// No traffic or geographic claims: the "home" and peer dots are schematic.
	home:=geo{35,-115}
	type marker struct{q projected;ip string}
	markers:=[]marker{}
	for i,peer:=range peers{
		if i>=40{break}
		g:=peerPosition(peer.IP)
		dlon:=math.Mod(g.lon-home.lon+540,360)-180
		c.path(pr,[]geo{home,{(home.lat+g.lat)/2,home.lon+dlon/2},{g.lat,home.lon+dlon}},2)
		q:=pr.point(g)
		if q.visible{
			c.dot(q.x,q.y,3);c.dot(q.x+1,q.y,3);c.dot(q.x,q.y+1,3)
			markers=append(markers,marker{q,peer.IP})
		}
	}
	q:=pr.point(home)
	if q.visible{
		for dx:=-1;dx<=1;dx++{for dy:=-1;dy<=1;dy++{c.dot(q.x+dx,q.y+dy,3)}}
	}
	if labels{for _,m:=range markers{c.labelMarker(m.q,m.ip)}}
	return c.rows(p,color)
}
func renderGlobe(s snapshot,w,h int,angle,rx,tx float64,mode,host string,p palette,color,only,labels bool)string{
	if w<=0||h<=0{return ""}
	// Bound allocation on unusual terminal sizes.
	if w>300{w=300};if h>120{h=120}
	var b strings.Builder
	lines:=0
	line:=func(v,c string){
		if lines>=h{return}
		if lines>0{b.WriteByte('\n')}
		b.WriteString(paint(fit(v,w),c,color))
		lines++
	}
	if w<16||h<6{
		line("BLACKWIRE "+mode,p.bright)
		line("Resize: 16x6",p.dim)
		return b.String()
	}
	line("BLACKWIRE // "+mode,p.bright)
	footer:=2
	if !only&&h>=10{
		line(fmt.Sprintf("HOST %s | PEERS %d",host,len(s.Peers)),p.accent)
		line(fmt.Sprintf("RX %s | TX %s",rate(rx),rate(tx)),p.bright)
		if s.Readable<4{line("Socket tables incomplete",p.accent)}
	}
	gh:=h-lines-footer
	gw:=w
	// On wide terminals reserve an adjacent list of actual peer IPs.
	side:=0
	if !only&&w>=90&&h>=14&&(!labels||w>=110){side=43;gw=w-side}
	rows:=globeDrawing(gw,gh,angle,s.Peers,p,color,labels)
	for i,row:=range rows{
		if lines>0{b.WriteByte('\n')}
		b.WriteString(row)
		if side>0{
			label:=""
			if i==0{label="   REMOTE SOCKET PEERS"}else if i-1<len(s.Peers){
				q:=s.Peers[i-1]
				label=fmt.Sprintf("   %s T:%d U:%d",q.IP,q.TCP,q.UDP)
			}
			b.WriteString(paint(fit(label,side),p.accent,color))
		}
		lines++
	}
	if w<36{line("NOT GEOLOCATION",p.dim)}else{line("Schematic positions; NOT geolocation",p.dim)}
	line("Ctrl+C to exit",p.dim)
	return b.String()
}
