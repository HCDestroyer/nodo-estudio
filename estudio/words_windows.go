package estudio

import (
	"time"

	"nodo/estudio/motor"
)

// textSource makes white (or other) letters. Colours are in the engine's order: blue, green, red.
func textSource(s string, size int, bgr int, bold bool) motor.Source {
	style, flags := "Regular", 0
	if bold {
		style, flags = "Bold", 1
	}
	t := motor.NewSource("text_gdiplus_v3", "text", motor.Settings{"text": s, "color": bgr, "font": map[string]any{"face": "Segoe UI", "style": style, "size": size, "flags": flags}})
	for range 50 { // the engine draws it with its next picture, and only then it has a size
		if w, _ := t.Size(); w > 0 || s == "" {
			break
		}
		time.Sleep(4 * time.Millisecond)
	}
	return t
}
