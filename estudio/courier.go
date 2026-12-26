package estudio

import (
	"context"
	"errors"
	"net"
	"strings"
	"sync/atomic"
	"time"

	srt "github.com/datarhei/gosrt"
)

// courier takes the program from the engine, inside this computer, and carries it to the server by SRT. The engine never
// sees the network: when the server goes away the courier calls again, for as long as it takes, and the program goes on.
type courier struct {
	in     *net.UDPConn
	server string
	cfg    srt.Config
	cancel context.CancelFunc
	done   chan struct{}

	up    atomic.Bool
	sent  atomic.Uint64 // bytes the server has been sent
	lost  atomic.Uint64 // packets that never made it
	why   atomic.Value  // string: why it is not there, by code
	conns atomic.Uint32
}

const again = time.Second // between one call and the next

func newCourier(server string, t target) (*courier, error) {
	in, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return nil, err
	}
	_ = in.SetReadBuffer(8 << 20) // a whole key frame comes at once
	c := srt.DefaultConfig()
	c.Latency = time.Duration(t.latency) * time.Millisecond
	c.ConnectionTimeout = 4 * time.Second
	c.StreamId, c.Passphrase = t.stream, t.pass
	if t.keyLen != 0 {
		c.PBKeylen = t.keyLen
	}
	ctx, cancel := context.WithCancel(context.Background())
	k := &courier{in: in, server: server, cfg: c, cancel: cancel, done: make(chan struct{})}
	k.why.Store("")
	go k.run(ctx)
	return k, nil
}

// addr is where the engine leaves the program.
func (k *courier) addr() string { return "udp://" + k.in.LocalAddr().String() + "?pkt_size=1316" }

func (k *courier) close() { k.cancel(); <-k.done }

func (k *courier) run(ctx context.Context) {
	defer close(k.done)
	defer k.in.Close()
	packets := make(chan []byte, 4096)
	go k.read(packets)
	for ctx.Err() == nil {
		conn, err := srt.DialWithContext(ctx, "srt", k.server, k.cfg)
		if err != nil {
			k.why.Store(reason(err))
			rest(ctx, packets, again)
			continue
		}
		drop(packets) // what waited meanwhile is old
		k.up.Store(true)
		k.why.Store("")
		k.conns.Add(1)
		k.carry(ctx, conn, packets)
		k.up.Store(false)
		conn.Close()
		if ctx.Err() == nil {
			k.why.Store("cut")
			rest(ctx, packets, again)
		}
	}
}

// read takes everything the engine sends. With nobody to give it to, it is thrown away.
func (k *courier) read(to chan<- []byte) {
	defer close(to)
	for {
		b := make([]byte, 1500)
		n, err := k.in.Read(b)
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			continue
		}
		select {
		case to <- b[:n]:
		default:
		}
	}
}

func (k *courier) carry(ctx context.Context, conn srt.Conn, packets <-chan []byte) {
	look := time.NewTicker(time.Second)
	defer look.Stop()
	var st srt.Statistics
	last := uint64(0)
	for {
		select {
		case <-ctx.Done():
			return
		case b, ok := <-packets:
			if !ok {
				return
			}
			if _, err := conn.Write(b); err != nil {
				return
			}
			k.sent.Add(uint64(len(b)))
		case <-look.C: // the engine may be quiet while the server goes away
			conn.Stats(&st)
			k.lost.Add(st.Accumulated.PktSendDrop - last)
			last = st.Accumulated.PktSendDrop
			if conn.CloseReason() != nil {
				return
			}
		}
	}
}

func drop(p <-chan []byte) {
	for {
		select {
		case _, ok := <-p:
			if !ok {
				return
			}
		default:
			return
		}
	}
}

func rest(ctx context.Context, p <-chan []byte, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
	drop(p)
}

// reason tells a server that is not there from one that says no.
func reason(err error) string {
	s := strings.ToLower(err.Error())
	switch {
	case strings.Contains(s, "passphrase") || strings.Contains(s, "secret"):
		return "password"
	case strings.Contains(s, "reject"):
		return "refused"
	case strings.Contains(s, "no such host") || strings.Contains(s, "lookup"):
		return "name"
	}
	return "silent"
}
