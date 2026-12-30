package estudio

import (
	"slices"
	"strings"
)

// Group is a place for scenes that go together, as the tabs of a drawer. Which ones it has is said by each scene.
type Group struct {
	Name  string `json:"name"`
	Color string `json:"color,omitempty"`
}

// GroupChange is a group as the page wants it. Was is the name that it had: its scenes go with it to the new one.
type GroupChange struct {
	Group
	Was string `json:"was"`
}

const maxGroups = 40

func goodGroup(name string) (string, bool) {
	name = strings.TrimSpace(name)
	return name, name != "" && len(name) <= 60
}

// tidyGroups leaves each group once, and the ones of all the scenes, in the order in which they are.
func (s *Settings) tidyGroups() {
	out, seen := []Group{}, map[string]bool{}
	add := func(g Group) {
		name, ok := goodGroup(g.Name)
		if !ok || seen[name] {
			return
		}
		if !aColor.MatchString(g.Color) {
			g.Color = ""
		}
		seen[name] = true
		out = append(out, Group{Name: name, Color: g.Color})
	}
	for _, g := range s.Groups {
		if len(out) < maxGroups {
			add(g)
		}
	}
	for _, t := range s.Takes {
		add(Group{Name: t.Group})
	}
	s.Groups = out
}

// changeGroups renames, orders, colors and removes them. The scenes of one that is not there any more have no group.
func (s *Settings) changeGroups(in []GroupChange) error {
	if len(in) > maxGroups {
		return ErrFull
	}
	names, next := map[string]string{}, []Group{}
	for _, g := range in {
		name, ok := goodGroup(g.Name)
		if !ok || slices.ContainsFunc(next, func(o Group) bool { return o.Name == name }) {
			return ErrInvalid
		}
		if g.Was != "" {
			names[g.Was] = name
		}
		next = append(next, Group{Name: name, Color: g.Color})
	}
	s.Groups, s.Takes = next, slices.Clone(s.Takes)
	for i := range s.Takes {
		s.Takes[i].Group = names[s.Takes[i].Group]
	}
	s.tidyGroups()
	return nil
}

// gather puts scenes in a group, that is made if it was not there; with no name they are left out of theirs.
func (s *Settings) gather(ids []string, name string) error {
	name = strings.TrimSpace(name)
	if len(name) > 60 || len(ids) == 0 {
		return ErrInvalid
	}
	for _, id := range ids {
		if s.take(id) == nil {
			return ErrNotFound
		}
	}
	if name != "" && len(s.Groups) >= maxGroups && !slices.ContainsFunc(s.Groups, func(g Group) bool { return g.Name == name }) {
		return ErrFull
	}
	s.Takes = slices.Clone(s.Takes)
	for _, id := range ids {
		s.take(id).Group = name
	}
	s.tidyGroups()
	return nil
}
