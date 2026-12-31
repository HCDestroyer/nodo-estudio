package estudio

// Key takes away what has a colour from an input, as with a person in front of a green cloth: there it lets what is behind be seen.
type Key struct {
	Color  string  `json:"color"`
	Near   float64 `json:"near"`   // how much like it the rest has to be to go too: 0 to 100
	Smooth float64 `json:"smooth"` // how little by little it goes: 0 to 100
	Spill  float64 `json:"spill"`  // how much of the colour is taken away from what stays: 0 to 100
}

// keyGreen is that of the cloths that are sold.
const keyGreen = "#00b140"

// tidy leaves in it what the engine takes.
func (k *Key) tidy() *Key {
	if k == nil {
		return nil
	}
	v := *k
	if !aColor.MatchString(v.Color) {
		v.Color = keyGreen
	}
	for _, x := range []*float64{&v.Near, &v.Smooth, &v.Spill} {
		if !(*x > 0) { // what is not a number neither
			*x = 0
		}
		*x = min(*x, 100)
	}
	return &v
}

// settings are those of the filter of the engine.
func (k *Key) settings() map[string]any {
	c := rgb(k.Color)
	// The skin is not so far from the cloth as the scale of the filter lets go: beyond the middle of it nothing would stay.
	part := func(v float64) int { return max(int(v*5+.5), 1) }
	return map[string]any{
		"key_color_type": "custom",
		"key_color":      uint32(c[2]*255+.5)<<16 | uint32(c[1]*255+.5)<<8 | uint32(c[0]*255+.5),
		"similarity":     part(k.Near), "smoothness": part(k.Smooth), "spill": part(k.Spill),
	}
}
