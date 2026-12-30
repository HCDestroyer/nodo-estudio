package estudio

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestTheAddressOfAServer(t *testing.T) {
	for in, want := range map[string]string{
		" https://tv.example ":                         "https://tv.example",
		"tv.example:8443":                              "https://tv.example:8443",
		"http://10.0.0.1:8880/#/restream/destinations": "http://10.0.0.1:8880",
		"https://ana:secreta@tv.example":               "",
		"srtla://tv.example:5000":                      "",
		"file:///c:/a":                                 "",
		"":                                             "",
	} {
		if got, err := parseServer(in); got != want || (err == nil) != (want != "") {
			t.Errorf("%q: %q %v", in, got, err)
		}
	}
}

// panel is a server where somebody signs in.
func panel(t *testing.T, two bool, studios int) (*httptest.Server, *[]string) {
	asked := &[]string{}
	v := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		what := r.Method + strings.TrimPrefix(r.URL.Path, "/api/v1")
		*asked = append(*asked, what)
		b, _ := io.ReadAll(r.Body)
		var in map[string]any
		_ = json.Unmarshal(b, &in)
		answer := func(code int, v any) { w.WriteHeader(code); _ = json.NewEncoder(w).Encode(v) }
		key := r.Header.Get("Authorization")
		switch {
		case what == "POST/auth/login" && in["username"] == "nadie":
			answer(403, nil)
		case what == "POST/auth/login" && in["username"] == "prisa":
			answer(429, nil)
		case what == "POST/auth/login" && in["password"] != "buena":
			answer(401, nil)
		case what == "POST/auth/login" && two:
			answer(200, map[string]any{"needs2fa": true, "challenge": "reto"})
		case what == "POST/auth/login/2fa" && (in["code"] != "123456" || in["challenge"] != "reto"):
			answer(401, nil)
		case what == "POST/auth/login", what == "POST/auth/login/2fa":
			answer(200, map[string]any{"token": "sesion"})
		case what == "POST/restream/studios" && key == "Bearer sesion":
			answer(studios, map[string]any{"key": "llave", "studio": map[string]any{"edit": true, "whole": true, "state": "off",
				"broadcasts": []map[string]any{{"id": "b1", "name": "Noticias", "state": "off"}}}})
		case what == "POST/auth/logout" && key == "Bearer sesion":
			answer(200, nil)
		default:
			answer(404, nil)
		}
	}))
	t.Cleanup(v.Close)
	return v, asked
}

func TestSigningInFromTheStudio(t *testing.T) {
	ctx := context.Background()
	v, asked := panel(t, false, 201)
	n := newNodo(NodoLink{}, nil)
	for _, c := range []struct {
		user, password string
		want           error
	}{{"ana", "mala", ErrNodoUser}, {"nadie", "buena", ErrNodoRole}, {"prisa", "buena", ErrNodoWait}} {
		if err := n.sign(ctx, v.URL, c.user, c.password, ""); !errors.Is(err, c.want) || n.state() != nil {
			t.Errorf("%s: %v", c.user, err)
		}
	}
	*asked = nil
	if err := n.sign(ctx, v.URL+"/#/restream", "ana", "buena", ""); err != nil {
		t.Fatal(err)
	}
	if want := []string{"POST/auth/login", "POST/restream/studios", "POST/auth/logout"}; !slices.Equal(*asked, want) {
		t.Errorf("asked %v", *asked)
	}
	link, _ := n.get()
	if link.Key != "llave" || link.Server != v.URL {
		t.Errorf("link %+v", link)
	}
	if st := n.state(); !st.Edit || !st.Whole || st.ID != "" || len(st.Broadcasts) != 1 {
		t.Errorf("state %+v", st)
	}
	if b, _ := json.Marshal(link); bytes.Contains(b, []byte("buena")) || bytes.Contains(b, []byte("sesion")) {
		t.Error("the password or the session were kept")
	}
}

func TestSigningInWithTheCodeOfThePhone(t *testing.T) {
	ctx := context.Background()
	v, _ := panel(t, true, 201)
	n := newNodo(NodoLink{}, nil)
	for code, want := range map[string]error{"": ErrNodoTwo, "000000": ErrNodoWrong} {
		if err := n.sign(ctx, v.URL, "ana", "buena", code); !errors.Is(err, want) || n.state() != nil {
			t.Errorf("%q: %v", code, err)
		}
	}
	if err := n.sign(ctx, v.URL, "ana", "buena", " 123456 "); err != nil {
		t.Error(err)
	}
}

