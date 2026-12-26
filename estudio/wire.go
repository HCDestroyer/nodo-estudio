package estudio

import (
	"context"
	"encoding/binary"
	"math/rand/v2"
	"net"
	"time"

	"golang.org/x/net/ipv4"
)

// newWire takes the program from the engine and leaves it in the network by UDP, plain or as RTP. Nobody answers there: it
// is not known whether it arrives.
func newWire(t target) (*courier, error) {
	in, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return nil, err
	}
	_ = in.SetReadBuffer(8 << 20)
	ctx, cancel := context.WithCancel(context.Background())
	k := &courier{in: in, server: t.server, cancel: cancel, done: make(chan struct{})}
	k.why.Store("")
	go k.throw(ctx, t)
	return k, nil
}

// wire opens the way out. A group needs to know by which network it goes and how many routers it may cross.
func (t target) wire(ctx context.Context) (net.Conn, error) {
	d := net.Dialer{}
	ip := net.ParseIP(t.local)
	if ip != nil {
		d.LocalAddr = &net.UDPAddr{IP: ip}
	}
	c, err := d.DialContext(ctx, "udp4", t.server)
	if err != nil {
		return nil, err
	}
	u := c.(*net.UDPConn)
	_ = u.SetWriteBuffer(4 << 20)
	if u.RemoteAddr().(*net.UDPAddr).IP.IsMulticast() {
		p := ipv4.NewPacketConn(u)
		_ = p.SetMulticastTTL(t.ttl)
		_ = p.SetMulticastLoopback(true)
		if all, err := net.Interfaces(); err == nil && ip != nil {
			for _, x := range all {
				addrs, _ := x.Addrs()
				for _, a := range addrs {
					if n, ok := a.(*net.IPNet); ok && n.IP.Equal(ip) {
						_ = p.SetMulticastInterface(&x)
					}
				}
			}
		}
	}
	return c, nil
}

func (k *courier) throw(ctx context.Context, t target) {
	defer close(k.done)
	defer k.in.Close()
	packets := make(chan []byte, 4096)
	go k.read(packets)
	head := make([]byte, 12, 1500)
	head[0], head[1] = 0x80, 33 // MPEG-TS
	binary.BigEndian.PutUint32(head[8:], rand.Uint32())
	seq, zero := uint16(rand.Uint32()), time.Now()
	for ctx.Err() == nil {
		c, err := t.wire(ctx)
		if err != nil {
			k.why.Store(reason(err))
			rest(ctx, packets, again)
			continue
		}
		k.up.Store(true)
		k.why.Store("")
		k.conns.Add(1)
		stop := context.AfterFunc(ctx, func() { c.Close() })
		for failed := 0; failed < 200 && ctx.Err() == nil; {
			var b []byte
			select {
			case <-ctx.Done():
			case b = <-packets:
			}
			if len(b) == 0 {
				continue
			}
			out := b
			if t.kind == "rtp" {
				seq++
				binary.BigEndian.PutUint16(head[2:], seq)
				binary.BigEndian.PutUint32(head[4:], uint32(time.Since(zero).Microseconds()*9/100))
				out = append(head[:12], b...)
			}
			if _, err := c.Write(out); err != nil { // nobody listens there yet, or the network is gone
				failed++
				k.lost.Add(1)
				continue
			}
			failed = 0
			k.sent.Add(uint64(len(b)))
		}
		stop()
		c.Close()
		k.up.Store(false)
		if ctx.Err() == nil {
			k.why.Store("cut")
			rest(ctx, packets, again)
		}
	}
}
