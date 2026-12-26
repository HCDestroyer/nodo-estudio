package estudio

import (
	"net"
	"net/url"
	"strconv"
	"strings"
)

// target is an address the program can go to.
type target struct {
	kind    string // srtla, srt, rtmp, udp, rtp or hls
	server  string // host:port
	latency int    // ms, of SRT, as the three that follow
	stream  string
	pass    string
	keyLen  int
	url     string // of RTMP and HLS
	key     string // of RTMP
	ttl     int    // how many routers a group may cross
	local   string // the address of the network it goes out by
}

// parseAddress reads where to send: srtla://…, srt://…, rtmp(s)://…/key, udp://…, rtp://… or http(s)://….m3u8. The latency is in milliseconds.
func parseAddress(s string) (target, error) {
	s = strings.TrimSpace(s)
	u, err := url.Parse(s)
	if err != nil || u.Hostname() == "" {
		return target{}, ErrAddress
	}
	switch strings.ToLower(u.Scheme) {
	case "srtla", "srt":
		port, err := strconv.Atoi(u.Port())
		if err != nil || port < 1 || port > 65535 {
			return target{}, ErrAddress
		}
		q := u.Query()
		t := target{kind: strings.ToLower(u.Scheme), server: net.JoinHostPort(u.Hostname(), u.Port()), latency: 2000}
		if t.kind == "srt" {
			t.latency = 500
		}
		if v := q.Get("latency"); v != "" {
			t.latency, err = strconv.Atoi(v)
			if t.kind == "srt" && t.latency > 30000 { // the programs with FFmpeg inside take microseconds, and so are many given
				t.latency /= 1000
			}
			if err != nil || t.latency < 20 || t.latency > 30000 {
				return target{}, ErrAddress
			}
		}
		t.stream, t.pass = q.Get("streamid"), q.Get("passphrase")
		if n := len(t.pass); n != 0 && (n < 10 || n > 79) || len(t.stream) > 512 {
			return target{}, ErrAddress
		}
		if v := q.Get("pbkeylen"); v != "" {
			if t.keyLen, err = strconv.Atoi(v); err != nil || t.keyLen != 16 && t.keyLen != 24 && t.keyLen != 32 {
				return target{}, ErrAddress
			}
		}
		return t, nil
	case "rtmp", "rtmps":
		i := strings.LastIndexByte(s, '/')
		if strings.Count(strings.Trim(u.Path, "/"), "/") < 1 || i == len(s)-1 {
			return target{}, ErrAddress
		}
		return target{kind: "rtmp", server: hostPort(u), url: s[:i], key: s[i+1:]}, nil
	case "udp", "rtp":
		t := target{kind: strings.ToLower(u.Scheme), server: net.JoinHostPort(u.Hostname(), u.Port()), ttl: 16, local: u.Query().Get("localaddr")}
		if p, err := strconv.Atoi(u.Port()); err != nil || p < 1 || p > 65535 || t.local != "" && net.ParseIP(t.local) == nil {
			return target{}, ErrAddress
		}
		if v := u.Query().Get("ttl"); v != "" {
			if t.ttl, err = strconv.Atoi(v); err != nil || t.ttl < 1 || t.ttl > 255 {
				return target{}, ErrAddress
			}
		}
		return t, nil
	case "http", "https": // the platforms that take HLS are given its pieces one by one
		if !strings.Contains(strings.ToLower(s), ".m3u8") {
			return target{}, ErrAddress
		}
		return target{kind: "hls", server: hostPort(u), url: s}, nil
	}
	return target{}, ErrAddress
}

func hostPort(u *url.URL) string {
	p := u.Port()
	if p == "" {
		switch strings.ToLower(u.Scheme) {
		case "http":
			p = "80"
		case "rtmps", "https":
			p = "443"
		default:
			p = "1935"
		}
	}
	return net.JoinHostPort(u.Hostname(), p)
}