// Whatever happens after signing in, the session of the panel does not stay open.
func TestTheSessionEndsWhenItCannotBeJoined(t *testing.T) {
	for code, want := range map[int]error{404: ErrNodoOld, 405: ErrNodoOld, 403: ErrNodoRole, 500: ErrNodoSilent} {
		v, asked := panel(t, false, code)
		n := newNodo(NodoLink{}, nil)
		if err := n.sign(context.Background(), v.URL, "ana", "buena", ""); !errors.Is(err, want) || n.state() != nil {
			t.Errorf("%d: %v", code, err)
		}
		if !slices.Contains(*asked, "POST/auth/logout") {
			t.Errorf("%d: the session stays open", code)
		}
	}
}

// Only what is changed goes to the server: the rest would undo what somebody else changed meanwhile.
func TestOnlyWhatChangesIsSent(t *testing.T) {
	var got []string
	v := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got = append(got, r.Method+strings.TrimPrefix(r.URL.Path, "/api/v1/studio")+string(b))
		_, _ = w.Write([]byte("{\"edit\":true}"))
	}))
	defer v.Close()
	s := &Studio{nodo: newNodo(NodoLink{Server: v.URL, Key: "llave"}, nil)}
	clip, key := "", "clave"
	for _, err := range []error{
		s.NodoSet(NodoChange{Clip: &clip}),
		s.NodoSet(NodoChange{Quality: &NodoQuality{Mode: "auto", Height: 1080}}),
		s.NodoSet(NodoChange{Targets: []NodoTargetChange{{ID: "yt", Same: true}}, Add: []string{"fb"}}),
		s.NodoTarget("yt", false),
		s.NodoServer("", "youtube", "Canal", "rtmps://a.example/live2", &key),
		s.NodoServer("yt/1", "", "Canal", "rtmps://a.example/live2", nil),
		s.NodoServerOut("yt"),
	} {
		if err != nil {
			t.Error(err)
		}
	}
	want := []string{
		`PUT{"clip":""}`,
		`PUT{"quality":{"mode":"auto","height":1080}}`,
		`PUT{"targets":[{"id":"yt","same":true}],"add":["fb"]}`,
		`PUT{"targets":[{"id":"yt","off":true}]}`,
		`POST/targets{"key":"clave","name":"Canal","platform":"youtube","url":"rtmps://a.example/live2"}`,
		`PUT/targets/yt/1{"name":"Canal","url":"rtmps://a.example/live2"}`,
		`DELETE/targets/yt`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("sent:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestThePictureWithoutASignal(t *testing.T) {
	dir := t.TempDir()
	save := func(name string, w, h int) string {
		pic := image.NewNRGBA(image.Rect(0, 0, w, h)) // clear, but for a corner
		for x := range w / 2 {
			for y := range h / 2 {
				pic.Set(x, y, color.NRGBA{255, 0, 0, 255})
			}
		}
		var b bytes.Buffer
		_ = png.Encode(&b, pic)
		f := filepath.Join(dir, name)
		_ = os.WriteFile(f, b.Bytes(), 0o600)
		return f
	}
	for _, c := range [][4]int{{4000, 3000, 1440, 1080}, {640, 360, 640, 360}, {1000, 4000, 270, 1080}, {3, 3, 16, 16}} {
		b, err := waitingPicture(save("a.png", c[0], c[1]))
		if err != nil {
			t.Fatal(err)
		}
		pic, err := jpeg.Decode(bytes.NewReader(b))
		if err != nil || pic.Bounds().Dx() != c[2] || pic.Bounds().Dy() != c[3] {
			t.Errorf("%v: %v %v", c, pic.Bounds(), err)
			continue
		}
		if r, _, _, _ := pic.At(c[2]-1, c[3]-1).RGBA(); r > 0x1800 {
			t.Errorf("%v: what is clear is not black: %x", c, r)
		}
	}
	text := filepath.Join(dir, "no.png")
	_ = os.WriteFile(text, []byte("esto no es una imagen"), 0o600)
	if _, err := waitingPicture(text); !errors.Is(err, ErrInvalid) {
		t.Errorf("something else: %v", err)
	}
	if _, err := waitingPicture(filepath.Join(dir, "falta.png")); !errors.Is(err, ErrNotFound) {
		t.Errorf("no file: %v", err)
	}
	if _, err := waitingPicture(save("b.png", 12000, 9000)); !errors.Is(err, ErrBig) {
		t.Errorf("too big: %v", err)
	}
}
