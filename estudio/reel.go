package estudio

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// A ReelStore server gives each of its overlays two links: one with what is seen (/o/...) and one that controls it (/c/...).
// The links are their own password: they are never told to the phone nor written in the log.

var aReel = regexp.MustCompile(`^(https?://[^/?#]+(?:/[^?#]*?)?)/([oc])/([^/?#]{6,200})/?(?:[?#].*)?$`)

// ErrReel says that a link is not one of those that control an overlay.
var ErrReel = errors.New("reel")

// reelLink splits a link of ReelStore: which one it is, and the link alone.
func reelLink(s string) (kind, base string) {
	m := aReel.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return "", ""
	}
	return m[2], m[1] + "/" + m[2] + "/" + m[3]
}

type reelZone struct {
	Role       string `json:"role"`
	X, Y, W, H float64
}

// reelView is what is used of what the two links tell.
type reelView struct {
	ID     string `json:"id"`
	Rev    int64  `json:"rev"`
	Scene  string `json:"scene"`
	Scenes []struct {
		ID   string  `json:"id"`
		Name string  `json:"name"`
		Pad  reelPad `json:"pad"`
	} `json:"scenes"`
	Layers []struct {
		ID      string     `json:"id"`
		Name    string     `json:"name"`
		Pad     reelPad    `json:"pad"`
		Visible bool       `json:"visible"`
		Enabled bool       `json:"enabled"`
		Zones   []reelZone `json:"zones"`
	} `json:"layers"`
}

type reelPad struct {
	Label  string `json:"label"`
	Color  string `json:"color"`
	Hidden bool   `json:"hidden"`
}

var caller = &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// call asks for an address of another program. The error never has the address.
func call(ctx context.Context, address string, into any) error {
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return ErrAddress
	}
	a, err := caller.Do(r)
	if err != nil {
		return ErrSilent
	}
	defer a.Body.Close()
	b, err := io.ReadAll(io.LimitReader(a.Body, 4<<20))
	if err != nil {
		return ErrSilent
	}
	if a.StatusCode >= 300 {
		return ErrRefused
	}
	if into != nil && json.Unmarshal(b, into) != nil {
		return ErrReel
	}
	return nil
}

// What another program answered to a button.
var (
	ErrSilent  = errors.New("link silent")
	ErrRefused = errors.New("link refused")
)

// ReelButtons makes a button for each scene and each layer that an overlay has in its own control.
func ReelButtons(link string) ([]Button, string, error) {
	kind, base := reelLink(link)
	if kind != "c" {
		return nil, "", ErrReel
	}
	var v reelView
	ctx, stop := context.WithTimeout(context.Background(), 6*time.Second)
	defer stop()
	if err := call(ctx, base+"/state", &v); err != nil {
		return nil, "", err
	}
	out := []Button{}
	add := func(name string, p reelPad, kind, path string) {
		if p.Label != "" {
			name = p.Label
		}
		if name = strings.TrimSpace(name); p.Hidden || name == "" || len(out) >= maxButtons {
			return
		}
		if len(name) > 80 {
			name = strings.ToValidUTF8(name[:80], "")
		}
		out = append(out, Button{Name: name, Color: p.Color, Steps: []Step{{Do: StepLink, Kind: kind, URL: base + "/do/" + path}}})
	}
	for _, x := range v.Scenes {
		add(x.Name, x.Pad, "", "scene/"+url.PathEscape(x.ID))
	}
	for _, x := range v.Layers {
		add(x.Name, x.Pad, linkReel, "layer/"+url.PathEscape(x.ID)+"/show")
	}
	if len(out) == 0 {
		return nil, "", ErrEmpty
	}
	out, err := checkButtons(out)
	return out, base, err
}

// lit says which of its trigger links are on now.
func (v *reelView) lit(base, link string) bool {
	path, ok := strings.CutPrefix(link, base+"/do/")
	if !ok || v == nil {
		return false
	}
	if id, ok := strings.CutPrefix(path, "scene/"); ok {
		return v.Scene != "" && url.PathEscape(v.Scene) == id
	}
	for _, l := range v.Layers {
		if path == "layer/"+url.PathEscape(l.ID)+"/show" {
			return l.Visible
		}
	}
	return false
}

// showOrHide is the link to call for a layer: it asks how it is right now.
func showOrHide(ctx context.Context, link string) (string, error) {
	base, _, ok := strings.Cut(link, "/do/layer/")
	if !ok {
		return link, nil
	}
	var v reelView
	if err := call(ctx, base+"/state", &v); err != nil {
		return "", err
	}
	if v.lit(base, link) {
		return strings.TrimSuffix(link, "show") + "hide", nil
	}
	return link, nil
}

// reelWindow is where an overlay wants the program: the hole of an L that is seen now. Of the two links, one knows where it is
// and the other one whether it is seen.
func reelWindow(out, ctl *reelView) (z reelZone, ok bool) {
	if out == nil || ctl == nil || out.ID != ctl.ID {
		return z, false
	}
	for i := len(ctl.Layers) - 1; i >= 0; i-- {
		if !ctl.Layers[i].Visible {
			continue
		}
		for _, l := range out.Layers {
			if l.ID != ctl.Layers[i].ID {
				continue
			}
			for _, z := range l.Zones {
				if z.Role == "window" && z.W >= 10 && z.H >= 10 && z.X >= 0 && z.Y >= 0 && z.X+z.W <= 100.5 && z.Y+z.H <= 100.5 {
					return z, true
				}
			}
		}
	}
	return z, false
}
