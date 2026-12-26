//go:build windows

package estudio

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func freeUDP(t *testing.T) int {
	c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	return c.LocalAddr().(*net.UDPAddr).Port
}

// send plays a clip to somewhere, again and again.
func send(t *testing.T, args ...string) *exec.Cmd {
	c := exec.Command("ffmpeg", append([]string{"-v", "error", "-re", "-stream_loop", "-1", "-i", clip("tono.mp4"), "-c", "copy"}, args...)...)
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Process.Kill(); _ = c.Wait() })
	return c
}

// camera is a network camera: it answers by RTSP and sends, inside the same connection, what comes to a port.
func camera(t *testing.T, from int) string {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				for r := bufio.NewReader(c); ; {
					q, err := http.ReadRequest(bufio.NewReader(io.MultiReader(strings.NewReader(""), rtspHead(r))))
					if err != nil {
						return
					}
					head := "RTSP/1.0 200 OK\r\nCSeq: " + q.Header.Get("CSeq") + "\r\nSession: 1\r\n"
					switch q.Method {
					case "OPTIONS":
						fmt.Fprint(c, head+"Public: DESCRIBE, SETUP, PLAY, TEARDOWN\r\n\r\n")
					case "DESCRIBE":
						sdp := "v=0\r\no=- 0 0 IN IP4 127.0.0.1\r\ns=x\r\nc=IN IP4 0.0.0.0\r\nt=0 0\r\nm=video 0 RTP/AVP 33\r\na=control:one\r\n"
						fmt.Fprintf(c, "%sContent-Type: application/sdp\r\nContent-Length: %d\r\n\r\n%s", head, len(sdp), sdp)
					case "SETUP":
						fmt.Fprint(c, head+"Transport: RTP/AVP/TCP;unicast;interleaved=0-1\r\n\r\n")
					case "PLAY":
						fmt.Fprint(c, head+"\r\n")
						u, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: from})
						if err != nil {
							return
						}
						defer u.Close()
						for b := make([]byte, 2000); ; {
							n, err := u.Read(b[4:])
							if err != nil {
								return
							}
							b[0], b[1] = '$', 0
							binary.BigEndian.PutUint16(b[2:], uint16(n))
							if _, err := c.Write(b[:4+n]); err != nil {
								return
							}
						}
					default:
						fmt.Fprint(c, head+"\r\n")
					}
				}
			}()
		}
	}()
	return "rtsp://" + ln.Addr().String() + "/cam"
}

// rtspHead reads one question and gives it as HTTP, that is written the same way.
func rtspHead(r *bufio.Reader) io.Reader {
	var b strings.Builder
	for {
		l, err := r.ReadString('\n')
		if err != nil {
			return strings.NewReader("")
		}
		b.WriteString(strings.Replace(l, " RTSP/1.0", " HTTP/1.1", 1))
		if l == "\r\n" {
			return strings.NewReader(b.String())
		}
	}
}

