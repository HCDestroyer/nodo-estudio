package estudio

import (
	"testing"
	"time"
)

func TestTheBlocksOfTheChannel(t *testing.T) {
	week, work := []int{0, 1, 2, 3, 4, 5, 6}, []int{1, 2, 3, 4, 5}
	c := Channel{List: "x", Blocks: []Block{{Days: week, At: "06:00", List: "a"}, {Days: work, At: "20:00", List: "n"}, {Days: []int{6}, At: "20:00", List: "s"}, {Days: week, At: "23:30", List: ""}}}
	at := func(v string) time.Time {
		x, err := time.ParseInLocation("2006-01-02 15:04:05", v, time.Local)
		if err != nil {
			t.Fatal(err)
		}
		return x
	}
	for _, x := range []struct{ now, list, since, next string }{ // 2026-12-26 is a Saturday
		{"2026-12-26 05:59:59", "", "2026-12-25 23:30:00", "2026-12-26 06:00:00"},
		{"2026-12-26 06:00:00", "a", "2026-12-26 06:00:00", "2026-12-26 20:00:00"},
		{"2026-12-26 20:10:00", "s", "2026-12-26 20:00:00", "2026-12-26 23:30:00"},
		{"2026-12-27 21:00:00", "a", "2026-12-27 06:00:00", "2026-12-27 23:30:00"},
		{"2026-12-28 21:00:00", "n", "2026-12-28 20:00:00", "2026-12-28 23:30:00"},
	} {
		if l, from := c.now(at(x.now)); l != x.list || !from.Equal(at(x.since)) {
			t.Errorf("%s: %q since %v", x.now, l, from)
		}
		if n := c.next(at(x.now)); !n.Equal(at(x.next)) {
			t.Errorf("%s: next %v", x.now, n)
		}
	}
	one := Channel{Blocks: []Block{{Days: []int{1}, At: "08:00", List: "a"}}} // once a week
	if l, from := one.now(at("2026-12-28 07:00:00")); l != "a" || !from.Equal(at("2026-12-21 08:00:00")) {
		t.Errorf("%q since %v", l, from)
	}
	if n := one.next(at("2026-12-28 08:00:00")); !n.Equal(at("2027-01-04 08:00:00")) {
		t.Errorf("next %v", n)
	}
	if l, from := (&Channel{List: "x"}).now(time.Now()); l != "x" || !from.IsZero() {
		t.Errorf("without blocks: %q %v", l, from)
	}
}

func TestCheckAuto(t *testing.T) {
	has := func(id string) bool { return id == "a" || id == "b" }
	a := Auto{Cameras: Cameras{Steps: []Entry{{Take: "a", Seconds: 0}, {Take: "gone", Seconds: 5}, {Take: "b", Seconds: 7}}},
		Channel: Channel{List: "gone", Lists: []List{{ID: "l", Name: " Día ", Items: []Entry{{File: `C:\v\uno.MP4`, Seconds: 9}, {File: `C:\v\foto.png`}, {Take: "a"}, {Take: "gone"}}}},
			Blocks: []Block{{Days: []int{5, 1, 1, 9}, At: "20:00", List: "l"}, {Days: []int{1}, At: "07:30"}, {At: "08:00", List: "l"}, {Days: []int{1}, At: "09:00", List: "gone"}}},
		Ads: Ads{Items: []Entry{{File: `C:\v\ad.mp4`}, {Take: "a", Seconds: 3}}, Count: 0}}
	if err := a.check(has, has); err != nil {
		t.Fatal(err)
	}
	if n := a.Cameras.Steps; len(n) != 2 || n[0].Seconds != 1 || n[1].Seconds != 7 {
		t.Errorf("%+v", n)
	}
	l := a.Channel.Lists[0]
	if l.Name != "Día" || len(l.Items) != 3 || l.Items[0].Seconds != 0 || l.Items[0].Name != "uno" || l.Items[1].Seconds != 2 || l.Items[2].Seconds != 0 || a.Channel.List != "l" {
		t.Errorf("%+v", a.Channel)
	}
	if b := a.Channel.Blocks; len(b) != 2 || b[0].At != "07:30" || len(b[1].Days) != 2 || b[1].Days[0] != 1 {
		t.Errorf("%+v", b)
	}
	if len(a.Ads.Items) != 1 || a.Ads.Count != 1 {
		t.Errorf("%+v", a.Ads)
	}
	for _, bad := range []Auto{{Ads: Ads{Items: []Entry{{File: "uno.mp4"}}}}, {Ads: Ads{Items: []Entry{{File: `C:\x.exe`}}}}, {Channel: Channel{Blocks: []Block{{Days: []int{1}, At: "24:00"}}}},
		{Channel: Channel{Lists: []List{{Name: ""}}}}, {Channel: Channel{Lists: []List{{ID: "x", Name: "a"}, {ID: "x", Name: "b"}}}}} {
		if bad.check(has, has) == nil {
			t.Errorf("%+v was taken", bad)
		}
	}
}
