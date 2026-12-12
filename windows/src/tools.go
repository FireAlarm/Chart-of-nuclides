package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

const NAv = 6.02214076e23

// Field is a text box the platform layer places on top of the page.
type Field struct {
	Text       string
	X, Y, W, H int
	Show       bool
	Dirty      bool // app changed Text; platform must copy it into the control
}

const (
	FNuc = iota
	FAmt
	FTime
	FGam
	FFel
	FH0
	FH1
	FConv
	FDist
	NFields
)

var AUN = []string{"g", "mg", "µg", "atoms", "Bq", "kBq", "MBq", "GBq", "Ci", "mCi", "µCi"}
var TUN = []string{"s", "min", "h", "d", "y"}
var TUNS = []float64{1, 60, 3600, 86400, 31556926}
var TOLS = []float64{1, 2, 5, 10, 25}

var FLTS = [][2]string{{"all", "Everything"}, {"meas", "Measured data only"}, {"stable", "Stable only"}, {"nat", "Found in nature"}, {"long", "Half-life over 1 year"}, {"alpha", "Alpha emitters"}, {"beta", "Beta emitters"}, {"gamma", "Gamma lines known"}}

func passes(n *Nuc, f string) bool {
	switch f {
	case "meas":
		return !n.Model
	case "stable":
		return n.HL == INF
	case "nat":
		return n.HasAb
	case "long":
		return n.HL > YR
	case "alpha":
		return hasMode(n, "A")
	case "beta":
		return hasMode(n, "B-")
	case "gamma":
		r := rad(n)
		return r != nil && len(r.G) > 0
	}
	return true
}

func lam(n *Nuc) float64 {
	if math.IsInf(n.HL, 1) {
		return 0
	}
	return math.Ln2 / n.HL
}

func sci(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "—"
	}
	if v == 0 {
		return "0"
	}
	a := math.Abs(v)
	if a >= 1e-3 && a < 1e5 {
		return prec(v, 3)
	}
	e := int(math.Floor(math.Log10(a)))
	return strconv.FormatFloat(v/math.Pow(10, float64(e)), 'f', 2, 64) + "×10" + sup(strconv.Itoa(e))
}

func actStr(bq float64) string {
	ci := bq / 3.7e10
	var c string
	switch {
	case ci >= 1:
		c = sci(ci) + " Ci"
	case ci >= 1e-3:
		c = sci(ci*1e3) + " mCi"
	case ci >= 1e-6:
		c = sci(ci*1e6) + " µCi"
	default:
		c = sci(ci*1e9) + " nCi"
	}
	return sci(bq) + " Bq · " + c
}

func massStr(g float64) string {
	switch {
	case g >= 0.9995:
		return sci(g) + " g"
	case g >= 1e-3:
		return sci(g*1e3) + " mg"
	case g >= 1e-6:
		return sci(g*1e6) + " µg"
	case g >= 1e-9:
		return sci(g*1e9) + " ng"
	}
	return sci(g) + " g"
}

func phiFns(x float64) (float64, float64) {
	if x < 1e-4 {
		return 1 - x/2 + x*x/6, 0.5 - x/6 + x*x/24
	}
	e := math.Exp(-x)
	return (1 - e) / x, (x - 1 + e) / (x * x)
}

type CalcRes struct {
	MP  []*Nuc
	L   []float64
	T   []float64
	Out [][]float64
}

// chainCalc follows the main decay path with an exponential integrator that is
// exact for the parent and stable for any mix of fast and slow members.
func chainCalc(root *Nuc, N0, tEnd float64) CalcRes {
	mp := mainPath(root)
	L := make([]float64, len(mp))
	Bf := make([]float64, len(mp))
	for i, n := range mp {
		L[i] = lam(n)
		Bf[i] = 1
		if i > 0 {
			if m := stepMode(mp[i-1], n); m != nil {
				Bf[i] = m.F
			}
		}
	}
	K := 260
	t0 := math.Max(tEnd*1e-10, 1e-9)
	T := []float64{0}
	for k := 0; k <= K; k++ {
		T = append(T, t0*math.Pow(tEnd/t0, float64(k)/float64(K)))
	}
	N := make([]float64, len(mp))
	N[0] = N0
	out := [][]float64{append([]float64{}, N...)}
	for k := 1; k < len(T); k++ {
		h := T[k] - T[k-1]
		nx := make([]float64, len(mp))
		for i := range mp {
			x := L[i] * h
			p1, p2 := phiFns(x)
			E := math.Exp(-x)
			if i == 0 {
				nx[0] = N[0] * E
			} else {
				s0 := Bf[i] * L[i-1] * N[i-1]
				s1 := Bf[i] * L[i-1] * nx[i-1]
				nx[i] = N[i]*E + h*(s0*p1+(s1-s0)*p2)
			}
		}
		N = nx
		out = append(out, append([]float64{}, N...))
	}
	return CalcRes{mp, L, T, out}
}

