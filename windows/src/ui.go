package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

type Font struct {
	Px, W int
}

// Canvas is what the platform layer must provide.
type Canvas interface {
	Fill(x, y, w, h int, c uint32)
	Round(x, y, w, h, r int, c uint32)
	Frame(x, y, w, h int, c uint32, wd int)
	RoundFrame(x, y, w, h, r int, c uint32, wd int)
	Line(x1, y1, x2, y2 int, c uint32, wd int, dash bool)
	Poly(p []int, c uint32)
	Circle(cx, cy, r int, fill, stroke uint32)
	Text(x, y int, s string, c uint32, f Font)
	TW(s string, f Font) int
	Clip(x, y, w, h int)
	NoClip()
	Face(name string)
}

// sq wraps a canvas so every rectangle has square corners (wall-chart look).
type sq struct{ Canvas }

func (q sq) Round(x, y, w, h, r int, c uint32)              { q.Canvas.Fill(x, y, w, h, c) }
func (q sq) RoundFrame(x, y, w, h, r int, c uint32, wd int) { q.Canvas.Frame(x, y, w, h, c, wd) }

type MenuItem struct {
	Label   string
	ID      int
	Checked bool
	Sep     bool
	Sub     []MenuItem
}

type hit struct {
	x, y, w, h int
	fn         func()
}

type App struct {
	W, H int
	sc   float64
	S    Settings
	T    Theme
	MC   map[string]uint32
	Head uint32
	HC   []uint32
	tab  int

	vs, vx, vy        float64
	fitted            bool
	sel               *Nuc
	dragging, inChart bool
	lx, ly, moved     int
	panelScroll       int
	panelH            int
	scroll            [6]int
	contentH          [6]int
	hits              []hit
	hand              bool

	curEl   int
	cur     *Nuc
	ch      *Chain
	view    string
	step    int
	Playing bool
	fig     string

	Fields     []*Field
	cU, tU     string
	fH0u, fH1u string
	fMode      string
	fData      string
	fSort      string
	uQ, uF     string
	gTol       float64
	drawer     bool
	Clip       string
	popup      []MenuItem
	popX, popY int
	Msg        string
	MenuDirty  bool
	statsCache []string
}

const (
	TabChart = iota
	TabChains
	TabTools
	TabStats
	TabHelp
	TabSimple
)

// SysDark is set by the platform layer from the system light/dark setting.
var SysDark = true

var TABNAMES = []string{"Chart", "Decay chains", "Tools", "Stats", "Help"}

func NewApp(sc float64) *App {
	a := &App{sc: sc, S: loadSettings(), view: "main", vs: 4, cU: "µCi", tU: "y", gTol: 2, fH0u: "d", fH1u: "y", fData: "meas", fSort: "z", uQ: "Activity", uF: "Bq"}
	for _, t := range []string{"Co-60", "1", "10", "", "", "", "", "1", "1"} {
		a.Fields = append(a.Fields, &Field{Text: t})
	}
	if a.S.Nav == "" {
		a.S.Nav = "tabs"
	}
	if a.S.Flt == "" {
		a.S.Flt = "all"
	}
	if a.S.Lang == "" {
		a.S.Lang = "auto"
	}
	a.applyLang()
	a.sel = G[92][146]
	if a.S.Simple {
		a.tab = TabSimple
	}
	return a
}

func (a *App) d(v float64) int { return int(math.Round(v * a.sc)) }

func (a *App) font(px float64, w int) Font { return Font{a.d(px), w} }

func (a *App) applyTheme() {
	want := a.S.Theme
	if want == "auto" {
		want = "wall"
		if SysDark {
			want = "night"
		}
	}
	a.T = THEMES[1]
	for _, t := range THEMES {
		if t.Key == want {
			a.T = t
		}
	}
	pickc := func(l []Opt, k string) (uint32, bool) {
		for _, o := range l {
			if o.Key == k && o.Set {
				if a.T.Dark {
					return o.D, true
				}
				return o.L, true
			}
		}
		return 0, false
	}
	if c, ok := pickc(TEXTCOLS, a.S.Text); ok {
		a.T.Ink = c
	}
	a.Head = a.T.Ink
	if a.S.Head == "accent" {
		a.Head = a.T.Acc
	} else if c, ok := pickc(HEADCOLS, a.S.Head); ok {
		a.Head = c
	}
	a.MC = map[string]uint32{}
	for k, v := range PALS[0].C {
		a.MC[k] = v
	}
	for _, p := range PALS {
		if p.Key == a.S.Pal {
			for k, v := range p.C {
				a.MC[k] = v
			}
		}
	}
	a.MC["B-N"] = a.MC["B-"]
	a.HC = HPALS[0].C
	for _, p := range HPALS {
		if p.Key == a.S.HPal {
			a.HC = p.C
		}
	}
	for _, n := range ALL {
		n.cOK, n.vt = false, nil
	}
	for _, n := range xtra {
		n.cOK, n.vt = false, nil
	}
	a.statsCache = nil
	a.MenuDirty = true
}

func (a *App) cmode() CMode {
	for _, m := range CMODES {
		if m.Key == a.S.CMode {
			return m
		}
	}
	return CMODES[0]
}

func (a *App) seq() []uint32 {
	r := make([]uint32, len(a.HC))
	for i := range a.HC {
		r[i] = a.HC[len(a.HC)-1-i]
	}
	return r
}

func (a *App) div() []uint32 {
	mid := uint32(0xeeeeee)
	if a.T.Dark {
		mid = 0x3a3f45
	}
	return []uint32{0x2166ac, 0x67a9cf, mid, 0xef8a62, 0xb2182b}
}

func (a *App) gray() uint32 {
	if a.T.Dark {
		return 0x2a3139
	}
	return 0xd5d9de
}

func (a *App) colOf(n *Nuc, cm string) uint32 {
	if cm == "mode" || cm == "hl" {
		if math.IsInf(n.HL, 1) {
			return a.T.St
		}
		if cm == "hl" {
			return a.HC[hbin(n.HL)]
		}
		if len(n.Modes) == 0 {
			return 0x999999
		}
		if c, ok := a.MC[n.Modes[0].M]; ok {
			return c
		}
		return 0x999999
	}
	if cm == "eo" {
		return EOC[eo(n)]
	}
	m := a.cmode()
	v, ok := m.F(n)
	if !ok || math.IsNaN(v) || math.IsInf(v, 0) {
		return a.gray()
	}
	if m.Log {
		v = math.Log10(v)
	}
	st := a.seq()
	if m.Div {
		st = a.div()
	}
	return ramp(st, (v-m.Lo)/(m.Hi-m.Lo))
}

func (a *App) col(n *Nuc) uint32 {
	if !n.cOK {
		n.c = a.colOf(n, a.S.CMode)
		if a.S.Flt != "all" && !passes(n, a.S.Flt) {
			n.c = mix(a.T.Bg, n.c, 0.13)
		}
		n.t = inkOn(n.c)
		cm := "mode"
		if a.S.CMode == "hl" {
			cm = "hl"
		}
		n.cc = a.colOf(n, cm)
		n.ct = inkOn(n.cc)
		n.cOK = true
	}
	return n.c
}

func (a *App) colc(n *Nuc) uint32 { a.col(n); return n.cc }

// faded color for model nuclides on the chart
func (a *App) shown(n *Nuc) (uint32, uint32) {
	c := a.col(n)
	if a.S.Fade && n.Model {
		return mix(a.T.Bg, c, 0.5), a.T.Ink
	}
	return c, n.t
}

func (a *App) vtxt(n *Nuc) string {
	if n.vt != nil {
		return *n.vt
	}
	var s string
	switch a.S.CMode {
	case "mode", "hl":
		s = hl1(n)
	case "eo":
		s = map[string]string{"ee": "e-e", "eo": "e-o", "oe": "o-e", "oo": "o-o"}[eo(n)]
	default:
		v, ok := a.cmode().F(n)
		if ok && !math.IsNaN(v) {
			switch a.S.CMode {
			case "ab":
				s = prec(v, 3) + "%"
			case "nz":
				s = strconv.Itoa(int(v))
			case "ba":
				s = strconv.FormatFloat(v, 'f', 2, 64)
			default:
				s = strconv.FormatFloat(v, 'f', 1, 64)
			}
		}
	}
	n.vt = &s
	return s
}

func (a *App) save() { saveSettings(a.S); a.applyTheme() }

func (a *App) FaceName() string {
	switch curLang {
	case "ja":
		return "Yu Gothic UI"
	case "zh":
		return "Microsoft YaHei UI"
	case "ko":
		return "Malgun Gothic"
	}
	for _, f := range FONTS {
		if f[0] == a.S.Font {
			return f[2]
		}
	}
	return FONTS[0][2]
}

/* ---------- menus ---------- */

func (a *App) Menus() []MenuItem {
	var cm, hl, th, pl, hp, tb, pr []MenuItem
	for i, m := range CMODES {
		cm = append(cm, MenuItem{Label: m.Name, ID: 1000 + i, Checked: a.S.CMode == m.Key})
		if i == 4 {
			cm = append(cm, MenuItem{Sep: true})
		}
	}
	for i, h := range HLTS {
		hl = append(hl, MenuItem{Label: h[1], ID: 1100 + i, Checked: a.S.Hlt == h[0]})
	}
	for i, t := range THEMES {
		th = append(th, MenuItem{Label: t.Name, ID: 1200 + i, Checked: a.S.Theme == t.Key})
	}
	for i, p := range PALS {
		pl = append(pl, MenuItem{Label: p.Name, ID: 1300 + i, Checked: a.S.Pal == p.Key})
	}
	for i, p := range HPALS {
		hp = append(hp, MenuItem{Label: p.Name, ID: 1400 + i, Checked: a.S.HPal == p.Key})
	}
	for i, t := range TABNAMES {
		tb = append(tb, MenuItem{Label: t + "\tCtrl+" + strconv.Itoa(i+1), ID: 1600 + i, Checked: a.tab == i})
	}
	tb = append(tb, MenuItem{Sep: true}, MenuItem{Label: tr("Simple view (elements only)") + "\tCtrl+E", ID: 1605, Checked: a.tab == TabSimple})
	for i, p := range PRESETS {
		pr = append(pr, MenuItem{Label: p.Name, ID: 1700 + i})
	}
	var fl []MenuItem
	for i, f := range FLTS {
		fl = append(fl, MenuItem{Label: f[1], ID: 1150 + i, Checked: a.S.Flt == f[0]})
	}
	view := []MenuItem{{Label: tr("Color by"), Sub: cm}, {Label: tr("Show"), Sub: fl}, {Label: tr("Highlight"), Sub: hl}, {Sep: true},
		{Label: tr("Side menu instead of tabs"), ID: 1530, Checked: a.S.Nav == "side"}, {Sep: true},
		{Label: tr("Labels when zoomed in"), ID: 1500, Checked: a.S.Labels},
		{Label: tr("Magic-number lines"), ID: 1501, Checked: a.S.Magic},
		{Label: tr("Gaps between squares"), ID: 1502, Checked: a.S.Gaps},
		{Label: tr("Fade model estimates"), ID: 1503, Checked: a.S.Fade}, {Sep: true},
		{Label: tr("Zoom in") + "\t+", ID: 1510}, {Label: tr("Zoom out") + "\t-", ID: 1511}, {Label: tr("Whole chart") + "\tHome", ID: 1512}, {Label: tr("Jump to"), Sub: pr}}
	var fo, tc, hc []MenuItem
	for i, f := range FONTS {
		fo = append(fo, MenuItem{Label: f[1] + " (" + f[2] + ")", ID: 2000 + i, Checked: a.S.Font == f[0]})
	}
	for i, o := range TEXTCOLS {
		tc = append(tc, MenuItem{Label: o.Name, ID: 2100 + i, Checked: a.S.Text == o.Key})
	}
	for i, o := range HEADCOLS {
		hc = append(hc, MenuItem{Label: o.Name, ID: 2200 + i, Checked: a.S.Head == o.Key})
	}
	theme := append(th, MenuItem{Sep: true}, MenuItem{Label: tr("Font"), Sub: fo}, MenuItem{Label: tr("Text color"), Sub: tc}, MenuItem{Label: tr("Heading color"), Sub: hc}, MenuItem{Sep: true}, MenuItem{Label: tr("Decay colors"), Sub: pl}, MenuItem{Label: tr("Half-life palette"), Sub: hp}, MenuItem{Sep: true}, MenuItem{Label: tr("Reset all settings"), ID: 1800})
	return []MenuItem{{Label: tr("&Go"), Sub: tb}, {Label: tr("&View"), Sub: view}, {Label: tr("&Theme"), Sub: theme}, {Label: tr("&Language"), Sub: a.langMenu()}, {Label: tr("&Help"), Sub: []MenuItem{{Label: tr("How to read the chart"), ID: 1604}, {Label: tr("About this program"), ID: 1900}}}}
}

