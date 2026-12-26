package estudio

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCopyAloneOfAnUntouchedStudio(t *testing.T) {
	path := filepath.Join(t.TempDir(), "estudio.json")
	if err := saveCopy(path, defaults()); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err != nil {
		t.Errorf("nothing was lost: %v", err)
	}
	s := defaults()
	s.Output.Address = "rtmp://10.0.0.1/live/uno"
	if err := saveCopy(path, s); err != nil {
		t.Fatal(err)
	}
	if got, err := Load(path); !errors.Is(err, errOld) || got.Output.Address == "" {
		t.Errorf("the settings that were lost: %v", err)
	}
}

func TestDamagedSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "estudio.json")
	if s, err := Load(path); err != nil || len(s.Takes) == 0 {
		t.Fatalf("with no file: %v", err)
	}
	s := defaults()
	s.Name, s.Doing, s.Output.Address = "Noticias", Doing{Air: true}, "rtmp://10.0.0.1/live/uno"
	if err := save(path, s); err != nil {
		t.Fatal(err)
	}
	if err := saveCopy(path, s); err != nil {
		t.Fatal(err)
	}
	good, _ := os.ReadFile(path)
	for name, bad := range map[string]string{
		"empty": "", "zeros": strings.Repeat("\x00", 4096), "half": string(good[:len(good)/2]), "other": "[]", "types": `{"takes":"x"}`, "null name": `{"name":3}`,
	} {
		if err := os.WriteFile(path, []byte(bad), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := Load(path)
		if !errors.Is(err, errOld) || got.Name != "Noticias" {
			t.Errorf("%s: %q, %v", name, got.Name, err)
		}
		if got.Doing.any() || WasLive(path) {
			t.Errorf("%s: a copy goes live by itself", name)
		}
	}
	if err := os.WriteFile(path, good[:100], 0o600); err != nil {
		t.Fatal(err)
	}
	putAside(path)
	if b, _ := os.ReadFile(filepath.Join(filepath.Dir(path), "estudio-danado.json")); len(b) == 0 {
		t.Error("the damaged file was not kept")
	}
	if got, err := Load(path); !errors.Is(err, errOld) || got.Name != "Noticias" {
		t.Errorf("with the file gone: %q, %v", got.Name, err)
	}
	if err := os.WriteFile(copyOf(path), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := Load(path); err == nil || errors.Is(err, errOld) || len(got.Takes) == 0 {
		t.Errorf("both damaged: %v", err)
	}
}
