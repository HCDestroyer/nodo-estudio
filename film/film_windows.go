package film

import (
	"fmt"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The libraries, with the number of the interface that the places below belong to: with another number they are not opened.
const (
	libUtil   = "avutil-60.dll"
	libCodec  = "avcodec-62.dll"
	libFormat = "avformat-62.dll"
	libScale  = "swscale-9.dll"
)

// Where things are in the structures of those libraries, from their public headers.
const (
	formatPB      = 32
	formatStreams = 48

	streamParams   = 16
	streamTimeBase = 32
	streamDuration = 48
	streamRate     = 88

	paramsType      = 0
	paramsCodec     = 4
	paramsFormat    = 44
	paramsWidth     = 72
	paramsHeight    = 76
	paramsAspect    = 80
	paramsRange     = 100
	paramsPrimaries = 104
	paramsTransfer  = 108
	paramsSpace     = 112

	frameLines  = 64
	frameWidth  = 104
	frameHeight = 108
	frameFormat = 116
	framePTS    = 136

	packetStream   = 36
	packetDuration = 64

	descFlags = 16
	hasAlpha  = 1 << 7
)

const (
	noTime    = -1 << 63
	again     = -11
	itsEnd    = -0x20464f45 // 'EOF '
	inside    = 1           // look for an option also in what is particular of the codec
	plain     = 0           // yuv420p
	bicubic   = 4 | 0x40000 // and rounded with care
	space709  = 1
	space601  = 6
	narrow    = 1
	toWrite   = 2
	tellWhere = 1 // SEEK_CUR
)

// readers are the kinds of file that are opened. Those that are only a list of others are not among them.
const readers = "mov,matroska,webm,avi,mpegts,mpeg,flv,asf,mxf,apng,gif"

type ratio struct{ Num, Den int32 }

func (r ratio) arg() uintptr { return uintptr(uint32(r.Num)) | uintptr(uint32(r.Den))<<32 }

type libs map[string]*windows.Proc

func (l libs) call(name string, args ...uintptr) uintptr {
	r, _, _ := syscall.SyscallN(l[name].Addr(), args...)
	return r
}

// try is for what gives a negative number when it cannot be.
func (l libs) try(name string, args ...uintptr) int { return int(int32(l.call(name, args...))) }

func open(bin string) (libs, error) {
	all := libs{}
	for _, x := range []struct {
		file  string
		names []string
	}{
		{libUtil, []string{"av_frame_alloc", "av_frame_free", "av_frame_get_buffer", "av_frame_make_writable", "av_frame_unref", "av_opt_set", "av_opt_set_q", "av_dict_set", "av_dict_free",
			"av_rescale_q", "av_get_pix_fmt", "av_pix_fmt_desc_get", "av_log_set_level"}},
		{libCodec, []string{"avcodec_alloc_context3", "avcodec_free_context", "avcodec_parameters_to_context", "avcodec_parameters_from_context", "avcodec_parameters_alloc", "avcodec_parameters_free", "avcodec_open2",
			"avcodec_send_packet", "avcodec_receive_frame", "avcodec_send_frame", "avcodec_receive_packet", "avcodec_find_encoder_by_name", "av_packet_alloc", "av_packet_free", "av_packet_unref", "av_packet_rescale_ts"}},
		{libScale, []string{"sws_getContext", "sws_freeContext", "sws_scale", "sws_setColorspaceDetails", "sws_getCoefficients"}},
		{libFormat, []string{"avformat_open_input", "avformat_close_input", "avformat_find_stream_info", "av_find_best_stream", "av_read_frame", "avformat_alloc_output_context2", "avformat_free_context",
			"avformat_new_stream", "avformat_write_header", "av_interleaved_write_frame", "av_write_trailer", "avio_open", "avio_closep", "avio_seek", "avio_size"}},
	} {
		h, err := windows.LoadLibraryEx(filepath.Join(bin, x.file), 0, windows.LOAD_WITH_ALTERED_SEARCH_PATH)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", x.file, err)
		}
		d := &windows.DLL{Name: x.file, Handle: h}
		for _, n := range x.names {
			if all[n], err = d.FindProc(n); err != nil {
				return nil, err
			}
		}
	}
	return all, nil
}

// at is what is in a place of a structure of the libraries.
func at[T any](p uintptr, off uintptr) *T {
	p += off
	return *(**T)(unsafe.Pointer(&p))
}

func ref[T any](p *T) uintptr { return uintptr(unsafe.Pointer(p)) }