func toAtoms(n *Nuc, v float64, u string) float64 {
	switch u {
	case "g":
		return v / float64(n.A) * NAv
	case "mg":
		return v * 1e-3 / float64(n.A) * NAv
	case "µg":
		return v * 1e-6 / float64(n.A) * NAv
	case "atoms":
		return v
	}
	bq := map[string]float64{"Bq": 1, "kBq": 1e3, "MBq": 1e6, "GBq": 1e9, "Ci": 3.7e10, "mCi": 3.7e7, "µCi": 3.7e4}[u]
	l := lam(n)
	if l == 0 {
		return math.NaN()
	}
	return v * bq / l
}

type gline struct {
	E, I float64
	N    *Nuc
}

var GLINES []gline

func initGlines() {
	for k, r := range RAD {
		var z, a int
		fmt.Sscanf(k, "%d-%d", &z, &a)
		for _, g := range r.G {
			if g[0] != 511 {
				GLINES = append(GLINES, gline{g[0], g[1], G[z][a-z]})
			}
		}
	}
	sort.Slice(GLINES, func(i, j int) bool { return GLINES[i].E < GLINES[j].E })
}

var CC = []uint32{0x1f77b4, 0xd62728, 0x2ca02c, 0xff7f0e, 0x9467bd, 0x8c564b, 0xe377c2, 0x17becf}

func atof(s string) float64 {
	s = strings.ReplaceAll(strings.TrimSpace(s), ",", ".")
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return math.NaN()
	}
	return v
}

// field records a text box position (drawn by the platform) and draws its label.
func (a *App) field(c Canvas, i, x, y, w int, label string) int {
	f := a.font(13, 500)
	c.Text(x, y, label, a.T.Mute, f)
	fy := y + a.d(20)
	h := a.d(30)
	c.Fill(x, fy, w, h, a.T.Bg)
	c.Frame(x, fy, w, h, mix(a.T.Bg, a.T.Ink, 0.4), 1)
	fl := a.Fields[i]
	fl.X, fl.Y, fl.W, fl.H = x+1, fy+1, w-2, h-2
	fl.Show = fy >= a.tb() && fy+h <= a.H && !a.drawer
	return fy + h
}

func (a *App) unitBtn(c Canvas, x, y int, label string, items []MenuItem) int {
	xx, yy := x, y
	return a.button(c, x, y, label+" ▼", false, false, func() { a.popup, a.popX, a.popY = items, xx, yy+a.d(34) })
}

