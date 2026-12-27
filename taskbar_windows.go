package main

import (
	"log"
	"os"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The window belongs to another program (nodo-estudio-ventana.exe). For the taskbar both are one: the shortcuts, which the
// installer marks with the same name, and what is pinned from the window opens the studio.

const appID = "HCDestroyer.NodoEstudio" // as in installer.nsi and ventana/app/src/main.rs

var (
	shell32            = windows.NewLazySystemDLL("shell32.dll")
	procSetAppID       = shell32.NewProc("SetCurrentProcessExplicitAppUserModelID")
	procStoreForWindow = shell32.NewProc("SHGetPropertyStoreForWindow")

	iidPropertyStore = windows.GUID{Data1: 0x886D8EEB, Data2: 0x8CF2, Data3: 0x4446, Data4: [8]byte{0x8D, 0x02, 0xCD, 0xBA, 0x1D, 0xBD, 0xCF, 0x99}}
	appModel         = windows.GUID{Data1: 0x9F4C2855, Data2: 0x9F79, Data3: 0x4B39, Data4: [8]byte{0xA8, 0xD0, 0xE1, 0xD4, 0x2D, 0xE1, 0xD5, 0xF3}}
)

const (
	storeSet    = 6
	storeCommit = 7

	relaunchCommand = 2
	relaunchIcon    = 3
	relaunchName    = 4
	modelID         = 5
)

type propertyKey struct {
	set windows.GUID
	id  uint32
}

// propVariant holds words (VT_LPWSTR).
type propVariant struct {
	kind uint16
	_    [3]uint16
	text *uint16
	_    uintptr
}

func nameApp() {
	if r, _, _ := procSetAppID.Call(uintptr(unsafe.Pointer(utf16(appID)))); r != 0 {
		log.Printf("taskbar: %#x", r)
	}
}

// ownWindow tells the taskbar that a window of another program is of this one.
func ownWindow(h uintptr) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	procOleInitialize.Call(0)
	defer procOleUninitialize.Call()
	var store *com
	if r, _, _ := procStoreForWindow.Call(h, uintptr(unsafe.Pointer(&iidPropertyStore)), uintptr(unsafe.Pointer(&store))); r != 0 || store == nil {
		log.Printf("taskbar: %#x", r)
		return
	}
	defer store.call(comRelease)
	for _, p := range []struct {
		id   uint32
		text string
	}{{relaunchCommand, `"` + exe + `"`}, {relaunchName, windowTitle}, {relaunchIcon, exe + ",0"}, {modelID, appID}} {
		k, v := propertyKey{appModel, p.id}, propVariant{kind: 31, text: utf16(p.text)}
		if r := store.call(storeSet, uintptr(unsafe.Pointer(&k)), uintptr(unsafe.Pointer(&v))); r != 0 {
			log.Printf("taskbar: %d: %#x", p.id, r)
		}
		runtime.KeepAlive(&v)
	}
	store.call(storeCommit)
}
