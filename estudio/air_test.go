//go:build windows

package estudio

import (
	"context"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"nodo/estudio/uplink"
)

func TestAirComesBack(t *testing.T) {
	at := "srt://127.0.0.1:" + itoa(20000+os.Getpid()%20000) // several copies of this test may run at once
	airComesBack(t, at+"?latency=200", "-i", at+"?mode=listener")
}

func TestAirByRTMPComesBack(t *testing.T) {
	at := "rtmp://127.0.0.1:" + itoa(20000+os.Getpid()%20000) + "/live/clave"
	airComesBack(t, at, "-listen", "1", "-i", at)
}

func airComesBack(t *testing.T, address string, from ...string) {
	set := defaults()
	set.Output.Address, set.Output.Height, set.Output.RecordOnAir = address, 720, false
	s := engine(t, set)
	defer s.Close()
	out := filepath.Join(os.Getenv("NODO_OUT"), t.Name())
	receive := func(name string) *exec.Cmd {
		os.Remove(out + name)
		c := exec.Command("ffmpeg", append(append([]string{"-loglevel", "error", "-y", "-analyzeduration", "500000"}, from...), "-c", "copy", out+name)...)
		if err := c.Start(); err != nil {
			t.Fatal(err)
		}
		return c
	}
	if err := s.StartAir(); err != nil { // with nobody at the other side yet
		t.Fatal(err)
	}
	for i := range 12 {
		began := time.Now()
		s.Over(&[]int{100 + i}[0], nil)
		if d := time.Since(began); d > 300*time.Millisecond {
			t.Errorf("with a dead server the studio takes %v to answer", d)
		}
		time.Sleep(250 * time.Millisecond)
	}
	if s.State().Air.Broken == 0 {
		t.Error("it does not say that nobody answers")
	}
	one := receive("1.ts")
	until(t, "on air", 12*time.Second, func() bool { a := s.State().Air; return a != nil && a.Broken == 0 && a.Mbps > 1 })
	time.Sleep(2 * time.Second)
	one.Process.Kill()
	one.Wait()
	until(t, "it sees the cut", 12*time.Second, func() bool { return s.State().Air.Broken != 0 })
	two := receive("2.ts")
	until(t, "on air again", 12*time.Second, func() bool { return s.State().Air.Broken == 0 })
	time.Sleep(3 * time.Second)
	began := time.Now()
	s.StopAir()
	if d := time.Since(began); d > 5*time.Second || s.State().Air != nil {
		t.Errorf("it took %v to end", d)
	}
	gone := time.AfterFunc(8*time.Second, func() { two.Process.Kill() })
	two.Wait()
	gone.Stop()
	for _, n := range []string{"1.ts", "2.ts"} {
		if got := probe(t, out+n); !strings.Contains(got, "h264,1280,720") || !strings.Contains(got, "aac") {
			t.Errorf("%s: %s", n, got)
		}
	}
}

// By two connections, one that loses 2 of every 100 packets and another that is unplugged halfway, to the receiver of a
// server: nothing is missing. NODO_RECEPCION is that receiver.
func TestAirByTwoConnections(t *testing.T) {
	rx := os.Getenv("NODO_RECEPCION")
	if rx == "" {
		t.Skip("NODO_RECEPCION is not set")
	}
	server := "127.0.0.1:" + itoa(20000+os.Getpid()%20000)
	set := defaults()
	set.Output.Address, set.Output.RecordOnAir = "srtla://"+server+"?streamid=movil&passphrase=0123456789ab&latency=2000", false
	set.Takes = append([]Take{{ID: "a", Name: "a", Kind: KindVideo, File: clip("tono.mp4"), Loop: true, Sound: true, Volume: 100}}, set.Takes...)
	set.Program = "a"
	c := exec.Command(rx, "-test.v", "-test.run", "TestFieldReception", "-at", server, "-for", "26s")
	var said strings.Builder
	c.Stdout, c.Stderr = &said, &said
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	s := engine(t, set)
	defer s.Close()
	by := func(id string, loses int) uplink.Path {
		to, _ := net.ResolveUDPAddr("udp4", lossy(t, server, loses))
		return uplink.Path{ID: id, Name: id, Kind: uplink.KindCable, Key: id, Dial: func(context.Context, *net.UDPAddr) (net.Conn, error) {
			return net.DialUDP("udp4", nil, to)
		}}
	}
	both := []uplink.Path{by("buena", 0), by("mala", 2)}
	use := func(p []uplink.Path) {
		s.mu.Lock()
		s.fixedNets = p
		s.useNetworks(p)
		s.mu.Unlock()
	}
	use(both)
	if err := s.StartAir(); err != nil {
		t.Fatal(err)
	}
	until(t, "on air", 8*time.Second, func() bool { return s.State().Air.Mbps > 4 })
	time.Sleep(4 * time.Second)
	share := 0.0
	for _, n := range s.State().Networks {
		t.Logf("%+v", n)
		if n.Mbps < 0.5 || n.MB < 1 {
			t.Errorf("%s carries nothing", n.ID)
		}
		if share += n.Share; (n.ID == "mala") != (n.Loss > 0.5) {
			t.Errorf("%s loses %v %%", n.ID, n.Loss)
		}
	}
	if share < 98 || share > 102 {
		t.Errorf("all together they are %v %%", share)
	}
	if st := s.Stats(); st.LostPct > 1 { // what one loses goes again by the other
		t.Errorf("%v %% was lost for ever", st.LostPct)
	}
	use(both[1:])
	time.Sleep(8 * time.Second)
	if a := s.State().Air; a.Broken != 0 || a.Mbps < 4 {
		t.Errorf("%+v", a)
	}
	s.StopAir()
	c.Wait()
	t.Log(said.String())
	if !strings.Contains(said.String(), " 0 continuity errors") {
		t.Error("something is missing")
	}
}

// A server that takes the call and says nothing: there is one attempt at a time, the studio goes on and ending is quick.
func TestAirWithAMuteServer(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	var calls atomic.Int32
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			calls.Add(1)
			go func() { io.Copy(io.Discard, c); c.Close(); calls.Add(-1) }()
		}
	}()
	set := defaults()
	set.Output.Address, set.Output.Height, set.Output.RecordOnAir = "rtmp://"+ln.Addr().String()+"/live/clave", 720, false
	s := engine(t, set)
	defer s.Close()
	if err := s.StartAir(); err != nil {
		t.Fatal(err)
	}
	for range 28 {
		began := time.Now()
		s.Over(&[]int{300}[0], nil)
		if d := time.Since(began); d > 300*time.Millisecond {
			t.Errorf("the studio takes %v to answer", d)
		}
		if n := calls.Load(); n > 1 {
			t.Fatalf("%d attempts at the same time", n)
		}
		time.Sleep(250 * time.Millisecond)
	}
	if s.State().Air.Broken == 0 {
		t.Error("it does not say that nobody answers")
	}
	began := time.Now()
	s.StopAir()
	if d := time.Since(began); d > 2*time.Second {
		t.Errorf("it took %v to end", d)
	}
	ln.Close()
}
