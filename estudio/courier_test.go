package estudio

import (
	"context"
	"encoding/binary"
	"math/rand/v2"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	srt "github.com/datarhei/gosrt"
)

// lossy passes packets between a caller and a server and loses some.
func lossy(t *testing.T, to string, percent int) string {
	in, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { in.Close() })
	var back atomic.Pointer[net.Addr]
	out, err := net.Dial("udp4", to)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { out.Close() })
	go func() {
		b := make([]byte, 2000)
		for {
			n, from, err := in.ReadFrom(b)
			if err != nil {
				return
			}
			back.Store(&from)
			if rand.IntN(100) >= percent {
				out.Write(b[:n])
			}
		}
	}()
	go func() {
		b := make([]byte, 2000)
		for {
			n, err := out.Read(b)
			if err != nil {
				return
			}
			if a := back.Load(); a != nil && rand.IntN(100) >= percent {
				in.WriteTo(b[:n], *a)
			}
		}
	}()
	return in.LocalAddr().String()
}

// A network that loses 5 of every 100 packets both ways, and a server that is not there at first: all that is sent once
// it answers gets there, in order.
func TestCourierLosesNothing(t *testing.T) {
	free, _ := net.ListenPacket("udp4", "127.0.0.1:0")
	server := free.LocalAddr().String()
	free.Close()
	tg := target{kind: "srt", latency: 800, stream: "sala", pass: "una clave larga"}
	k, err := newCourier(lossy(t, server, 5), tg, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer k.close()
	engine, err := net.Dial("udp4", k.in.LocalAddr().String())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var sent atomic.Uint32
	go func() {
		b := make([]byte, 1316)
		for i := uint32(1); ctx.Err() == nil; i++ {
			binary.BigEndian.PutUint32(b, i)
			engine.Write(b)
			sent.Store(i)
			time.Sleep(time.Millisecond)
		}
	}()
	time.Sleep(1200 * time.Millisecond)
	if k.up.Load() {
		t.Fatal("it says it is there with nobody at the other side")
	}
	cfg := srt.DefaultConfig()
	cfg.Latency = 800 * time.Millisecond
	cfg.PeerIdleTimeout = 6 * time.Second // a busy computer is not a server that left
	ln, err := srt.Listen("srt", server, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	// The answer to a call goes only once. When this network loses it, the server is left with a connection where nothing comes, and
	// the studio has to call again.
	b := make([]byte, 1500)
	last, got := uint32(0), 0
	var conn srt.Conn
	for calls := 1; got == 0; calls++ {
		conn, _, err = ln.Accept(func(r srt.ConnRequest) srt.ConnType {
			if r.StreamId() != tg.stream || r.SetPassphrase(tg.pass) != nil {
				return srt.REJECT
			}
			return srt.PUBLISH
		})
		if err != nil || conn == nil {
			t.Fatal(err)
		}
		if n, err := conn.Read(b); err == nil && n == 1316 {
			last, got = binary.BigEndian.Uint32(b), 1
		} else if calls == 5 {
			t.Fatalf("nothing came in %d calls: %v", calls, conn.CloseReason())
		}
	}
	first := last
	for end := time.Now().Add(8 * time.Second); time.Now().Before(end); {
		n, err := conn.Read(b)
		if err != nil || n != 1316 {
			t.Fatalf("%d %v after %d: %v", n, err, got, conn.CloseReason())
		}
		i := binary.BigEndian.Uint32(b)
		if i != last+1 {
			t.Fatalf("after %d came %d", last, i)
		}
		last = i
		got++
	}
	// How many go in this time depends on the computer. That they do not stay behind does not: at most the wait of the connection.
	if now := sent.Load(); got < 500 || now-last > (now-first)/2 {
		t.Errorf("%d packets came, from %d to %d, and %d were sent", got, first, last, now)
	}
	conn.Close()
	// The goodbye may be one of the packets that this network loses: then it is known by the silence.
	until(t, "it sees that the server left", 6*time.Second, func() bool { return !k.up.Load() || k.conns.Load() > 1 })
}

func TestCourierSaysWhy(t *testing.T) {
	ln, err := srt.Listen("srt", "127.0.0.1:0", srt.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go ln.Accept(func(r srt.ConnRequest) srt.ConnType {
		if r.SetPassphrase("la clave buena") != nil {
			r.SetRejectionReason(srt.REJ_BADSECRET)
			return srt.REJECT
		}
		return srt.PUBLISH
	})
	k, _ := newCourier(ln.Addr().String(), target{latency: 200, pass: "la clave mala"}, nil)
	defer k.close()
	for range 40 {
		if time.Sleep(50 * time.Millisecond); k.why.Load() != "" {
			break
		}
	}
	if w := k.why.Load().(string); !strings.Contains("password refused", w) || w == "" || k.up.Load() {
		t.Errorf("with a wrong password: %q", w)
	}
}