func (a *App) paintTools(c Canvas, x0, y, cw int) int {
	c.Text(x0, y, tr("Tools"), a.Head, a.font(30, 700))
	y += a.d(54)
	// ---- decay calculator
	top := y
	c.Fill(x0, y, cw, a.d(3), a.T.Ink)
	ix, iw := x0+a.d(16), cw-a.d(32)
	y += a.d(16)
	c.Text(ix, y, tr("Decay calculator"), a.Head, a.font(22, 700))
	y += a.d(34)
	y = a.para(c, ix, y, iw, tr("Start with an amount of any radionuclide and see what is left after a given time, including every daughter on its main decay path."), a.font(14, 400), a.T.Mute) + a.d(6)
	fx := ix
	a.field(c, FNuc, fx, y, a.d(170), tr("Nuclide"))
	fx += a.d(184)
	a.field(c, FAmt, fx, y, a.d(110), tr("Amount"))
	var au []MenuItem
	for i, u := range AUN {
		au = append(au, MenuItem{Label: u, ID: 3000 + i, Checked: a.cU == u})
	}
	fx += a.d(116) + a.unitBtn(c, fx+a.d(116), y+a.d(20)-1, a.cU, au) + a.d(18)
	a.field(c, FTime, fx, y, a.d(100), tr("Time elapsed"))
	var tu []MenuItem
	for i, u := range TUN {
		tu = append(tu, MenuItem{Label: u, ID: 3100 + i, Checked: a.tU == u})
	}
	fx += a.d(106) + a.unitBtn(c, fx+a.d(106), y+a.d(20)-1, a.tU, tu) + a.d(18)
	if a.sel != nil && fx+a.d(180) < ix+iw {
		s := a.sel
		a.button(c, fx, y+a.d(20)-1, tr("Use selected nuclide"), false, false, func() { a.Fields[FNuc].Text, a.Fields[FNuc].Dirty = nm(s), true })
	}
	y += a.d(64)
	a.field(c, FDist, ix, y, a.d(120), tr("Distance for dose rate (m)"))
	y += a.d(64)
	y = a.paintCalc(c, ix, y, iw) + a.d(10)
	c.Frame(x0, top, cw, y-top, a.T.Line, 1)
	y += a.d(24)
	// ---- gamma finder
	top = y
	c.Fill(x0, y, cw, a.d(3), a.T.Ink)
	y += a.d(16)
	c.Text(ix, y, tr("Gamma line finder"), a.Head, a.font(22, 700))
	y += a.d(34)
	y = a.para(c, ix, y, iw, tr("Enter a gamma-ray energy from a detector spectrum to see which nuclides give off a line there."), a.font(14, 400), a.T.Mute) + a.d(6)
	a.field(c, FGam, ix, y, a.d(140), tr("Energy (keV)"))
	var tl []MenuItem
	for i, t := range TOLS {
		tl = append(tl, MenuItem{Label: "± " + prec(t, 3) + " keV", ID: 3200 + i, Checked: a.gTol == t})
	}
	bx := ix + a.d(150)
	bx += a.unitBtn(c, bx, y+a.d(20)-1, "± "+prec(a.gTol, 3)+" keV", tl) + a.d(16)
	for _, q := range [][2]string{{"662", "Cs-137"}, {"1332", "Co-60"}, {"1461", "K-40"}, {"609", tr("radon daughters")}, {"2614", tr("thorium series")}, {"364", "I-131"}} {
		qq := q[0]
		lb := q[0] + " (" + q[1] + ")"
		if bx+c.TW(lb, a.font(14, 600))+a.d(26) > ix+iw {
			break
		}
		bx += a.button(c, bx, y+a.d(20)-1, lb, false, false, func() { a.Fields[FGam].Text, a.Fields[FGam].Dirty = qq, true }) + a.d(6)
	}
	y += a.d(64)
	y = a.paintGamma(c, ix, y, iw) + a.d(10)
	c.Frame(x0, top, cw, y-top, a.T.Line, 1)
	y += a.d(24)
	y = a.paintFinder(c, x0, y, cw) + a.d(24)
	return a.paintConv(c, x0, y, cw)
}

func (a *App) paintCalc(c Canvas, x, y, w int) int {
	f := a.font(15, 400)
	n := parseQuery(a.Fields[FNuc].Text)
	if n == nil {
		return a.para(c, x, y, w, tr("Type a nuclide such as Co-60, Cs-137 or U-238."), f, a.T.Mute)
	}
	v := atof(a.Fields[FAmt].Text)
	tu := 1.0
	for i, u := range TUN {
		if u == a.tU {
			tu = TUNS[i]
		}
	}
	t := atof(a.Fields[FTime].Text) * tu
	if !(v > 0) || !(t > 0) {
		return a.para(c, x, y, w, tr("Enter an amount and a time above zero."), f, a.T.Mute)
	}
	N0 := toAtoms(n, v, a.cU)
	if math.IsNaN(N0) {
		return a.para(c, x, y, w, tr("A stable nuclide has no activity, so give the amount as a mass or a number of atoms."), f, a.T.Mute)
	}
	R := chainCalc(n, N0, t)
	last := R.Out[len(R.Out)-1]
	tot := 0.0
	type row struct {
		m    *Nuc
		N, A float64
	}
	var rows []row
	for i, m := range R.MP {
		if last[i] > N0*1e-15 {
			rows = append(rows, row{m, last[i], last[i] * R.L[i]})
			tot += last[i] * R.L[i]
		}
	}
	hn := ""
	if !math.IsInf(n.HL, 1) {
		hn = " " + tr("({0} half-lives)", sci(t/n.HL))
	}
	y = a.para(c, x, y, w, untag(tr("After {0}{1}, {2} of the {3} is left.", fmtHL(t, false), hn, sci(last[0]/N0*100)+"%", nm(n))+" "+tr("Total activity of the chain: {0}.", actStr(tot))), a.font(16, 600), a.T.Ink) + a.d(8)
	// table
	c1, c2 := x, x+w*30/100
	c3 := x + w*62/100
	fh := a.font(13, 600)
	c.Text(c1, y, tr("Nuclide"), a.T.Mute, fh)
	c.Text(c2, y, tr("Amount"), a.T.Mute, fh)
	c.Text(c3, y, tr("Activity"), a.T.Mute, fh)
	y += a.d(22)
	c.Fill(x, y, w, a.d(2), a.T.Ink)
	y += a.d(8)
	fm := a.font(13, 400)
	fb := a.font(15, 700)
	for _, r := range rows {
		c.Text(c1, y, nm(r.m), a.T.Ink, fb)
		c.Text(c1, y+a.d(20), hlS(r.m, true), a.T.Mute, fm)
		c.Text(c2, y, massStr(r.N*float64(r.m.A)/NAv), a.T.Ink, f)
		c.Text(c2, y+a.d(20), tr("{0} atoms", sci(r.N)), a.T.Mute, fm)
		if r.A > 0 {
			p := strings.SplitN(actStr(r.A), " · ", 2)
			c.Text(c3, y, p[0], a.T.Ink, f)
			c.Text(c3, y+a.d(20), p[1], a.T.Mute, fm)
		} else {
			c.Text(c3, y, "—", a.T.Ink, f)
		}
		y += a.d(44)
		c.Line(x, y-a.d(4), x+w, y-a.d(4), a.T.Line, 1, false)
	}
	y += a.d(10)
	y = a.doseLine(c, x, y, w, func() (out [][2]interface{}) {
		for _, r := range rows {
			out = append(out, [2]interface{}{r.m, r.A})
		}
		return
	}()) + a.d(10)
	y = a.section(c, x, y, w, tr("Activity over time"), 18)
	y = a.calcChart(c, x, y, w, R) + a.d(10)
	if !math.IsInf(n.HL, 1) {
		y = a.para(c, x, y, w, tr("Rules of thumb for {0}: 50% left after {1}, 10% after {2}, 1% after {3}, 0.1% after {4}.", nm(n), hlS(n, false), fmtHL(n.HL*3.32, false), fmtHL(n.HL*6.64, false), fmtHL(n.HL*9.97, false))+" "+tr("Specific activity {0} per gram.", actStr(lam(n)*NAv/float64(n.A))), a.font(14, 400), a.T.Mute) + a.d(4)
	}
	note := tr("Follows the main decay path only (side branches are ignored) and uses the mass number as the atomic mass.")
	for _, m := range R.MP {
		if m.Model {
			note += " " + tr("Some members are model estimates.")
			break
		}
	}
	return a.para(c, x, y, w, note, a.font(13, 400), a.T.Mute)
}

