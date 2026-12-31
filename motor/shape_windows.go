package motor

import (
	"log"
	"sync"
	"sync/atomic"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Look is the shape that is cut from a picture, and the light around it. All in pixels of the picture.
type Look struct {
	Points     [10][2]float32 // the corners, already as far inside as Round is; those that are not needed are the first one again
	Corners    int
	Round      float32
	Edge       float32       // how wide the line is, inwards
	Glow       float32       // how far its light goes, outwards
	Strength   float32       // of that light: 0 to 1
	Colors     [6][3]float32 // of the line, one after another around it: 0 to 1
	Count      int           // how many of them
	Middle     [2]float32
	Half       [2]float32
	Motion     int
	Sides      int
	Band       float32    // of a box: how far from its sides the line is still theirs
	Soft       float32    // how far from its edge it is all there
	Fade       [4]float32 // how wide each side of the box goes from nothing to all: left, top, right and bottom
	Wide, High float32    // the whole picture
}

// How the light moves, and where it is.
const (
	MotionNone = iota
	MotionPulse
	MotionRun
	MotionSpin
)

const (
	SidesAll = iota
	SidesLeftRight
	SidesTopBottom
)

// Shape cuts the picture of a source. It is a filter of ours: the card does it while it draws the source, in each frame.
type Shape struct {
	filter Source
	look   atomic.Pointer[Look]
}

// shapes is what the library is told once, and what it asks about later from its own threads.
var shapes struct {
	mu   sync.Mutex
	next *Shape // the one that is being made
	last uintptr
	all  map[uintptr]*shaping
	info *sourceInfo

	// Only the library's graphics thread, or whoever is inside it, touches these.
	effect uintptr
	failed bool
	param  map[string]uintptr
}

type shaping struct {
	s      *Shape
	source uintptr
}

const shapeKind = "nodo_shape"

// sourceInfo is the beginning of the library's obs_source_info: it is told how much of it comes.
type sourceInfo struct {
	id                                    *byte
	kind, flags                           uint32
	name, create, destroy, width, height  uintptr
	defaults, properties, update, on, off uintptr
	show, hide, tick, render              uintptr
}

// startShapes tells the library about the filter. Each time it starts, once its modules are in.
func startShapes() {
	g := &shapes
	g.mu.Lock()
	defer g.mu.Unlock()
	g.all, g.effect, g.failed = map[uintptr]*shaping{}, 0, false
	if g.info == nil {
		id := str(shapeKind)
		g.info = &sourceInfo{id: id, kind: 1, flags: 1, // a filter, of pictures
			name: windows.NewCallback(func(uintptr) uintptr { return uintptr(unsafe.Pointer(id)) }),
			create: windows.NewCallback(func(_, source uintptr) uintptr {
				g.mu.Lock()
				defer g.mu.Unlock()
				g.last++
				g.all[g.last] = &shaping{g.next, source}
				return g.last
			}),
			destroy: windows.NewCallback(func(n uintptr) uintptr {
				g.mu.Lock()
				defer g.mu.Unlock()
				delete(g.all, n)
				return 0
			}),
			render: windows.NewCallback(func(n, _ uintptr) uintptr { drawShape(n); return 0 }),
		}
	}
	call("obs_register_source_s", uintptr(unsafe.Pointer(g.info)), unsafe.Sizeof(*g.info))
}

func stopShapes() {
	call("obs_enter_graphics")
	if shapes.effect != 0 {
		call("gs_effect_destroy", shapes.effect)
		shapes.effect = 0
	}
	call("obs_leave_graphics")
}

// NewShape puts the filter over a source. Until it has a look, the source is seen as it is. On the engine's thread.
func NewShape(on Source) *Shape {
	s := &Shape{}
	shapes.mu.Lock()
	shapes.next = s
	shapes.mu.Unlock()
	if s.filter = NewSource(shapeKind, "shape", nil); s.filter == 0 {
		return s
	}
	call("obs_source_filter_add", uintptr(on), uintptr(s.filter))
	return s
}

// Set changes how it is. Any thread.
func (s *Shape) Set(l Look) { s.look.Store(&l) }

// Release takes the filter out. The source must still be there.
func (s *Shape) Release(on Source) {
	if s.filter != 0 {
		call("obs_source_filter_remove", uintptr(on), uintptr(s.filter))
		s.filter.Release()
		s.filter = 0
	}
}

func drawShape(n uintptr) {
	g := &shapes
	g.mu.Lock()
	x := g.all[n]
	g.mu.Unlock()
	if x == nil {
		return
	}
	var l *Look
	if x.s != nil {
		l = x.s.look.Load()
	}
	if l == nil || !loadShapes() || !yes("obs_source_process_filter_begin", x.source, gsRGBA, 0) {
		call("obs_source_skip_video_filter", x.source)
		return
	}
	set := func(name string, v [4]float32) {
		call("gs_effect_set_vec4", g.param[name], uintptr(unsafe.Pointer(&v)))
	}
	p := &l.Points
	set("size", [4]float32{l.Wide, l.High, l.Round, l.Edge})
	set("p01", [4]float32{p[0][0], p[0][1], p[1][0], p[1][1]})
	set("p23", [4]float32{p[2][0], p[2][1], p[3][0], p[3][1]})
	set("p45", [4]float32{p[4][0], p[4][1], p[5][0], p[5][1]})
	set("p67", [4]float32{p[6][0], p[6][1], p[7][0], p[7][1]})
	set("p89", [4]float32{p[8][0], p[8][1], p[9][0], p[9][1]})
	for i, c := range l.Colors {
		set("c"+string(rune('0'+i)), [4]float32{c[0], c[1], c[2], 0})
	}
	set("light", [4]float32{l.Glow, l.Strength, float32(l.Count), float32(l.Corners)})
	set("box", [4]float32{l.Middle[0], l.Middle[1], max(l.Half[0], 1), max(l.Half[1], 1)})
	// Every movement comes to its beginning once a minute, so the numbers stay small and nothing jumps.
	at := float32(uint64(call("obs_get_video_frame_time"))%60_000_000_000) / 1e9
	set("way", [4]float32{at, float32(l.Motion), float32(l.Sides), l.Band})
	set("fade", l.Fade)
	set("soft", [4]float32{l.Soft})
	call("gs_blend_state_push")
	call("gs_blend_function", 1, 5) // what comes out is multiplied by its own transparency already
	call("obs_source_process_filter_end", x.source, g.effect, uintptr(l.Wide), uintptr(l.High))
	call("gs_blend_state_pop")
}

func loadShapes() bool {
	g := &shapes
	if g.effect != 0 || g.failed {
		return g.effect != 0
	}
	var why uintptr
	g.effect = call("gs_effect_create", uintptr(unsafe.Pointer(str(shapeEffect))), uintptr(unsafe.Pointer(str("nodo_shape.effect"))), uintptr(unsafe.Pointer(&why)))
	if g.effect == 0 {
		g.failed = true
		if why != 0 {
			log.Printf("the shapes cannot be drawn: %s", text(why))
			call("bfree", why)
		}
		return false
	}
	g.param = map[string]uintptr{}
	for _, n := range []string{"size", "p01", "p23", "p45", "p67", "p89", "c0", "c1", "c2", "c3", "c4", "c5", "light", "box", "way", "fade", "soft"} {
		g.param[n] = call("gs_effect_get_param_by_name", g.effect, uintptr(unsafe.Pointer(str(n))))
	}
	return true
}

// The distance to the shape says everything: what is inside, the line and its light. The way to know it for any figure of
// straight sides is the usual one: the nearest of its sides, and how many of them are crossed.
const shapeEffect = `
uniform float4x4 ViewProj;
uniform texture2d image;
uniform float4 size;
uniform float4 p01;
uniform float4 p23;
uniform float4 p45;
uniform float4 p67;
uniform float4 p89;
uniform float4 c0;
uniform float4 c1;
uniform float4 c2;
uniform float4 c3;
uniform float4 c4;
uniform float4 c5;
uniform float4 light;
uniform float4 box;
uniform float4 way;
uniform float4 fade;
uniform float4 soft;

sampler_state smooth_one {
	Filter   = Linear;
	AddressU = Clamp;
	AddressV = Clamp;
};

struct VertData {
	float4 pos : POSITION;
	float2 uv  : TEXCOORD0;
};

VertData Corner(VertData v)
{
	VertData o;
	o.pos = mul(float4(v.pos.xyz, 1.0), ViewProj);
	o.uv = v.uv;
	return o;
}

float2 Side(float2 p, float2 a, float2 b)
{
	float2 e = b - a;
	float2 w = p - a;
	float2 q = w - e * saturate(dot(w, e) / max(dot(e, e), 0.0001));
	float c1 = step(a.y, p.y);
	float c2 = 1.0 - step(b.y, p.y);
	float c3 = 1.0 - step(e.x * w.y, e.y * w.x);
	float n = c1 + c2 + c3;
	return float2(dot(q, q), (n > 2.5 || n < 0.5) ? -1.0 : 1.0);
}

float Distance(float2 p)
{
	float2 a = Side(p, p01.xy, p01.zw);
	float2 b = Side(p, p01.zw, p23.xy);
	float2 c = Side(p, p23.xy, p23.zw);
	float2 d = Side(p, p23.zw, p45.xy);
	float near = min(min(a.x, b.x), min(c.x, d.x));
	float s = a.y * b.y * c.y * d.y;
	if (light.w > 4.5) { // the figures with four corners at most end here
		float2 e = Side(p, p45.xy, p45.zw);
		float2 f = Side(p, p45.zw, p67.xy);
		float2 g = Side(p, p67.xy, p67.zw);
		float2 h = Side(p, p67.zw, p89.xy);
		float2 i = Side(p, p89.xy, p89.zw);
		float2 j = Side(p, p89.zw, p01.xy);
		near = min(near, min(min(min(e.x, f.x), min(g.x, h.x)), min(i.x, j.x)));
		s = s * e.y * f.y * g.y * h.y * i.y * j.y;
	}
	return sqrt(near) * s - size.z;
}

float3 Linear(float3 c)
{
	return pow(max(c, 0.0), 2.2);
}

// How much of a colour there is in a point: they go one after another around the shape, and each one turns into the next.
float Part(float u, float i)
{
	float d = abs(u - i);
	return saturate(1.0 - min(d, light.z - d));
}

// The library mixes light and not numbers, so the light is worked out as such and written as a picture is.
float4 Paint(VertData v) : TARGET
{
	float2 p = v.uv * size.xy;
	float far = max(light.x, 1.0);
	float2 out_of = abs(p - box.xy) - box.zw;
	if (max(out_of.x, out_of.y) > light.x * 3.0 + 2.0)
		return float4(0.0, 0.0, 0.0, 0.0); // no light comes here
	float d = Distance(p);
	float inside = saturate(0.5 - d);
	if (soft.x > 0.0)
		inside *= smoothstep(0.0, soft.x, -d);
	float4 from = float4(p - box.xy + box.zw, box.xy + box.zw - p); // each side: left, top, right and bottom
	float4 come = smoothstep(0.0, 1.0, saturate(from / max(fade, 0.0001)));
	inside *= come.x * come.y * come.z * come.w;
	float4 o = image.SampleLevel(smooth_one, v.uv, 0.0);
	o = float4(Linear(o.rgb), o.a) * inside;

	float2 q = (p - box.xy) / box.zw;
	float t = way.x;
	float turn = atan2(q.y, q.x) / 6.2831853 + 0.5;
	float m = 1.0;
	float around = turn;
	if (way.y > 2.5) {
		around = frac(turn - t * 0.25);
	} else if (way.y > 1.5) {
		float tail = frac(turn - t * 0.3);
		m = 0.06 + 0.94 * tail * tail * tail * saturate((1.0 - tail) * 40.0);
	} else if (way.y > 0.5) {
		m = 0.6 + 0.4 * sin(3.14159265 * t);
	}
	if (way.z > 0.5) {
		float2 a = way.z > 1.5 ? abs(q.yx) : abs(q);
		float reach = way.z > 1.5 ? box.w : box.z;
		if (way.w > 0.0) // the whole side of a box, from corner to corner
			m *= 1.0 - smoothstep(way.w, way.w + light.x * 0.6 + 1.0, reach * (1.0 - a.x));
		else
			m *= smoothstep(-0.05, 0.1, a.x - a.y);
	}

	float3 color = Linear(c0.rgb);
	if (light.z > 1.5) {
		float u = around * light.z;
		color = color * Part(u, 0.0) + Linear(c1.rgb) * Part(u, 1.0);
		if (light.z > 2.5) color += Linear(c2.rgb) * Part(u, 2.0);
		if (light.z > 3.5) color += Linear(c3.rgb) * Part(u, 3.0);
		if (light.z > 4.5) color += Linear(c4.rgb) * Part(u, 4.0);
		if (light.z > 5.5) color += Linear(c5.rgb) * Part(u, 5.0);
	}
	float away = max(d, 0.0) + max(-d - size.w, 0.0) * 2.5;
	float shine = light.y * m * (0.6 * exp(-away / (far * 0.25)) + 0.4 * exp(-away / (far * 0.9)));
	shine *= saturate((far * 3.0 - away) / far); // it ends somewhere
	float cover = shine * 0.55; // light adds to what is behind more than it hides it
	o = float4(min(o.rgb * (1.0 - cover) + color * shine, 1.0), o.a * (1.0 - cover) + cover);

	float ring = inside * saturate(d + size.w + 0.5) * m * saturate(size.w);
	float core = light.y * saturate(1.0 - abs(d + size.w * 0.5) / max(size.w * 0.5, 0.5));
	float3 tube = lerp(color, float3(1.0, 1.0, 1.0), core * 0.55);
	o = o * (1.0 - ring) + float4(tube * ring, ring);
	return float4(pow(max(o.rgb, 0.0), 1.0 / 2.2), o.a);
}

technique Draw
{
	pass
	{
		vertex_shader = Corner(v);
		pixel_shader  = Paint(v);
	}
}
`
