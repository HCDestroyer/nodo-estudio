package estudio

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Saver is a moving background for the pauses: a picture that this program draws, with words over it.
type Saver struct {
	Style string `json:"style"`
	Text  string `json:"text"`
	Color string `json:"color"`
	Clock bool   `json:"clock"`
	Items []Item `json:"items"` // of «photos», one after another; of «bounce», the logo
}

var savers = []string{"aurora", "stars", "bubbles", "bounce", "photos"}

// check tidies one whose files are in dir already.
func (v *Saver) check(dir string) error {
	v.Text = strings.TrimSpace(v.Text)
	if !slices.Contains(savers, v.Style) || len(v.Text) > 200 || len(v.Items) > 60 {
		return ErrInvalid
	}
	if !aColor.MatchString(v.Color) {
		v.Color = "#b8ff3d"
	}
	if v.Items == nil || v.Style != "photos" && v.Style != "bounce" {
		v.Items = []Item{}
	}
	if v.Style == "photos" && len(v.Items) == 0 || v.Style == "bounce" && len(v.Items) > 1 {
		return ErrInvalid
	}
	return checkItems(v.Items, dir)
}

// checkItems tidies files of the library.
func checkItems(items []Item, dir string) error {
	for i := range items {
		it := &items[i]
		if it.File == "" || filepath.Base(it.File) != it.File {
			return ErrInvalid
		}
		if _, err := os.Stat(filepath.Join(dir, it.File)); err != nil {
			return ErrNotFound
		}
		it.Video = slices.Contains(videos, strings.ToLower(filepath.Ext(it.File)))
		it.Seconds = clamp(it.Seconds, 2, 600)
	}
	return nil
}
