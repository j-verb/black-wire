package main

import (
	"bufio"
	"encoding/hex"
	"flag"
	"fmt"
	"math"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const version = "0.2.1"

type peer struct {
	IP string
	TCP, UDP, Established int
	Ports map[int]bool
}
type snapshot struct {
	Peers []peer
	RX, TX uint64
	Readable int
}
type palette struct { bright, dim, accent string }
var themes = map[string]palette{
	"green":{"92","32","97"}, "amber":{"93","33","97"},
	"cyan":{"96","36","97"}, "red":{"91","31","97"},
	"purple":{"95","35","97"}, "white":{"97","90","37"},
}

func decodeEndpoint(s string) (string, int, bool) {
	a := strings.Split(s, ":")
	if len(a) != 2 { return "",0,false }
	b, err := hex.DecodeString(a[0])
	if err != nil || (len(b)!=4 && len(b)!=16) { return "",0,false }
	// Linux procfs encodes each 32-bit word in native byte order.
	for i:=0;i<len(b);i+=4 {
		b[i],b[i+3]=b[i+3],b[i]
		b[i+1],b[i+2]=b[i+2],b[i+1]
	}
	p,err:=strconv.ParseUint(a[1],16,16)
	ip:=net.IP(b)
	if err!=nil || ip.IsUnspecified() || p==0 { return "",0,false }
	return ip.String(),int(p),true
}

func readSockets(path string, tcp bool, peers map[string]*peer) bool {
	f,err:=os.Open(path)
	if err!=nil { return false }
	defer f.Close()
	s:=bufio.NewScanner(f)
	s.Scan()
	for s.Scan() {
		fields:=strings.Fields(s.Text())
		if len(fields)<4 || (tcp && fields[3]=="0A") {continue}
		ip,port,ok:=decodeEndpoint(fields[2])
		if !ok {continue}
		p:=peers[ip]
		if p==nil { p=&peer{IP:ip,Ports:map[int]bool{}}; peers[ip]=p }
		p.Ports[port]=true
		if tcp {p.TCP++; if fields[3]=="01" {p.Established++}} else {p.UDP++}
	}
	return s.Err()==nil
}

func counters() (uint64,uint64) {
	f,e:=os.Open("/proc/net/dev")
	if e!=nil{return 0,0}
	defer f.Close()
	var rx,tx uint64
	s:=bufio.NewScanner(f)
	for s.Scan(){
		line:=strings.SplitN(s.Text(),":",2)
		if len(line)!=2 || strings.TrimSpace(line[0])=="lo" {continue}
		a:=strings.Fields(line[1])
		if len(a)<16 {continue}
		r,er:=strconv.ParseUint(a[0],10,64)
		t,et:=strconv.ParseUint(a[8],10,64)
		if er==nil && et==nil {rx+=r;tx+=t}
	}
	return rx,tx
}
func collect() snapshot {
	ps:=map[string]*peer{}
	out:=snapshot{}
	for _,k:=range []struct{file string;tcp bool}{{"tcp",true},{"tcp6",true},{"udp",false},{"udp6",false}} {
		if readSockets("/proc/net/"+k.file,k.tcp,ps){out.Readable++}
	}
	for _,p:=range ps {out.Peers=append(out.Peers,*p)}
	sort.Slice(out.Peers,func(i,j int)bool{
		a,b:=out.Peers[i],out.Peers[j]
		if a.Established!=b.Established{return a.Established>b.Established}
		if a.TCP+a.UDP!=b.TCP+b.UDP{return a.TCP+a.UDP>b.TCP+b.UDP}
		return a.IP<b.IP
	})
	out.RX,out.TX=counters()
	return out
}
func demo(t int) snapshot {
	ips:=[]string{"192.0.2.18","198.51.100.42","203.0.113.7","192.0.2.81","198.51.100.96","203.0.113.104","192.0.2.13","2001:db8::feed","198.51.100.11","203.0.113.19"}
	out:=snapshot{Readable:4,RX:uint64(t)*78123,TX:uint64(t)*13434}
	for i,ip:=range ips {
		if i>=7 && (t/5+i)%3==0{continue}
		n:=1+(t/4+i*3)%5
		out.Peers=append(out.Peers,peer{IP:ip,TCP:n,UDP:i%2,Established:n,Ports:map[int]bool{443:true,8000+i:true}})
	}
	return out
}
func size() (int,int) {
	w,h:=100,28
	if n,e:=strconv.Atoi(os.Getenv("COLUMNS"));e==nil&&n>0{w=n}
	if n,e:=strconv.Atoi(os.Getenv("LINES"));e==nil&&n>0{h=n}
	c:=exec.Command("stty","size"); c.Stdin=os.Stdin
	if b,e:=c.Output();e==nil {
		var r,col int
		if _,e=fmt.Sscanf(string(b),"%d %d",&r,&col);e==nil&&r>0&&col>0{w,h=col,r}
	}
	return w,h
}
func fit(s string,n int)string{
	if n<=0{return ""}
	if len(s)>n{return s[:n]}
	return s+strings.Repeat(" ",n-len(s))
}
func paint(s,code string, enabled bool)string{
	if !enabled{return s}
	return "\x1b["+code+"m"+s+"\x1b[0m"
}
func rate(n float64) string {
	units:=[]string{"B/s","KiB/s","MiB/s","GiB/s","TiB/s"}
	i:=0
	for n>=1024 && i<len(units)-1 {n/=1024;i++}
	return fmt.Sprintf("%.1f %s",n,units[i])
}
func delta(a,b uint64,seconds float64)float64{
	if a<b || seconds<=0 {return 0};return float64(a-b)/seconds
}
func ports(p peer)string{
	list:=[]int{}
	for x:=range p.Ports{list=append(list,x)}
	sort.Ints(list)
	ss:=[]string{}
	for _,x:=range list {ss=append(ss,strconv.Itoa(x))}
	return strings.Join(ss,",")
}
func pulse(n,frame,offset int,animated bool)string{
	if n<=0{return ""}
	b:=[]byte(strings.Repeat("-",n))
	if animated{b[(frame+offset)%n]='>';b[(frame+offset+n-1)%n]='='}
	return string(b)
}
func render(s snapshot,w,h,frame int,rx,tx float64, mode,host string,p palette,color,plain bool)string{
	var b strings.Builder
	line:=func(v string,c string){b.WriteString(paint(fit(v,w),c,color));b.WriteByte('\n')}
	if w<48||h<12 {
		line("BLACKWIRE | resize to 48x12",p.bright)
		line(fmt.Sprintf("%d peers | %s",len(s.Peers),mode),p.dim)
		return b.String()
	}
	line("B L A C K W I R E   //   "+mode+"   "+time.Now().Format("15:04:05"),p.bright)
	line(strings.Repeat("=",w),p.dim)
	line(fmt.Sprintf("HOST %-18s  PEERS %d",host,len(s.Peers)),p.accent)
	line(fmt.Sprintf("RX %-16s TX %s",rate(rx),rate(tx)),p.bright)
	if s.Readable==0 {line("Connection tables unavailable.",p.accent)} else if s.Readable<4 {line("Some connection tables unavailable.",p.accent)} else {line("LOCAL SOCKET GRAPH",p.dim)}
	avail:=h-9
	if avail>len(s.Peers){avail=len(s.Peers)}
	if avail<0{avail=0}
	if avail==0{line("Waiting for connected remote endpoints...",p.dim)}
	// Width is shared between the link and endpoint, with compact layout on small terminals.
	link:=w/5
	if link>24{link=24};if link<7{link=7}
	for i:=0;i<avail;i++{
		x:=s.Peers[i]
		left:="    | "
		if i==0{left="[ME]+ "}
		if i==avail-1&&i>0{left="    ` "}
		end:=fmt.Sprintf("%s  T:%d U:%d  [%s]",x.IP,x.TCP,x.UDP,ports(x))
		if w<75{end=fmt.Sprintf("%s T:%d U:%d",x.IP,x.TCP,x.UDP)}
		b.WriteString(paint(left,p.dim,color))
		b.WriteString(paint(pulse(link,frame,i*3,!plain),p.bright,color))
		b.WriteString(paint("o "+fit(end,w-len(left)-link-2),p.accent,color))
		b.WriteByte('\n')
	}
	if n:=len(s.Peers)-avail;n>0{line(fmt.Sprintf("    + %d more peers",n),p.dim)}else{line("",p.dim)}
	line(strings.Repeat("-",w),p.dim)
	line("T: TCP sockets  U: connected UDP sockets",p.dim)
	line("Links are decorative | Ctrl+C to exit",p.dim)
	return strings.TrimRight(b.String(),"\n")
}
func run() error {
	theme:=flag.String("theme","green","green, amber, cyan, red, purple, white")
	sim:=flag.Bool("demo",false,"display simulated peers and traffic")
	once:=flag.Bool("once",false,"print one snapshot and exit")
	plain:=flag.Bool("plain",false,"disable animated link pulses")
	noColor:=flag.Bool("no-color",false,"disable ANSI colors")
	interval:=flag.Duration("interval",time.Second,"connection refresh interval (minimum 500ms)")
	v:=flag.Bool("version",false,"print version")
	globe:=flag.Bool("globe",false,"rotating globe view")
	only:=flag.Bool("globe-only",false,"minimal rotating globe view")
	speed:=flag.Float64("speed",18,"globe rotation in degrees per second")
	static:=flag.Bool("static",false,"disable globe rotation")
	noLabels:=flag.Bool("no-labels",false,"hide globe peer IP labels")
	flag.Parse()
	if *v{fmt.Println("BLACKWIRE v"+version);return nil}
	p,ok:=themes[*theme];if !ok{return fmt.Errorf("unknown theme %q",*theme)}
	if *interval<500*time.Millisecond{return fmt.Errorf("interval must be >= 500ms")}
	if math.IsNaN(*speed)||math.IsInf(*speed,0)||*speed<0||*speed>360{return fmt.Errorf("speed must be between 0 and 360")}
	host,_:=os.Hostname();if host==""{host="localhost"}
	mode:="LIVE"
	if *sim{mode="SIMULATED";host="DEMO-NODE"}
	stat,err:=os.Stdout.Stat()
	tty:=err==nil && stat.Mode()&os.ModeCharDevice!=0
	color:=!*noColor && tty && os.Getenv("NO_COLOR")==""
	if !tty{*once=true}
	get:=func(t int)snapshot{if *sim{return demo(t)};return collect()}
	s:=get(0)
	w,h:=size()
	started:=time.Now()
	drawView:=func(frame int,rx,tx float64,still bool)string{
		if *globe||*only{
			angle:=0.0
			if !*static && !*plain && !still{angle=radians(math.Mod(time.Since(started).Seconds()*(*speed),360))}
			return renderGlobe(s,w,h,angle,rx,tx,mode,host,p,color,*only,!*only&&!*noLabels)
		}
		return render(s,w,h,frame,rx,tx,mode,host,p,color,*plain||still)
	}
	if *once{
		fmt.Println(drawView(0,0,0,true))
		return nil
	}
	fmt.Print("\x1b[?1049h\x1b[?25l\x1b[?7l")
	defer fmt.Print("\x1b[0m\x1b[?7h\x1b[?25h\x1b[?1049l")
	sig:=make(chan os.Signal,1);signal.Notify(sig,os.Interrupt,syscall.SIGTERM);defer signal.Stop(sig)
	resize:=make(chan os.Signal,1);signal.Notify(resize,syscall.SIGWINCH);defer signal.Stop(resize)
	refresh:=time.NewTicker(*interval);defer refresh.Stop()
	frames:=time.NewTicker(125*time.Millisecond);defer frames.Stop()
	last:=time.Now()
	var rx,tx float64
	frame,tick:=0,0
	draw:=func(){
		fmt.Print("\x1b[H",drawView(frame,rx,tx,false),"\x1b[J")
	}
	draw()
	for {
		select {
		case <-sig:return nil
		case <-resize:w,h=size();draw()
		case now:=<-refresh.C:
			tick++
			next:=get(tick)
			elapsed:=now.Sub(last).Seconds()
			rx,tx=delta(next.RX,s.RX,elapsed),delta(next.TX,s.TX,elapsed)
			s,last=next,now
			w,h=size()
		case <-frames.C:
			frame=(frame+1)%1000000
			draw()
		}
	}
}
func main(){if err:=run();err!=nil{fmt.Fprintln(os.Stderr,"blackwire:",err);os.Exit(1)}}
