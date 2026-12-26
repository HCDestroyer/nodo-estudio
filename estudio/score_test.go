package estudio

import (
	"testing"
	"time"
)

func TestTheGame(t *testing.T) {
	now := time.UnixMilli(1_700_000_000_000)
	g := Graphic{Name: "m", Kind: GraphicScore, Score: &Score{Sport: "futbol", Timed: true, Home: Team{Name: " Local ", Color: "x", Points: -4}}, Watch: &Watch{}}
	if err := g.check(t.TempDir()); err != nil || g.Score.Home.Name != "Local" || g.Score.Home.Points != 0 || g.Score.Home.Color != "#1f6feb" {
		t.Fatalf("%v %+v", err, g.Score)
	}
	do := func(what string, n, sec int) {
		t.Helper()
		if err := g.play(what, n, sec, now); err != nil {
			t.Fatal(what, err)
		}
	}
	do("clock", 1, -1)
	do("clock", 1, -1) // twice does nothing
	now = now.Add(61 * time.Second)
	do("home", 1, -1)
	do("home", -5, -1)
	do("away", 3, -1)
	do("added", 2, -1)
	if g.Watch.gone(now) != 61000 || g.Score.Home.Points != 0 || g.Score.Away.Points != 3 || g.Score.Added != 2 {
		t.Errorf("%+v %+v", g.Watch, g.Score)
	}
	edited := g
	edited.Score, edited.Watch = &Score{Sport: "futbol", Home: Team{Name: "otro"}}, &Watch{}
	old := g
	edited.keepScore(&old)
	if edited.Score.Away.Points != 3 || edited.Score.Home.Name != "otro" || !edited.Watch.On {
		t.Errorf("an edit loses the game: %+v %+v", edited.Score, edited.Watch)
	}
	do("period", 1, 2700)
	if g.Watch.On || g.Watch.gone(now.Add(time.Minute)) != 2700_000 || g.Score.Period != 1 || g.Score.Added != 0 {
		t.Errorf("%+v %+v", g.Watch, g.Score)
	}
	do("clock", 1, -1)
	now = now.Add(5 * time.Second)
	do("clock", 0, -1)
	now = now.Add(time.Hour)
	do("clock", 1, -1)
	if got := g.Watch.gone(now.Add(time.Second)); got != 2706_000 {
		t.Errorf("after a stop: %d", got)
	}
	do("zero", 0, 0)
	if g.Score.Away.Points != 0 || g.Watch.gone(now) != 0 || g.Score.Home.Name != "Local" {
		t.Errorf("%+v", g.Score)
	}
	g.Watch = &Watch{Down: true, Length: 600}
	do("time", 0, 90)
	if g.Watch.gone(now) != 510_000 {
		t.Errorf("a countdown: %+v", g.Watch)
	}
	if g.play("x", 1, 0, now) == nil || (&Graphic{Kind: GraphicLogo}).play("home", 1, 0, now) == nil || (&Graphic{Name: "m", Kind: GraphicScore}).check("") == nil {
		t.Error("what is not a game")
	}
}