var HLTS = [][2]string{{"none", "None"}, {"z", "Isotopes (same Z)"}, {"n", "Isotones (same N)"}, {"a", "Isobars (same A)"}}

type Preset struct {
	Name string
	Z, N int
	S    float64
}

var PRESETS = []Preset{{"Card view: U-235", 92, 143, 130}, {"Light nuclei", 4, 5, 40}, {"Iron peak", 26, 30, 32}, {"Fission products", 52, 80, 26}, {"Lead to uranium", 87, 136, 28}, {"Transuranics", 98, 152, 30}, {"Superheavy", 112, 170, 30}}

// Command runs a menu command. It returns true if the about box should show.
func (a *App) Command(id int) bool {
	switch {
	case id >= 1000 && id < 1000+len(CMODES):
		a.S.CMode = CMODES[id-1000].Key
	case id >= 1100 && id < 1100+len(HLTS):
		a.S.Hlt = HLTS[id-1100][0]
	case id >= 1200 && id < 1200+len(THEMES):
		a.S.Theme = THEMES[id-1200].Key
	case id >= 1300 && id < 1300+len(PALS):
		a.S.Pal = PALS[id-1300].Key
	case id >= 1400 && id < 1400+len(HPALS):
		a.S.HPal = HPALS[id-1400].Key
		a.S.CMode = "hl"
	case id == 1500:
		a.S.Labels = !a.S.Labels
	case id == 1501:
		a.S.Magic = !a.S.Magic
	case id == 1502:
		a.S.Gaps = !a.S.Gaps
	case id == 1503:
		a.S.Fade = !a.S.Fade
	case id == 1510:
		a.zoomCenter(1.6)
		return false
	case id == 1511:
		a.zoomCenter(1 / 1.6)
		return false
	case id == 1512:
		a.setTab(TabChart)
		a.fit()
		return false
	case id >= 2000 && id < 2000+len(FONTS):
		a.S.Font = FONTS[id-2000][0]
	case id >= 2100 && id < 2100+len(TEXTCOLS):
		a.S.Text = TEXTCOLS[id-2100].Key
	case id >= 2200 && id < 2200+len(HEADCOLS):
		a.S.Head = HEADCOLS[id-2200].Key
	case id >= 1150 && id < 1150+len(FLTS):
		a.S.Flt = FLTS[id-1150][0]
	case id == 1530:
		if a.S.Nav == "side" {
			a.S.Nav = "tabs"
		} else {
			a.S.Nav = "side"
		}
	case id == 4100:
		a.S.Lang = "auto"
		a.applyLang()
	case id > 4100 && id <= 4100+len(LANGS):
		a.S.Lang = LANGS[id-4101][0]
		a.applyLang()
	case id >= 3000 && id < 3000+len(AUN):
		a.cU = AUN[id-3000]
		return false
	case id >= 3100 && id < 3100+len(TUN):
		a.tU = TUN[id-3100]
		return false
	case id >= 3200 && id < 3200+len(TOLS):
		a.gTol = TOLS[id-3200]
		return false
	case id >= 3300 && id < 3300+len(TUN):
		a.fH0u = TUN[id-3300]
		return false
	case id >= 3400 && id < 3400+len(TUN):
		a.fH1u = TUN[id-3400]
		return false
	case id >= 3500 && id < 3500+len(FMODES):
		a.fMode = FMODES[id-3500][0]
		return false
	case id >= 3600 && id < 3600+len(FDATA):
		a.fData = FDATA[id-3600][0]
		return false
	case id >= 3700 && id < 3700+len(FSORT):
		a.fSort = FSORT[id-3700][0]
		return false
	case id >= 3800 && id < 3800+len(UQS):
		a.uQ = UQS[id-3800].Name
		a.uF = UQS[id-3800].Units[0][0].(string)
		return false
	case id >= 3900 && id < 3900+len(a.curUQ().Units):
		a.uF = a.curUQ().Units[id-3900][0].(string)
		return false
	case id >= 1600 && id < 1606:
		a.setTab(id - 1600)
		return false
	case id >= 1700 && id < 1700+len(PRESETS):
		p := PRESETS[id-1700]
		a.setTab(TabChart)
		a.focus(p.Z, p.N, p.S)
		return false
	case id == 1800:
		a.S = DEFS
		a.applyLang()
	case id == 1900:
		return true
	default:
		return false
	}
	a.save()
	return false
}

func (a *App) TakePopup() ([]MenuItem, int, int) {
	p := a.popup
	a.popup = nil
	return p, a.popX, a.popY
}

/* ---------- layout ---------- */

func (a *App) tb() int     { return a.d(56) }
func (a *App) toolH() int  { return a.d(46) }
func (a *App) legH() int   { return a.d(70) }
func (a *App) panelW() int { return clampi(int(float64(a.W)*0.3), a.d(330), a.d(440)) }
func (a *App) chartR() (int, int, int, int) {
	y := a.tb() + a.toolH()
	return 0, y, a.W - a.panelW(), a.H - y - a.legH()
}