func TestSignalsComeIn(t *testing.T) {
	s := engine(t, defaults())
	at := func(p int) string { return fmt.Sprintf("127.0.0.1:%d", p) }
	hls := t.TempDir()
	web := httptest.NewServer(http.FileServer(http.Dir(hls)))
	defer web.Close()
	send(t, "-f", "hls", "-hls_time", "1", "-hls_list_size", "4", "-hls_flags", "delete_segments", filepath.Join(hls, "a.m3u8"))
	srt1, srt2, udp, rtp, rtmp, cam := freeUDP(t), freeUDP(t), freeUDP(t), freeUDP(t), freeUDP(t), freeUDP(t)
	send(t, "-f", "mpegts", "srt://"+at(srt1)+"?mode=listener")
	udpSender := send(t, "-f", "mpegts", "udp://"+at(udp)+"?pkt_size=1316")
	rtpSender := send(t, "-f", "rtp_mpegts", "rtp://"+at(rtp))
	send(t, "-f", "flv", "-listen", "1", "rtmp://"+at(rtmp)+"/live/x")
	send(t, "-f", "rtp_mpegts", "rtp://"+at(cam))
	ids := map[string]string{}
	for name, url := range map[string]string{
		"srt": "srt://" + at(srt1), "srt that waits": "srt://" + at(srt2) + "?mode=listener&passphrase=una-clave-larga&streamid=%23!::r=sala",
		"udp": "udp://" + at(udp) + "?localaddr=127.0.0.1", "rtp": "rtp://" + at(rtp) + "?localaddr=127.0.0.1",
		"hls": web.URL + "/a.m3u8", "rtmp": "rtmp://" + at(rtmp) + "/live/x", "rtsp": camera(t, cam),
	} {
		k, err := s.AddTake(Take{Name: name, Kind: KindStream, URL: url, Sound: true})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		ids[name] = k.ID
	}
	time.Sleep(time.Second)
	send(t, "-f", "mpegts", "srt://"+at(srt2)+"?mode=caller&passphrase=una-clave-larga&streamid=%23!::r=sala")
	began := time.Now()
	missing := map[string]bool{}
	for n := range ids {
		missing[n] = true
	}
	for len(missing) > 0 && time.Since(began) < 18*time.Second {
		has, lev := s.State().Has, s.Levels()
		for n := range missing {
			if has[ids[n]] && lev[ids[n]] != 0 {
				t.Logf("%s in %v", n, time.Since(began).Round(100*time.Millisecond))
				delete(missing, n)
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	if len(missing) > 0 {
		t.Errorf("without picture or sound: %v", missing)
	}
	// Those that just go quiet are noticed, and come back. One changes its address.
	_ = udpSender.Process.Kill()
	_ = rtpSender.Process.Kill()
	until(t, "the signals that ended are seen", 9*time.Second, func() bool { h := s.State().Has; return !h[ids["udp"]] && !h[ids["rtp"]] })
	send(t, "-f", "rtp_mpegts", "rtp://"+at(rtp))
	until(t, "the signal is back", 14*time.Second, func() bool { return s.State().Has[ids["rtp"]] })
	k := *s.set.take(ids["udp"])
	k.URL = web.URL + "/a.m3u8"
	if err := s.ChangeTake(k); err != nil {
		t.Fatal(err)
	}
	until(t, "the new address", 9*time.Second, func() bool { return s.State().Has[ids["udp"]] })
}

func TestSignalsGoOut(t *testing.T) {
	set := defaults()
	set.Output.RecordOnAir = false
	s := engine(t, set)
	k, err := s.AddTake(Take{Name: "a", Kind: KindVideo, File: clip("tono.mp4"), Loop: true, Sound: true})
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Go(k.ID, true)
	dir := t.TempDir()
	var mu sync.Mutex
	pieces := 0
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		defer mu.Unlock()
		if r.Method == http.MethodPut || r.Method == http.MethodPost {
			_ = os.WriteFile(filepath.Join(dir, filepath.Base(r.URL.Path)), b, 0o600)
			pieces++
		}
	}))
	defer web.Close()
	for _, kind := range []string{"udp", "rtp", "hls"} {
		p := freeUDP(t) &^ 1
		out := filepath.Join(dir, kind+".ts")
		to := fmt.Sprintf("%s://127.0.0.1:%d", kind, p)
		from := map[string]string{"udp": to + "?localaddr=127.0.0.1", "rtp": to + "?localaddr=127.0.0.1"}[kind]
		if kind == "hls" {
			to, out = web.URL+"/subida/out.m3u8", filepath.Join(dir, "out.m3u8")
		}
		o := s.State().Output
		o.Address = to
		if err := s.SetOutput(o); err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		var get *exec.Cmd
		if from != "" {
			get = exec.Command("ffmpeg", "-v", "error", "-protocol_whitelist", "file,udp,rtp", "-probesize", "1M", "-i", from, "-t", "3", "-c", "copy", "-y", out)
			if err := get.Start(); err != nil {
				t.Fatal(err)
			}
			time.Sleep(300 * time.Millisecond)
		}
		if err := s.StartAir(); err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		until(t, kind+" gives", 6*time.Second, func() bool { a := s.State().Air; return a != nil && a.Mbps > 1 && a.Broken == 0 })
		if get != nil {
			done := make(chan error, 1)
			go func() { done <- get.Wait() }()
			select {
			case <-done:
			case <-time.After(9 * time.Second):
				_ = get.Process.Kill()
				t.Errorf("%s: it does not arrive", kind)
			}
		} else {
			until(t, "the pieces", 9*time.Second, func() bool { mu.Lock(); defer mu.Unlock(); return pieces > 5 })
		}
		s.StopAir()
		if kind == "hls" {
			time.Sleep(time.Second)
		}
		if g := probe(t, out); !strings.Contains(g, "h264") || !strings.Contains(g, "aac") || !strings.Contains(g, "1920") {
			t.Errorf("%s: %s", kind, g)
		} else {
			t.Logf("%s: %s", kind, strings.Join(strings.Fields(g), " "))
		}
	}
}

