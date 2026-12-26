package estudio

import "slices"

// Space is how the person arranged the screen: the height of the monitors and where each panel is. It is of the computer, not
// of the panel that is open.
type Space struct {
	Top     int      `json:"top"`  // of the monitors, in % of the window; 0 is as much as fits
	Tile    int      `json:"tile"` // width of a scene; 0 is as it comes
	Pad     int      `json:"pad"`  // and of a button
	Columns []Column `json:"columns"`
}

// Column has stacks, one below another; the panels of a stack share its place, one at a time.
type Column struct {
	Width  int        `json:"width"` // %
	Stacks [][]string `json:"stacks"`
}

const (
	maxColumns  = 3
	narrowest   = 20
	shortestTop = 20
	tallestTop  = 75
)

func firstSpace() Space {
	return Space{Columns: []Column{
		{Width: 67, Stacks: [][]string{{"scenes", "buttons", "replay"}, {"score"}, {"words"}, {"prompter"}, {"mixer"}}},
		{Width: 33, Stacks: [][]string{{"sound"}, {"graphics"}}},
	}}
}

// repair leaves every panel in one place, whatever was saved: none can be lost, and a new one gets the place it comes with.
func (s *Space) repair() {
	first := firstSpace()
	left := map[string]int{}
	for i, c := range first.Columns {
		for _, st := range c.Stacks {
			for _, id := range st {
				left[id] = i
			}
		}
	}
	var cols []Column
	for _, c := range s.Columns {
		n := Column{Width: c.Width}
		for _, st := range c.Stacks {
			var keep []string
			for _, id := range st {
				if _, ok := left[id]; ok {
					delete(left, id)
					keep = append(keep, id)
				}
			}
			if keep != nil {
				n.Stacks = append(n.Stacks, keep)
			}
		}
		if n.Stacks == nil {
			continue
		}
		if len(cols) == maxColumns {
			cols[maxColumns-1].Stacks = append(cols[maxColumns-1].Stacks, n.Stacks...)
			continue
		}
		cols = append(cols, n)
	}
	if cols == nil {
		s.Columns = first.Columns
	} else {
		for _, c := range first.Columns {
			for _, st := range c.Stacks {
				for _, id := range st {
					if i, ok := left[id]; ok {
						at := &cols[min(i, len(cols)-1)]
						at.Stacks = append(at.Stacks, []string{id})
					}
				}
			}
		}
		s.Columns = cols
	}
	total := 0
	for _, c := range s.Columns {
		total += max(c.Width, 0)
	}
	if total != 100 || slices.ContainsFunc(s.Columns, func(c Column) bool { return c.Width < narrowest }) {
		for i := range s.Columns {
			s.Columns[i].Width = 100 / len(s.Columns)
		}
		s.Columns[0].Width += 100 % len(s.Columns)
	}
	within := func(v *int, low, high int) {
		if *v != 0 {
			*v = min(max(*v, low), high)
		}
	}
	within(&s.Top, shortestTop, tallestTop)
	within(&s.Tile, 120, 320)
	within(&s.Pad, 88, 200)
}
