// Package machine measures how much of the computer is in use, by everything and by this program.
package machine

import "strings"

// Use is a share of the computer. The GPU's are -1 when Windows does not tell them.
type Use struct {
	CPU    float64 `json:"cpu"`    // % of all its cores
	MB     float64 `json:"mb"`     // memory
	GPU    float64 `json:"gpu"`    // % of its video card, drawing
	Encode float64 `json:"encode"` // % of the card's part that compresses video
}

// Sample is the computer and, of that, this program.
type Sample struct {
	All     Use     `json:"all"`
	Own     Use     `json:"own"`
	TotalMB float64 `json:"totalMB"`
}

// engine is one of the parts of a video card, as Windows names its counters:
// pid_1234_luid_0x00000000_0x0000D1C5_phys_0_eng_0_engtype_3D
func engine(name string) (pid, part, kind string) {
	rest, ok := strings.CutPrefix(name, "pid_")
	if !ok {
		return
	}
	pid, part, _ = strings.Cut(rest, "_")
	if _, k, ok := strings.Cut(part, "_engtype_"); ok {
		kind = k
	}
	return
}

// cards sums what the programs use of each part and takes the busiest one, as the Task Manager does.
func cards(used map[string]float64, mine func(pid string) bool) (all, own, allEnc, ownEnc float64) {
	a, o := map[string]float64{}, map[string]float64{}
	for name, v := range used {
		pid, part, _ := engine(name)
		if a[part] += v; mine(pid) {
			o[part] += v
		}
	}
	for part, v := range a {
		_, kind, _ := strings.Cut(part, "_engtype_")
		switch {
		case kind == "3D":
			all, own = max(all, v), max(own, o[part])
		case strings.HasPrefix(kind, "VideoEncode") || strings.HasPrefix(kind, "Video Codec"):
			allEnc, ownEnc = max(allEnc, v), max(ownEnc, o[part])
		}
	}
	return min(all, 100), min(own, 100), min(allEnc, 100), min(ownEnc, 100)
}