// What does not answer, answers something else or has its port taken leaves a take without picture, never a studio that falls.
func TestSignalsThatAreNotThere(t *testing.T) {
	s := engine(t, defaults())
	busy, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	taken := busy.LocalAddr().String()
	odd := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/junk.ts":
			_, _ = w.Write([]byte(strings.Repeat("this is not a video ", 9000)))
		case "/junk.m3u8":
			fmt.Fprint(w, "#EXTM3U\n#EXT-X-TARGETDURATION:1\n#EXTINF:1,\nfile:///c:/windows/win.ini\n#EXTINF:1,\n/none.ts\n")
		case "/cut.ts":
			b, _ := os.ReadFile(clip("tono.mp4"))
			w.Header().Set("Content-Length", "99999999")
			_, _ = w.Write(b[:min(len(b), 200000)])
		default:
			http.NotFound(w, r)
		}
	}))
	defer odd.Close()
	junk := freeUDP(t)
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		c, err := net.Dial("udp4", fmt.Sprintf("127.0.0.1:%d", junk))
		if err != nil {
			return
		}
		defer c.Close()
		for b := make([]byte, 1316); ; time.Sleep(5 * time.Millisecond) {
			for i := range b {
				b[i] = byte(i * 7)
			}
			b[0] = 0x47
			_, _ = c.Write(b)
			select {
			case <-stop:
				return
			default:
			}
		}
	}()
	urls := []string{"srt://127.0.0.1:1", "srt://" + taken + "?mode=listener", "udp://" + taken + "?localaddr=127.0.0.1", "rtp://" + taken + "?localaddr=127.0.0.1", "rtsp://127.0.0.1:1/x", "rtsp://" + strings.TrimPrefix(odd.URL, "http://") + "/x",
		"rtmp://127.0.0.1:1/live/x", "rtmp://" + strings.TrimPrefix(odd.URL, "http://") + "/live/x", odd.URL + "/no.m3u8", odd.URL + "/junk.m3u8", odd.URL + "/junk.ts", odd.URL + "/cut.ts", fmt.Sprintf("udp://127.0.0.1:%d?localaddr=127.0.0.1", junk), "http://nadie.invalid/a.m3u8"}
	var ids []string
	for _, u := range urls {
		k, err := s.AddTake(Take{Name: "x", Kind: KindStream, URL: u, Sound: true})
		if err != nil {
			t.Fatalf("%s: %v", u, err)
		}
		ids = append(ids, k.ID)
	}
	_ = s.Go(ids[0], false)
	time.Sleep(9 * time.Second)
	for i, id := range ids {
		if s.State().Has[id] {
			t.Errorf("%s has a picture", urls[i])
		}
	}
	_ = s.Go("wait", true)
	time.Sleep(time.Second)
	for i, id := range ids {
		began := time.Now()
		if err := s.RemoveTake(id); err != nil {
			t.Error(err)
		}
		if d := time.Since(began); d > 2*time.Second {
			t.Errorf("%s took %v to go", urls[i], d)
		}
	}
}
