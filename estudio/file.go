package estudio

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// errOld says that the settings were lost and these are those of the last copy.
var errOld = errors.New("the settings were damaged: these are the last copy")

// copyEach is how old the copy of the settings may get while they change.
const copyEach = 10 * time.Minute

// copyOf is where the last good settings are kept, for the day the file gets damaged.
func copyOf(path string) string { return strings.TrimSuffix(path, ".json") + "-copia.json" }

// Load reads the settings; with no file, the first ones. When the file is damaged they are those of the copy, with errOld.
func Load(path string) (Settings, error) {
	s, err := read(path)
	if err == nil {
		return s, nil
	}
	if old, e := read(copyOf(path)); e == nil {
		if errors.Is(err, os.ErrNotExist) && old.untouched() { // 0.5.0 wrote only the copy until the first change
			return old, nil
		}
		return old, errors.Join(errOld, err)
	}
	if errors.Is(err, os.ErrNotExist) {
		return defaults(), nil
	}
	return defaults(), err
}

// untouched says that nothing has been set up yet: with no file, there is nothing that was lost.
func (s *Settings) untouched() bool {
	return len(s.Takes) == 1 && s.Takes[0].Kind == KindWait && len(s.Mics) == 0 && s.Output.Address == "" && s.Nodo.Key == ""
}

func read(path string) (Settings, error) {
	var b []byte
	var err error
	for i := range 5 {
		if i > 0 {
			time.Sleep(50 * time.Millisecond)
		}
		if b, err = os.ReadFile(path); err == nil || errors.Is(err, os.ErrNotExist) {
			break
		}
	}
	if err != nil {
		return Settings{}, err
	}
	s := defaults()
	if err := json.Unmarshal(b, &s); err != nil {
		return s, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	s.repair()
	return s, nil
}

// putAside keeps a damaged file with another name: what it had may still be of use, and the next change would write over it.
func putAside(path string) {
	_ = os.Rename(path, strings.TrimSuffix(path, ".json")+"-danado.json")
}

// saveCopy keeps the settings for the day the file gets damaged. What was on air is left out: a copy never goes live by itself.
func saveCopy(path string, s Settings) error {
	s.Doing = Doing{}
	return save(copyOf(path), s)
}

// save writes the settings so that a power cut leaves the old file or the new one, never half of it.
func save(path string, s any) error {
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), "estudio-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	for i := range 5 { // an antivirus or a copy of the disk may be reading the old one
		if i > 0 {
			time.Sleep(20 * time.Millisecond)
		}
		if err = os.Rename(f.Name(), path); err == nil {
			break
		}
	}
	return err
}