// text is a word for the libraries. It is kept until the end: they get only its address.
func (k *work) text(s string) uintptr {
	b, err := windows.BytePtrFromString(s)
	if err != nil {
		b, _ = windows.BytePtrFromString("")
	}
	k.words = append(k.words, b)
	return ref(b)
}

// held is what the libraries write in by its address: it does not move while they have it.
type held struct {
	in, out, dec, enc, params, scale    uintptr
	frame, small, last, packet, options uintptr
	codec, made                         uintptr
}

type work struct {
	libs
	words          []*byte
	h              *held
	tell           func(int)
	turn           int
	index          int32
	base           ratio // of the times of the original
	stream         uintptr
	streamOut      uintptr
	w, h2, fmt     int32 // of the pictures that come
	upW, upH       int   // of those that go, before they are turned
	planes         int
	at, count      int64
	step           int64
	begun, started bool
	first          int64
}

// convert writes in to what from shows, without its sound.
func convert(bin, from, to string, turn int, tell func(int)) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	l, err := open(bin)
	if err != nil {
		return err
	}
	l.call("av_log_set_level", 8) // only what ends it all
	pin := runtime.Pinner{}
	k := &work{libs: l, h: &held{}, tell: tell, turn: turn, at: -1}
	pin.Pin(k.h)
	defer pin.Unpin()
	defer k.close()
	if err := k.read(from); err != nil {
		return err
	}
	if err := k.pictures(to); err != nil {
		return err
	}
	if !k.begun {
		return ErrRead
	}
	if k.write(0) != nil || k.try("av_write_trailer", k.h.out) < 0 {
		return ErrMake
	}
	if k.try("avio_closep", k.h.out+formatPB) < 0 { // the disk may be full
		return ErrMake
	}
	return nil
}

func (k *work) close() {
	h := k.h
	if h.out != 0 {
		k.call("avio_closep", h.out+formatPB)
		k.call("avformat_free_context", h.out)
	}
	k.call("sws_freeContext", h.scale)
	k.call("avcodec_free_context", ref(&h.dec))
	k.call("avcodec_free_context", ref(&h.enc))
	k.call("avcodec_parameters_free", ref(&h.params))
	for _, f := range []*uintptr{&h.frame, &h.small, &h.last} {
		k.call("av_frame_free", ref(f))
	}
	k.call("av_packet_free", ref(&h.packet))
	k.call("av_packet_free", ref(&h.made))
	k.call("av_dict_free", ref(&h.options))
	if h.in != 0 {
		k.call("avformat_close_input", ref(&h.in))
	}
}

// read opens the original and what understands it.
func (k *work) read(from string) error {
	h := k.h
	k.call("av_dict_set", ref(&h.options), k.text("format_whitelist"), k.text(readers), 0)
	k.call("av_dict_set", ref(&h.options), k.text("protocol_whitelist"), k.text("file"), 0)
	if k.try("avformat_open_input", ref(&h.in), k.text("file:"+from), 0, ref(&h.options)) < 0 || k.try("avformat_find_stream_info", h.in, 0) < 0 {
		return ErrRead
	}
	n := k.try("av_find_best_stream", h.in, 0, ^uintptr(0), ^uintptr(0), ref(&h.codec), 0)
	if n < 0 || h.codec == 0 {
		return ErrRead
	}
	k.index = int32(n)
	k.stream = *at[uintptr](*at[uintptr](h.in, formatStreams), uintptr(n)*8)
	k.base = *at[ratio](k.stream, streamTimeBase)
	if d := *at[int64](k.stream, streamDuration); d > 0 && k.ms(d) > Most.Milliseconds() {
		return ErrLong
	}
	k.step = 33
	if r := *at[ratio](k.stream, streamRate); r.Num > 0 && r.Den > 0 {
		k.step = max(1, int64(1000*float64(r.Den)/float64(r.Num)+.5))
	}
	h.dec = k.call("avcodec_alloc_context3", h.codec)
	if h.dec == 0 || k.try("avcodec_parameters_to_context", h.dec, *at[uintptr](k.stream, streamParams)) < 0 {
		return ErrRead
	}
	k.option(h.dec, "threads", fmt.Sprint(hands()))
	if k.try("avcodec_open2", h.dec, h.codec, 0) < 0 {
		return ErrRead
	}
	h.frame, h.packet, h.made = k.call("av_frame_alloc"), k.call("av_packet_alloc"), k.call("av_packet_alloc")
	return nil
}

// hands are the parts of the processor that it uses: half of them, for the program may be on air.
func hands() int { return min(max(runtime.NumCPU()/2, 1), 8) }

func (k *work) option(of uintptr, name, value string) int {
	return k.try("av_opt_set", of, k.text(name), k.text(value), inside)
}

