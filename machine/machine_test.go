package machine

import (
	"runtime"
	"testing"
	"time"
)

func TestCards(t *testing.T) {
	used := map[string]float64{
		"pid_10_luid_0x0_0xA_phys_0_eng_0_engtype_3D":          20,
		"pid_11_luid_0x0_0xA_phys_0_eng_0_engtype_3D":          15,
		"pid_10_luid_0x0_0xB_phys_0_eng_0_engtype_3D":          5,
		"pid_10_luid_0x0_0xA_phys_0_eng_3_engtype_VideoEncode": 12,
		"pid_11_luid_0x0_0xA_phys_0_eng_5_engtype_VideoDecode": 90,
		"other": 7,
	}
	all, own, e, oe := cards(used, func(p string) bool { return p == "10" })
	if all != 35 || own != 20 || e != 12 || oe != 12 {
		t.Error(all, own, e, oe)
	}
}

// Two threads that never rest are seen as two cores of this program.
func TestLook(t *testing.T) {
	var m Meter
	defer m.Close()
	if _, ready := m.Look(); ready {
		t.Error("it answers before measuring")
	}
	stop := make(chan struct{})
	for range 2 {
		go func() {
			runtime.LockOSThread()
			for {
				select {
				case <-stop:
					return
				default:
				}
			}
		}()
	}
	time.Sleep(2 * time.Second)
	close(stop)
	began := time.Now()
	s, ready := m.Look()
	t.Logf("%+v, in %v", s, time.Since(began).Round(time.Millisecond))
	want := 200 / float64(runtime.NumCPU())
	if !ready || s.Own.CPU < want*.8 || s.Own.CPU > want*1.35 {
		t.Errorf("this program: %.1f %%, not %.1f", s.Own.CPU, want)
	}
	if s.All.CPU < s.Own.CPU || s.All.CPU > 100 || s.TotalMB < 1000 || s.All.MB > s.TotalMB || s.Own.MB < 1 {
		t.Error("the computer")
	}
	if again, _ := m.Look(); again != s {
		t.Error("it measured again too soon")
	}
}