func clampi(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// SearchRect is where the platform puts its edit box and Find button (only on the chart tab).
func (a *App) SearchRect() (x, y, w, h, bw int, show bool) {
	bw = a.d(70)
	w = a.d(170)
	h = a.d(30)
	x = a.W - w - bw - a.d(24)
	y = (a.tb() - h) / 2
	x -= a.simpleW()
	return x, y, w, h, bw, a.tab == TabChart && !a.drawer
}

func (a *App) setTab(t int) {
	a.tab = t
	if (t == TabSimple) != a.S.Simple {
		a.S.Simple = t == TabSimple
		saveSettings(a.S)
	}
	if t != TabChains {
		a.Playing = false
	}
	if t == TabChains && a.curEl == 0 {
		a.chooseEl(92, nil)
	}
	a.MenuDirty = true
}

func (a *App) Resize(w, h int) {
	a.W, a.H = w, h
	if !a.fitted && w > 0 {
		a.fit()
		a.fitted = true
	}
}

func (a *App) fit() {
	_, _, w, h := a.chartR()
	a.vs = math.Min(float64(w)/float64(NMAX+4), float64(h)/float64(ZMAX+4))
	a.vx = (float64(w)-float64(NMAX+1)*a.vs)/2 + a.vs
	a.vy = (float64(h) - float64(ZMAX+1)*a.vs) / 2
}

func (a *App) focus(z, n int, s float64) {
	_, _, w, h := a.chartR()
	if s == 0 {
		s = math.Max(a.vs, 34*a.sc)
	} else {
		s *= a.sc
	}
	a.vs = s
	a.vx = float64(w)/2 - (float64(n)+0.5)*s
	a.vy = float64(h)/2 - (float64(ZMAX-z)+0.5)*s
}

func (a *App) zoomAt(px, py, f float64) {
	ns := math.Min(200*a.sc, math.Max(1, a.vs*f))
	f = ns / a.vs
	a.vx = px - (px-a.vx)*f
	a.vy = py - (py-a.vy)*f
	a.vs = ns
}

func (a *App) zoomCenter(f float64) {
	_, _, w, h := a.chartR()
	a.zoomAt(float64(w)/2, float64(h)/2, f)
}

/* ---------- input ---------- */

func (a *App) addHit(x, y, w, h int, fn func()) { a.hits = append(a.hits, hit{x, y, w, h, fn}) }

func (a *App) hitAt(x, y int) *hit {
	for i := len(a.hits) - 1; i >= 0; i-- {
		h := a.hits[i]
		if x >= h.x && x < h.x+h.w && y >= h.y && y < h.y+h.h {
			return &a.hits[i]
		}
	}
	return nil
}

func (a *App) inChartXY(x, y int) bool {
	cx, cy, w, h := a.chartR()
	return a.tab == TabChart && x >= cx && x < cx+w && y >= cy && y < cy+h
}

func (a *App) MouseDown(x, y int) {
	if h := a.hitAt(x, y); h != nil {
		h.fn()
		return
	}
	if a.inChartXY(x, y) {
		a.dragging, a.lx, a.ly, a.moved = true, x, y, 0
	}
}

func (a *App) MouseMove(x, y int, down bool) {
	if a.dragging && down {
		a.vx += float64(x - a.lx)
		a.vy += float64(y - a.ly)
		a.moved += absi(x-a.lx) + absi(y-a.ly)
		a.lx, a.ly = x, y
	}
	a.hand = a.hitAt(x, y) != nil
}

func (a *App) MouseUp(x, y int) {
	if a.dragging && a.moved < 6 {
		cx, cy, _, _ := a.chartR()
		N := int(math.Floor((float64(x-cx) - a.vx) / a.vs))
		Z := ZMAX - int(math.Floor((float64(y-cy)-a.vy)/a.vs))
		if Z >= 0 && Z <= ZMAX && N >= 0 && N <= NMAX && G[Z][N] != nil {
			a.pick(G[Z][N], false)
		}
	}
	a.dragging = false
}

func absi(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func (a *App) Wheel(x, y, delta int) {
	if a.inChartXY(x, y) {
		cx, cy, _, _ := a.chartR()
		a.zoomAt(float64(x-cx), float64(y-cy), math.Exp(float64(delta)*0.0015))
		return
	}
	if a.tab == TabChart {
		if x >= a.W-a.panelW() {
			a.panelScroll = clampi(a.panelScroll-delta, 0, maxi(0, a.panelH-(a.H-a.tb())))
		}
		return
	}
	a.scroll[a.tab] = clampi(a.scroll[a.tab]-delta, 0, maxi(0, a.contentH[a.tab]-(a.H-a.tb())))
}

func maxi(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Key handles a virtual key; ctrl is true when Ctrl is held.
func (a *App) Key(k int, ctrl bool) {
	if ctrl && k == 'E' {
		if a.tab == TabSimple {
			a.setTab(TabChart)
		} else {
			a.setTab(TabSimple)
		}
		return
	}
	if ctrl && k == 'C' && a.sel != nil && a.tab == TabChart {
		a.Clip = a.copyText(a.sel)
		return
	}
	if ctrl && k >= '1' && k <= '5' {
		a.setTab(k - '1')
		return
	}
	switch k {
	case 0x21: // page up
		a.Wheel(a.W/2, a.H/2, a.H/2)
	case 0x22:
		a.Wheel(a.W/2, a.H/2, -a.H/2)
	}
	if a.tab == TabChart {
		switch k {
		case 0xBB, 0x6B: // + keys
			a.zoomCenter(1.4)
		case 0xBD, 0x6D:
			a.zoomCenter(1 / 1.4)
		case 0x24:
			a.fit()
		case 0x25, 0x26, 0x27, 0x28:
			if a.sel != nil {
				dz, dn := 0, 0
				switch k {
				case 0x25:
					dn = -1
				case 0x27:
					dn = 1
				case 0x26:
					dz = 1
				case 0x28:
					dz = -1
				}
				z, n := a.sel.Z+dz, a.sel.N+dn
				if z >= 0 && z <= ZMAX && n >= 0 && n <= NMAX && G[z][n] != nil {
					a.pick(G[z][n], true)
				}
			}
		}
	}
	if a.tab == TabChains && a.ch != nil {
		switch k {
		case 0x25:
			a.Playing = false
			a.setStep(a.step - 1)
		case 0x27:
			a.Playing = false
			a.setStep(a.step + 1)
		case 0x20:
			a.togglePlay()
		}
	}
}

func (a *App) Tick() bool {
	if a.Playing && a.tab == TabChains && a.ch != nil {
		if a.step >= len(a.ch.MP)-1 {
			a.Playing = false
		} else {
			a.setStep(a.step + 1)
		}
		return true
	}
	return false
}

func (a *App) Search(q string) {
	n := parseQuery(q)
	if n == nil {
		a.Msg = tr("Not found. Try U-235 or 60Co.")
		return
	}
	a.Msg = ""
	a.setTab(TabChart)
	a.pick(n, true)
}

func (a *App) pick(n *Nuc, center bool) {
	a.sel = n
	k := fmt.Sprintf("%d-%d", n.Z, n.N)
	r := []string{k}
	for _, x := range a.S.Recent {
		if x != k && len(r) < 12 {
			r = append(r, x)
		}
	}
	a.S.Recent = r
	saveSettings(a.S)
	a.panelScroll = 0
	if center {
		a.focus(n.Z, n.N, math.Max(a.vs/a.sc, 34))
	}
}

/* ---------- drawing helpers ---------- */

func (a *App) wrap(c Canvas, s string, f Font, w int) []string {
	var out []string
	for _, para := range strings.Split(s, "\n") {
		words := strings.Fields(para)
		line := ""
		for _, wd := range words {
			t := wd
			if line != "" {
				t = line + " " + wd
			}
			if c.TW(t, f) > w && line != "" {
				out = append(out, line)
				line = wd
			} else {
				line = t
			}
		}
		out = append(out, line)
	}
	return out
}

func (a *App) para(c Canvas, x, y, w int, s string, f Font, col uint32) int {
	lh := int(float64(f.Px) * 1.45)
	for _, l := range a.wrap(c, s, f, w) {
		c.Text(x, y, l, col, f)
		y += lh
	}
	return y
}

func (a *App) paraH(c Canvas, s string, f Font, w int) int {
	return len(a.wrap(c, s, f, w)) * int(float64(f.Px)*1.45)
}

func fitT(c Canvas, t string, f Font, w int) string {
	if c.TW(t, f) <= w {
		return t
	}
	r := []rune(t)
	for len(r) > 1 && c.TW(string(r)+"…", f) > w {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}

// button draws a chip button and registers a hit.
func (a *App) button(c Canvas, x, y int, label string, primary, on bool, fn func()) int {
	f := a.font(14, 600)
	w := c.TW(label, f) + a.d(26)
	h := a.d(32)
	bg, fg, br := a.T.Bg, a.T.Ink, mix(a.T.Bg, a.T.Ink, 0.4)
	if primary || on {
		bg, fg, br = a.T.Ink, a.T.Bg, a.T.Ink
	}
	c.Fill(x, y, w, h, bg)
	c.Frame(x, y, w, h, br, 1)
	c.Text(x+a.d(13), y+(h-f.Px)/2-a.d(1), label, fg, f)
	if fn != nil {
		a.addHit(x, y, w, h, fn)
	}
	return w
}

// box is a bordered panel on the page background.
func (a *App) box(c Canvas, x, y, w, h int) {
	c.Fill(x, y, w, h, a.T.Bg)
	c.Frame(x, y, w, h, a.T.Line, 1)
}

// section draws a bold heading followed by a hairline rule.
func (a *App) section(c Canvas, x, y, w int, t string, px float64) int {
	f := a.font(px, 700)
	c.Text(x, y, t, a.Head, f)
	tw := c.TW(t, f)
	c.Line(x+tw+a.d(12), y+f.Px*6/10, x+w, y+f.Px*6/10, mix(a.T.Bg, a.T.Ink, 0.35), 1, false)
	return y + int(float64(f.Px)*1.7)
}

func (a *App) pill(c Canvas, x, y int, label string, bg uint32) int {
	f := a.font(13, 600)
	w := c.TW(label, f) + a.d(16)
	h := a.d(22)
	if bg == 0xffffffff {
		c.RoundFrame(x, y, w, h, h/2, a.T.Ink, 1)
		c.Text(x+a.d(8), y+(h-f.Px)/2-1, label, a.T.Ink, f)
	} else {
		c.Round(x, y, w, h, h/2, bg)
		c.Text(x+a.d(8), y+(h-f.Px)/2-1, label, inkOn(bg), f)
	}
	return w
}

func (a *App) arrow(c Canvas, x1, y1, x2, y2 float64, col uint32, wd int, dash bool, head float64) {
	dx, dy := x2-x1, y2-y1
	l := math.Hypot(dx, dy)
	if l < 1 {
		return
	}
	ux, uy := dx/l, dy/l
	bx, by := x2-ux*head, y2-uy*head
	c.Line(int(x1), int(y1), int(bx), int(by), col, wd, dash)
	px, py := -uy*head*0.5, ux*head*0.5
	c.Poly([]int{int(x2), int(y2), int(bx + px), int(by + py), int(bx - px), int(by - py)}, col)
}

/* ---------- paint ---------- */

func (a *App) Paint(c0 Canvas) {
	c0.Face(a.FaceName())
	var c Canvas = sq{c0}
	a.hits = a.hits[:0]
	for _, f := range a.Fields {
		f.Show = false
	}
	c.Fill(0, 0, a.W, a.H, a.T.Bg)
	switch a.tab {
	case TabChart:
		a.paintChart(c)
	case TabChains:
		a.paintPage(c, a.paintChains)
	case TabStats:
		a.paintPage(c, a.paintStats)
	case TabHelp:
		a.paintPage(c, a.paintHelp)
	case TabSimple:
		a.paintPage(c, a.paintSimple)
	case TabTools:
		a.paintPage(c, a.paintTools)
	}
	a.paintTop(c)
	if a.drawer {
		a.paintDrawer(c)
	}
	if a.MenuDirty {
		// platform rebuilds menus
	}
}

func (a *App) simpleW() int { return a.d(130) }

func (a *App) paintTop(c Canvas) {
	h := a.tb()
	c.Fill(0, 0, a.W, h, a.T.Band)
	c.Line(0, h-1, a.W, h-1, a.T.Line, 1, false)
	ft := a.font(23, 700)
	title := tr("Chart of nuclides")
	tx := a.d(18)
	if a.S.Nav == "side" {
		hb := a.d(36)
		hy := (h - hb) / 2
		c.Frame(tx, hy, hb, hb, mix(a.T.Band, a.T.BandInk, 0.5), 1)
		for i := 0; i < 3; i++ {
			c.Fill(tx+a.d(9), hy+a.d(11)+i*a.d(6), hb-a.d(18), a.d(2), a.T.BandInk)
		}
		a.addHit(tx, hy, hb, hb, func() { a.drawer = !a.drawer })
		tx += hb + a.d(14)
	}
	c.Text(tx, (h-ft.Px)/2-a.d(3), title, a.T.BandInk, ft)
	x := tx + c.TW(title, ft) + a.d(28)
	if a.S.Nav == "side" {
		f := a.font(15, 600)
		names := append(append([]string{}, TABNAMES...), tr("Simple view"))
		c.Text(x, (h-f.Px)/2-a.d(1), names[mini(a.tab, len(names)-1)], mix(a.T.Band, a.T.BandInk, 0.8), f)
	} else if a.tab != TabSimple {
		f := a.font(15, 600)
		for i, t := range TABNAMES {
			i := i
			w := c.TW(t, f) + a.d(24)
			col := mix(a.T.Band, a.T.BandInk, 0.72)
			if a.tab == i {
				col = a.T.BandInk
				c.Fill(x, h-a.d(4), w, a.d(3), a.T.Acc2)
			}
			c.Text(x+a.d(12), (h-f.Px)/2-a.d(1), t, col, f)
			a.addHit(x, 0, w, h, func() { a.setTab(i) })
			x += w
		}
	} else {
		f := a.font(14, 400)
		c.Text(x, (h-f.Px)/2, tr("Simple view · one tile per element"), mix(a.T.Band, a.T.BandInk, 0.72), f)
	}
	// simple / full toggle at the right
	if a.S.Nav == "side" {
		goto msg
	}
	{
		lbl := tr("Simple view")
		if a.tab == TabSimple {
			lbl = tr("Full chart")
		}
		f := a.font(14, 600)
		bw := c.TW(lbl, f) + a.d(26)
		bx := a.W - a.d(18) - bw
		if a.tab == TabChart {
			bx = a.W - a.d(24) - a.simpleW() + (a.simpleW() - bw) - a.d(4)
			sx, _, sw, _, sbw, _ := a.SearchRect()
			bx = sx + sw + a.d(6) + sbw + a.d(12)
		}
		by := (h - a.d(32)) / 2
		c.Frame(bx, by, bw, a.d(32), mix(a.T.Band, a.T.BandInk, 0.5), 1)
		c.Text(bx+a.d(13), by+(a.d(32)-f.Px)/2-a.d(1), lbl, a.T.BandInk, f)
		a.addHit(bx, by, bw, a.d(32), func() {
			if a.tab == TabSimple {
				a.setTab(TabChart)
			} else {
				a.setTab(TabSimple)
			}
		})
	}
msg:
	if a.tab == TabChart && a.Msg != "" {
		sx, sy, _, sh, _, _ := a.SearchRect()
		fm := a.font(13, 400)
		w := c.TW(a.Msg, fm)
		if sx-w-a.d(10) > x {
			c.Text(sx-w-a.d(10), sy+(sh-fm.Px)/2, a.Msg, 0xff8a80, fm)
		}
	}
}

func (a *App) paintPage(c Canvas, fn func(Canvas, int, int, int) int) {
	top := a.tb()
	c.Clip(0, top, a.W, a.H-top)
	cw := mini(a.W-a.d(48), a.d(1120))
	x0 := (a.W - cw) / 2
	y0 := top + a.d(20) - a.scroll[a.tab]
	end := fn(c, x0, y0, cw)
	a.contentH[a.tab] = end + a.scroll[a.tab] - top + a.d(40)
	c.NoClip()
	// scrollbar
	vh := a.H - top
	if a.contentH[a.tab] > vh {
		th := maxi(a.d(30), vh*vh/a.contentH[a.tab])
		ty := top + (vh-th)*a.scroll[a.tab]/maxi(1, a.contentH[a.tab]-vh)
		c.Round(a.W-a.d(8), ty, a.d(5), th, a.d(3), a.T.Line)
	}
}

func mini(a, b int) int {
	if a < b {
		return a
	}
	return b
}

/* ---------- chart tab ---------- */

func (a *App) paintChart(c Canvas) {
	cx0, cy0, w, h := a.chartR()
	// toolbar
	ty := a.tb() + a.d(7)
	x := a.d(12)
	cm := a.cmode()
	x += a.button(c, x, ty, tr("Color:")+" "+cm.Name+" ▼", false, false, func() {
		var it []MenuItem
		for i, m := range CMODES {
			it = append(it, MenuItem{Label: m.Name, ID: 1000 + i, Checked: a.S.CMode == m.Key})
		}
		a.popup, a.popX, a.popY = it, a.d(12), ty+a.d(34)
	}) + a.d(6)
	hn := HLTS[0][1]
	for _, hh := range HLTS {
		if hh[0] == a.S.Hlt {
			hn = hh[1]
		}
	}
	hx := x
	x += a.button(c, x, ty, tr("Highlight:")+" "+hn+" ▼", false, false, func() {
		var it []MenuItem
		for i, hh := range HLTS {
			it = append(it, MenuItem{Label: hh[1], ID: 1100 + i, Checked: a.S.Hlt == hh[0]})
		}
		a.popup, a.popX, a.popY = it, hx, ty+a.d(34)
	}) + a.d(6)
	fn := FLTS[0][1]
	for _, f := range FLTS {
		if f[0] == a.S.Flt {
			fn = f[1]
		}
	}
	fx := x
	x += a.button(c, x, ty, tr("Show:")+" "+fn+" ▼", a.S.Flt != "all", false, func() {
		var it []MenuItem
		for i, f := range FLTS {
			it = append(it, MenuItem{Label: f[1], ID: 1150 + i, Checked: a.S.Flt == f[0]})
		}
		a.popup, a.popX, a.popY = it, fx, ty+a.d(34)
	}) + a.d(6)
	x += a.button(c, x, ty, "+", false, false, func() { a.zoomCenter(1.6) }) + a.d(4)
	x += a.button(c, x, ty, "−", false, false, func() { a.zoomCenter(1 / 1.6) }) + a.d(4)
	x += a.button(c, x, ty, tr("Whole chart"), false, false, func() { a.fit() }) + a.d(6)
	px := x
	x += a.button(c, x, ty, tr("Jump to")+" ▼", false, false, func() {
		var it []MenuItem
		for i, p := range PRESETS {
			it = append(it, MenuItem{Label: p.Name, ID: 1700 + i})
		}
		a.popup, a.popX, a.popY = it, px, ty+a.d(34)
	})

	// chart
	c.Clip(cx0, cy0, w, h)
	a.drawChart(c, cx0, cy0, w, h)
	c.NoClip()
	c.Frame(cx0, cy0, w, h, a.T.Ink, 1)

	// legend
	a.drawLegend(c, a.d(12), cy0+h+a.d(8), w-a.d(24))

	// panel
	pw := a.panelW()
	pxl := a.W - pw
	c.Fill(pxl, a.tb(), pw, a.H-a.tb(), a.T.Bg)
	c.Fill(pxl, a.tb(), a.d(3), a.H-a.tb(), a.T.Ink)
	c.Clip(pxl, a.tb(), pw, a.H-a.tb())
	end := a.drawInfo(c, pxl+a.d(16), a.tb()+a.d(16)-a.panelScroll, pw-a.d(32))
	a.panelH = end + a.panelScroll - a.tb() + a.d(20)
	c.NoClip()
	vh := a.H - a.tb()
	if a.panelH > vh {
		th := maxi(a.d(30), vh*vh/a.panelH)
		tyy := a.tb() + (vh-th)*a.panelScroll/maxi(1, a.panelH-vh)
		c.Round(a.W-a.d(7), tyy, a.d(5), th, a.d(3), a.T.Line)
	}
}

func (a *App) drawChart(c Canvas, ox, oy, w, h int) {
	s := a.vs
	vx, vy := a.vx+float64(ox), a.vy+float64(oy)
	n0 := maxi(0, int(math.Floor(-a.vx/s)))
	n1 := mini(NMAX, int(math.Ceil((float64(w)-a.vx)/s)))
	r0 := maxi(0, int(math.Floor(-a.vy/s)))
	r1 := mini(ZMAX, int(math.Ceil((float64(h)-a.vy)/s)))
	g := 0.0
	if a.S.Gaps && s >= 5 {
		g = math.Max(1, s*0.06)
	}
	for r := r0; r <= r1; r++ {
		Z := ZMAX - r
		row := G[Z]
		y0 := vy + float64(r)*s
		for N := n0; N <= n1; N++ {
			n := row[N]
			if n == nil {
				continue
			}
			x0 := vx + float64(N)*s
			col, _ := a.shown(n)
			xa, ya := int(math.Floor(x0+g/2)), int(math.Floor(y0+g/2))
			xb, yb := int(math.Floor(x0+s-g/2)), int(math.Floor(y0+s-g/2))
			if xb <= xa {
				xb = xa + 1
			}
			if yb <= ya {
				yb = ya + 1
			}
			c.Fill(xa, ya, xb-xa, yb-ya, col)
		}
	}
	card := a.S.Labels && s >= 86*a.sc
	if card {
		a.drawCards(c, vx, vy, s, r0, r1, n0, n1)
	} else if a.S.Labels && s >= 24 {
		two := s >= 42
		f1 := Font{int(math.Min(s*0.26, 16*a.sc)), 600}
		f2 := Font{int(math.Min(s*0.17, 12*a.sc)), 400}
		for r := r0; r <= r1; r++ {
			Z := ZMAX - r
			for N := n0; N <= n1; N++ {
				n := G[Z][N]
				if n == nil {
					continue
				}
				_, tc := a.shown(n)
				cxm := vx + float64(N)*s + s/2
				cym := vy + float64(r)*s + s/2
				lab := SYM[Z] + strconv.Itoa(n.A)
				if Z == 0 {
					lab = "n"
				}
				yy := cym - float64(f1.Px)/2
				if two {
					yy -= s * 0.13
				}
				c.Text(int(cxm)-c.TW(lab, f1)/2, int(yy), lab, tc, f1)
				if two {
					t := a.vtxt(n)
					c.Text(int(cxm)-c.TW(t, f2)/2, int(cym+s*0.17-float64(f2.Px)/2), t, tc, f2)
				}
			}
		}
	}
	// highlight
	if a.sel != nil && a.S.Hlt != "none" {
		for r := r0; r <= r1; r++ {
			Z := ZMAX - r
			for N := n0; N <= n1; N++ {
				n := G[Z][N]
				if n == nil || n == a.sel {
					continue
				}
				if (a.S.Hlt == "z" && n.Z == a.sel.Z) || (a.S.Hlt == "n" && n.N == a.sel.N) || (a.S.Hlt == "a" && n.A == a.sel.A) {
					c.Frame(int(vx+float64(N)*s)+1, int(vy+float64(r)*s)+1, int(s)-2, int(s)-2, a.T.Acc, maxi(2, int(s/10)))
				}
			}
		}
	}
	// magic lines
	if a.S.Magic {
		lc := mix(a.T.Bg, a.T.Ink, 0.45)
		two := s >= 6
		for _, m := range MAGIC {
			off := 0.0
			if !two {
				off = s / 2
			}
			if m <= ZMAX {
				y := int(vy + float64(ZMAX-m)*s + off)
				c.Line(ox, y, ox+w, y, lc, 1, true)
				if two {
					c.Line(ox, y+int(s), ox+w, y+int(s), lc, 1, true)
				}
			}
			xx := int(vx + float64(m)*s + off)
			c.Line(xx, oy, xx, oy+h, lc, 1, true)
			if two {
				c.Line(xx+int(s), oy, xx+int(s), oy+h, lc, 1, true)
			}
		}
	}
	if a.sel != nil {
		x := int(vx + float64(a.sel.N)*s)
		y := int(vy + float64(ZMAX-a.sel.Z)*s)
		c.Frame(x-2, y-2, int(s)+4, int(s)+4, a.T.Acc, a.d(3))
	}
	if card {
		return
	}
	// axes
	f := a.font(12, 400)
	c.Fill(ox, oy+h-a.d(20), w, a.d(20), a.T.Bg)
	c.Fill(ox, oy, a.d(34), h-a.d(20), a.T.Bg)
	steps := []int{1, 2, 5, 10, 20, 50}
	st := 50
	for _, k := range steps {
		if float64(k)*s >= 40*a.sc {
			st = k
			break
		}
	}
	for N := (n0 + st - 1) / st * st; N <= n1; N += st {
		xx := int(vx + (float64(N)+0.5)*s)
		if xx > ox+a.d(44) {
			t := "N " + strconv.Itoa(N)
			c.Text(xx-c.TW(t, f)/2, oy+h-a.d(17), t, a.T.Mute, f)
		}
	}
	zs := 20
	for _, k := range []int{1, 2, 5, 10, 20} {
		if float64(k)*s >= 16*a.sc {
			zs = k
			break
		}
	}
	for Z := (ZMAX - r1 + zs - 1) / zs * zs; Z <= ZMAX-r0; Z += zs {
		yy := int(vy + (float64(ZMAX-Z)+0.5)*s)
		if yy < oy+h-a.d(24) && yy > oy {
			t := strconv.Itoa(Z)
			if s >= 14*a.sc {
				t = SYM[Z]
			}
			c.Text(ox+a.d(17)-c.TW(t, f)/2, yy-f.Px/2, t, a.T.Mute, f)
		}
	}
}

func (a *App) drawCards(c Canvas, vx, vy, s float64, r0, r1, n0, n1 int) {
	pad := s * 0.07
	f1 := Font{int(math.Min(s*0.15, 24*a.sc)), 700}
	f2 := Font{int(math.Min(s*0.1, 15*a.sc)), 400}
	f2b := Font{int(float64(f2.Px) * 1.1), 600}
	lh := float64(f2.Px) * 1.3
	wd := int(s - 2*pad)
	bc := mix(a.T.Bg, a.T.Ink, 0.45)
	for r := r0; r <= r1; r++ {
		Z := ZMAX - r
		for N := n0; N <= n1; N++ {
			n := G[Z][N]
			if n == nil {
				continue
			}
			x0 := vx + float64(N)*s
			y0 := vy + float64(r)*s
			c.Frame(int(x0), int(y0), int(s), int(s), bc, 1)
			_, tc := a.shown(n)
			x := int(x0 + pad)
			y := y0 + pad
			bot := y0 + s - pad
			head := SYM[Z] + " " + strconv.Itoa(n.A)
			if Z == 0 {
				head = "n 1"
			}
			c.Text(x, int(y), fitT(c, head, f1, wd), tc, f1)
			y += float64(f1.Px) * 1.3
			for i, t := range cardLines(n) {
				if y+lh > bot+2 {
					break
				}
				f := f2
				if i == 0 {
					f = f2b
				}
				c.Text(x, int(y), fitT(c, t, f, wd), tc, f)
				if i == 0 {
					y += lh * 1.15
				} else {
					y += lh
				}
			}
		}
	}
}

func (a *App) swatch(c Canvas, x, y int, col uint32, label string, f Font) int {
	sz := a.d(13)
	c.Round(x, y+(f.Px-sz)/2+1, sz, sz, a.d(3), col)
	c.Text(x+sz+a.d(6), y, label, a.T.Mute, f)
	return sz + a.d(6) + c.TW(label, f) + a.d(16)
}

func (a *App) drawLegend(c Canvas, x, y, w int) {
	f := a.font(13, 400)
	lh := a.d(22)
	cx, cy := x, y
	put := func(col uint32, l string) {
		ww := a.d(13) + a.d(6) + c.TW(l, f) + a.d(16)
		if cx+ww > x+w {
			cx = x
			cy += lh
		}
		a.swatch(c, cx, cy, col, l, f)
		cx += ww
	}
	switch a.S.CMode {
	case "mode":
		put(a.T.St, tr("Stable"))
		for _, m := range [][2]string{{"B-", "β⁻"}, {"EC", "EC / β⁺"}, {"A", "α"}, {"SF", tr("Fission")}, {"P", tr("Proton emission")}, {"N", tr("Neutron emission")}, {"2B-", tr("Double β")}} {
			put(a.MC[m[0]], m[1])
		}
	case "hl":
		put(a.T.St, tr("Stable"))
		for i, b := range HB {
			put(a.HC[i], b.L)
		}
	case "eo":
		for _, k := range []string{"ee", "eo", "oe", "oo"} {
			put(EOC[k], EOL[k])
		}
	default:
		m := a.cmode()
		t := m.Name
		if m.Mdl {
			t += " " + tr("(mass-model estimate)")
		}
		fb := a.font(13, 600)
		c.Text(cx, cy, t, a.T.Ink, fb)
		cx += c.TW(t, fb) + a.d(14)
		lo, hi := prec(m.Lo, 4)+m.Unit, prec(m.Hi, 4)+m.Unit
		if m.Log {
			lo, hi = "0.0001%", "100%"
		}
		c.Text(cx, cy, lo, a.T.Mute, f)
		cx += c.TW(lo, f) + a.d(6)
		st := a.seq()
		if m.Div {
			st = a.div()
		}
		gw := a.d(140)
		for i := 0; i < gw; i++ {
			c.Fill(cx+i, cy+a.d(3), 1, a.d(11), ramp(st, float64(i)/float64(gw-1)))
		}
		cx += gw + a.d(6)
		c.Text(cx, cy, hi, a.T.Mute, f)
		cx += c.TW(hi, f) + a.d(16)
		if a.S.CMode == "ab" {
			put(a.gray(), tr("Not found in nature"))
		}
	}
	if a.S.Magic && a.S.CMode == "mode" {
		put(mix(a.T.Bg, a.T.Ink, 0.45), tr("Dashed lines: magic numbers"))
	}
}

func fnum(v float64, d int, approx bool) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "—"
	}
	s := strconv.FormatFloat(v, 'f', d, 64) + " MeV"
	if approx {
		return "≈" + s
	}
	return s
}

func (a *App) drawInfo(c Canvas, x, y, w int) int {
	n := a.sel
	if n == nil {
		return y
	}
	col := a.col(n)
	ts := a.d(76)
	c.Round(x, y, ts, ts, a.d(10), col)
	fs := a.font(13, 500)
	fsym := a.font(26, 700)
	sym := SYM[n.Z]
	if n.Z == 0 {
		sym = "n"
	}
	as := strconv.Itoa(n.A)
	c.Text(x+(ts-c.TW(as, fs))/2, y+a.d(12), as, n.t, fs)
	c.Text(x+(ts-c.TW(sym, fsym))/2, y+a.d(30), sym, n.t, fsym)
	fh := a.font(22, 700)
	c.Frame(x, y, ts, ts, mix(col, 0, 0.25), 1)
	c.Text(x+ts+a.d(14), y+a.d(12), nm(n), a.Head, fh)
	sub := NAME[n.Z]
	if n.Model {
		sub += " · " + tr("model estimate")
	}
	c.Text(x+ts+a.d(14), y+a.d(44), sub, a.T.Mute, a.font(14, 400))
	y += ts + a.d(14)

	// key values grid
	ab := "—"
	if n.HasAb {
		ab = prec(n.Ab, 6) + "%"
	} else if !math.IsInf(n.HL, 1) {
		ab = tr("0 (not primordial)")
	}
	jp := tr("not included")
	if n.Z%2 == 0 && n.N%2 == 0 {
		jp = "0⁺"
	}
	kv := [][2]string{{tr("Protons Z"), strconv.Itoa(n.Z)}, {tr("Neutrons N"), strconv.Itoa(n.N)}, {tr("Mass number A"), strconv.Itoa(n.A)}, {tr("Half-life"), hlS(n, false)}, {tr("Spin-parity Jπ"), jp}, {tr("Natural abundance"), ab}, {tr("Even/odd"), EOL[eo(n)]}}
	if l := lam(n); l > 0 {
		kv = append(kv, [2]string{tr("Decay constant λ"), sci(l) + " s⁻¹"}, [2]string{tr("Mean life τ"), fmtHL(1/l, false)}, [2]string{tr("Specific activity"), tr("{0} per g", strings.SplitN(actStr(l*NAv/float64(n.A)), " · ", 2)[0])})
	}
	y = a.kvGrid(c, x, y, w, kv)

	fb := a.font(15, 400)
	fbb := a.font(15, 600)
	lh := a.d(24)
	if len(n.Modes) == 0 {
		c.Text(x, y, tr("Stable: no observed decay."), a.T.Ink, fb)
		y += lh
	}
	for _, m := range n.Modes {
		m := m
		c.Round(x, y+a.d(4), a.d(13), a.d(13), a.d(3), a.MC[m.M])
		xx := x + a.d(20)
		t := ML[m.M]
		c.Text(xx, y, t, a.T.Ink, fbb)
		xx += c.TW(t, fbb) + a.d(6)
		t = pct(m.F)
		c.Text(xx, y, t, a.T.Ink, fb)
		xx += c.TW(t, fb) + a.d(6)
		if m.M == "SF" {
			c.Text(xx, y, "→ "+tr("fission fragments"), a.T.Ink, fb)
		} else if d := dau(n, m.M); d != nil {
			c.Text(xx, y, "→", a.T.Ink, fb)
			xx += c.TW("→ ", fb)
			l := nm(d)
			c.Text(xx, y, l, a.T.Acc, fbb)
			lw := c.TW(l, fbb)
			c.Line(xx, y+fbb.Px+a.d(3), xx+lw, y+fbb.Px+a.d(3), a.T.Acc, 1, false)
			dd := d
			a.addHit(xx, y, lw, lh, func() { a.pick(dd, true) })
		}
		y += lh
	}
	y += a.d(6)
	if mp := mainPath(n); len(mp) > 1 {
		var s []string
		for _, p := range mp {
			s = append(s, nm(p))
		}
		y = a.para(c, x, y, w, tr("Main path:")+" "+strings.Join(s, " → "), a.font(14, 400), a.T.Ink) + a.d(8)
	}

	// radiation box
	ems, gam := emis(n)
	f14 := a.font(14, 400)
	inner := w - a.d(24)
	bh := a.d(36)
	if n.HL == INF {
		bh += a.d(22)
	} else {
		for _, e := range ems {
			bh += maxi(a.paraH(c, e.Text, f14, inner-a.d(70)), a.d(24)) + a.d(6)
		}
		bh += maxi(a.paraH(c, tr("Gamma rays: {0}", gam), f14, inner-a.d(40)), a.d(24)) + a.d(6)
	}
	yy := a.section(c, x, y+a.d(4), w, tr("Radiation released"), 15)
	if n.HL == INF {
		c.Text(x+a.d(12), yy, tr("None: this nuclide is stable."), a.T.Ink, f14)
	} else {
		for _, e := range ems {
			pw := a.pill(c, x+a.d(12), yy, e.Label, a.MC[e.Mode])
			ny := a.para(c, x+a.d(12)+pw+a.d(8), yy+a.d(1), inner-pw-a.d(8), e.Text, f14, a.T.Ink)
			yy = maxi(ny, yy+a.d(24)) + a.d(6)
		}
		pw := a.pill(c, x+a.d(12), yy, "γ", 0xffffffff)
		a.para(c, x+a.d(12)+pw+a.d(8), yy+a.d(1), inner-a.d(40), tr("Gamma rays: {0}", gam), f14, a.T.Ink)
	}
	y += bh + a.d(12)

	// mass & energy
	p := phys(n)
	y = a.section(c, x, y, w, tr("Mass and energy values"), 15)
	me := [][2]string{{tr("Binding energy B"), fnum(p.B, 2, !p.Meas)}, {tr("B per nucleon"), fnum(p.BA, 3, !p.Meas)}, {tr("Mass excess Δ"), fnum(p.Me, 2, !p.Meas)}, {"Qβ⁻", fnum(p.Qb, 2, true)}, {"QEC", fnum(p.Qe, 2, true)}, {"Qα", fnum(p.Qa, 2, true)}, {"Sn", fnum(p.Sn, 2, true)}, {"Sp", fnum(p.Sp, 2, true)}, {"S2n", fnum(p.S2n, 2, true)}, {"S2p", fnum(p.S2p, 2, true)}}
	y = a.kvGrid(c, x, y, w, me)
	note := tr("Values marked ≈ come from the liquid-drop mass formula and can be off by a few MeV.")
	if p.Meas {
		note = tr("B, B/A and Δ are measured values.") + " " + note
	}
	y = a.para(c, x, y, w, note, a.font(13, 400), a.T.Mute) + a.d(8)
	if t, ok := NOTES[fmt.Sprintf("%d-%d", n.Z, n.A)]; ok {
		y = a.para(c, x, y, w, tr(t), a.font(14, 400), a.T.Mute) + a.d(8)
	}
	if n.Model {
		y = a.para(c, x, y, w, tr("Values for this nuclide come from a simple physics model, not measurement, and may be off by orders of magnitude."), a.font(13, 400), a.T.Mute) + a.d(8)
	}
	y += a.d(4)
	nn := n
	bx := x
	bx += a.button(c, bx, y, tr("Show decay chain"), true, false, func() { a.setTab(TabChains); a.chooseEl(nn.Z, nn) }) + a.d(6)
	sv := tr("Save")
	if a.isFav(n) {
		sv = tr("Remove from saved")
	}
	bw := c.TW(sv, a.font(14, 600)) + a.d(26)
	if bx+bw > x+w {
		bx = x
		y += a.d(40)
	}
	bx += a.button(c, bx, y, sv, false, false, func() { a.toggleFav(nn) }) + a.d(6)
	y += a.d(40)
	bx = x
	bx += a.button(c, bx, y, tr("Copy details"), false, false, func() { a.Clip = a.copyText(nn) }) + a.d(6)
	if lam(n) > 0 {
		a.button(c, bx, y, tr("Decay calculator"), false, false, func() {
			a.Fields[FNuc].Text, a.Fields[FNuc].Dirty = nm(nn), true
			a.setTab(TabTools)
		})
	}
	return y + a.d(40)
}

func (a *App) kvGrid(c Canvas, x, y, w int, kv [][2]string) int {
	gap := a.d(14)
	cw := (w - gap) / 2
	h := a.d(50)
	fl := a.font(12, 500)
	fv := a.font(15, 500)
	for i, p := range kv {
		cx := x + (i%2)*(cw+gap)
		cy := y + (i/2)*(h+gap)
		c.Line(cx, cy+h, cx+cw, cy+h, a.T.Line, 1, false)
		c.Text(cx, cy+a.d(6), p[0], a.T.Mute, fl)
		c.Text(cx, cy+a.d(24), fitT(c, p[1], fv, cw-a.d(6)), a.T.Ink, fv)
	}
	rows := (len(kv) + 1) / 2
	return y + rows*(h+gap) + a.d(6)
}

/* ---------- decay chains tab ---------- */

func ptPos(Z int) (int, int) {
	switch {
	case Z == 1:
		return 1, 1
	case Z == 2:
		return 1, 18
	case Z <= 4:
		return 2, Z - 2
	case Z <= 10:
		return 2, Z + 8
	case Z <= 12:
		return 3, Z - 10
	case Z <= 18:
		return 3, Z
	case Z <= 36:
		return 4, Z - 18
	case Z <= 54:
		return 5, Z - 36
	case Z <= 56:
		return 6, Z - 54
	case Z <= 71:
		return 9, Z - 54
	case Z <= 86:
		return 6, Z - 68
	case Z <= 88:
		return 7, Z - 86
	case Z <= 103:
		return 10, Z - 86
	}
	return 7, Z - 100
}

func (a *App) chooseEl(z int, n *Nuc) {
	a.curEl = z
	if n == nil {
		n = defaultIso(z)
	}
	a.cur = n
	a.ch = chainOf(n)
	a.step = 0
	a.Playing = false
}

func (a *App) setStep(i int) {
	if a.ch == nil {
		return
	}
	a.step = clampi(i, 0, len(a.ch.MP)-1)
}

func (a *App) togglePlay() {
	if a.ch == nil {
		return
	}
	if a.Playing {
		a.Playing = false
		return
	}
	if a.step >= len(a.ch.MP)-1 {
		a.step = 0
	}
	a.Playing = true
}

func (a *App) paintChains(c Canvas, x0, y, cw int) int {
	// periodic table
	cs := mini(a.d(46), (cw-a.d(2))/18)
	fz := Font{maxi(a.d(8), cs/5), 400}
	fsy := Font{maxi(a.d(10), cs*2/5), 600}
	for Z := 1; Z <= 118; Z++ {
		r, col := ptPos(Z)
		rr := float64(r - 1)
		if r >= 9 {
			rr = float64(r-2) + 0.35
		}
		bx := x0 + (col-1)*cs
		by := y + int(rr*float64(cs))
		bg := a.T.Card
		if !STZ[Z] {
			bg = a.T.Pink
		}
		fg, mu := a.T.Ink, a.T.Mute
		if Z == a.curEl {
			bg, fg, mu = a.T.Ink, a.T.Bg, a.T.Bg
		}
		c.Fill(bx+1, by+1, cs-2, cs-2, bg)
		c.Frame(bx+1, by+1, cs-2, cs-2, a.T.Line, 1)
		zs := strconv.Itoa(Z)
		c.Text(bx+(cs-c.TW(zs, fz))/2, by+cs/8, zs, mu, fz)
		c.Text(bx+(cs-c.TW(SYM[Z], fsy))/2, by+cs*3/8, SYM[Z], fg, fsy)
		zz := Z
		a.addHit(bx, by, cs, cs, func() { a.chooseEl(zz, nil) })
	}
	y += int(9.45*float64(cs)) + a.d(8)
	y = a.para(c, x0, y, cw, tr("Pink elements have no stable isotope. Pick an element, then an isotope."), a.font(13, 400), a.T.Mute) + a.d(6)
	if a.ch == nil {
		return y
	}
	// isotope chips
	fc := a.font(13, 600)
	xx := x0
	for _, n := range isotopes(a.curEl) {
		bw, bh := a.d(48), a.d(32)
		if xx+bw > x0+cw {
			xx = x0
			y += bh + a.d(6)
		}
		cc := a.colc(n)
		if n.Model {
			cc = mix(a.T.Bg, cc, 0.6)
		}
		c.Round(xx, y, bw, bh, a.d(7), cc)
		if n == a.cur {
			c.RoundFrame(xx-2, y-2, bw+4, bh+4, a.d(8), a.T.Ink, 2)
		}
		t := strconv.Itoa(n.A)
		tc := n.ct
		if n.Model {
			tc = a.T.Ink
		}
		c.Text(xx+(bw-c.TW(t, fc))/2, y+(bh-fc.Px)/2-1, t, tc, fc)
		nn := n
		a.addHit(xx, y, bw, bh, func() { a.chooseEl(a.curEl, nn) })
		xx += bw + a.d(6)
	}
	y += a.d(48)
	return a.paintChain(c, x0, y, cw)
}

func (a *App) paintChain(c Canvas, x0, y, cw int) int {
	ch := a.ch
	r := ch.Root
	mp := ch.MP
	sub := NAME[r.Z]
	if r.Model {
		sub += " · " + tr("model estimate")
	}
	c.Text(x0, y, sub, a.T.Mute, a.font(14, 400))
	y += a.d(22)
	title := tr("{0} decay chain", nm(r))
	if r.HL == INF {
		title = tr("{0} is stable", nm(r))
	}
	ft := a.font(30, 700)
	c.Text(x0, y, title, a.Head, ft)
	rr := r
	a.button(c, x0+c.TW(title, ft)+a.d(20), y+a.d(4), tr("View on chart"), false, false, func() { a.setTab(TabChart); a.pick(rr, true) })
	y += a.d(48)
	fbody := a.font(16, 400)
	nA, nB := 0, 0
	for i := 0; i+1 < len(mp); i++ {
		if mp[i+1].A == mp[i].A-4 {
			nA++
		} else if mp[i+1].A == mp[i].A {
			nB++
		}
	}
	if r.HL == INF {
		y = a.para(c, x0, y, cw, tr("{0} does not decay.", nm(r)), fbody, a.T.Ink) + a.d(6)
	} else {
		var gem []string
		for _, n := range mp {
			if rd := rad(n); rd != nil {
				var best [2]float64
				for _, g := range rd.G {
					if g[0] != 511 && g[1] > best[1] {
						best = g
					}
				}
				if best[1] >= 10 {
					gem = append(gem, nm(n)+" ("+prec(best[0], 6)+" keV)")
				}
			}
		}
		var s string
		last := mp[len(mp)-1]
		if len(mp) > 1 {
			st := ""
			if last.HL == INF {
				st = " " + tr("(stable)")
			}
			s = untag(trn("{1} turns into {2} in <b>{0} step</b>.|{1} turns into {2} in <b>{0} steps</b>.", len(mp)-1, nm(r), nm(last)+st)) + " " +
				untag(tr("Along the main path it gives off <b>{0} α</b> and <b>{1} β</b> particles.", nA, nB))
			if len(gem) > 0 {
				s += " " + trn("The strongest gamma-ray emitter is {1}.|The strongest gamma-ray emitters are {1}.", len(gem), andList(gem))
			}
			s += " "
		} else {
			s = tr("{0} mainly ends by spontaneous fission.", nm(r)) + " "
		}
		var slow *Nuc
		for _, n := range mp {
			if !math.IsInf(n.HL, 1) && (slow == nil || n.HL > slow.HL) {
				slow = n
			}
		}
		if slow != nil && len(mp) > 2 {
			s += untag(tr("The slowest step is {0} ({1}), so it sets the pace of the whole chain.", nm(slow), hlS(slow, true)))
		}
		y = a.para(c, x0, y, cw, s, fbody, a.T.Ink) + a.d(10)
		// stat boxes
		var ends []string
		for _, n := range ch.Nodes {
			if n.HL == INF {
				ends = append(ends, nm(n))
			}
		}
		e := strings.Join(ends, ", ")
		if ch.Fis {
			if e == "" {
				e = tr("Fission")
			} else {
				e += " + " + tr("fission")
			}
		}
		if e == "" {
			e = "—"
		}
		nEnd := len(ends)
		if ch.Fis {
			nEnd++
		}
		boxes := [][2]string{{hlS(r, false), tr("Half-life of {0}", nm(r))}, {strconv.Itoa(len(ch.Nodes)), tr("Nuclides incl. side branches")}, {e, trn("End product|End products", nEnd)}}
		var slow2 *Nuc
		for _, n := range mp[1:] {
			if !math.IsInf(n.HL, 1) && (slow2 == nil || n.HL > slow2.HL) {
				slow2 = n
			}
		}
		if slow2 != nil {
			boxes = append(boxes, [2]string{nm(slow2), tr("Slowest later step ({0})", hlS(slow2, true))})
		}
		y = a.statBoxes(c, x0, y, cw, boxes, 22) + a.d(4)
	}
	if ps := parentsOf(r); len(ps) > 0 {
		f := a.font(15, 400)
		fl := a.font(15, 600)
		c.Text(x0, y, tr("Fed by:"), a.T.Ink, f)
		xx := x0 + c.TW(tr("Fed by:")+"  ", f)
		for _, p := range ps {
			l := nm(p)
			lw := c.TW(l, fl)
			if xx+lw > x0+cw {
				xx = x0
				y += a.d(24)
			}
			c.Text(xx, y, l, a.T.Acc, fl)
			c.Line(xx, y+fl.Px+a.d(3), xx+lw, y+fl.Px+a.d(3), a.T.Acc, 1, false)
			pp := p
			a.addHit(xx, y, lw, a.d(22), func() { a.chooseEl(pp.Z, pp) })
			xx += lw + a.d(14)
		}
		y += a.d(32)
	}
	if len(mp) < 2 {
		return y
	}
	// key
	c.Round(x0, y, cw, a.d(10), 0, a.T.Bg)
	kh := a.d(34)
	kx := x0
	c.Text(x0, y+a.d(6), tr("Arrow directions on the grid:"), a.T.Mute, a.font(14, 400))
	kx += c.TW(tr("Arrow directions on the grid:")+"  ", a.font(14, 400))
	for _, m := range []string{"A", "B-", "EC"} {
		kx += a.pill(c, kx, y+a.d(4), GL[m]+" "+ML[m], a.MC[m]) + a.d(8)
	}
	c.Text(kx+a.d(6), y+a.d(6), tr("Thick arrows: main path · dashed: side branches"), a.T.Mute, a.font(14, 400))
	y += kh
	// controls
	bx := x0
	branches := len(ch.Nodes) > len(mp)
	if branches {
		bx += a.button(c, bx, y, tr("Main path"), false, a.view == "main", func() { a.view = "main" }) + a.d(4)
		bx += a.button(c, bx, y, tr("All branches"), false, a.view == "all", func() { a.view = "all" }) + a.d(16)
	}
	bx += a.button(c, bx, y, "◄", false, false, func() { a.Playing = false; a.setStep(a.step - 1) }) + a.d(4)
	pl := tr("Play")
	if a.Playing {
		pl = tr("Pause")
	}
	bx += a.button(c, bx, y, pl, true, false, func() { a.togglePlay() }) + a.d(4)
	bx += a.button(c, bx, y, "►", false, false, func() { a.Playing = false; a.setStep(a.step + 1) }) + a.d(12)
	st := tr("End")
	if a.step < len(mp)-1 {
		st = tr("Step {0} of {1}", a.step+1, len(mp)-1)
	}
	c.Text(bx, y+a.d(7), st, a.T.Mute, a.font(14, 400))
	y += a.d(44)
	// explanation box
	y = a.explainBox(c, x0, y, cw) + a.d(10)
	// diagram
	y = a.drawDiagram(c, x0, y, cw) + a.d(16)
	// steps list
	y = a.section(c, x0, y, cw, tr("Step by step"), 22)
	y = a.para(c, x0, y, cw, tr("Bars compare half-lives on a log scale: longer bar, slower step. Click a step to show it on the diagram."), a.font(13, 400), a.T.Mute) + a.d(6)
	for i, n := range mp {
		y = a.stepRow(c, x0, y, cw, i, n) + a.d(8)
	}
	return y
}

func (a *App) statBoxes(c Canvas, x, y, w int, boxes [][2]string, big float64) int {
	gap := a.d(10)
	n := len(boxes)
	cols := n
	minw := a.d(200)
	for cols > 1 && ((w-(cols-1)*gap)/cols < minw || (n%cols != 0 && cols > 2)) {
		cols--
	}
	bw := (w - (cols-1)*gap) / cols
	bh := a.d(big*1.25 + 44)
	fb := a.font(big, 700)
	fl := a.font(13, 400)
	for i, b := range boxes {
		bx := x + (i%cols)*(bw+gap)
		by := y + (i/cols)*(bh+gap)
		a.box(c, bx, by, bw, bh)
		c.Text(bx+a.d(12), by+a.d(10), fitT(c, b[0], fb, bw-a.d(20)), a.T.Ink, fb)
		c.Text(bx+a.d(12), by+bh-a.d(26), fitT(c, b[1], fl, bw-a.d(20)), a.T.Mute, fl)
	}
	rows := (n + cols - 1) / cols
	return y + rows*(bh+gap)
}

func (a *App) explainBox(c Canvas, x, y, w int) int {
	mp := a.ch.MP
	cur := mp[a.step]
	f := a.font(15, 400)
	fb := a.font(15, 700)
	var head string
	var mode string
	var lines []string
	if a.step+1 < len(mp) {
		nx := mp[a.step+1]
		m := stepMode(cur, nx)
		if m != nil {
			mode = m.M
			head = nm(cur) + " → " + nm(nx)
			if t := untag(tr("{0} by {1}", head, "\x00")); strings.HasSuffix(t, "\x00") {
				head = strings.TrimSuffix(t, "\x00")
			}
			extra := ""
			if m.F < 0.995 {
				extra = " " + tr("({0} of atoms)", pct(m.F))
			}
			lines = append(lines, MX[m.M]+fmt.Sprintf(" Z %d → %d, N %d → %d.", cur.Z, nx.Z, cur.N, nx.N)+extra)
			lines = append(lines, tr("Half-life {0}, so this step {1}.", hlS(cur, false), rel(cur.HL)))
			if rs := relShort(cur); rs != "" {
				lines = append(lines, tr("Releases: {0}", rs)+".")
			}
		}
	} else if cur.HL == INF {
		head = untag(tr("{0} is stable, so the chain stops here.", nm(cur)))
	} else {
		head = untag(tr("{0} ends the main path by spontaneous fission, splitting into lighter nuclei.", nm(cur)))
	}
	inner := w - a.d(32)
	h := a.d(22) + a.d(26)
	for _, l := range lines {
		h += a.paraH(c, l, f, inner) + a.d(2)
	}
	a.box(c, x, y, w, h)
	c.Fill(x, y, a.d(4), h, a.T.Acc)
	yy := y + a.d(12)
	c.Text(x+a.d(18), yy, head, a.T.Ink, fb)
	if mode != "" {
		a.pill(c, x+a.d(18)+c.TW(head, fb)+a.d(4), yy-a.d(1), GL[mode]+" "+ML[mode], a.MC[mode])
	}
	yy += a.d(28)
	for _, l := range lines {
		yy = a.para(c, x+a.d(18), yy, inner, l, f, a.T.Ink) + a.d(2)
	}
	return y + h
}

func (a *App) drawDiagram(c Canvas, x0, y, cw int) int {
	ch := a.ch
	nodes := ch.MP
	var edges []Edge
	if a.view == "all" {
		nodes = ch.Nodes
		edges = ch.Edges
	} else {
		for i := 0; i+1 < len(ch.MP); i++ {
			m := stepMode(ch.MP[i], ch.MP[i+1])
			mm, ff := "B-", 1.0
			if m != nil {
				mm, ff = m.M, m.F
			}
			edges = append(edges, Edge{ch.MP[i], ch.MP[i+1], mm, ff})
		}
	}
	n0, n1, z0, z1 := 999, -1, 999, -1
	for _, n := range nodes {
		n0, n1 = mini(n0, n.N), maxi(n1, n.N)
		z0, z1 = mini(z0, n.Z), maxi(z1, n.Z)
	}
	nN, nZ := n1-n0+1, z1-z0+1
	L := a.d(40)
	cs := float64(cw-L-a.d(10)) / float64(nN)
	cs = math.Min(cs, 80*a.sc)
	if cs < 30*a.sc {
		cs = 30 * a.sc
	}
	H := int(float64(nZ)*cs) + a.d(30)
	a.box(c, x0, y, cw, H+a.d(10))
	c.Clip(x0, y, cw, H+a.d(10))
	T := y + a.d(6)
	X := func(n *Nuc) float64 { return float64(x0+L) + float64(n.N-n0)*cs }
	Y := func(n *Nuc) float64 { return float64(T) + float64(z1-n.Z)*cs }
	for i := 0; i <= nN; i++ {
		xx := x0 + L + int(float64(i)*cs)
		c.Line(xx, T, xx, T+int(float64(nZ)*cs), a.T.Line, 1, false)
	}
	for j := 0; j <= nZ; j++ {
		yy := T + int(float64(j)*cs)
		c.Line(x0+L, yy, x0+L+int(float64(nN)*cs), yy, a.T.Line, 1, false)
	}
	fm := a.font(12, 400)
	for Z := z0; Z <= z1; Z++ {
		t := SYM[Z]
		if Z == 0 {
			t = "n"
		}
		c.Text(x0+L-a.d(6)-c.TW(t, fm), T+int((float64(z1-Z)+0.5)*cs)-fm.Px/2, t, a.T.Mute, fm)
	}
	stp := 1
	if cs < 55*a.sc {
		stp = 2
	}
	for N := n0; N <= n1; N += stp {
		t := strconv.Itoa(N)
		c.Text(x0+L+int((float64(N-n0)+0.5)*cs)-c.TW(t, fm)/2, T+int(float64(nZ)*cs)+a.d(6), t, a.T.Mute, fm)
	}
	ins := cs * 0.15
	hs := cs/2 - ins
	cur := ch.MP[a.step]
	if a.step < len(ch.MP) {
		c.RoundFrame(int(X(cur)+ins-4), int(Y(cur)+ins-4), int(cs-2*ins+8), int(cs-2*ins+8), a.d(9), a.T.Acc, a.d(3))
	}
	f1 := Font{int(math.Min(cs*0.19, 14*a.sc)), 600}
	f2 := Font{int(math.Min(cs*0.14, 11*a.sc)), 400}
	for _, n := range nodes {
		k := a.colc(n)
		_, on := ch.MS[kn(n)]
		if !on {
			k = mix(a.T.Card, k, 0.55)
		}
		c.Round(int(X(n)+ins), int(Y(n)+ins), int(cs-2*ins), int(cs-2*ins), a.d(6), k)
		tc := n.ct
		if !on {
			tc = a.T.Ink
		}
		l := nm(n)
		c.Text(int(X(n)+cs/2)-c.TW(l, f1)/2, int(Y(n)+cs*0.45)-f1.Px/2, l, tc, f1)
		h := hl1(n)
		c.Text(int(X(n)+cs/2)-c.TW(h, f2)/2, int(Y(n)+cs*0.68)-f2.Px/2, h, tc, f2)
		nn := n
		if i, on := ch.MS[kn(n)]; on {
			ii := i
			a.addHit(int(X(n)), int(Y(n)), int(cs), int(cs), func() { a.Playing = false; a.setStep(ii) })
		} else {
			a.addHit(int(X(n)), int(Y(n)), int(cs), int(cs), func() { a.chooseEl(nn.Z, nn) })
		}
	}
	nextN := (*Nuc)(nil)
	if a.step+1 < len(ch.MP) {
		nextN = ch.MP[a.step+1]
	}
	for _, e := range edges {
		ia, oa := ch.MS[kn(e.A)]
		ib, ob := ch.MS[kn(e.B)]
		main := oa && ob && ib == ia+1
		hot := e.A == cur && e.B == nextN
		ax, ay := X(e.A)+cs/2, Y(e.A)+cs/2
		bx, by := X(e.B)+cs/2, Y(e.B)+cs/2
		dx, dy := bx-ax, by-ay
		l := math.Hypot(dx, dy)
		ux, uy := dx/l, dy/l
		o := hs/math.Max(math.Abs(ux), math.Abs(uy)) + 1
		cc := arrowC(a.MC[e.M])
		wd := a.d(1.6)
		if main {
			wd = a.d(3)
		}
		if hot {
			wd = a.d(5)
		}
		a.arrow(c, ax+ux*o, ay+uy*o, bx-ux*o, by-uy*o, cc, maxi(1, wd), !main, 10*a.sc)
		if e.F < 0.995 {
			mx, my := int((ax+bx)/2), int((ay+by)/2)
			t := pct(e.F)
			fl := a.font(11, 500)
			tw := c.TW(t, fl) + a.d(8)
			c.Round(mx-tw/2, my-a.d(8), tw, a.d(16), a.d(4), a.T.Bg)
			c.RoundFrame(mx-tw/2, my-a.d(8), tw, a.d(16), a.d(4), cc, 1)
			c.Text(mx-tw/2+a.d(4), my-fl.Px/2-1, t, a.T.Ink, fl)
		}
	}
	// badges
	fb := a.font(10, 700)
	for i, n := range ch.MP {
		found := false
		for _, m := range nodes {
			if m == n {
				found = true
			}
		}
		if !found {
			continue
		}
		bx, by := int(X(n)+ins), int(Y(n)+ins)
		c.Circle(bx, by, a.d(8), a.T.Bg, a.T.Ink)
		t := strconv.Itoa(i + 1)
		c.Text(bx-c.TW(t, fb)/2, by-fb.Px/2-1, t, a.T.Ink, fb)
	}
	c.NoClip()
	return y + H + a.d(10)
}

func (a *App) stepRow(c Canvas, x, y, w, i int, n *Nuc) int {
	mp := a.ch.MP
	f := a.font(15, 400)
	fm := a.font(14, 400)
	inner := w - a.d(70)
	var nx *Nuc
	var m *Mode
	if i+1 < len(mp) {
		nx = mp[i+1]
		m = stepMode(n, nx)
	}
	var side []string
	for _, x := range n.Modes {
		if x.F < 1e-5 || (m != nil && x.M == m.M) {
			continue
		}
		if x.M == "SF" {
			side = append(side, tr("{0} split by fission", pct(x.F)))
		} else if d := dau(n, x.M); d != nil {
			side = append(side, tr("{0} take a side branch: {1}", pct(x.F), GL[x.M]+" "+ML[x.M]+" → "+branchText(d, a.ch.MS)))
		}
	}
	// measure
	h := a.d(14) + a.d(26)
	if !math.IsInf(n.HL, 1) {
		h += a.d(24) + a.paraH(c, tr("This step {0}.", rel(n.HL)), f, inner) + a.paraH(c, tr("Releases: {0}", relShort(n)), fm, inner)
	} else {
		h += a.d(24)
	}
	if m != nil {
		h += a.d(30)
	}
	for _, s := range side {
		h += a.paraH(c, "• "+s, fm, inner)
	}
	h += a.d(10)
	on := i == a.step
	a.box(c, x, y, w, h)
	if on {
		c.Frame(x, y, w, h, a.T.Ink, a.d(2))
	}
	ii := i
	a.addHit(x, y, w, h, func() { a.Playing = false; a.setStep(ii) })
	c.Circle(x+a.d(28), y+a.d(26), a.d(13), a.T.Card, a.T.Ink)
	t := strconv.Itoa(i + 1)
	fb := a.font(13, 700)
	c.Text(x+a.d(28)-c.TW(t, fb)/2, y+a.d(26)-fb.Px/2-1, t, a.T.Ink, fb)
	xx := x + a.d(58)
	yy := y + a.d(14)
	c.Round(xx, yy+a.d(4), a.d(13), a.d(13), a.d(3), a.colc(n))
	fh := a.font(17, 700)
	c.Text(xx+a.d(20), yy, nm(n), a.T.Ink, fh)
	c.Text(xx+a.d(28)+c.TW(nm(n), fh), yy+a.d(3), NAME[n.Z], a.T.Mute, fm)
	yy += a.d(28)
	if !math.IsInf(n.HL, 1) {
		bw := mini(a.d(320), inner-a.d(130))
		v := (math.Log10(n.HL) + 9) / 27
		v = math.Max(0.03, math.Min(1, v))
		c.Round(xx, yy+a.d(5), bw, a.d(8), a.d(4), a.T.Line)
		c.Round(xx, yy+a.d(5), int(float64(bw)*v), a.d(8), a.d(4), a.T.Acc)
		ht := hlS(n, false)
		if n.Model {
			ht += " " + tr("(model)")
		}
		c.Text(xx+bw+a.d(10), yy, ht, a.T.Ink, fm)
		yy += a.d(24)
		yy = a.para(c, xx, yy, inner, tr("This step {0}.", rel(n.HL)), f, a.T.Ink)
		rs := relShort(n)
		if rs == "" {
			rs = "—"
		}
		yy = a.para(c, xx, yy, inner, tr("Releases: {0}", rs), fm, a.T.Mute)
	} else {
		c.Text(xx, yy, untag(tr("<b>Stable.</b> The chain ends here.")), a.T.Ink, a.font(15, 600))
		yy += a.d(24)
	}
	if m != nil {
		yy += a.d(4)
		pw := a.pill(c, xx, yy, GL[m.M]+" "+ML[m.M]+func() string {
			if m.F < 0.995 {
				return " " + pct(m.F)
			}
			return ""
		}(), a.MC[m.M])
		c.Text(xx+pw+a.d(8), yy+a.d(2), tr("becomes {0}", nm(nx)), a.T.Ink, f)
		yy += a.d(26)
	}
	for _, s := range side {
		yy = a.para(c, xx, yy, inner, "• "+s, fm, a.T.Mute)
	}
	return y + h
}

/* ---------- stats tab ---------- */

func (a *App) paintStats(c Canvas, x0, y, cw int) int {
	c.Text(x0, y, tr("The nuclide landscape in numbers"), a.Head, a.font(30, 700))
	y += a.d(52)
	var st, rad, md, nat, ev []*Nuc
	for _, n := range ALL {
		if !n.Model {
			ev = append(ev, n)
		}
		if n.HL == INF {
			st = append(st, n)
		} else if !n.Model {
			rad = append(rad, n)
		}
		if n.Model {
			md = append(md, n)
		}
		if n.HasAb {
			nat = append(nat, n)
		}
	}
	gam := 0
	for _, r := range RAD {
		if len(r.G) > 0 {
			gam++
		}
	}
	y = a.statBoxes(c, x0, y, cw, [][2]string{{strconv.Itoa(len(ALL)), tr("Nuclides plotted")}, {strconv.Itoa(len(st)), tr("Stable")}, {strconv.Itoa(len(rad)), tr("Radionuclides with evaluated data")}, {strconv.Itoa(len(md)), tr("Model estimates")}, {strconv.Itoa(len(nat)), tr("Found in nature (primordial)")}, {strconv.Itoa(gam), tr("With gamma-ray lines listed")}}, 30)
	y = a.para(c, x0, y+a.d(4), cw, tr("About 3,340 nuclides have been observed so far, and 251 are usually counted as stable. The extra squares at the edges of this chart are estimates, and isomers are not included."), a.font(14, 400), a.T.Mute) + a.d(14)

	pm := func(n *Nuc) string {
		if n.HL == INF {
			return "S"
		}
		return n.Modes[0].M
	}
	ca, ce := map[string]int{}, map[string]int{}
	for _, n := range ALL {
		ca[pm(n)]++
	}
	for _, n := range ev {
		ce[pm(n)]++
	}
	order := []string{"S", "B-", "EC", "A", "SF", "P", "N", "2B-", "2EC", "B-N"}
	lbl := map[string]string{"S": tr("Stable"), "B-": tr("β⁻ decay"), "EC": "EC / β⁺", "A": tr("α decay"), "SF": tr("Spontaneous fission"), "P": tr("Proton emission"), "N": tr("Neutron emission"), "2B-": tr("Double β⁻"), "2EC": tr("Double EC"), "B-N": tr("β⁻ + neutron")}
	y = a.section(c, x0, y, cw, tr("How the nuclides decay"), 22)
	y = a.para(c, x0, y, cw, tr("Main decay mode of every plotted nuclide. The gray figure counts only those with evaluated data."), a.font(13, 400), a.T.Mute) + a.d(4)
	mx := 0
	for _, m := range order {
		mx = maxi(mx, ca[m])
	}
	for _, m := range order {
		if ca[m] == 0 {
			continue
		}
		col := a.MC[m]
		if m == "S" {
			col = a.T.St
		}
		y = a.barRow(c, x0, y, cw, lbl[m], float64(ca[m])/float64(mx), col, strconv.Itoa(ca[m]), tr("{0} evaluated", ce[m]))
	}
	y += a.d(14)
	y = a.section(c, x0, y, cw, tr("Half-lives of evaluated radionuclides"), 22) + a.d(4)
	hb := make([]int, len(HB))
	for _, n := range rad {
		hb[hbin(n.HL)]++
	}
	hm := 0
	for _, v := range hb {
		hm = maxi(hm, v)
	}
	for i, b := range HB {
		y = a.barRow(c, x0, y, cw, b.L, float64(hb[i])/float64(hm), a.HC[i], strconv.Itoa(hb[i]), "")
	}
	y += a.d(14)
	y = a.section(c, x0, y, cw, tr("Isotopes per element"), 22)
	y = a.para(c, x0, y, cw, tr("Light bars are all plotted isotopes; dark bars the stable ones. Element 1 is on the left, 118 on the right."), a.font(13, 400), a.T.Mute) + a.d(6)
	type pe struct{ z, all, st int }
	var per []pe
	pmx := 0
	for z := 1; z <= 118; z++ {
		p := pe{z: z}
		for _, n := range G[z] {
			if n != nil {
				p.all++
				if n.HL == INF {
					p.st++
				}
			}
		}
		per = append(per, p)
		pmx = maxi(pmx, p.all)
	}
	ch := a.d(170)
	bw := float64(cw) / 118
	light := mix(a.T.Bg, a.T.Acc, 0.35)
	for i, p := range per {
		bx := x0 + int(float64(i)*bw)
		ww := maxi(1, int(bw)-1)
		ha := ch * p.all / pmx
		hs := ch * p.st / pmx
		c.Fill(bx, y+ch-ha, ww, ha, light)
		if hs > 0 {
			c.Fill(bx, y+ch-hs, ww, hs, a.T.Acc)
		}
		pp := p
		a.addHit(bx, y, maxi(1, int(bw)), ch, func() { a.setTab(TabChains); a.chooseEl(pp.z, nil) })
	}
	c.Line(x0, y+ch, x0+cw, y+ch, a.T.Line, 1, false)
	fl := a.font(12, 400)
	for _, l := range []struct {
		z int
		s string
	}{{1, "H"}, {20, "Ca"}, {50, "Sn"}, {82, "Pb"}, {118, "Og"}} {
		xx := x0 + int((float64(l.z)-0.5)*bw) - c.TW(l.s, fl)/2
		c.Text(clampi(xx, x0, x0+cw-c.TW(l.s, fl)), y+ch+a.d(4), l.s, a.T.Mute, fl)
	}
	y += ch + a.d(26)
	y = a.para(c, x0, y, cw, tr("Click a bar to open that element's decay chains."), a.font(13, 400), a.T.Mute) + a.d(14)

	// records
	y = a.section(c, x0, y, cw, tr("Records"), 22) + a.d(4)
	var longR, shortR, heavy *Nuc
	for _, n := range rad {
		if longR == nil || n.HL > longR.HL {
			longR = n
		}
		if shortR == nil || n.HL < shortR.HL {
			shortR = n
		}
	}
	for _, n := range st {
		if heavy == nil || n.A > heavy.A {
			heavy = n
		}
	}
	mostSt, mostAll := per[0], per[0]
	var noSt []string
	for _, p := range per {
		if p.st > mostSt.st {
			mostSt = p
		}
		if p.all > mostAll.all {
			mostAll = p
		}
		if p.st == 0 && p.z < 83 {
			noSt = append(noSt, NAME[p.z])
		}
	}
	type bx struct {
		z, a int
		ba   float64
	}
	var bxs []bx
	for k, v := range BEX {
		var z, aa int
		fmt.Sscanf(k, "%d-%d", &z, &aa)
		bxs = append(bxs, bx{z, aa, v / float64(aa)})
	}
	sort.Slice(bxs, func(i, j int) bool { return bxs[i].ba > bxs[j].ba })
	var dm []*Nuc
	for _, n := range ALL {
		if contains(MAGIC, n.Z) && contains(MAGIC, n.N) {
			dm = append(dm, n)
		}
	}
	recs := []struct {
		t    string
		v    string
		link []*Nuc
	}{
		{tr("Longest-lived radionuclide"), nm(longR) + ": " + hlS(longR, false) + " " + tr("(double beta decay)"), []*Nuc{longR}},
		{tr("Shortest-lived evaluated nuclide"), nm(shortR) + ": " + hlS(shortR, false), []*Nuc{shortR}},
		{tr("Most tightly bound nucleus"), fmt.Sprintf("%s-%d: ", SYM[bxs[0].z], bxs[0].a) + tr("{0} MeV per nucleon, just ahead of {1}", fmt.Sprintf("%.3f", bxs[0].ba), andList([]string{fmt.Sprintf("%s-%d", SYM[bxs[1].z], bxs[1].a), fmt.Sprintf("%s-%d", SYM[bxs[2].z], bxs[2].a)})), []*Nuc{G[bxs[0].z][bxs[0].a-bxs[0].z]}},
		{tr("Most stable isotopes"), tr("{0} with {1}", NAME[mostSt.z], mostSt.st), nil},
		{tr("Most isotopes plotted"), tr("{0} with {1}", NAME[mostAll.z], mostAll.all), nil},
		{tr("Heaviest stable nuclide"), nm(heavy), []*Nuc{heavy}},
		{tr("Elements below lead with no stable isotope"), andList(noSt), nil},
		{tr("Doubly magic nuclei plotted"), "", dm},
	}
	for _, r := range recs {
		hh := a.d(62)
		a.box(c, x0, y, cw, hh)
		c.Text(x0+a.d(14), y+a.d(10), r.t, a.T.Mute, a.font(13, 400))
		f := a.font(16, 500)
		fl := a.font(16, 600)
		if r.v != "" {
			c.Text(x0+a.d(14), y+a.d(32), fitT(c, r.v, f, cw-a.d(28)), a.T.Ink, f)
			if len(r.link) == 1 {
				n := r.link[0]
				a.addHit(x0, y, cw, hh, func() { a.setTab(TabChart); a.pick(n, true) })
			}
		} else {
			xx := x0 + a.d(14)
			for _, n := range r.link {
				l := nm(n)
				c.Text(xx, y+a.d(32), l, a.T.Acc, fl)
				lw := c.TW(l, fl)
				nn := n
				a.addHit(xx, y+a.d(28), lw, a.d(24), func() { a.setTab(TabChart); a.pick(nn, true) })
				xx += lw + a.d(14)
			}
		}
		y += hh + a.d(8)
	}
	return y
}

func contains(s []int, v int) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func (a *App) barRow(c Canvas, x, y, w int, label string, frac float64, col uint32, val, extra string) int {
	f := a.font(14, 400)
	fb := a.font(14, 600)
	lw := mini(a.d(160), w*28/100)
	ew := mini(a.d(110), w*22/100)
	if extra == "" {
		ew = 0
	}
	vw := a.d(72)
	bw := w - lw - ew - vw - a.d(20)
	c.Text(x, y, label, a.T.Ink, f)
	c.Round(x+lw, y+a.d(3), bw, a.d(14), a.d(4), a.T.Card)
	c.Round(x+lw, y+a.d(3), maxi(a.d(3), int(float64(bw)*frac)), a.d(14), a.d(4), col)
	c.Text(x+lw+bw+a.d(10)+vw-c.TW(val, fb), y, val, a.T.Ink, fb)
	if extra != "" {
		c.Text(x+lw+bw+vw+a.d(20), y, extra, a.T.Mute, a.font(13, 400))
	}
	return y + a.d(26)
}
