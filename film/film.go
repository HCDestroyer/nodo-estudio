// Package film makes, of the videos that the editing programs write, others that a page can play, and keeps in them what is
// see-through. An animation without background leaves those programs as a MOV that no browser opens.
//
// It uses the libraries that come with the engine. It runs in a process of its own: a broken file ends that process, and
// never the program that is on air.
package film

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

var (
	ErrRead = errors.New("no picture can be read from it")
	ErrLong = errors.New("too long")
	ErrMake = errors.New("it could not be made")
)

const (
	// Most is how long it can be: this is for what goes over the picture, and not for whole programmes.
	Most = 10 * time.Minute
	// longest is the size of its longest side: more is not seen, and costs in each frame.
	longest = 1920
	// closest is how near two pictures can be: with more than 60 a second, some are left out.
	closest = 12 // ms
)

// Serve is what the process apart does. It says how far it is, in parts of a hundred, and how it ended.
func Serve(bin string, args []string, out io.Writer) {
	turn := 0
	if len(args) == 3 {
		turn, _ = strconv.Atoi(args[2])
	} else if len(args) != 2 {
		return
	}
	last := -1
	err := convert(bin, args[0], args[1], turn, func(n int) {
		if n != last {
			last = n
			fmt.Fprintln(out, n)
		}
	})
	if err != nil {
		fmt.Fprintln(out, err)
		return
	}
	fmt.Fprintln(out, "done")
}

// Child runs Serve in another process, that cmd gives, and waits for it. tell may be nil.
func Child(cmd *exec.Cmd, tell func(percent int)) error {
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	end := ErrMake // it broke
	for r := bufio.NewScanner(out); r.Scan(); {
		l := strings.TrimSpace(r.Text())
		if n, err := strconv.Atoi(l); err == nil {
			if tell != nil {
				tell(n)
			}
			continue
		}
		switch l {
		case "done":
			end = nil
		case ErrRead.Error():
			end = ErrRead
		case ErrLong.Error():
			end = ErrLong
		}
	}
	if err := cmd.Wait(); err != nil && end == nil {
		return ErrMake
	}
	return end
}

// Command is the process apart: this same program, with the words that ask it for Serve.
type Command func(ctx context.Context, from, to string, turn int) *exec.Cmd

// fitted is the size that a picture will have. Its sides are even: the colour is kept for every two points.
func fitted(w, h int) (int, int) {
	if m := max(w, h); m > longest {
		w, h = (w*longest+m/2)/m, (h*longest+m/2)/m
	}
	return max(w&^1, 2), max(h&^1, 2)
}

// turned writes in to a plane of w by h points, turned to the right.
func turned(to []byte, toLine int, from []byte, fromLine, w, h, degrees int) {
	for y := range h {
		row := from[y*fromLine : y*fromLine+w]
		for x, v := range row {
			switch degrees {
			case 90:
				to[x*toLine+h-1-y] = v
			case 180:
				to[(h-1-y)*toLine+w-1-x] = v
			case 270:
				to[(w-1-x)*toLine+y] = v
			default:
				to[y*toLine+x] = v
			}
		}
	}
}
