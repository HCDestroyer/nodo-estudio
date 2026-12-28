package motor

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Video is the size and pace of the picture.
type Video struct{ Width, Height, FPS int }

// Config says where the library is and what to make.
type Config struct {
	Root   string // the folder with bin/64bit, obs-plugins/64bit and data
	Config string // where modules keep their settings
	Video  Video
	Log    func(string) // called from any thread
}

// Engine is the running library. There is one per process.
type Engine struct {
	cfg    Config
	jobs   chan func()
	done   chan struct{}
	graph  graphics
	look   look
	move   moves
	seats  seats
	meters meters
	Failed []string // modules that did not load
}

type videoInfo struct {
	module                 *byte
	fpsNum, fpsDen         uint32
	baseW, baseH           uint32
	outW, outH             uint32
	format, adapter        uint32
	gpuConversion          uint32
	space, colorRange, how uint32
}

const (
	formatNV12 = 2
	space709   = 2
	rangeTV    = 1
	bicubic    = 2
	stereo     = 2
)

// modules that the studio uses. Any other in the folder is left alone.
var modules = []string{"win-dshow", "win-wasapi", "win-capture", "obs-ffmpeg", "obs-nvenc", "obs-qsv11", "obs-x264",
	"obs-outputs", "obs-text", "image-source", "obs-transitions", "obs-filters", "rtmp-services", "decklink", "obs-browser"}

var kernel = windows.NewLazySystemDLL("kernel32.dll")

// Open starts the library.
func Open(cfg Config) (*Engine, error) {
	e := &Engine{cfg: cfg, jobs: make(chan func()), done: make(chan struct{})}
	started := make(chan error, 1)
	go func() {
		runtime.LockOSThread() // the library is started and used from one thread, with its COM apartment
		if err := e.start(); err != nil {
			started <- err
			return
		}
		started <- nil
		for f := range e.jobs {
			f()
		}
		e.stopGraphics()
		call("obs_shutdown")
		close(e.done)
	}()
	if err := <-started; err != nil {
		return nil, err
	}
	return e, nil
}

// holdSoundQueue keeps the queue of Windows where the microphones work open for as long as the program lives. Without it, a
// microphone that opened next to a camera of a mixer could find it closed: it was never heard, and the engine never closed.
func holdSoundQueue() {
	if p := windows.NewLazySystemDLL("rtworkq.dll").NewProc("RtwqStartup"); p.Find() == nil {
		_, _, _ = p.Call()
	}
}

// Do runs f on the engine's thread and waits for it. Never call it from the window's thread: the library may need that
// thread to answer, for example when it opens a monitor.
func (e *Engine) Do(f func()) {
	d := make(chan struct{})
	e.jobs <- func() { defer close(d); f() }
	<-d
}

// Close stops the library. Release every source and output first.
func (e *Engine) Close() {
	close(e.jobs)
	<-e.done
}

var procDpiAwareness = windows.NewLazySystemDLL("user32.dll").NewProc("SetProcessDpiAwarenessContext")

// realPixels asks Windows for the pixels as they are. Capturing the screen does not work without it.
func realPixels() {
	if procDpiAwareness.Find() == nil { // Windows 10 1703 and later
		procDpiAwareness.Call(^uintptr(3)) // per monitor, v2
	}
}

func (e *Engine) start() error {
	holdSoundQueue()
	realPixels()
	bin := filepath.Join(e.cfg.Root, "bin", "64bit")
	// The library looks for its helpers from its own folder.
	if err := os.Chdir(bin); err != nil {
		return err
	}
	if err := load(bin); err != nil {
		return err
	}
	e.hookLog()
	if err := os.MkdirAll(e.cfg.Config, 0o700); err != nil {
		return err
	}
	slash := func(p string) string { return filepath.ToSlash(p) }
	if !yes("obs_startup", uintptr(unsafe.Pointer(str("es-ES"))), uintptr(unsafe.Pointer(str(slash(e.cfg.Config)))), 0) {
		return errors.New("the video library did not start")
	}
	call("obs_add_data_path", uintptr(unsafe.Pointer(str(slash(filepath.Join(e.cfg.Root, "data", "libobs"))+"/"))))
	v := e.cfg.Video
	info := videoInfo{module: str("libobs-d3d11"), fpsNum: uint32(v.FPS), fpsDen: 1, baseW: uint32(v.Width), baseH: uint32(v.Height),
		outW: uint32(v.Width), outH: uint32(v.Height), format: formatNV12, gpuConversion: 1, space: space709, colorRange: rangeTV, how: bicubic}
	if r := int32(call("obs_reset_video", uintptr(unsafe.Pointer(&info)))); r != 0 {
		return fmt.Errorf("the graphics card could not be used (%d)", r)
	}
	sound := [2]uint32{48000, stereo}
	if !yes("obs_reset_audio", uintptr(unsafe.Pointer(&sound))) {
		return errors.New("the sound could not be started")
	}
	for _, m := range modules {
		var mod uintptr
		dll := slash(filepath.Join(e.cfg.Root, "obs-plugins", "64bit", m+".dll"))
		dir := slash(filepath.Join(e.cfg.Root, "data", "obs-plugins", m))
		r := int32(call("obs_open_module", uintptr(unsafe.Pointer(&mod)), uintptr(unsafe.Pointer(str(dll))), uintptr(unsafe.Pointer(str(dir)))))
		if r != 0 || !yes("obs_init_module", mod) {
			e.Failed = append(e.Failed, m)
		}
	}
	call("obs_post_load_modules")
	startShapes()
	return nil
}

var (
	logOnce sync.Once
	vsn     = windows.NewLazySystemDLL("msvcrt.dll").NewProc("_vsnprintf")
)

// hookLog sends what the library says to cfg.Log.
func (e *Engine) hookLog() {
	if e.cfg.Log == nil {
		return
	}
	logOnce.Do(func() {
		cb := windows.NewCallback(func(level, format, args, _ uintptr) uintptr {
			if int32(level) > 300 { // debug
				return 0
			}
			buf := make([]byte, 2048)
			vsn.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)-1), format, args)
			e.cfg.Log(strings.TrimRight(windows.ByteSliceToString(buf), "\r\n"))
			return 0
		})
		call("base_set_log_handler", cb, 0)
	})
}

// Health is how the engine keeps up.
type Health struct {
	Frames, Lagged uint32
	FrameMs        float64
}

// Health may be called from any thread.
func (e *Engine) Health() Health {
	return Health{Frames: uint32(call("obs_get_total_frames")), Lagged: uint32(call("obs_get_lagged_frames")),
		FrameMs: float64(call("obs_get_average_frame_time_ns")) / 1e6}
}

// Version of the library.
func (e *Engine) Version() string { return text(call("obs_get_version_string")) }

// Encoders lists the encoders of this computer.
func (e *Engine) Encoders() []string {
	var out []string
	e.Do(func() {
		for i := uintptr(0); ; i++ {
			var id uintptr
			if !yes("obs_enum_encoder_types", i, uintptr(unsafe.Pointer(&id))) {
				return
			}
			out = append(out, text(id))
		}
	})
	return out
}
