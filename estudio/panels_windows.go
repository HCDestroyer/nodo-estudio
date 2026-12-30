package estudio

import (
	"encoding/json"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Panel is a whole studio that is kept with a name: its takes, its sound, its graphics and what it does by itself. Where
// the program goes is of this computer, the same for all.
type Panel struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Takes    []Take    `json:"takes"`
	Groups   []Group   `json:"groups"`
	Mics     []Mic     `json:"mics"`
	Preview  string    `json:"preview"`
	FadeMs   int       `json:"fadeMs"`
	Graphics []Graphic `json:"graphics"`
	Auto     Auto      `json:"auto"`
	Replay   Replay    `json:"replay"`
	Prompter Prompter  `json:"prompter"`
	Buttons  []Button  `json:"buttons"`
	Reel     string    `json:"reel"`
	Used     time.Time `json:"used"`
}

// PanelInfo is what the page shows of one.
type PanelInfo struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Takes int    `json:"takes"`
	Used  int64  `json:"used"`
	Open  bool   `json:"open"`
}

// MaxPanels is how many are kept.
const MaxPanels = 60

func (s *Studio) panelFile(id string) string {
	return filepath.Join(filepath.Dir(s.opt.Settings), "paneles", id+".json")
}

// loadPanels reads those that are not open. The open one is in the settings, always up to date.
func (s *Studio) loadPanels() {
	if s.set.Panel == "" {
		s.set.Panel = random(8)
	}
	s.panels = map[string]*Panel{}
	files, _ := filepath.Glob(s.panelFile("*"))
	for _, f := range files {
		var p Panel
		b, err := os.ReadFile(f)
		if err == nil {
			err = json.Unmarshal(b, &p)
		}
		if err != nil || p.ID != strings.TrimSuffix(filepath.Base(f), ".json") {
			log.Printf("the panel %s cannot be read: %v", filepath.Base(f), err)
			s.lostPanel = true // its files are not to be deleted
			continue
		}
		if p.ID != s.set.Panel {
			s.panels[p.ID] = &p
		}
	}
}

func (s *Studio) panelList() []PanelInfo {
	out := []PanelInfo{{ID: s.set.Panel, Name: s.set.Name, Takes: len(s.set.Takes) - 1, Open: true}}
	for _, p := range slices.SortedFunc(maps.Values(s.panels), func(a, b *Panel) int { return b.Used.Compare(a.Used) }) {
		out = append(out, PanelInfo{ID: p.ID, Name: p.Name, Takes: max(0, len(p.Takes)-1), Used: p.Used.Unix()})
	}
	return out
}

// inUse tells whether a file of the library is of this panel or of another.
func (s *Studio) inUse(file string) bool {
	if s.lostPanel || s.set.uses(file) {
		return true
	}
	for _, p := range s.panels {
		if (&Settings{Takes: p.Takes, Graphics: p.Graphics}).uses(file) {
			return true
		}
	}
	return false
}

func (s *Settings) panel() Panel {
	return Panel{ID: s.Panel, Name: s.Name, Takes: slices.Clone(s.Takes), Groups: s.Groups, Mics: slices.Clone(s.Mics), Preview: s.Preview, FadeMs: s.FadeMs, Graphics: slices.Clone(s.Graphics), Auto: s.Auto, Replay: s.Replay, Prompter: s.Prompter, Buttons: s.Buttons, Reel: s.Reel, Used: time.Now()}
}

func (s *Studio) writePanel(p Panel) error {
	return save(s.panelFile(p.ID), p)
}

// NewPanel keeps the open one and opens another: a copy of it, or an empty one.
func (s *Studio) NewPanel(name string, same bool, setup *Setup) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if name = strings.TrimSpace(name); name == "" || len(name) > 80 {
		return ErrInvalid
	}
	if len(s.panels)+1 >= MaxPanels {
		return ErrFull
	}
	if s.air != nil && !same || s.rec != nil && !same {
		return ErrOnAir
	}
	d := defaults()
	p := d.panel()
	if err := setup.into(&p, s.graphicsDir()); err != nil {
		return err
	}
	old := s.set.panel()
	if err := s.writePanel(old); err != nil {
		return ErrOpen
	}
	s.panels[old.ID] = &old
	if same { // everything stays as it is, on air too: only from now on it is another
		s.set.Panel, s.set.Name = random(8), name
		s.keep()
		return nil
	}
	p.ID, p.Name = random(8), name
	s.usePanel(p)
	return nil
}

// OpenPanel keeps the open one and opens another that was kept.
func (s *Studio) OpenPanel(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.panels[id]
	if p == nil {
		return ErrNotFound
	}
	if s.air != nil || s.rec != nil {
		return ErrOnAir
	}
	old := s.set.panel()
	if err := s.writePanel(old); err != nil {
		return ErrOpen
	}
	s.panels[old.ID] = &old
	s.usePanel(*p)
	return nil
}

// RemovePanel forgets one that is not open.
func (s *Studio) RemovePanel(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.panels[id]
	if p == nil {
		return ErrNotFound
	}
	if err := os.Remove(s.panelFile(id)); err != nil && !os.IsNotExist(err) {
		return ErrOpen
	}
	delete(s.panels, id)
	for _, g := range p.Graphics {
		s.sweep(g.media())
	}
	for _, t := range p.Takes {
		if t.Saver != nil {
			s.sweep(t.Saver.Items)
		}
	}
	return nil
}

// usePanel closes all that is open and opens what the panel has. s.mu is held, and nothing is on air.
func (s *Studio) usePanel(p Panel) {
	s.stopPilot()
	s.stopDeskPilot()
	s.forgetReplays()
	_ = s.goTo("wait", true)
	s.set.Preview = "wait"
	s.show()
	s.e.Do(func() {
		s.e.SetCells(nil)
		for _, mixes := range []bool{true, false} { // the mixes use the others
			for id := range maps.Clone(s.open) {
				if t := s.set.take(id); id != "wait" && (t != nil && t.Kind == KindMix) == mixes {
					s.closeTake(id)
				}
			}
		}
		for id := range maps.Clone(s.mics) {
			s.closeMic(id)
		}
	})
	clear(s.pilot.closing)
	next := s.set
	next.Panel, next.Name, next.Takes, next.Groups, next.Mics, next.Preview, next.Program, next.FadeMs, next.Graphics, next.Auto, next.Replay, next.Prompter, next.Buttons, next.Reel = p.ID, p.Name, slices.Clone(p.Takes), p.Groups, slices.Clone(p.Mics), p.Preview, "wait", p.FadeMs, slices.Clone(p.Graphics), p.Auto, p.Replay, p.Prompter, p.Buttons, p.Reel
	next.repair()
	next.Auto.On = false // a channel does not begin just because its panel is opened
	s.set = next
	delete(s.panels, p.ID)
	s.review, s.notice = Review{}, ""
	clear(s.shown)
	s.cues = follow{}
	s.useDesk()
	s.e.Do(func() {
		s.openAll()
		s.cells()
	})
	s.show()
	s.graphicsChanged()
}
