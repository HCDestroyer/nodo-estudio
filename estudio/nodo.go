package estudio

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

// A Nodo server takes the program to several platforms with a single upload. The studio is connected to one of its
// broadcasts with a link that its panel gives: from then on it changes the title, chooses the destinations, and opens and
// closes them with the air. The keys of the platforms never leave the server.

// NodoLink is what is kept of the connection. The key only opens that broadcast, and the panel can take it away.
type NodoLink struct {
	Server string `json:"server,omitempty"` // https://host:port
	Key    string `json:"key,omitempty"`
	// Given is the address for the signal the server gave last: while the output still has it, it follows the server's.
	Given string `json:"given,omitempty"`
	// Alone leaves the destinations as they are when going on air and off.
	Alone bool `json:"alone,omitempty"`
}

// NodoTarget is a platform the server sends to.
type NodoTarget struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Platform string `json:"platform"`
	Off      bool   `json:"off"`
	Words    bool   `json:"words"` // it takes the title from the server
	Title    string `json:"title"`
	State    string `json:"state"`
	Error    string `json:"error"`
	Viewers  int    `json:"viewers"`
	Counted  bool   `json:"counted"`
	Watch    string `json:"watch"`
	Own      bool   `json:"own"` // a server by its address, that may be changed from here
	URL      string `json:"url"`
	HasKey   bool   `json:"hasKey"`
	// Quality is its own, when it is not the one of the broadcast.
	Quality *NodoQuality `json:"quality,omitempty"`
}

// NodoQuality is how the server sends the picture. What is zero is as it comes.
type NodoQuality struct {
	Mode     string `json:"mode"` // auto, encode or copy
	Height   int    `json:"height,omitempty"`
	Kbps     int    `json:"kbps,omitempty"`
	FPS      int    `json:"fps,omitempty"`
	Vertical bool   `json:"vertical,omitempty"`
}

// NodoOther is a broadcast or a channel of the server, to choose one.
type NodoOther struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	State string `json:"state"`
}

// NodoState is the broadcast as the server last told.
type NodoState struct {
	Server string `json:"server"`
	Alone  bool   `json:"alone"`
	// Trouble is why it cannot be reached: gone (the panel took it away), silent, or "".
	Trouble     string       `json:"trouble"`
	Known       bool         `json:"known"` // it has answered since the program opened
	Name        string       `json:"name"`
	Title       string       `json:"title"`
	Description string       `json:"description"`
	State       string       `json:"state"`
	Error       string       `json:"error"`
	Targets     []NodoTarget `json:"targets"`
	Links       bool         `json:"links"`   // the server takes the signal by several connections
	Takes       bool         `json:"takes"`   // it waits for a signal like the studio's
	Opening     bool         `json:"opening"` // the destinations are still to be opened
	Closing     bool         `json:"closing"` // or to be closed
	// Edit says that the server lets what follows be changed from here: the ones before 0.19 do not.
	Edit    bool        `json:"edit"`
	ID      string      `json:"id"` // "" while no broadcast is chosen
	Quality NodoQuality `json:"quality"`
	Privacy string      `json:"privacy"` // public, unlisted, private or "" for the usual one
	Clip    string      `json:"clip"`    // what plays without a signal: card, a picture of the server, or ""
	Text    string      `json:"text"`    // of the card
	// Whole is that the person signed in: they choose among their broadcasts, their destinations and the channels.
	Whole      bool         `json:"whole"`
	Broadcasts []NodoOther  `json:"broadcasts"`
	Saved      []NodoTarget `json:"saved"`
	Channels   []NodoOther  `json:"channels"`
}

type nodoAnswer struct {
	NodoState
	Receive []string `json:"receive"`
}

var (
	ErrNodoGone   = errors.New("nodo gone")
	ErrNodoCode   = errors.New("nodo code")
	ErrNodoSilent = errors.New("nodo silent")
	ErrNodoTarget = errors.New("nodo target")
	ErrNodoOn     = errors.New("nodo on")
	ErrNodoWait   = errors.New("nodo wait")
	ErrNodoUser   = errors.New("nodo user")  // the name or the password is another
	ErrNodoTwo    = errors.New("nodo two")   // it asks for the code of the phone
	ErrNodoWrong  = errors.New("nodo wrong") // and that one is not
	ErrNodoRole   = errors.New("nodo role")
	ErrNodoOld    = errors.New("nodo old")
)

const (
	nodoEvery = 3 * time.Second
	nodoSlow  = 20 * time.Second // when it does not answer or was taken away
)

// nodo talks with the server. It has its own lock: a server that does not answer never holds the studio.
type nodo struct {
	c    http.Client
	mu   sync.Mutex
	link NodoLink
	st   NodoState
	turn int // changes with the link: an answer to the last one is not taken
	open bool
	shut bool
	wake chan struct{}
	// took is told the address where the signal goes, when the server says another.
	took func(address string)
}

