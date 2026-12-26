package estudio

import "time"

const (
	restAfter = 6 * time.Second  // from a change to the next: what waited before it has to go out
	calmFor   = 30 * time.Second // without waiting, before asking for more
	calmMore  = 12 * time.Second // and then, while it goes well
	calmMost  = 4 * time.Minute
)

// care is how the quality follows the links. When packets begin to wait it goes down enough for the queue to go out, then
// to what the links gave meanwhile, and from there up little by little. A rate that was too much is not tried again for a
// while, longer each time.
type care struct {
	changed time.Time // the last time
	calm    time.Time // since when nothing waits
	late    uint64
	drain   bool // letting the queue out
	began   time.Time
	waited  float64 // when it was last looked at whether the queue gets shorter
	room    int     // kbit/s of video the links gave while they were full
	roof    int     // not to go over until then
	until   time.Time
	pause   time.Duration
	rises   int // one after the other
	links   int // that work
}

// rise is how much more is asked for (%), the first time and the next ones: a network that came back is used soon.
var rise = [...]int{115, 125, 140}

// with takes how many links work. One more makes what was learned with less of no use.
func (k *care) with(links int, now time.Time) {
	if links > k.links && k.links > 0 {
		k.until = now
		if !k.drain {
			k.roof = 0
		}
		k.rises = max(k.rises, 1)
	}
	k.links = links
}

// next gives the bitrate the stream should have now. Waits is how long the packets in the queue have waited, late how
// many were of no use so far and taken what the server gets, in kbit/s: with the links full, all they give.
func (k *care) next(now time.Time, video, most, audio int, waits, patience float64, late uint64, taken float64) int {
	if k.calm.IsZero() {
		k.calm, k.late = now, late
	}
	lost := late > k.late
	k.late = late
	if waits > 100 {
		k.calm, k.rises = now, 0
	}
	part := func(of float64) int { return max(leastVideo, int(taken*of)-audio) / 50 * 50 }
	if k.drain {
		if waits > 100 { // the links are still full: what they gave in the last seconds is what they give
			if now.Sub(k.began) > 1500*time.Millisecond {
				k.room = part(0.75)
			}
			if now.Sub(k.changed) < restAfter {
				return video
			}
			if shorter := waits < k.waited*0.8; shorter {
				k.changed, k.waited = now, waits
				return video
			}
			k.changed, k.waited, k.room = now, waits, 0
			return max(leastVideo, min(video*8/10, part(0.6))/50*50)
		}
		if now.Sub(k.calm) < 2*time.Second {
			return video
		}
		k.drain, k.changed = false, now
		if k.room > 0 { // if not, it was a moment
			k.roof = min(k.roof, k.room)
		}
		return max(video, k.roof)
	}
	if lost || waits > patience {
		if roof := video * 9 / 10; k.roof > 0 && roof > k.roof*8/10 && roof < k.roof*13/10 && now.Sub(k.until) < calmMost {
			k.pause = min(2*k.pause, calmMost)
		} else {
			k.pause = 2 * calmFor
		}
		k.roof, k.until, k.room = video*9/10/50*50, now.Add(k.pause), 0
		k.changed, k.began, k.drain, k.waited = now, now, true, waits
		return max(leastVideo, video*3/10/50*50, min(video*8/10/50*50, part(0.6))) // not to nothing for a bad second
	}
	calm := calmFor
	if k.rises > 0 {
		calm = calmMore
	}
	if video >= most || now.Sub(k.calm) < calm || now.Sub(k.changed) < calm {
		return video
	}
	to := min(most, (video*rise[min(k.rises, len(rise)-1)]/100+49)/50*50)
	if now.Before(k.until) {
		to = min(to, k.roof)
	}
	if to < min(most, video*104/100) {
		return video
	}
	k.changed = now
	k.rises++
	return to
}

const leastVideo = 300