func (k *work) ms(t int64) int64 {
	return int64(k.call("av_rescale_q", uintptr(t), k.base.arg(), ratio{1, 1000}.arg()))
}

// pictures takes every picture from the original to the new one.
func (k *work) pictures(to string) error {
	h := k.h
	size := int64(k.call("avio_size", *at[uintptr](h.in, formatPB)))
	for k.try("av_read_frame", h.in, h.packet) >= 0 {
		if *at[int32](h.packet, packetStream) == k.index {
			k.try("avcodec_send_packet", h.dec, h.packet) // one that is broken is left out
			if err := k.come(to); err != nil {
				return err
			}
			if where := int64(k.call("avio_seek", *at[uintptr](h.in, formatPB), 0, tellWhere)); size > 0 && where > 0 {
				k.tell(int(min(99, where*100/size)))
			}
		}
		k.call("av_packet_unref", h.packet)
	}
	k.try("avcodec_send_packet", h.dec, 0)
	return k.come(to)
}

// come takes the pictures that are ready.
func (k *work) come(to string) error {
	h := k.h
	for k.try("avcodec_receive_frame", h.dec, h.frame) >= 0 {
		err := k.picture(to)
		k.call("av_frame_unref", h.frame)
		if err != nil {
			return err
		}
	}
	return nil
}

func (k *work) picture(to string) error {
	h := k.h
	when := k.count * k.step
	if t := *at[int64](h.frame, framePTS); t != noTime {
		if !k.started {
			k.first = t
		}
		when = k.ms(t - k.first)
	}
	k.started = true
	k.count++
	if when > Most.Milliseconds() {
		return ErrLong
	}
	if k.at >= 0 && when-k.at < closest {
		return nil
	}
	w, high, kind := *at[int32](h.frame, frameWidth), *at[int32](h.frame, frameHeight), *at[int32](h.frame, frameFormat)
	if w < 1 || high < 1 || w > 16384 || high > 16384 {
		return ErrRead
	}
	if !k.begun {
		if err := k.begin(to, int(w), int(high), kind); err != nil {
			return err
		}
	}
	if h.scale == 0 || w != k.w || high != k.h2 || kind != k.fmt {
		if err := k.scaler(w, high, kind); err != nil {
			return err
		}
	}
	if k.try("av_frame_make_writable", h.small) < 0 || k.try("sws_scale", h.scale, h.frame, h.frame+frameLines, 0, uintptr(high), h.small, h.small+frameLines) < 0 {
		return ErrMake
	}
	out := h.small
	if h.last != 0 {
		if k.try("av_frame_make_writable", h.last) < 0 {
			return ErrMake
		}
		k.upright()
		out = h.last
	}
	*at[int64](out, framePTS), k.at = when, when
	return k.write(out)
}

func (k *work) frame(w, h int, kind int32) (uintptr, error) {
	f := k.call("av_frame_alloc")
	if f == 0 {
		return 0, ErrMake
	}
	*at[int32](f, frameWidth), *at[int32](f, frameHeight), *at[int32](f, frameFormat) = int32(w), int32(h), kind
	if k.try("av_frame_get_buffer", f, 0) < 0 {
		return f, ErrMake
	}
	return f, nil
}

