package main

import (
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Windows' own dialogs to choose files and folders (IFileOpenDialog), dark as the rest of the program.

var (
	procCoCreateInstance = ole32.NewProc("CoCreateInstance")

	clsidFileOpen = windows.GUID{Data1: 0xDC1C5A9C, Data2: 0xE88A, Data3: 0x4DDE, Data4: [8]byte{0xA5, 0xA1, 0x60, 0xF8, 0x2A, 0x20, 0xAE, 0xF7}}
	iidFileOpen   = windows.GUID{Data1: 0xD57C7288, Data2: 0xD4AD, Data3: 0x4768, Data4: [8]byte{0xBE, 0x02, 0x9D, 0x96, 0x95, 0x32, 0xD9, 0x60}}
)

// Places of the functions in the tables of the interfaces.
const (
	comRelease       = 2
	dialogShow       = 3
	dialogFileTypes  = 4
	dialogOptions    = 9
	dialogGetOptions = 10
	dialogTitle      = 17
	dialogResults    = 27
	itemsCount       = 7
	itemsAt          = 8
	itemName         = 5

	fosPickFolders = 0x20
	fosFileSystem  = 0x40
	fosMany        = 0x200
	fosMustExist   = 0x800 | 0x1000
	nameFileSystem = 0x80058000
)

type com struct{ table *[40]uintptr }

func (c *com) call(n int, args ...uintptr) uintptr {
	r, _, _ := syscall.SyscallN(c.table[n], append([]uintptr{uintptr(unsafe.Pointer(c))}, args...)...)
	return r
}

type fileType struct{ name, spec *uint16 }

func utf16(s string) *uint16 {
	p, _ := windows.UTF16PtrFromString(s)
	return p
}

// goDark asks Windows to draw its dialogs dark. It has no public name in uxtheme (SetPreferredAppMode); without it they are
// just light.
func goDark() {
	h, err := windows.LoadLibraryEx("uxtheme.dll", 0, windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
	if err != nil || windows.RtlGetVersion().BuildNumber < 18362 {
		return
	}
	if f, err := windows.GetProcAddressByOrdinal(h, 135); err == nil {
		_, _, _ = syscall.SyscallN(f, 2)
	}
}

// PickFile opens the dialog for a kind of file. It is run on a thread of its own, so the program goes on meanwhile.
func (d *desk) PickFile(kind string) []string {
	got := make(chan []string)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		procOleInitialize.Call(0)
		defer procOleUninitialize.Call()
		got <- d.pick(kind)
	}()
	return <-got
}

func (d *desk) pick(kind string) []string {
	const images, clips, films = "*.png;*.jpg;*.jpeg;*.gif;*.webp;*.apng", "*.mp4;*.webm", ";*.mov;*.mkv;*.avi;*.ts;*.m4v"
	title, name, spec, opts := "Elegir imagen", "Imágenes", images+";*.bmp", uintptr(fosMustExist)
	switch kind {
	case "folder":
		title, spec, opts = "Carpeta de las grabaciones", "", fosPickFolders
	case "video":
		title, name, spec = "Elegir video", "Videos y sonido", clips+films+";*.mp3;*.wav;*.m4a"
	case "list":
		title, name, spec, opts = "Elegir videos e imágenes", "Videos e imágenes", clips+films+";"+images+";*.bmp", opts|fosMany
	case "logo":
		title, spec = "Elegir logo", images+";*.svg"
	case "over":
		title, name, spec = "Elegir imagen o animación", "Imágenes y animaciones", images+";*.svg;"+clips+films
	case "ads":
		title, name, spec, opts = "Elegir imágenes y videos", "Imágenes y videos", images+";*.svg;"+clips+films, opts|fosMany
	}
	var dlg *com
	if r, _, _ := procCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidFileOpen)), 0, 1, uintptr(unsafe.Pointer(&iidFileOpen)), uintptr(unsafe.Pointer(&dlg))); r != 0 || dlg == nil {
		return nil
	}
	defer dlg.call(comRelease)
	var had uint32
	dlg.call(dialogGetOptions, uintptr(unsafe.Pointer(&had)))
	dlg.call(dialogOptions, uintptr(had)|fosFileSystem|opts)
	dlg.call(dialogTitle, uintptr(unsafe.Pointer(utf16(title))))
	if spec != "" {
		types := []fileType{{utf16(name), utf16(spec)}}
		dlg.call(dialogFileTypes, 1, uintptr(unsafe.Pointer(&types[0])))
	}
	if dlg.call(dialogShow, d.hwnd) != 0 { // «cancel» too
		return nil
	}
	var items *com
	if dlg.call(dialogResults, uintptr(unsafe.Pointer(&items))) != 0 || items == nil {
		return nil
	}
	defer items.call(comRelease)
	var n uint32
	items.call(itemsCount, uintptr(unsafe.Pointer(&n)))
	var out []string
	for i := range n {
		var it *com
		if items.call(itemsAt, uintptr(i), uintptr(unsafe.Pointer(&it))) != 0 || it == nil {
			continue
		}
		var path *uint16
		if it.call(itemName, nameFileSystem, uintptr(unsafe.Pointer(&path))) == 0 && path != nil {
			out = append(out, windows.UTF16PtrToString(path))
			procTaskMemFree.Call(uintptr(unsafe.Pointer(path)))
		}
		it.call(comRelease)
	}
	return out
}
