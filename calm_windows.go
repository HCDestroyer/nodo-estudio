package main

import (
	"context"
	"log"
	"path/filepath"
	"time"

	"nodo/estudio/estudio"
	"nodo/estudio/machine"
)

// drive is what may take the internet from the program: it is closed on air and opened again after.
type drive interface {
	Rest() error
	Wake() error
}

// calmAfter is how long after the air it is opened again: who ends a program often starts it again.
const calmAfter = 20 * time.Second

// calm lets nothing of Windows take the connections of a program, until ctx ends. wanted says whether it is on air and the
// person lets it be done. What was closed is open again when done is closed.
func calm(ctx context.Context, d drive, wanted func() bool, every, after time.Duration) (done chan struct{}) {
	done = make(chan struct{})
	say := func(what string, err error) {
		if err != nil {
			log.Printf("onedrive: %s: %v", what, err)
		}
	}
	go func() {
		defer close(done)
		on, closed, since := false, true, time.Now() // it may have been left closed the last time
		defer func() {
			if closed {
				say("open", d.Wake())
			}
		}()
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			switch now := wanted(); {
			case now && !on:
				say("close", d.Rest())
				on, closed = true, true
			case !now && on:
				on, since = false, time.Now()
			case !now && closed && time.Since(since) >= after:
				say("open", d.Wake())
				closed = false
			}
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}()
	return done
}

// calmDrive does it with OneDrive.
func calmDrive(ctx context.Context, s *estudio.Studio, dir string) chan struct{} {
	return calm(ctx, machine.Drive{Mark: filepath.Join(dir, "onedrive-en-pausa")}, s.WantsCalm, time.Second, calmAfter)
}
