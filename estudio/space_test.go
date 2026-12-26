package estudio

import (
	"reflect"
	"slices"
	"testing"
)

func TestSpaceKeepsEveryPanel(t *testing.T) {
	first := firstSpace()
	var all []string
	for _, c := range first.Columns {
		all = append(all, slices.Concat(c.Stacks...)...)
	}
	slices.Sort(all)
	for name, s := range map[string]Space{
		"nothing":   {},
		"half":      {Top: 300, Columns: []Column{{Width: 100, Stacks: [][]string{{"sound", "scenes"}}}}},
		"twice":     {Top: 1, Columns: []Column{{Width: 50, Stacks: [][]string{{"sound"}, {"sound"}, nil}}, {Width: 50, Stacks: [][]string{{"sound", "no"}}}}},
		"many":      {Columns: []Column{{Width: 25, Stacks: [][]string{{"sound"}}}, {Width: 25, Stacks: [][]string{{"scenes"}}}, {Width: 25, Stacks: [][]string{{"replay"}}}, {Width: 25, Stacks: [][]string{{"mixer"}}}}},
		"too thin":  {Columns: []Column{{Width: 95, Stacks: [][]string{{"sound"}}}, {Width: 5, Stacks: [][]string{{"scenes"}}}}},
		"below all": {Columns: []Column{{Width: -20, Stacks: [][]string{{"sound"}}}, {Width: 120, Stacks: [][]string{{"scenes"}}}}},
	} {
		s.repair()
		var got []string
		wide := 0
		for _, c := range s.Columns {
			got = append(got, slices.Concat(c.Stacks...)...)
			if wide += c.Width; c.Width < narrowest || len(c.Stacks) == 0 {
				t.Errorf("%s: %+v", name, s.Columns)
			}
		}
		slices.Sort(got)
		if !slices.Equal(got, all) || wide != 100 || len(s.Columns) > maxColumns || s.Top != 0 && (s.Top < shortestTop || s.Top > tallestTop) {
			t.Errorf("%s: %+v", name, s)
		}
	}
	mine := Space{Top: 40, Columns: []Column{{Width: 30, Stacks: [][]string{{"sound", "graphics"}}}, {Width: 70, Stacks: [][]string{{"scenes"}, {"buttons"}, {"replay"}, {"score"}, {"words", "prompter"}, {"mixer"}}}}}
	same := mine
	if same.repair(); !reflect.DeepEqual(same, mine) {
		t.Errorf("a good one was changed: %+v", same)
	}
}