func (a *App) calcChart(c Canvas, x, y, w int, R CalcRes) int {
	H := mini(a.d(300), w*55/100)
	pl, pb := a.d(56), a.d(30)
	A := make([][]float64, len(R.Out))
	ymax := 0.0
	for k, N := range R.Out {
		A[k] = make([]float64, len(N))
		for i := range N {
			A[k][i] = N[i] * R.L[i]
			if A[k][i] > ymax && !math.IsInf(A[k][i], 0) {
				ymax = A[k][i]
			}
		}
	}
	if !(ymax > 0) {
		return y
	}
	var idx []int
	peak := func(i int) float64 {
		m := 0.0
		for k := range A {
			m = math.Max(m, A[k][i])
		}
		return m
	}
	for i := range R.MP {
		if R.L[i] > 0 {
			idx = append(idx, i)
		}
	}
	sort.Slice(idx, func(p, q int) bool { return peak(idx[p]) > peak(idx[q]) })
	if len(idx) > 8 {
		idx = idx[:8]
	}
	y1 := math.Ceil(math.Log10(ymax))
	y0 := y1 - 10
	x0, x1 := math.Log10(R.T[1]), math.Log10(R.T[len(R.T)-1])
	X := func(t float64) int { return x + pl + int((math.Log10(t)-x0)/(x1-x0)*float64(w-pl-a.d(8))) }
	Y := func(v float64) int {
		lv := math.Max(math.Log10(math.Max(v, 1e-300)), y0)
		return y + int((1-(lv-y0)/(y1-y0))*float64(H-pb))
	}
	fl := a.font(11, 400)
	for e := y0; e <= y1; e += 2 {
		yy := Y(math.Pow(10, e))
		c.Line(x+pl, yy, x+w-a.d(8), yy, a.T.Line, 1, false)
		t := "10" + sup(strconv.Itoa(int(e)))
		c.Text(x+pl-a.d(6)-c.TW(t, fl), yy-fl.Px/2, t, a.T.Mute, fl)
	}
	for _, tk := range []struct {
		t float64
		l string
	}{{1, "1 s"}, {60, "1 min"}, {3600, "1 h"}, {86400, "1 d"}, {YR, "1 y"}, {1e3 * YR, "1 ky"}, {1e6 * YR, "1 My"}, {1e9 * YR, "1 Gy"}} {
		if tk.t >= R.T[1] && tk.t <= R.T[len(R.T)-1] {
			xx := X(tk.t)
			c.Line(xx, y, xx, y+H-pb, a.T.Line, 1, false)
			c.Text(xx-c.TW(tk.l, fl)/2, y+H-pb+a.d(6), tk.l, a.T.Mute, fl)
		}
	}
	c.Text(x, y, "Bq", a.T.Mute, fl)
	for j, i := range idx {
		px, py := -1, 0
		for k := 1; k < len(R.T); k++ {
			v := A[k][i]
			if v < math.Pow(10, y0) {
				px = -1
				continue
			}
			xx, yy := X(R.T[k]), Y(v)
			if px >= 0 {
				c.Line(px, py, xx, yy, CC[j], a.d(2), false)
			}
			px, py = xx, yy
		}
	}
	y += H + a.d(8)
	lx := x
	for j, i := range idx {
		l := nm(R.MP[i])
		ww := a.d(13) + a.d(6) + c.TW(l, a.font(13, 400)) + a.d(16)
		if lx+ww > x+w {
			lx = x
			y += a.d(22)
		}
		a.swatch(c, lx, y, CC[j], l, a.font(13, 400))
		lx += ww
	}
	return y + a.d(26)
}

