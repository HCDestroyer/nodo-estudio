package machine

import (
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Host is what Windows may do in the middle of a program, and is better known before it.
type Host struct {
	Battery bool // it works on its battery
	Percent int
	Restart bool // an update waits for the computer to start again
	// Free are the connections, by the name Windows shows, by which it thinks it may download as much as it wants.
	Free []string
}

var (
	kernel32         = windows.NewLazySystemDLL("kernel32.dll")
	procPowerStatus  = kernel32.NewProc("GetSystemPowerStatus")
	procCreate       = windows.NewLazySystemDLL("ole32.dll").NewProc("CoCreateInstance")
	clsidNetworkList = windows.GUID{Data1: 0xDCB00C01, Data2: 0x570F, Data3: 0x4A9B, Data4: [8]byte{0x8D, 0x69, 0x19, 0x9F, 0xDB, 0xA5, 0x72, 0x3B}}
	iidNetworkList   = windows.GUID{Data1: 0xDCB00000, Data2: 0x570F, Data3: 0x4A9B, Data4: [8]byte{0x8D, 0x69, 0x19, 0x9F, 0xDB, 0xA5, 0x72, 0x3B}}
	iidCost          = windows.GUID{Data1: 0xDCB0000A, Data2: 0x570F, Data3: 0x4A9B, Data4: [8]byte{0x8D, 0x69, 0x19, 0x9F, 0xDB, 0xA5, 0x72, 0x3B}}
)

// LookHost asks Windows. What it does not say is taken as well.
func LookHost() Host {
	var h Host
	var p struct {
		Line, Flag, Percent, Saver byte
		Left, Full                 uint32
	}
	if r, _, _ := procPowerStatus.Call(uintptr(unsafe.Pointer(&p))); r != 0 {
		h.Battery = p.Line == 0
		h.Percent = min(int(p.Percent), 100)
	}
	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows\CurrentVersion\WindowsUpdate\Auto Update\RebootRequired`, registry.QUERY_VALUE); err == nil {
		k.Close()
		h.Restart = true
	}
	h.Free = freeNetworks()
	return h
}

// face is a COM object: its first word is the list of what it does.
type face struct{ does *[32]uintptr }

const (
	faceQuery   = 0
	faceRelease = 2

	listConnections   = 9 // INetworkListManager
	manyNext          = 8 // IEnumNetworkConnections
	connectionIsOn    = 9 // INetworkConnection
	connectionAdapter = 12
	costGet           = 3 // INetworkConnectionCost

	costUnrestricted = 1
	clsAll           = 23 // wherever the object is served from
)

func (f *face) call(n int, a ...uintptr) uintptr {
	r, _, _ := syscall.SyscallN(f.does[n], append([]uintptr{uintptr(unsafe.Pointer(f))}, a...)...)
	return r
}

func freeNetworks() []string {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := windows.CoInitializeEx(0, windows.COINIT_MULTITHREADED); err == nil || err == syscall.Errno(1) {
		defer windows.CoUninitialize()
	}
	var list *face
	if r, _, _ := procCreate.Call(uintptr(unsafe.Pointer(&clsidNetworkList)), 0, clsAll, uintptr(unsafe.Pointer(&iidNetworkList)), uintptr(unsafe.Pointer(&list))); r != 0 || list == nil {
		return nil
	}
	defer list.call(faceRelease)
	var many *face
	if list.call(listConnections, uintptr(unsafe.Pointer(&many))) != 0 || many == nil {
		return nil
	}
	defer many.call(faceRelease)
	names := adapters()
	var out []string
	for range 64 {
		var c *face
		var got uint32
		if many.call(manyNext, 1, uintptr(unsafe.Pointer(&c)), uintptr(unsafe.Pointer(&got))) != 0 || c == nil {
			break
		}
		if name := names[adapterOf(c)]; name != "" && costOf(c)&0xFFFF == costUnrestricted {
			out = append(out, name)
		}
		c.call(faceRelease)
	}
	return out
}

func adapterOf(c *face) string {
	var id windows.GUID
	if c.call(connectionAdapter, uintptr(unsafe.Pointer(&id))) != 0 {
		return ""
	}
	return strings.ToUpper(id.String())
}

func costOf(c *face) (cost uint32) {
	var x *face
	if c.call(faceQuery, uintptr(unsafe.Pointer(&iidCost)), uintptr(unsafe.Pointer(&x))) != 0 || x == nil {
		return 0
	}
	defer x.call(faceRelease)
	if x.call(costGet, uintptr(unsafe.Pointer(&cost))) != 0 {
		return 0
	}
	return cost
}

// adapters are the names people see, by the adapter's own.
func adapters() map[string]string {
	out := map[string]string{}
	size := uint32(32 << 10)
	for range 4 {
		buf := make([]byte, size)
		first := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0]))
		err := windows.GetAdaptersAddresses(windows.AF_UNSPEC, windows.GAA_FLAG_SKIP_DNS_SERVER|windows.GAA_FLAG_SKIP_MULTICAST|windows.GAA_FLAG_SKIP_ANYCAST, 0, first, &size)
		if err == windows.ERROR_BUFFER_OVERFLOW {
			continue
		}
		if err == nil {
			for a := first; a != nil; a = a.Next {
				out[strings.ToUpper(windows.BytePtrToString(a.AdapterName))] = windows.UTF16PtrToString(a.FriendlyName)
			}
		}
		break
	}
	return out
}

// running is the file of a program of this session, by its name; "" when it is not running.
func running(name string) string {
	var mine uint32
	if windows.ProcessIdToSessionId(windows.GetCurrentProcessId(), &mine) != nil {
		return ""
	}
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(snap)
	e := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		var its uint32
		if !strings.EqualFold(windows.UTF16ToString(e.ExeFile[:]), name) || windows.ProcessIdToSessionId(e.ProcessID, &its) != nil || its != mine {
			continue
		}
		p, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, e.ProcessID)
		if err != nil {
			continue
		}
		var buf [1024]uint16
		n := uint32(len(buf))
		err = windows.QueryFullProcessImageName(p, 0, &buf[0], &n)
		windows.CloseHandle(p)
		if err == nil {
			return filepath.Clean(windows.UTF16ToString(buf[:n]))
		}
	}
	return ""
}