func newNodo(link NodoLink, took func(string)) *nodo {
	n := &nodo{link: link, took: took, wake: make(chan struct{}, 1)}
	n.c = http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return n
}

// parseNodo reads the link of the panel, https://server/estudio/CODE, or an address and a code with a space between.
func parseNodo(s string) (server, code string, err error) {
	s = strings.TrimSpace(s)
	if a, c, ok := strings.Cut(s, " "); ok {
		s = strings.TrimRight(a, "/") + "/estudio/" + strings.TrimSpace(c)
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Hostname() == "" || u.Scheme != "http" && u.Scheme != "https" || u.User != nil {
		return "", "", ErrAddress
	}
	path, code, ok := strings.Cut(u.Path, "/estudio/")
	code = strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(code))
	if !ok || len(code) != 8 || strings.ContainsAny(code, "/?#") {
		return "", "", ErrAddress
	}
	return u.Scheme + "://" + u.Host + path, code, nil
}

// send makes a request to the server and gives what it answered.
func (n *nodo) send(ctx context.Context, method, address, key string, body any) (int, []byte, error) {
	var in io.Reader
	kind := "application/json"
	switch x := body.(type) {
	case nil:
	case []byte: // a picture
		in, kind = bytes.NewReader(x), "application/octet-stream"
	default:
		b, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		in = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, address, in)
	if err != nil {
		return 0, nil, ErrAddress
	}
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	if in != nil {
		req.Header.Set("Content-Type", kind)
	}
	r, err := n.c.Do(req)
	if err != nil {
		return 0, nil, ErrNodoSilent
	}
	defer r.Body.Close()
	b, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return 0, nil, ErrNodoSilent
	}
	return r.StatusCode, b, nil
}

func (n *nodo) ask(ctx context.Context, link NodoLink, method, path string, body, out any) error {
	code, b, err := n.send(ctx, method, link.Server+"/api/v1/studio"+path, link.Key, body)
	switch {
	case err != nil:
		return err
	case code == http.StatusUnauthorized:
		return ErrNodoGone
	case code == http.StatusForbidden:
		return ErrNodoCode
	case code == http.StatusTooManyRequests:
		return ErrNodoWait
	case code == http.StatusConflict:
		return ErrNodoOn
	case code == http.StatusNotFound:
		return ErrNotFound
	case code >= 400 && code < 500:
		if strings.HasSuffix(path, "/start") {
			return ErrNodoTarget
		}
		return ErrInvalid
	case code >= 300:
		return ErrNodoSilent
	}
	if out != nil && json.Unmarshal(b, out) != nil { // something else answers at that address
		return ErrNodoSilent
	}
	return nil
}

// pair changes the code of a link for a key.
func (n *nodo) pair(ctx context.Context, text string) error {
	server, code, err := parseNodo(text)
	if err != nil {
		return err
	}
	name, _ := os.Hostname()
	var got struct {
		Key    string     `json:"key"`
		Studio nodoAnswer `json:"studio"`
	}
	if err := n.ask(ctx, NodoLink{Server: server}, http.MethodPost, "/pair", map[string]string{"code": code, "name": name}, &got); err != nil {
		return err
	}
	if got.Key == "" {
		return ErrNodoSilent
	}
	n.join(NodoLink{Server: server, Key: got.Key}, got.Studio)
	return nil
}

func (n *nodo) join(link NodoLink, a nodoAnswer) {
	n.mu.Lock()
	n.link, n.st, n.open, n.shut = link, NodoState{}, false, false
	n.turn++
	turn := n.turn
	n.mu.Unlock()
	n.take(turn, a, nil)
}

// drop forgets the server, and tells it so.
func (n *nodo) drop(ctx context.Context) {
	n.mu.Lock()
	old := n.link
	n.link, n.st, n.open, n.shut = NodoLink{}, NodoState{}, false, false
	n.turn++
	n.mu.Unlock()
	if old.Key != "" {
		_ = n.ask(ctx, old, http.MethodDelete, "", nil, nil)
	}
}

// take keeps what the server answered.
func (n *nodo) take(turn int, a nodoAnswer, err error) {
	n.mu.Lock()
	if turn != n.turn {
		n.mu.Unlock()
		return
	}
	switch {
	case errors.Is(err, ErrNodoGone):
		n.st.Trouble = "gone"
	case errors.Is(err, ErrNodoSilent), errors.Is(err, ErrNodoWait):
		n.st.Trouble = "silent"
	case err == nil:
		n.st = a.NodoState
		n.st.Known, n.st.Trouble, n.st.Takes = true, "", false
		if n.st.Targets == nil {
			n.st.Targets = []NodoTarget{}
		}
	}
	address := ""
	if err == nil {
		address = n.address(a.Receive)
		n.st.Takes = address != ""
	}
	tell := address != "" && address != n.link.Given
	n.mu.Unlock()
	if tell && n.took != nil {
		n.took(address)
	}
}

