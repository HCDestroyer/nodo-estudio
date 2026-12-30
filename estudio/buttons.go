package estudio

import (
	"net/url"
	"slices"
	"strings"
)

// Button of the panel of buttons: one press does several things, in their order.
type Button struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"` // #rrggbb, or none
	Key   string `json:"key"`   // of the keyboard: a letter or F1 to F12
	Steps []Step `json:"steps"`
}

// Step is one of the things that a button does.
type Step struct {
	Do   string `json:"do"`
	ID   string `json:"id,omitempty"`   // the take, graphic or microphone
	Kind string `json:"kind,omitempty"` // what of it
	N    int    `json:"n,omitempty"`
	URL  string `json:"url,omitempty"`
}

// What a button can do.
const (
	StepTake    = "take"    // a take goes on air. Kind: cut
	StepGo      = "go"      // what is ready goes on air. Kind: cut
	StepGraphic = "graphic" // Kind: show, hide, or the other way around
	StepPlay    = "play"    // the scoreboard, the stopwatch or the pages. Kind and N as in Play
	StepAgain   = "again"   // the replay of what is on air
	StepAds     = "ads"
	StepMic     = "mic" // Kind: on, off, or the other way around
	StepRecord  = "record"
	StepPilot   = "pilot" // Kind: cameras or channel
	StepLink    = "link"  // another program is called by its address. Kind: linkReel
	StepWait    = "wait"  // N tenths of a second
)

// linkReel is the link that shows a layer of ReelStore: when it is seen already, it is hidden. Its own "toggle" is another
// thing: it says whether the layer may be seen at all.
const linkReel = "reel"

const (
	maxButtons = 60
	maxSteps   = 8
)

var (
	stepKinds = map[string][]string{
		StepTake: {"", "cut"}, StepGo: {"", "cut"}, StepGraphic: {"", "show", "hide"}, StepAgain: {""}, StepAds: {""}, StepMic: {"", "on", "off"},
		StepRecord: {""}, StepPilot: {PilotCameras, PilotChannel, PilotBoth, PilotMixer}, StepLink: {"", linkReel}, StepWait: {""},
		StepPlay: {"home", "away", "homeExtra", "awayExtra", "period", "added", "clock", "zero", "turn", "page"},
	}
	taken = []string{"F", "C", "R"} // the page uses them
)

func (t *Step) check() error {
	kinds, ok := stepKinds[t.Do]
	if !ok || !slices.Contains(kinds, t.Kind) || len(t.ID) > 80 {
		return ErrInvalid
	}
	needs := t.Do == StepTake || t.Do == StepGraphic || t.Do == StepPlay || t.Do == StepMic
	if needs == (t.ID == "") {
		return ErrInvalid
	}
	switch t.Do {
	case StepWait:
		t.N = clamp(t.N, 1, 600)
	case StepPlay:
		t.N = clamp(t.N, -999, 999)
	default:
		t.N = 0
	}
	if t.Do != StepLink {
		t.URL = ""
		return nil
	}
	u, err := url.Parse(strings.TrimSpace(t.URL))
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Hostname() == "" || len(t.URL) > 2000 {
		return ErrAddress
	}
	t.URL = u.String()
	return nil
}

func checkButtons(in []Button) ([]Button, error) {
	if len(in) > maxButtons {
		return nil, ErrFull
	}
	out, ids, keys := []Button{}, map[string]bool{}, map[string]bool{}
	for _, b := range in {
		if b.Name = strings.TrimSpace(b.Name); b.Name == "" || len(b.Name) > 80 || len(b.Steps) == 0 || len(b.Steps) > maxSteps {
			return nil, ErrInvalid
		}
		if !aColor.MatchString(b.Color) {
			b.Color = ""
		}
		if b.Key = strings.ToUpper(b.Key); !goodKey(b.Key) || keys[b.Key] {
			b.Key = ""
		}
		keys[b.Key] = true
		if b.ID == "" || len(b.ID) > 20 || ids[b.ID] {
			b.ID = random(8)
		}
		ids[b.ID] = true
		b.Steps = slices.Clone(b.Steps)
		for i := range b.Steps {
			if err := b.Steps[i].check(); err != nil {
				return nil, err
			}
		}
		out = append(out, b)
	}
	return out, nil
}

func goodKey(k string) bool {
	if len(k) == 1 {
		return k[0] >= 'A' && k[0] <= 'Z' && !slices.Contains(taken, k)
	}
	return slices.Contains([]string{"F1", "F2", "F3", "F4", "F6", "F7", "F8", "F9", "F10"}, k)
}
