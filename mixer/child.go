package mixer

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"time"
)

// line is what the process of the mixer writes: how it is, or why it ends.
type line struct {
	State *State `json:"state,omitempty"`
	End   string `json:"end,omitempty"`
}

// goodBye is how long the process may take to end by itself.
const goodBye = 1500 * time.Millisecond

type runner func(ctx context.Context, orders <-chan Order, tell func(State)) error

// Serve is the process of the mixer: orders come by in and what the mixer says goes by out, a line of JSON each. It ends with in.
func Serve(in io.Reader, out io.Writer, run runner) {
	ctx, cancel := context.WithCancel(context.Background())
	orders := make(chan Order, 8)
	go func() {
		defer cancel()
		for d := json.NewDecoder(in); ; {
			var o Order
			if d.Decode(&o) != nil {
				return
			}
			select {
			case orders <- o:
			case <-ctx.Done():
				return
			}
		}
	}()
	e := json.NewEncoder(out)
	if err := run(ctx, orders, func(s State) { _ = e.Encode(line{State: &s}) }); err != nil {
		_ = e.Encode(line{End: err.Error()})
	}
}

// Child runs Serve in another process and speaks with it.
func Child(cmd func(ctx context.Context) *exec.Cmd) func(ctx context.Context, orders <-chan Order, tell func(State)) error {
	return func(ctx context.Context, orders <-chan Order, tell func(State)) error {
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		c := cmd(ctx)
		in, err := c.StdinPipe()
		if err != nil {
			return err
		}
		out, err := c.StdoutPipe()
		if err != nil {
			return err
		}
		// It ends with what it reads, and says good bye to the mixer: ended at once, the mixer refuses the next one for some seconds.
		c.Cancel, c.WaitDelay = in.Close, goodBye
		if err := c.Start(); err != nil {
			return ErrDriver
		}
		defer c.Wait()
		defer cancel()
		go func() {
			defer in.Close()
			for e := json.NewEncoder(in); ; {
				select {
				case o := <-orders:
					if e.Encode(o) != nil {
						return
					}
				case <-ctx.Done():
					return
				}
			}
		}()
		for r := bufio.NewScanner(out); r.Scan(); {
			var l line
			switch {
			case json.Unmarshal(r.Bytes(), &l) != nil:
			case l.State != nil:
				tell(*l.State)
			case l.End != "":
				if ctx.Err() != nil { // it was asked to
					return ctx.Err()
				}
				for _, e := range []error{ErrNone, ErrDriver, ErrOther, ErrLost} {
					if e.Error() == l.End {
						return e
					}
				}
				return errors.New(l.End)
			}
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return ErrLost // it broke
	}
}