// address is the first the server gives that this program can go to. n.mu is held.
func (n *nodo) address(receive []string) string {
	u, err := url.Parse(n.link.Server)
	if err != nil {
		return ""
	}
	host := u.Hostname()
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	for _, r := range receive {
		r = strings.Replace(r, "{host}", host, 1)
		if _, err := parseAddress(r); err == nil {
			return r
		}
	}
	return ""
}

func (n *nodo) get() (NodoLink, int) {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.link, n.turn
}

// do asks for something and keeps the answer.
func (n *nodo) do(ctx context.Context, method, path string, body any) error {
	link, turn := n.get()
	if link.Key == "" {
		return ErrNodoGone
	}
	var a nodoAnswer
	err := n.ask(ctx, link, method, path, body, &a)
	n.take(turn, a, err)
	return err
}

// onAir opens the destinations: the program goes out at once, and they follow as soon as the server answers.
func (n *nodo) onAir() {
	n.mu.Lock()
	n.open, n.shut = n.link.Key != "" && !n.link.Alone, false
	n.mu.Unlock()
	n.poke()
}

// offAir closes them, before the signal ends: the platforms get a proper end and not a cut. It waits a little for the
// server; after that it goes on trying by itself.
func (n *nodo) offAir() {
	n.mu.Lock()
	n.shut = n.link.Key != "" && !n.link.Alone
	n.open = false
	shut := n.shut
	n.mu.Unlock()
	if shut {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		n.pending(ctx)
	}
}

// pending opens or closes the destinations when that is still to be done.
func (n *nodo) pending(ctx context.Context) {
	n.mu.Lock()
	open, shut, turn := n.open, n.shut, n.turn
	n.mu.Unlock()
	path := "/start"
	if shut {
		path = "/stop"
	} else if !open {
		return
	}
	err := n.do(ctx, http.MethodPost, path, nil)
	if err != nil {
		log.Printf("nodo %s: %v", path, err)
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.turn != turn || err != nil && !errors.Is(err, ErrNodoGone) {
		return
	}
	if shut {
		n.shut = false
	} else if n.open == open {
		n.open = false
	}
}

func (n *nodo) poke() {
	select {
	case n.wake <- struct{}{}:
	default:
	}
}

// run asks the server how everything is until stop closes.
func (n *nodo) run(stop <-chan struct{}) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		select {
		case <-stop:
			cancel()
		case <-ctx.Done():
		}
	}()
	for {
		if link, _ := n.get(); link.Key != "" {
			n.pending(ctx)
			_ = n.do(ctx, http.MethodGet, "", nil)
		}
		wait := nodoEvery
		if st := n.state(); st != nil && st.Trouble == "gone" {
			wait = nodoSlow
		}
		select {
		case <-stop:
			return
		case <-n.wake:
		case <-time.After(wait):
		}
	}
}

// state is what the page shows; nil with no server.
func (n *nodo) state() *NodoState {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.link.Key == "" {
		return nil
	}
	st := n.st
	st.Server, st.Alone, st.Opening, st.Closing = n.link.Server, n.link.Alone, n.open, n.shut
	st.Targets = append([]NodoTarget{}, n.st.Targets...)
	return &st
}

// ---- the studio ----

// nodoTook puts the address the server gave in the output, unless the person wrote another.
func (s *Studio) nodoTook(address string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.air != nil {
		return // the next time it is told
	}
	link, _ := s.nodo.get()
	if o := &s.set.Output; o.Address == "" || o.Address == s.set.Nodo.Given || s.set.Nodo.Key != link.Key { // or a new server
		o.Address = address
		s.review = Review{}
	}
	s.nodo.mu.Lock()
	s.nodo.link.Given = address
	s.set.Nodo = s.nodo.link
	s.nodo.mu.Unlock()
	s.keep()
}

// keepNodo writes the connection as it is now.
func (s *Studio) keepNodo() {
	s.mu.Lock()
	defer s.mu.Unlock()
	link, _ := s.nodo.get()
	if link.Key == "" && s.set.Output.Address == s.set.Nodo.Given && s.air == nil {
		s.set.Output.Address = ""
	}
	s.set.Nodo = link
	s.keep()
}

// PairNodo connects the studio with the link of the panel.
func (s *Studio) PairNodo(link string) error {
	if s.State().Air != nil {
		return ErrOnAir
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := s.nodo.pair(ctx, link); err != nil {
		return err
	}
	s.keepNodo()
	return nil
}

// DropNodo leaves the server.
func (s *Studio) DropNodo() error {
	if s.State().Air != nil {
		return ErrOnAir
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	s.nodo.drop(ctx)
	s.keepNodo()
	return nil
}

// NodoAlone chooses whether the destinations open and close with the air.
func (s *Studio) NodoAlone(alone bool) {
	s.nodo.mu.Lock()
	s.nodo.link.Alone = alone
	s.nodo.open = s.nodo.open && !alone
	s.nodo.mu.Unlock()
	s.keepNodo()
}
