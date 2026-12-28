package machine

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// Drive is OneDrive, that uploads and downloads whenever it wants. It is closed as its own menu does, and opened again
// after the program: nothing of what it keeps is touched. A mark says that it was closed here, for the next time that the
// studio opens if this one fell.
type Drive struct {
	Mark string // the file of the mark
	name string // of the program; "" is OneDrive's
}

func (d Drive) program() string {
	if d.name != "" {
		return d.name
	}
	return "OneDrive.exe"
}

// Rest closes it, if it is running.
func (d Drive) Rest() error {
	path := running(d.program())
	if path == "" {
		return nil
	}
	if err := os.WriteFile(d.Mark, []byte(path), 0o600); err != nil {
		return err // without the mark it might stay closed
	}
	if err := hidden(path, "/shutdown").Run(); err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			_ = os.Remove(d.Mark)
			return err
		}
	}
	return nil
}

// Wake opens it again if it was closed here.
func (d Drive) Wake() error {
	b, err := os.ReadFile(d.Mark)
	if err != nil {
		return nil
	}
	path := filepath.Clean(strings.TrimSpace(string(b)))
	if !filepath.IsAbs(path) || !strings.EqualFold(filepath.Base(path), d.program()) {
		return os.Remove(d.Mark)
	}
	for i := 0; i < 20 && running(d.program()) != ""; i++ { // it takes a moment to close
		time.Sleep(100 * time.Millisecond)
	}
	if running(d.program()) == "" {
		c := hidden(path, "/background")
		if err := c.Start(); err != nil {
			if errors.Is(err, os.ErrNotExist) { // it was removed meanwhile
				return os.Remove(d.Mark)
			}
			return err
		}
		_ = c.Process.Release()
	}
	return os.Remove(d.Mark)
}

func hidden(path, arg string) *exec.Cmd {
	c := exec.Command(path, arg)
	c.Dir = filepath.Dir(path)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c
}
