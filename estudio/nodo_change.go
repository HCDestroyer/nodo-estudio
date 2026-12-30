package estudio

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"golang.org/x/image/draw"
)

// What is changed in the server from here, so that nobody has to open its panel in the middle of a program.

// nodoDo asks the server for something, and does not wait for it more than a while.
func (s *Studio) nodoDo(method, path string, body any) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return s.nodo.do(ctx, method, path, body)
}

// parseServer reads the address of a server, or of any page of its panel.
func parseServer(s string) (string, error) {
	s = strings.TrimSpace(s)
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Hostname() == "" || u.Scheme != "http" && u.Scheme != "https" || u.User != nil {
		return "", ErrAddress
	}
	return u.Scheme + "://" + u.Host, nil
}

// sign opens a session with the account of the panel, changes it for a key of this studio and ends it. Neither the
// name nor the password are kept.
func (n *nodo) sign(ctx context.Context, address, user, password, two string) error {
	server, err := parseServer(address)
	if err != nil {
		return err
	}
	var in struct {
		Token     string `json:"token"`
		Needs2FA  bool   `json:"needs2fa"`
		Challenge string `json:"challenge"`
	}
	enter := func(path string, body any, bad error) error {
		code, b, err := n.send(ctx, http.MethodPost, server+"/api/v1/auth/login"+path, "", body)
		switch {
		case err != nil:
			return err
		case code == http.StatusUnauthorized:
			return bad
		case code == http.StatusForbidden:
			return ErrNodoRole
		case code == http.StatusTooManyRequests:
			return ErrNodoWait
		case code != http.StatusOK || json.Unmarshal(b, &in) != nil:
			return ErrNodoSilent
		}
		return nil
	}
	if err := enter("", map[string]string{"username": user, "password": password}, ErrNodoUser); err != nil {
		return err
	}
	if in.Needs2FA && in.Token == "" {
		if strings.TrimSpace(two) == "" {
			return ErrNodoTwo
		}
		if err := enter("/2fa", map[string]string{"challenge": in.Challenge, "code": strings.TrimSpace(two)}, ErrNodoWrong); err != nil {
			return err
		}
	}
	if in.Token == "" {
		return ErrNodoSilent
	}
	defer func() { _, _, _ = n.send(ctx, http.MethodPost, server+"/api/v1/auth/logout", in.Token, nil) }()
	name, _ := os.Hostname()
	code, b, err := n.send(ctx, http.MethodPost, server+"/api/v1/restream/studios", in.Token, map[string]string{"name": name})
	var got struct {
		Key    string     `json:"key"`
		Studio nodoAnswer `json:"studio"`
	}
	switch {
	case err != nil:
		return err
	case code == http.StatusForbidden:
		return ErrNodoRole
	case code == http.StatusNotFound || code == http.StatusMethodNotAllowed:
		return ErrNodoOld
	case code != http.StatusCreated || json.Unmarshal(b, &got) != nil || got.Key == "":
		return ErrNodoSilent
	}
	n.join(NodoLink{Server: server, Key: got.Key}, got.Studio)
	return nil
}

