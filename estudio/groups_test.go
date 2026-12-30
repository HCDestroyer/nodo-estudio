package estudio

import (
	"slices"
	"strings"
	"testing"
)

func TestGroups(t *testing.T) {
	s := Settings{Takes: []Take{{ID: "a", Group: "Cámaras"}, {ID: "b"}, {ID: "c", Group: "Videos"}, {ID: "d", Group: "Cámaras"}}, Groups: []Group{{Name: "Videos", Color: "#ff0000"}, {Name: " "}, {Name: "Videos"}, {Name: "Vacío", Color: "red"}}}
	of := func() (out string) {
		for _, x := range s.Takes {
			out += x.Group + "|"
		}
		return out
	}
	want := func(what string, groups []Group, takes string) {
		t.Helper()
		if !slices.Equal(s.Groups, groups) || of() != takes {
			t.Errorf("%s: %+v, %s", what, s.Groups, of())
		}
	}
	s.tidyGroups()
	want("tidy", []Group{{"Videos", "#ff0000"}, {"Vacío", ""}, {"Cámaras", ""}}, "Cámaras||Videos|Cámaras|")
	if err := s.changeGroups([]GroupChange{{Group{"Fijas", "#00ff00"}, "Cámaras"}, {Group{"Nuevo", ""}, ""}, {Group{"Vacío", ""}, "Vacío"}}); err != nil {
		t.Fatal(err)
	}
	want("renamed, ordered and one removed", []Group{{"Fijas", "#00ff00"}, {"Nuevo", ""}, {"Vacío", ""}}, "Fijas|||Fijas|")
	// Two that change their names with each other.
	if err := s.changeGroups([]GroupChange{{Group{"Nuevo", ""}, "Fijas"}, {Group{"Fijas", ""}, "Nuevo"}}); err != nil {
		t.Fatal(err)
	}
	want("swapped", []Group{{"Nuevo", ""}, {"Fijas", ""}}, "Nuevo|||Nuevo|")
	before := s.Takes
	if err := s.gather([]string{"b", "c"}, " Fijas "); err != nil {
		t.Fatal(err)
	}
	want("gathered", []Group{{"Nuevo", ""}, {"Fijas", ""}}, "Nuevo|Fijas|Fijas|Nuevo|")
	if before[1].Group != "" {
		t.Error("the ones of before were changed: another one may be reading them")
	}
	if err := s.gather([]string{"a"}, "Otro más"); err != nil || len(s.Groups) != 3 {
		t.Error("a new one is made", err, s.Groups)
	}
	if err := s.gather([]string{"a", "b"}, ""); err != nil {
		t.Fatal(err)
	}
	want("left out", []Group{{"Nuevo", ""}, {"Fijas", ""}, {"Otro más", ""}}, "||Fijas|Nuevo|")
	for what, err := range map[string]error{
		"nobody":         s.gather(nil, "x"),
		"who":            s.gather([]string{"a", "zz"}, "x"),
		"long":           s.gather([]string{"a"}, strings.Repeat("x", 61)),
		"twice":          s.changeGroups([]GroupChange{{Group{"x", ""}, ""}, {Group{"x ", ""}, ""}}),
		"without a name": s.changeGroups([]GroupChange{{Group{" ", ""}, "Nuevo"}}),
		"too many":       s.changeGroups(make([]GroupChange, maxGroups+1)),
	} {
		if err == nil {
			t.Errorf("%s is taken", what)
		}
	}
	want("nothing of that changed them", []Group{{"Nuevo", ""}, {"Fijas", ""}, {"Otro más", ""}}, "||Fijas|Nuevo|")
}