func (a *App) paintGamma(c Canvas, x, y, w int) int {
	e := atof(a.Fields[FGam].Text)
	if !(e > 0) {
		return y
	}
	f := a.font(15, 400)
	if math.Abs(e-511) <= a.gTol {
		y = a.para(c, x, y, w, tr("511 keV is the annihilation line given off by every β⁺ (positron) emitter, such as F-18, Na-22 or Ga-68."), a.font(14, 400), a.T.Mute) + a.d(6)
	}
	var hits []gline
	for _, g := range GLINES {
		if math.Abs(g.E-e) <= a.gTol {
			hits = append(hits, g)
		}
	}
	sort.Slice(hits, func(i, j int) bool {
		di, dj := math.Abs(hits[i].E-e), math.Abs(hits[j].E-e)
		if di != dj {
			return di < dj
		}
		return hits[i].I > hits[j].I
	})
	if len(hits) == 0 {
		return a.para(c, x, y, w, tr("No listed line within ±{0} keV. This app lists the main lines of {1} nuclides only; try a wider tolerance.", prec(a.gTol, 3), gammaCount()), f, a.T.Ink)
	}
	c1, c2, c3 := x, x+w*40/100, x+w*70/100
	fh := a.font(13, 600)
	c.Text(c1, y, tr("Line"), a.T.Mute, fh)
	c.Text(c2, y, tr("Nuclide"), a.T.Mute, fh)
	c.Text(c3, y, tr("Half-life"), a.T.Mute, fh)
	y += a.d(22)
	c.Fill(x, y, w, a.d(2), a.T.Ink)
	y += a.d(8)
	fb := a.font(15, 700)
	fm := a.font(13, 400)
	for _, g := range hits {
		c.Text(c1, y, prec(g.E, 6)+" keV", a.T.Ink, fb)
		d := g.E - e
		sg := "+"
		if d < 0 {
			sg = ""
		}
		c.Text(c1, y+a.d(20), tr("{0}% of decays", prec(g.I, 4))+fmt.Sprintf(" · Δ %s%.1f", sg, d), a.T.Mute, fm)
		c.Text(c2, y, nm(g.N), a.T.Acc, fb)
		c.Text(c3, y, hlS(g.N, true), a.T.Ink, f)
		n := g.N
		a.addHit(x, y-a.d(4), w, a.d(44), func() { a.setTab(TabChart); a.pick(n, true) })
		y += a.d(46)
		c.Line(x, y-a.d(6), x+w, y-a.d(6), a.T.Line, 1, false)
	}
	return y
}

/* ---------- dose estimate ---------- */

func gammaMeV(n *Nuc) (float64, bool) {
	r := rad(n)
	if r == nil || len(r.G) == 0 {
		return 0, false
	}
	s := 0.0
	for _, g := range r.G {
		s += g[0] / 1000 * g[1] / 100
	}
	return s, true
}

func (a *App) doseLine(c Canvas, x, y, w int, rows [][2]interface{}) int {
	d := atof(a.Fields[FDist].Text)
	if !(d > 0) {
		d = 1
	}
	d = math.Max(d, 0.01)
	s := 0.0
	var miss []string
	for _, r := range rows {
		n, act := r[0].(*Nuc), r[1].(float64)
		if act <= 0 {
			continue
		}
		if e, ok := gammaMeV(n); ok {
			s += act / 1e6 * e
		} else if rad(n) == nil {
			miss = append(miss, nm(n))
		}
	}
	if s == 0 {
		return a.para(c, x, y, w, tr("No gamma-line data for this chain in the app, so no dose-rate estimate."), a.font(13, 400), a.T.Mute)
	}
	v := 0.146 * s / (d * d)
	vs := sci(v) + " µSv/h"
	if v >= 1000 {
		vs = sci(v/1000) + " mSv/h"
	}
	y = a.para(c, x, y, w, tr("Gamma dose rate at {0} m: about {1}.", prec(d, 4), vs), a.font(16, 600), a.T.Ink) + a.d(2)
	note := tr("Rough estimate (±30%) for an unshielded point source in air, using only the gamma lines listed in this app.")
	if len(miss) > 0 {
		if len(miss) > 6 {
			miss = append(miss[:6], "…")
		}
		note = tr("Rough estimate (±30%) for an unshielded point source in air, using only the gamma lines listed in this app; {0} not counted.", strings.Join(miss, ", "))
	}
	return a.para(c, x, y, w, note+" "+tr("Doubling the distance cuts it to a quarter."), a.font(13, 400), a.T.Mute)
}

