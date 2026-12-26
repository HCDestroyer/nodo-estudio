// Command atem-simulado answers as a small ATEM on this computer: go run ./scripts/atem-simulado [127.0.0.1:9910]
package main

import (
	"fmt"
	"os"
	"time"

	"nodo/estudio/mixer/sim"
)

func main() {
	at := "127.0.0.1:9910"
	if len(os.Args) > 1 {
		at = os.Args[1]
	}
	m, err := sim.Start(at)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	last := [2]int{}
	for {
		p, v := m.Now()
		if now := [2]int{p, v}; now != last {
			fmt.Println("program", p, "preview", v)
			last = now
		}
		time.Sleep(50 * time.Millisecond)
	}
}
