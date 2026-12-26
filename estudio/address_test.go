package estudio

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestParseAddress(t *testing.T) {
	for in, want := range map[string]target{
		"srt://tv.example:7000?latency=1000000&streamid=sala":                                  {kind: "srt", server: "tv.example:7000", latency: 1000, stream: "sala"},
		"srtla://tv.example:5000?streamid=sala&passphrase=abcdefghij&latency=3000&pbkeylen=32": {kind: "srtla", server: "tv.example:5000", latency: 3000, stream: "sala", pass: "abcdefghij", keyLen: 32},
		"srt://10.0.0.1:9000?streamid=%23%21%3A%3Ar%3Dsala":                                    {kind: "srt", server: "10.0.0.1:9000", latency: 500, stream: "#!::r=sala"},
		" rtmp://tv.example/live/clave ":                                                       {kind: "rtmp", server: "tv.example:1935", url: "rtmp://tv.example/live", key: "clave"},
		"rtmps://tv.example:444/app/x?y=1":                                                     {kind: "rtmp", server: "tv.example:444", url: "rtmps://tv.example:444/app", key: "x?y=1"},
	} {
		if g, err := parseAddress(in); err != nil || g != want {
			t.Errorf("%s: %+v %v", in, g, err)
		}
	}
	for _, bad := range []string{"", "hola", "http://x/y", "srt://x", "srt://x:0", "srtla://x:1?latency=5", "srt://x:1?passphrase=corta", "srt://x:1?pbkeylen=17", "rtmp://x/app", "rtmp://x/app/"} {
		if _, err := parseAddress(bad); !errors.Is(err, ErrAddress) {
			t.Errorf("%q was taken", bad)
		}
	}
}

func TestSettingsSurvive(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a", "estudio.json")
	s, err := Load(p)
	if err != nil || len(s.Takes) != 1 || s.Program != "wait" {
		t.Fatalf("%+v %v", s, err)
	}
	s.Takes = append(s.Takes, Take{ID: "x", Name: "Cámara", Kind: KindCamera, Device: "d"})
	s.Program = "x"
	if err := save(p, s); err != nil {
		t.Fatal(err)
	}
	if s, err = Load(p); err != nil || s.Program != "x" || len(s.Takes) != 2 {
		t.Fatalf("%+v %v", s, err)
	}
	// What is on air is gone from the file, and so is the waiting screen.
	os.WriteFile(p, []byte(`{"program":"zz","preview":"","takes":[],"fadeMs":9,"output":{"height":5,"kbps":1}}`), 0o600)
	if s, err = Load(p); err != nil || s.Program != "wait" || s.Preview != "wait" || len(s.Takes) != 1 || s.FadeMs != 100 || s.Output.Height != 1080 || s.Output.Kbps != 800 {
		t.Fatalf("%+v %v", s, err)
	}
	os.WriteFile(p, []byte(`{"takes":`), 0o600)
	if s, err = Load(p); err == nil || len(s.Takes) != 1 {
		t.Fatalf("a broken file: %+v %v", s, err)
	}
}

func TestCheckTake(t *testing.T) {
	s := defaults()
	s.Takes = append(s.Takes, Take{ID: "a", Kind: KindCamera}, Take{ID: "b", Kind: KindMix})
	f := filepath.Join(t.TempDir(), "x.png")
	os.WriteFile(f, []byte("x"), 0o600)
	good := []Take{{Name: "A", Kind: KindCamera, Device: "1"}, {Name: "B", Kind: KindImage, File: f}, {Name: "C", Kind: KindMix, Layout: "side", Parts: []string{"a", "wait"}}, {Name: "D", Kind: KindPhone}}
	bad := []Take{{Name: " ", Kind: KindPhone}, {Name: "A", Kind: KindCamera}, {Name: "A", Kind: "x"}, {Name: "A", Kind: KindVideo, File: "x.mp4"}, {Name: "A", Kind: KindVideo, File: f + "z"},
		{Name: "A", Kind: KindMix, Layout: "side", Parts: []string{"a"}}, {Name: "A", Kind: KindMix, Layout: "side", Parts: []string{"a", "b"}}, {Name: "A", Kind: KindMix, Layout: "side", Parts: []string{"a", "q"}}, {Name: "A", Kind: KindMix, Layout: "zz"}}
	for _, k := range good {
		if err := s.check(&k); err != nil {
			t.Errorf("%+v: %v", k, err)
		}
	}
	for _, k := range bad {
		if s.check(&k) == nil {
			t.Errorf("%+v was taken", k)
		}
	}
}