// SignNodo connects the studio with the account that a person has in the panel.
func (s *Studio) SignNodo(address, user, password, two string) error {
	if s.State().Air != nil {
		return ErrOnAir
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	old, _ := s.nodo.get()
	if err := s.nodo.sign(ctx, address, strings.TrimSpace(user), password, two); err != nil {
		return err
	}
	if old.Key != "" { // the one of a link, that is no longer used
		_ = s.nodo.ask(ctx, old, http.MethodDelete, "", nil, nil)
	}
	s.keepNodo()
	return nil
}

// NodoUse goes to another broadcast of the person who signed in.
func (s *Studio) NodoUse(id string) error {
	if s.State().Air != nil {
		return ErrOnAir
	}
	return s.nodoDo(http.MethodPost, "/use", map[string]string{"id": id})
}

// NodoNew makes a broadcast from a channel of the server that waits for a signal, and goes to it.
func (s *Studio) NodoNew(name, channel string) error {
	if s.State().Air != nil {
		return ErrOnAir
	}
	return s.nodoDo(http.MethodPost, "/broadcasts", map[string]string{"name": name, "channel": channel})
}

// NodoRun opens or closes the destinations now, whether the program is on air or not: without a signal, they get what
// the server has for that.
func (s *Studio) NodoRun(on bool) error {
	path := "/stop"
	if on {
		path = "/start"
	}
	s.nodo.mu.Lock()
	s.nodo.open, s.nodo.shut = false, false // this is the last word
	s.nodo.mu.Unlock()
	return s.nodoDo(http.MethodPost, path, nil)
}

// NodoChange is what is changed of the broadcast; what does not come stays.
type NodoChange struct {
	Name    *string            `json:"name,omitempty"`
	Privacy *string            `json:"privacy,omitempty"`
	Quality *NodoQuality       `json:"quality,omitempty"`
	Clip    *string            `json:"clip,omitempty"`
	Text    *string            `json:"text,omitempty"`
	Targets []NodoTargetChange `json:"targets,omitempty"`
	Add     []string           `json:"add,omitempty"`
	Remove  []string           `json:"remove,omitempty"`
}

// NodoTargetChange is what is changed of one of its destinations.
type NodoTargetChange struct {
	ID      string       `json:"id"`
	Title   *string      `json:"title,omitempty"`
	Quality *NodoQuality `json:"quality,omitempty"`
	Same    bool         `json:"same,omitempty"` // the quality of the broadcast again
}

func (s *Studio) NodoSet(c NodoChange) error { return s.nodoDo(http.MethodPut, "", c) }

// NodoClip gives the server a picture of this computer, for when there is no signal.
func (s *Studio) NodoClip(file string) error {
	b, err := waitingPicture(file)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	return s.nodo.do(ctx, http.MethodPost, "/clip", b)
}

// waitingPicture is a picture as the server takes it: no bigger than 1920 by 1080, over black where it has holes.
func waitingPicture(file string) ([]byte, error) {
	if err := checkSize(file); err != nil {
		return nil, err
	}
	f, err := os.Open(file)
	if err != nil {
		return nil, ErrNotFound
	}
	defer f.Close()
	if c, _, err := image.DecodeConfig(f); err != nil {
		return nil, ErrInvalid
	} else if c.Width*c.Height > 100e6 { // it would take the memory of the program on air
		return nil, ErrBig
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	pic, _, err := image.Decode(f)
	if err != nil {
		return nil, ErrInvalid
	}
	b := pic.Bounds()
	at := inside(box{0, 0, 1920, 1080}, float64(b.Dx()), float64(b.Dy()))
	w, h := max(int(at[2]), 16), max(int(at[3]), 16)
	if b.Dx() <= w && b.Dy() <= h {
		w, h = max(b.Dx(), 16), max(b.Dy(), 16)
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(out, out.Bounds(), image.Black, image.Point{}, draw.Src)
	draw.CatmullRom.Scale(out, out.Bounds(), pic, b, draw.Over, nil)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: 92}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// NodoWords changes the title and the description everywhere the server sends to.
func (s *Studio) NodoWords(title, description string) error {
	return s.nodoDo(http.MethodPut, "", map[string]any{"title": title, "description": description})
}

// NodoTarget turns a destination on or off.
func (s *Studio) NodoTarget(id string, on bool) error {
	return s.nodoDo(http.MethodPut, "", map[string]any{"targets": []map[string]any{{"id": id, "off": !on}}})
}

// NodoServer adds to the broadcast a platform or a server, by its address and its key, or changes one. Without a key, the one the server has stays.
func (s *Studio) NodoServer(id, platform, name, address string, key *string) error {
	body := map[string]any{"name": name, "url": address}
	if platform != "" { // the servers before 0.19 do not know it
		body["platform"] = platform
	}
	if key != nil {
		body["key"] = *key
	}
	if id == "" {
		return s.nodoDo(http.MethodPost, "/targets", body)
	}
	return s.nodoDo(http.MethodPut, "/targets/"+url.PathEscape(id), body)
}

// NodoServerOut removes a server from the broadcast.
func (s *Studio) NodoServerOut(id string) error {
	return s.nodoDo(http.MethodDelete, "/targets/"+url.PathEscape(id), nil)
}
