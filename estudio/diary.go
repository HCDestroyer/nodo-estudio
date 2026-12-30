package estudio

import (
	"fmt"
	"log"
	"slices"
	"strings"
	"time"

	"nodo/estudio/uplink"
)

// diary writes in the log what explains a cut afterwards: each connection that goes and comes, the networks there are,
// and the times this computer was asleep. Only what changes is written.
type diary struct {
	links map[string]string // how each one was
	nets  []string
	last  time.Time
	write func(string, ...any)
}

// asleepFor is how long without a look means that the computer was asleep, or too busy for anything.
const asleepFor = 5 * time.Second

func (d *diary) say(format string, a ...any) {
	if d.write != nil {
		d.write(format, a...)
		return
	}
	log.Printf(format, a...)
}

// awake is told the time at each look.
func (d *diary) awake(now time.Time) {
	now = now.Round(0) // by the clock on the wall: the other one may stop while it sleeps
	if gone := now.Sub(d.last); !d.last.IsZero() && gone > asleepFor {
		d.say("nothing ran for %v: the computer was asleep, or without a free moment", gone.Round(time.Second))
	}
	d.last = now
}

// networks is told the ones there are.
func (d *diary) networks(ways []uplink.Path) {
	var names []string
	for _, w := range ways {
		names = append(names, w.Name)
	}
	slices.Sort(names)
	if d.nets != nil && slices.Equal(names, d.nets) || d.nets == nil && len(names) == 0 {
		return
	}
	d.nets = append([]string{}, names...)
	if len(names) == 0 {
		d.say("networks: none")
		return
	}
	d.say("networks: %s", strings.Join(names, ", "))
}

// air is told how the connections are while the program goes out; with none, that it ended.
func (d *diary) air(links []uplink.LinkStatus) {
	if links == nil {
		d.links = nil
		return
	}
	now := map[string]string{}
	for _, l := range links {
		state := l.State
		if state == uplink.StateIdle { // it works, with nothing to send at this moment
			state = uplink.StateLive
		}
		now[l.ID] = state
		if d.links[l.ID] == state {
			continue
		}
		more := ""
		if l.Error != "" {
			more = ": " + l.Error
		} else if l.RTTMs > 0 {
			more = fmt.Sprintf(" (%.0f ms, %.1f %% lost)", l.RTTMs, l.LossPct)
		}
		d.say("connection %s: %s%s", l.Name, state, more)
	}
	for id, was := range d.links {
		if _, ok := now[id]; !ok && was != uplink.StateOff {
			d.say("connection %s: gone from this computer", id)
		}
	}
	d.links = now
}