/* ---------- nuclide finder ---------- */

var FMODES = [][2]string{{"", "Any mode"}, {"S", "Stable only"}, {"A", "α (alpha)"}, {"B-", "β⁻ (beta-minus)"}, {"EC", "EC / β⁺"}, {"SF", "Spontaneous fission"}, {"P", "Proton emission"}, {"N", "Neutron emission"}}
var FDATA = [][2]string{{"meas", "Measured data only"}, {"all", "Include estimates"}, {"nat", "Found in nature"}, {"gamma", "Has gamma lines"}}
var FSORT = [][2]string{{"z", "Element"}, {"hl", "Half-life"}, {"a", "Mass number"}}

func findEl(q string) int {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return 0
	}
	for i, s := range SYM {
		if i > 0 && strings.ToLower(s) == q {
			return i
		}
	}
	for i, s := range NAME {
		if i > 0 && strings.ToLower(s) == q {
			return i
		}
	}
	if v, err := strconv.Atoi(q); err == nil && v > 0 && v <= 118 {
		return v
	}
	return -1
}

func tuOf(u string) float64 {
	for i, x := range TUN {
		if x == u {
			return TUNS[i]
		}
	}
	return 1
}

func topG(n *Nuc) string {
	r := rad(n)
	if r == nil {
		return ""
	}
	var best [2]float64
	for _, g := range r.G {
		if g[0] != 511 && g[1] > best[1] {
			best = g
		}
	}
	if best[1] == 0 {
		return ""
	}
	return prec(best[0], 6) + " keV"
}

func (a *App) finderRows() ([]*Nuc, bool) {
	z := findEl(a.Fields[FFel].Text)
	if z < 0 {
		return nil, false
	}
	h0, h1 := -1.0, math.Inf(1)
	if v := atof(a.Fields[FH0].Text); !math.IsNaN(v) {
		h0 = v * tuOf(a.fH0u)
	}
	if v := atof(a.Fields[FH1].Text); !math.IsNaN(v) {
		h1 = v * tuOf(a.fH1u)
	}
	var r []*Nuc
	for _, n := range ALL {
		if z > 0 && n.Z != z {
			continue
		}
		switch a.fData {
		case "meas":
			if n.Model {
				continue
			}
		case "nat":
			if !n.HasAb {
				continue
			}
		case "gamma":
			if rr := rad(n); rr == nil || len(rr.G) == 0 {
				continue
			}
		}
		if a.fMode == "S" {
			if n.HL == INF {
				r = append(r, n)
			}
			continue
		}
		if a.fMode != "" {
			ok := false
			for _, m := range n.Modes {
				if m.M == a.fMode && m.F >= 0.01 {
					ok = true
				}
			}
			if !ok {
				continue
			}
		}
		if h0 >= 0 && !(n.HL >= h0) {
			continue
		}
		if !math.IsInf(h1, 1) && !(n.HL <= h1) {
			continue
		}
		r = append(r, n)
	}
	sort.SliceStable(r, func(i, j int) bool {
		switch a.fSort {
		case "hl":
			return r[i].HL < r[j].HL
		case "a":
			if r[i].A != r[j].A {
				return r[i].A < r[j].A
			}
		}
		if r[i].Z != r[j].Z {
			return r[i].Z < r[j].Z
		}
		return r[i].A < r[j].A
	})
	return r, true
}

func optName(l [][2]string, k string) string {
	for _, o := range l {
		if o[0] == k {
			return o[1]
		}
	}
	return l[0][1]
}

func optMenu(l [][2]string, cur string, base int) []MenuItem {
	var it []MenuItem
	for i, o := range l {
		it = append(it, MenuItem{Label: o[1], ID: base + i, Checked: o[0] == cur})
	}
	return it
}

func unitMenu(cur string, base int) []MenuItem {
	var it []MenuItem
	for i, u := range TUN {
		it = append(it, MenuItem{Label: u, ID: base + i, Checked: u == cur})
	}
	return it
}

