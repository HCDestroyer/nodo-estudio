package estudio

import (
	"net"
	"net/url"
	"strconv"
	"strings"

	"nodo/estudio/motor"
)

// stream is a signal of the network that comes in as a take.
type stream struct {
	input   string // as the engine wants it
	format  string // when it cannot be guessed
	options string
	waits   bool // it is the other side that sends to this computer
}

// parseStream reads the address of a signal: srt, udp, rtp, rtsp, rtmp, or http for HLS and the like. Nothing else goes to
// the engine: it would also open files, and its RIST library brings the whole program down when a port is busy. The latency of SRT is in milliseconds.
func parseStream(s string) (stream, error) {
	s = strings.TrimSpace(s)
	u, err := url.Parse(s)
	if err != nil || len(s) > 2000 || strings.ContainsAny(s, "\r\n\t\"'<>\\ |") {
		return stream{}, ErrAddress
	}
	if strings.EqualFold(u.Scheme, "srtla") {
		return stream{}, ErrJoined
	}
	scheme, host, q := strings.ToLower(u.Scheme), u.Hostname(), u.Query()
	port, _ := strconv.Atoi(u.Port())
	hasPort := port > 0 && port < 65536
	at := net.JoinHostPort(host, u.Port())
	local := ""
	if v := q.Get("localaddr"); v != "" {
		if net.ParseIP(v) == nil {
			return stream{}, ErrAddress
		}
		local = "&localaddr=" + v
	}
	switch scheme {
	case "srt":
		mode := q.Get("mode")
		if mode == "" && (host == "" || host == "0.0.0.0") {
			mode = "listener"
		}
		if host == "" && mode == "listener" {
			host = "0.0.0.0"
		}
		if !hasPort || host == "" || mode != "" && mode != "listener" && mode != "caller" {
			return stream{}, ErrAddress
		}
		q.Del("mode")
		t, err := parseAddress((&url.URL{Scheme: "srt", Host: net.JoinHostPort(host, u.Port()), RawQuery: q.Encode()}).String())
		if err != nil || strings.ContainsAny(t.pass, "&+%=?#") {
			return stream{}, ErrAddress
		}
		in := "srt://" + t.server + "?latency=" + strconv.Itoa(t.latency*1000)
		if mode == "listener" {
			in += "&mode=listener"
		}
		if t.pass != "" {
			in += "&passphrase=" + t.pass
		}
		if t.keyLen != 0 {
			in += "&pbkeylen=" + strconv.Itoa(t.keyLen)
		}
		if t.stream != "" {
			in += "&streamid=" + strings.ReplaceAll(url.QueryEscape(t.stream), "+", "%20")
		}
		return stream{input: in, format: "mpegts", waits: mode == "listener"}, nil
	case "udp":
		if !hasPort {
			return stream{}, ErrAddress
		}
		return stream{input: "udp://" + at + "?fifo_size=50000&overrun_nonfatal=1&buffer_size=4194304&reuse=1" + local, format: "mpegts", waits: true}, nil
	case "rtp":
		if !hasPort {
			return stream{}, ErrAddress
		}
		return stream{input: "rtp://" + at + "?buffer_size=4194304" + local, options: "protocol_whitelist=rtp,udp", waits: true}, nil
	case "rtsp", "rtsps":
		if host == "" {
			return stream{}, ErrAddress
		}
		return stream{input: s, options: "rtsp_transport=tcp"}, nil // UDP loses packets, and home routers block it
	case "rtmp", "rtmps", "http", "https":
		if host == "" {
			return stream{}, ErrAddress
		}
		return stream{input: s}, nil
	}
	return stream{}, ErrAddress
}

func (t Take) streamSettings() motor.Settings {
	x, _ := parseStream(t.URL)
	set := motor.Settings{"is_local_file": false, "input": x.input, "input_format": x.format, "ffmpeg_options": x.options, "hw_decode": true, "reconnect_delay_sec": 2,
		"restart_on_activate": false, "clear_on_media_end": true, "buffering_mb": 2}
	return set
}
