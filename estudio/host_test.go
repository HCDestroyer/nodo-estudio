package estudio

import (
	"reflect"
	"testing"

	"nodo/estudio/machine"
	"nodo/estudio/uplink"
)

func TestHostChecks(t *testing.T) {
	cable, phone := uplink.Path{ID: "Ethernet", Kind: uplink.KindCable, Use: uplink.UseNormal}, uplink.Path{ID: "Ethernet 3", Kind: uplink.KindMobile, Use: uplink.UseNormal}
	off := phone
	off.Use = uplink.UseOff
	free := machine.Host{Free: []string{"Ethernet", "Ethernet 3", "Wi-Fi"}}
	for name, c := range map[string]struct {
		h    machine.Host
		nets []uplink.Path
		want []Check
	}{
		"an office":        {free, []uplink.Path{cable, off}, nil},
		"the street":       {free, []uplink.Path{cable, phone}, []Check{{ID: "data", State: CheckWarn, About: []string{"Ethernet", "Ethernet 3"}}}},
		"only the phone":   {free, []uplink.Path{phone}, []Check{{ID: "data", State: CheckWarn, About: []string{"Ethernet 3"}}}},
		"already measured": {machine.Host{}, []uplink.Path{cable, phone}, nil},
		"all of it": {machine.Host{Battery: true, Percent: 40, Restart: true, Free: free.Free}, []uplink.Path{phone}, []Check{{ID: "power", State: CheckWarn, Value: 40}, {ID: "updates", State: CheckWarn},
			{ID: "data", State: CheckWarn, About: []string{"Ethernet 3"}}}},
	} {
		if got := hostChecks(c.h, c.nets); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v", name, got)
		}
	}
}