func csvq(v string) string {
	if strings.ContainsAny(v, ",;\"") {
		return "\"" + strings.ReplaceAll(v, "\"", "\"\"") + "\""
	}
	return v
}

func (a *App) paintFinder(c Canvas, x0, y, cw int) int {
	top := y
	c.Fill(x0, y, cw, a.d(3), a.T.Ink)
	ix, iw := x0+a.d(16), cw-a.d(32)
	y += a.d(16)
	c.Text(ix, y, tr("Nuclide finder"), a.Head, a.font(22, 700))
	y += a.d(34)
	y = a.para(c, ix, y, iw, tr("List every nuclide that matches, for example all alpha emitters with half-lives between a day and a year. Click a row to open it. Leave a box empty for \"any\"."), a.font(14, 400), a.T.Mute) + a.d(6)
	fx := ix
	a.field(c, FFel, fx, y, a.d(150), tr("Element"))
	fx += a.d(164)
	a.field(c, FH0, fx, y, a.d(80), tr("Half-life from"))
	fx += a.d(86) + a.unitBtn(c, fx+a.d(86), y+a.d(20)-1, a.fH0u, unitMenu(a.fH0u, 3300)) + a.d(18)
	a.field(c, FH1, fx, y, a.d(80), tr("Half-life to"))
	fx += a.d(86) + a.unitBtn(c, fx+a.d(86), y+a.d(20)-1, a.fH1u, unitMenu(a.fH1u, 3400)) + a.d(18)
	y += a.d(64)
	bx := ix
	bx += a.unitBtn(c, bx, y, tr("Decays by")+": "+optName(FMODES, a.fMode), optMenu(FMODES, a.fMode, 3500)) + a.d(8)
	bx += a.unitBtn(c, bx, y, tr("Data")+": "+optName(FDATA, a.fData), optMenu(FDATA, a.fData, 3600)) + a.d(8)
	a.unitBtn(c, bx, y, tr("Sort by")+": "+optName(FSORT, a.fSort), optMenu(FSORT, a.fSort, 3700))
	y += a.d(46)
	rows, ok := a.finderRows()
	if !ok {
		y = a.para(c, ix, y, iw, tr("Element not recognized. Use a symbol (U), a name (uranium) or an atomic number (92)."), a.font(14, 400), a.T.Mute)
	} else {
		lbl := trn("{0} nuclide|{0} nuclides", len(rows))
		if len(rows) > 200 {
			lbl += " " + tr("(first 200 shown)")
		}
		fb := a.font(17, 700)
		c.Text(ix, y+a.d(5), lbl, a.T.Ink, fb)
		rr := rows
		a.button(c, ix+c.TW(lbl, fb)+a.d(14), y, tr("Copy as CSV"), false, false, func() {
			l := []string{"nuclide,Z,N,A,half_life_s,half_life,decay_modes,natural_abundance_percent,main_gamma_keV"}
			for _, n := range rr {
				hs := "stable"
				if n.HL != INF {
					hs = strconv.FormatFloat(n.HL, 'g', 6, 64)
				}
				var ms []string
				for _, m := range n.Modes {
					ms = append(ms, ML[m.M]+" "+pct(m.F))
				}
				ab := ""
				if n.HasAb {
					ab = prec(n.Ab, 6)
				}
				l = append(l, strings.Join([]string{nm(n), strconv.Itoa(n.Z), strconv.Itoa(n.N), strconv.Itoa(n.A), hs, csvq(hlS(n, false)), csvq(strings.Join(ms, "; ")), ab, strings.TrimSuffix(topG(n), " keV")}, ","))
			}
			a.Clip = strings.Join(l, "\r\n")
		})
		y += a.d(44)
		c1, c2, c3, c4 := ix, ix+iw*25/100, ix+iw*48/100, ix+iw*76/100
		fh := a.font(13, 600)
		for i, t := range []string{tr("Nuclide"), tr("Half-life"), tr("Decays by"), tr("Main γ")} {
			c.Text([]int{c1, c2, c3, c4}[i], y, t, a.T.Mute, fh)
		}
		y += a.d(22)
		c.Fill(ix, y, iw, a.d(2), a.T.Ink)
		y += a.d(6)
		f := a.font(15, 400)
		fl := a.font(15, 600)
		for i, n := range rows {
			if i >= 200 {
				break
			}
			lb := nm(n)
			if n.Model {
				lb += " (" + tr("est.") + ")"
			}
			c.Text(c1, y, lb, a.T.Acc, fl)
			c.Text(c2, y, hlS(n, true), a.T.Ink, f)
			var ms []string
			for _, m := range n.Modes {
				if m.F >= 0.01 {
					ms = append(ms, ML[m.M])
				}
			}
			md := tr("stable")
			if len(ms) > 0 {
				md = strings.Join(ms, ", ")
			}
			c.Text(c3, y, fitT(c, md, f, c4-c3-a.d(8)), a.T.Ink, f)
			c.Text(c4, y, topG(n), a.T.Ink, f)
			nn := n
			a.addHit(ix, y-a.d(4), iw, a.d(30), func() { a.setTab(TabChart); a.pick(nn, true) })
			y += a.d(30)
			c.Line(ix, y-a.d(5), ix+iw, y-a.d(5), a.T.Line, 1, false)
		}
	}
	y += a.d(12)
	c.Frame(x0, top, cw, y-top, a.T.Line, 1)
	return y
}