// begin opens the new one, now that it is known how the pictures are.
func (k *work) begin(to string, w, high int, kind int32) (err error) {
	h := k.h
	goes := int32(plain)
	k.planes = 3
	if d := k.call("av_pix_fmt_desc_get", uintptr(uint32(kind))); d != 0 && *at[uint64](d, descFlags)&hasAlpha != 0 {
		goes, k.planes = int32(k.try("av_get_pix_fmt", k.text("yuva420p"))), 4
	}
	if a := *at[ratio](*at[uintptr](k.stream, streamParams), paramsAspect); a.Num > 0 && a.Den > 0 { // of points that are not square
		w = int(int64(w) * int64(a.Num) / int64(a.Den))
	}
	k.upW, k.upH = fitted(w, high)
	if h.small, err = k.frame(k.upW, k.upH, goes); err != nil {
		return err
	}
	outW, outH := k.upW, k.upH
	if k.turn%180 != 0 {
		outW, outH = outH, outW
	}
	if k.turn != 0 {
		if h.last, err = k.frame(outW, outH, goes); err != nil {
			return err
		}
	}
	codec := k.call("avcodec_find_encoder_by_name", k.text("libvpx-vp9"))
	if codec == 0 {
		return ErrMake
	}
	h.enc, h.params = k.call("avcodec_alloc_context3", codec), k.call("avcodec_parameters_alloc")
	*at[int32](h.params, paramsType) = 0
	*at[int32](h.params, paramsCodec) = *at[int32](codec, 20)
	*at[int32](h.params, paramsFormat) = goes
	*at[int32](h.params, paramsWidth), *at[int32](h.params, paramsHeight) = int32(outW), int32(outH)
	for _, p := range []uintptr{paramsPrimaries, paramsTransfer, paramsSpace} {
		*at[int32](h.params, p) = space709
	}
	*at[int32](h.params, paramsRange) = narrow
	if k.try("avcodec_parameters_to_context", h.enc, h.params) < 0 || k.try("av_opt_set_q", h.enc, k.text("time_base"), ratio{1, 1000}.arg(), 0) < 0 {
		return ErrMake
	}
	for _, o := range [][2]string{{"b", "0"}, {"crf", "20"}, {"g", "60"}, {"deadline", "realtime"}, {"cpu-used", "6"}, {"row-mt", "1"}, {"lag-in-frames", "0"}, {"auto-alt-ref", "0"}, {"threads", fmt.Sprint(hands())}} {
		if k.option(h.enc, o[0], o[1]) < 0 {
			return ErrMake
		}
	}
	if k.try("avcodec_open2", h.enc, codec, 0) < 0 || k.try("avformat_alloc_output_context2", ref(&h.out), 0, k.text("webm"), 0) < 0 {
		return ErrMake
	}
	if k.streamOut = k.call("avformat_new_stream", h.out, 0); k.streamOut == 0 {
		return ErrMake
	}
	*at[ratio](k.streamOut, streamTimeBase) = ratio{1, 1000}
	if k.try("avcodec_parameters_from_context", *at[uintptr](k.streamOut, streamParams), h.enc) < 0 || k.try("avio_open", h.out+formatPB, k.text("file:"+to), toWrite) < 0 || k.try("avformat_write_header", h.out, 0) < 0 {
		return ErrMake
	}
	k.begun = true
	return nil
}

// scaler prepares the change of size and of way of keeping the colour.
func (k *work) scaler(w, high, kind int32) error {
	h := k.h
	k.call("sws_freeContext", h.scale)
	h.scale = k.call("sws_getContext", uintptr(w), uintptr(high), uintptr(uint32(kind)), uintptr(k.upW), uintptr(k.upH), uintptr(uint32(*at[int32](h.small, frameFormat))), bicubic, 0, 0, 0)
	if h.scale == 0 {
		return ErrRead
	}
	k.w, k.h2, k.fmt = w, high, kind
	params := *at[uintptr](k.stream, streamParams)
	space, full := *at[int32](params, paramsSpace), uintptr(0)
	if space < 1 || space > 10 || space == 2 || space == 3 || space == 8 { // it does not say it: by its size, as everyone does
		if space = space709; high < 720 {
			space = space601
		}
	}
	if *at[int32](params, paramsRange) == 2 {
		full = 1
	}
	k.call("sws_setColorspaceDetails", h.scale, k.call("sws_getCoefficients", uintptr(space)), full, k.call("sws_getCoefficients", space709), 0, 0, 1<<16, 1<<16)
	return nil
}

// upright turns the picture as the telephone was held.
func (k *work) upright() {
	for p := range uintptr(k.planes) {
		w, high := k.upW, k.upH
		if p == 1 || p == 2 {
			w, high = w/2, high/2
		}
		line, to := int(*at[int32](k.h.small, frameLines+p*4)), int(*at[int32](k.h.last, frameLines+p*4))
		rows := high
		if k.turn%180 != 0 {
			rows = w
		}
		turned(unsafe.Slice(at[byte](*at[uintptr](k.h.last, p*8), 0), to*rows), to, unsafe.Slice(at[byte](*at[uintptr](k.h.small, p*8), 0), line*high), line, w, high, k.turn)
	}
}

// write gives a picture to the new one; 0 is that there are no more.
func (k *work) write(frame uintptr) error {
	h := k.h
	if k.try("avcodec_send_frame", h.enc, frame) < 0 {
		return ErrMake
	}
	p := h.made
	for {
		n := k.try("avcodec_receive_packet", h.enc, p)
		if n == again || n == itsEnd {
			return nil
		}
		if n < 0 {
			return ErrMake
		}
		*at[int32](p, packetStream), *at[int64](p, packetDuration) = 0, k.step
		k.call("av_packet_rescale_ts", p, ratio{1, 1000}.arg(), at[ratio](k.streamOut, streamTimeBase).arg())
		if k.try("av_interleaved_write_frame", h.out, p) < 0 {
			return ErrMake
		}
	}
}
