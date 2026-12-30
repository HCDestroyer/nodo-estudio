package estudio

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"nodo/estudio/uplink"
)

func TestTheLogExplainsACut(t *testing.T) {
	var said []string
	d := diary{write: func(f string, a ...any) { said = append(said, fmt.Sprintf(f, a...)) }}
	at := time.Date(2026, 12, 28, 21, 0, 0, 0, time.UTC)
	path := func(names ...string) (out []uplink.Path) {
		for _, n := range names {
			out = append(out, uplink.Path{ID: n, Name: n})
		}
		return out
	}
	link := func(id, state string, rtt float64) uplink.LinkStatus {
		return uplink.LinkStatus{ID: id, Name: id, State: state, RTTMs: rtt}
	}
	for i := range 40 { // the same thing many times is written once
		d.awake(at.Add(time.Duration(i) * 250 * time.Millisecond))
		d.networks(path("Wi-Fi", "Ethernet"))
		state := uplink.StateLive
		if i%2 == 1 {
			state = uplink.StateIdle
		}
		d.air([]uplink.LinkStatus{link("Wi-Fi", state, 20), link("Ethernet", uplink.StateLive, 9)})
	}
	d.air([]uplink.LinkStatus{link("Wi-Fi", uplink.StateSilent, 0), link("Ethernet", uplink.StateLive, 9)})
	d.networks(path("Ethernet"))
	d.air([]uplink.LinkStatus{link("Ethernet", uplink.StateLive, 9)})
	d.networks(nil)
	d.networks(nil)
	d.awake(at.Add(3 * time.Minute))
	d.air(nil)
	want := []string{
		"networks: Ethernet, Wi-Fi",
		"connection Wi-Fi: live (20 ms, 0.0 % lost)",
		"connection Ethernet: live (9 ms, 0.0 % lost)",
		"connection Wi-Fi: silent",
		"networks: Ethernet",
		"connection Wi-Fi: gone from this computer",
		"networks: none",
		"nothing ran for 2m50s: the computer was asleep, or without a free moment",
	}
	if !slices.Equal(said, want) {
		t.Errorf("said %q", said)
	}
}