/* ---------- unit converter ---------- */

type uq struct {
	Name  string
	Units [][2]interface{}
}

var UQS = []uq{
	{"Activity", [][2]interface{}{{"Bq", 1.0}, {"kBq", 1e3}, {"MBq", 1e6}, {"GBq", 1e9}, {"TBq", 1e12}, {"Ci", 3.7e10}, {"mCi", 3.7e7}, {"µCi", 3.7e4}, {"nCi", 37.0}, {"pCi", 0.037}, {"dpm", 1.0 / 60}}},
	{"Absorbed dose", [][2]interface{}{{"Gy", 1.0}, {"mGy", 1e-3}, {"µGy", 1e-6}, {"rad", 0.01}, {"mrad", 1e-5}}},
	{"Dose equivalent", [][2]interface{}{{"Sv", 1.0}, {"mSv", 1e-3}, {"µSv", 1e-6}, {"rem", 0.01}, {"mrem", 1e-5}}},
	{"Energy", [][2]interface{}{{"eV", 1.0}, {"keV", 1e3}, {"MeV", 1e6}, {"GeV", 1e9}, {"J", 1 / 1.602176634e-19}, {"erg", 1e-7 / 1.602176634e-19}, {"u (mass)", 931.49410242e6}}},
}

func (a *App) curUQ() uq {
	for _, q := range UQS {
		if q.Name == a.uQ {
			return q
		}
	}
	return UQS[0]
}

func (a *App) paintConv(c Canvas, x0, y, cw int) int {
	top := y
	c.Fill(x0, y, cw, a.d(3), a.T.Ink)
	ix, iw := x0+a.d(16), cw-a.d(32)
	y += a.d(16)
	c.Text(ix, y, tr("Unit converter"), a.Head, a.font(22, 700))
	y += a.d(40)
	q := a.curUQ()
	var qm, um []MenuItem
	for i, u := range UQS {
		qm = append(qm, MenuItem{Label: tr(u.Name), ID: 3800 + i, Checked: u.Name == q.Name})
	}
	from := q.Units[0]
	for i, u := range q.Units {
		um = append(um, MenuItem{Label: tr(u[0].(string)), ID: 3900 + i, Checked: u[0].(string) == a.uF})
		if u[0].(string) == a.uF {
			from = u
		}
	}
	bx := ix
	bx += a.unitBtn(c, bx, y+a.d(20)-1, tr(q.Name), qm) + a.d(14)
	a.field(c, FConv, bx, y, a.d(140), tr("Value"))
	bx += a.d(146)
	a.unitBtn(c, bx, y+a.d(20)-1, tr(from[0].(string)), um)
	y += a.d(62)
	v := atof(a.Fields[FConv].Text)
	if !math.IsNaN(v) {
		base := v * from[1].(float64)
		f := a.font(15, 400)
		fb := a.font(15, 700)
		for _, u := range q.Units {
			c.Text(ix, y, tr(u[0].(string)), a.T.Mute, f)
			c.Text(ix+a.d(140), y, sci(base/u[1].(float64)), a.T.Ink, fb)
			y += a.d(28)
			c.Line(ix, y-a.d(5), ix+mini(iw, a.d(420)), y-a.d(5), a.T.Line, 1, false)
		}
		if q.Name == "Absorbed dose" || q.Name == "Dose equivalent" {
			y = a.para(c, ix, y+a.d(6), iw, tr("Gy and rad measure absorbed energy; Sv and rem weight it by radiation type. For gamma and beta radiation 1 Gy ≈ 1 Sv."), a.font(13, 400), a.T.Mute)
		}
	}
	y += a.d(12)
	c.Frame(x0, top, cw, y-top, a.T.Line, 1)
	return y
}

// gammaCount is how many nuclides have gamma lines listed.
func gammaCount() int {
	m := map[*Nuc]bool{}
	for _, g := range GLINES {
		m[g.N] = true
	}
	return len(m)
}
