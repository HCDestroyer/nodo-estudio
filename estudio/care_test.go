package estudio

import (
	"testing"
	"time"
)

// A network that gives 3 Mbit/s and then 8: the quality goes under the first and comes back with the second.
func TestCareFollowsTheRoom(t *testing.T) {
	const most, audio = 6000, 160
	var k care
	now := time.Unix(0, 0)
	video, room, queue, late := most, 3000.0, 0.0, uint64(0)
	low, end := most, 0
	for i := range 4 * 60 * 6 {
		now = now.Add(250 * time.Millisecond)
		if i == 4*120 {
			room = 8000
		}
		asked := float64(video+audio) * 1.05
		queue = max(0, queue+(asked-room)/4) // kbit waiting
		waits := queue / room * 1000
		k.with(1, now)
		video = k.next(now, video, most, audio, waits, 250, late, min(room, asked+queue*4))
		if i > 4*20 && i < 4*110 && queue > room*1.5 {
			t.Fatalf("at %d s %.0f ms are waiting with %d kbit/s", i/4, waits, video)
		}
		low, end = min(low, video), video
	}
	if low < 800 || low > 3000 || end != most {
		t.Fatalf("lowest %d, end %d", low, end)
	}
}
