package machine

import (
	"os"
	"runtime"
	"strconv"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	kernel     = windows.NewLazySystemDLL("kernel32.dll")
	idleCycles = kernel.NewProc("QueryIdleProcessorCycleTime")
	ownCycles  = kernel.NewProc("QueryProcessCycleTime")
	memStatus  = kernel.NewProc("GlobalMemoryStatusEx")
	memOf      = kernel.NewProc("K32GetProcessMemoryInfo")
	pdh        = windows.NewLazySystemDLL("pdh.dll")
	pdhOpen    = pdh.NewProc("PdhOpenQueryW")
	pdhAdd     = pdh.NewProc("PdhAddEnglishCounterW")
	pdhCollect = pdh.NewProc("PdhCollectQueryData")
	pdhArray   = pdh.NewProc("PdhGetFormattedCounterArrayW")
	pdhClose   = pdh.NewProc("PdhCloseQuery")
)

// Meter measures when it is asked to: between one question and the next. Nothing runs meanwhile.
// It counts cycles, because the times that Windows keeps miss most of what a program like this one does in short bursts.
type Meter struct {
	mu             sync.Mutex
	hz             float64
	at             time.Time
	idle           uint64
	own            map[uint32]uint64
	query, counter uintptr
	last           Sample
}

// Least is how far apart two measures are.
const Least = 900 * time.Millisecond

// Look says how much is in use. ready is false until there is something to compare with.
func (m *Meter) Look() (s Sample, ready bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.hz == 0 {
		m.hz = clockHz()
		m.openCards() // it takes a while the first time
	}
	now := time.Now()
	past := now.Sub(m.at)
	if !m.at.IsZero() && past < Least {
		return m.last, m.last.TotalMB > 0
	}
	idle, own := idleNow(), map[uint32]uint64{}
	mb, spent := 0.0, uint64(0)
	pids := tree(uint32(os.Getpid()))
	for pid := range pids {
		c, bytes := of(pid)
		own[pid] = c
		mb += bytes / (1 << 20)
		if was, ok := m.own[pid]; ok && c > was {
			spent += c - was
		}
	}
	first, wasIdle := m.own == nil || past > time.Minute, m.idle
	m.at, m.idle, m.own = now, idle, own
	used := m.cards()
	if first {
		m.last = Sample{}
		return m.last, false
	}
	whole := m.hz * past.Seconds() * float64(runtime.NumCPU())
	percent := func(v float64) float64 { return min(100, max(0, v*100/whole)) }
	s.Own.CPU, s.Own.MB = percent(float64(spent)), mb
	s.All.CPU = max(s.Own.CPU, percent(whole-float64(idle-wasIdle)))
	s.All.MB, s.TotalMB = memory()
	if used == nil {
		s.All.GPU, s.Own.GPU, s.All.Encode, s.Own.Encode = -1, -1, -1, -1
	} else {
		s.All.GPU, s.Own.GPU, s.All.Encode, s.Own.Encode = cards(used, func(pid string) bool {
			n, _ := strconv.ParseUint(pid, 10, 32)
			return pids[uint32(n)]
		})
	}
	m.last = s
	return s, true
}

// Close lets go of the counters.
func (m *Meter) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.query != 0 {
		pdhClose.Call(m.query)
		m.query = 0
	}
}

// clockHz is the pace of the counter of cycles: the one that the processor is sold with.
func clockHz() float64 {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `HARDWARE\DESCRIPTION\System\CentralProcessor\0`, registry.QUERY_VALUE)
	if err != nil {
		return 3e9
	}
	defer k.Close()
	v, _, err := k.GetIntegerValue("~MHz")
	if err != nil || v == 0 {
		return 3e9
	}
	return float64(v) * 1e6
}

func idleNow() (sum uint64) {
	per := make([]uint64, 256)
	n := uint32(len(per) * 8)
	if r, _, _ := idleCycles.Call(uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&per[0]))); r == 0 {
		return 0
	}
	for _, v := range per[:min(int(n/8), len(per))] {
		sum += v
	}
	return sum
}

// tree is this program and the ones it opened: the window, and those that draw web pages.
func tree(root uint32) map[uint32]bool {
	out := map[uint32]bool{root: true}
	h, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return out
	}
	defer windows.CloseHandle(h)
	above := map[uint32]uint32{}
	e := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(h, &e); err == nil; err = windows.Process32Next(h, &e) {
		above[e.ProcessID] = e.ParentProcessID
	}
	for range 4 {
		for pid, up := range above {
			if out[up] && pid != 0 {
				out[pid] = true
			}
		}
	}
	return out
}

func of(pid uint32) (cycles uint64, bytes float64) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return 0, 0
	}
	defer windows.CloseHandle(h)
	ownCycles.Call(uintptr(h), uintptr(unsafe.Pointer(&cycles)))
	var c struct {
		size, faults       uint32
		peak, now          uintptr
		pools              [4]uintptr
		pagefile, peakFile uintptr
	}
	c.size = uint32(unsafe.Sizeof(c))
	memOf.Call(uintptr(h), uintptr(unsafe.Pointer(&c)), uintptr(c.size))
	return cycles, float64(c.now)
}

func memory() (used, total float64) {
	var m struct {
		size, load  uint32
		total, free uint64
		rest        [5]uint64
	}
	m.size = uint32(unsafe.Sizeof(m))
	memStatus.Call(uintptr(unsafe.Pointer(&m)))
	return float64(m.total-m.free) / (1 << 20), float64(m.total) / (1 << 20)
}

// openCards asks for the counters of the video cards. Windows has them since 2017.
func (m *Meter) openCards() {
	if pdhAdd.Find() != nil {
		return
	}
	if r, _, _ := pdhOpen.Call(0, 0, uintptr(unsafe.Pointer(&m.query))); r != 0 {
		m.query = 0
		return
	}
	path, _ := windows.UTF16PtrFromString(`\GPU Engine(*)\Utilization Percentage`)
	if r, _, _ := pdhAdd.Call(m.query, uintptr(unsafe.Pointer(path)), 0, uintptr(unsafe.Pointer(&m.counter))); r != 0 {
		pdhClose.Call(m.query)
		m.query = 0
	}
}

func (m *Meter) cards() map[string]float64 {
	if m.query == 0 {
		return nil
	}
	if r, _, _ := pdhCollect.Call(m.query); r != 0 {
		return nil
	}
	type item struct {
		name   *uint16
		status uint32
		_      uint32
		value  float64
	}
	const asDouble, moreData = 0x200, 0x800007D2
	var size, count uint32
	r, _, _ := pdhArray.Call(m.counter, asDouble, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), 0)
	if uint32(r) != moreData || size == 0 {
		return nil
	}
	buf := make([]item, int(size)/int(unsafe.Sizeof(item{}))+1)
	r, _, _ = pdhArray.Call(m.counter, asDouble, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&buf[0])))
	if r != 0 {
		return nil
	}
	out := make(map[string]float64, count)
	for _, x := range buf[:count] {
		if x.status <= 1 && x.value > 0 { // valid, or new
			out[windows.UTF16PtrToString(x.name)] += x.value
		}
	}
	runtime.KeepAlive(buf)
	return out
}
