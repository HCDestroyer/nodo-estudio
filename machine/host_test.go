package machine

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestHost(t *testing.T) {
	h := LookHost()
	t.Logf("%+v", h)
	for range 200 { // it is looked at each time that the person checks: nothing may be left open
		LookHost()
	}
	if h.Percent < 0 || h.Percent > 100 {
		t.Error(h.Percent)
	}
}

// A program that closes and opens as OneDrive does, with another name.
const twin = `package main

import (
	"os"
	"path/filepath"
	"time"
)

func main() {
	me, _ := os.Executable()
	end := filepath.Join(filepath.Dir(me), "end")
	if len(os.Args) > 1 && os.Args[1] == "/shutdown" {
		os.WriteFile(end, nil, 0o600)
		return
	}
	os.Remove(end)
	os.WriteFile(filepath.Join(filepath.Dir(me), "with"), []byte(os.Args[1]), 0o600)
	for range 300 {
		if _, err := os.Stat(end); err == nil {
			time.Sleep(300 * time.Millisecond)
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}
`

func TestDriveClosesAndOpensAgain(t *testing.T) {
	dir := t.TempDir()
	src, exe := filepath.Join(dir, "main.go"), filepath.Join(dir, "NodoGemelo.exe")
	if err := os.WriteFile(src, []byte(twin), 0o600); err != nil {
		t.Fatal(err)
	}
	if b, err := exec.Command("go", "build", "-o", exe, src).CombinedOutput(); err != nil {
		t.Skip(string(b))
	}
	d := Drive{Mark: filepath.Join(dir, "mark"), name: "NodoGemelo.exe"}
	is := func(on bool) {
		t.Helper()
		for range 60 {
			if (running(d.name) != "") == on {
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatal("running is not", on)
	}
	if err := d.Rest(); err != nil || d.Wake() != nil { // it was not open: it stays closed
		t.Fatal(err)
	}
	is(false)
	c := exec.Command(exe, "/first")
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	go func() { _ = c.Wait() }()
	is(true)
	if err := d.Rest(); err != nil {
		t.Fatal(err)
	}
	if err := d.Wake(); err != nil { // at once, while it is still closing
		t.Fatal(err)
	}
	is(true)
	time.Sleep(200 * time.Millisecond)
	if b, _ := os.ReadFile(filepath.Join(dir, "with")); string(b) != "/background" {
		t.Errorf("opened with %q", b)
	}
	if _, err := os.Stat(d.Mark); err == nil {
		t.Error("the mark is still there")
	}
	if err := d.Rest(); err != nil {
		t.Fatal(err)
	}
	is(false)
	if err := os.WriteFile(d.Mark, []byte(`C:\Windows\System32\notepad.exe`), 0o600); err != nil { // a mark that is not its own
		t.Fatal(err)
	}
	if err := d.Wake(); err != nil || running("notepad.exe") == `C:\Windows\System32\notepad.exe` {
		t.Error("it opened something else", err)
	}
}
