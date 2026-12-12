package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Mode is one decay route with its branching fraction.
type Mode struct {
	M string
	F float64
}

// Phys holds mass-derived quantities (MeV).
type Phys struct {
	B, BA, Me, Qb, Qe, Qa, Sn, Sp, S2n, S2p float64
	Meas                                    bool
}

// Rad holds radiation data for a nuclide.
type Rad struct {
	A, B, P []float64    // alpha energies, beta-max, positron-max (MeV)
	G       [][2]float64 // gamma keV, intensity %
	X       bool         // no significant gamma
}

// Nuc is one nuclide.
type Nuc struct {
	Z, N, A int
	HL      float64
	Modes   []Mode
	Model   bool
	Ab      float64
	HasAb   bool

	p      *Phys
	cOK    bool
	c, t   uint32 // chart color, text color on it
	cc, ct uint32 // chain color (decay mode / half-life)
	cl     []string
	vt     *string
	h1     string
}

var (
	SYM   = strings.Split(rawSYM, " ")
	NAME  = strings.Split(rawNAME, " ")
	ALL   []*Nuc
	G     [119][]*Nuc
	NMAX  int
	ZMAX  = 118
	RAD   = map[string]*Rad{}
	xtra  = map[int]*Nuc{}
	STZ   = map[int]bool{}
	PAR   map[int][]*Nuc
	YR    = 31556926.0
	INF   = math.Inf(1)
	MAGIC = []int{2, 8, 20, 28, 50, 82, 126}
)

var units = map[string]float64{"ns": 1e-9, "us": 1e-6, "ms": 1e-3, "s": 1, "m": 60, "h": 3600, "d": 86400, "y": 31556926}

func key(z, n int) int { return z*1000 + n }

var reg = map[int]*Nuc{}

func add(n *Nuc) { reg[key(n.Z, n.N)] = n }

func initData() {
	for _, s := range strings.Split(rawSTAB, ";") {
		p := strings.SplitN(s, ":", 2)
		z, _ := strconv.Atoi(p[0])
		for _, a := range strings.Split(p[1], ",") {
			A, _ := strconv.Atoi(a)
			add(&Nuc{Z: z, N: A - z, A: A, HL: INF})
		}
	}
	for _, l := range strings.Split(strings.TrimSpace(rawCUR), "\n") {
		f := strings.Fields(l)
		z, _ := strconv.Atoi(f[0])
		A, _ := strconv.Atoi(f[1])
		h := f[2]
		i := strings.IndexFunc(h, func(r rune) bool { return r >= 'a' && r <= 'z' && r != 'e' })
		v, _ := strconv.ParseFloat(h[:i], 64)
		n := &Nuc{Z: z, N: A - z, A: A, HL: v * units[h[i:]]}
		for _, m := range strings.Split(f[3], ",") {
			q := strings.Split(m, ":")
			fr, _ := strconv.ParseFloat(q[1], 64)
			n.Modes = append(n.Modes, Mode{q[0], fr})
		}
		add(n)
	}
	for z := 1; z <= 118; z++ {
		a0, a1 := rng(z)
		for A := a0; A <= a1; A++ {
			N := A - z
			if N >= 0 {
				if _, ok := reg[key(z, N)]; !ok {
					add(model(z, N))
				}
			}
		}
	}
	for _, n := range reg {
		ALL = append(ALL, n)
		if n.N > NMAX {
			NMAX = n.N
		}
	}
	sort.Slice(ALL, func(i, j int) bool {
		if ALL[i].Z != ALL[j].Z {
			return ALL[i].Z < ALL[j].Z
		}
		return ALL[i].N < ALL[j].N
	})
	for z := range G {
		G[z] = make([]*Nuc, NMAX+1)
	}
	for _, n := range ALL {
		G[n.Z][n.N] = n
		if n.HL == INF {
			STZ[n.Z] = true
		}
	}
	// abundances
	for _, s := range strings.Split(rawAB, ";") {
		p := strings.SplitN(s, ":", 2)
		z, _ := strconv.Atoi(p[0])
		for _, x := range strings.Split(p[1], ",") {
			q := strings.Split(x, "=")
			A, _ := strconv.Atoi(q[0])
			v, _ := strconv.ParseFloat(q[1], 64)
			if n := reg[key(z, A-z)]; n != nil {
				n.Ab, n.HasAb = v, true
			}
		}
	}
	// radiation
	for _, l := range strings.Split(strings.TrimSpace(rawRADS), "\n") {
		f := strings.Fields(l)
		r := &Rad{}
		for _, t := range f[2:] {
			k, v := t[0], t[1:]
			switch k {
			case 'x':
				r.X = true
			case 'g':
				q := strings.Split(v, "@")
				e, _ := strconv.ParseFloat(q[0], 64)
				in, _ := strconv.ParseFloat(q[1], 64)
				r.G = append(r.G, [2]float64{e, in})
			default:
				x, _ := strconv.ParseFloat(v, 64)
				switch k {
				case 'a':
					r.A = append(r.A, x)
				case 'b':
					r.B = append(r.B, x)
				case 'p':
					r.P = append(r.P, x)
				}
			}
		}
		RAD[f[0]+"-"+f[1]] = r
	}
	initGlines()
}

func rad(n *Nuc) *Rad { return RAD[fmt.Sprintf("%d-%d", n.Z, n.A)] }

/* ---------- liquid-drop model ---------- */

func B(Z, A int) float64 {
	N := A - Z
	if A < 1 || Z < 0 || N < 0 {
		return math.NaN()
	}
	a := float64(A)
	b := 15.75*a - 17.8*math.Pow(a, 2.0/3) - 0.711*float64(Z*(Z-1))/math.Cbrt(a) - 23.7*float64((N-Z)*(N-Z))/a
	d := 11.18 / math.Sqrt(a)
	if Z%2 == 0 && N%2 == 0 {
		b += d
	} else if Z%2 == 1 && N%2 == 1 {
		b -= d
	}
	return b
}

func Bm(z, a int) float64 {
	if a == 1 {
		return 0
	}
	return B(z, a)
}

func tBeta(Q float64) float64 {
	E := Q/0.511 + 1
	return math.Pow(10, 5.7) / math.Max((math.Pow(E, 5)-1)/30, 1e-9)
}

func model(Z, N int) *Nuc {
	A := Z + N
	b := B(Z, A)
	o := &Nuc{Z: Z, N: N, A: A, Model: true}
	Qn, Qp := -1.0, -1.0
	if N > 0 {
		Qn = B(Z, A-1) - b
	}
	if Z > 1 {
		Qp = B(Z-1, A-1) - b
	}
	if Qn > 0.3 {
		o.HL, o.Modes = 1e-21, []Mode{{"N", 1}}
		return o
	}
	if Qp > 0.6 {
		o.HL, o.Modes = math.Pow(10, -3-Qp), []Mode{{"P", 1}}
		return o
	}
	type rt struct {
		m string
		t float64
	}
	var r []rt
	Qb := 0.782 + B(Z+1, A) - b
	Qe, Qa := -1.0, -1.0
	if Z > 1 {
		Qe = -0.782 + B(Z-1, A) - b
	}
	if Z > 2 && N > 2 {
		Qa = B(Z-2, A-4) + 28.296 - b
	}
	if Qb > 0 && Qb >= Qe {
		r = append(r, rt{"B-", tBeta(Qb)})
	} else if Qe > 0 {
		r = append(r, rt{"EC", tBeta(Qe)})
	} else {
		zv := float64(A) / (1.98 + 0.0155*math.Pow(float64(A), 2.0/3))
		if float64(Z) < zv {
			r = append(r, rt{"B-", 1e7})
		} else {
			r = append(r, rt{"EC", 1e7})
		}
	}
	if Qa > 0.5 && Z >= 50 {
		lt := (1.66175*float64(Z)-8.5166)/math.Sqrt(Qa) - 0.20228*float64(Z) - 33.9069
		if lt < 35 {
			r = append(r, rt{"A", math.Pow(10, lt)})
		}
	}
	if Z >= 90 {
		x := float64(Z*Z) / float64(A)
		lt := math.Max(30-5*(x-34), -3)
		if Z%2 == 1 || N%2 == 1 {
			lt += 3
		}
		if lt < 35 {
			r = append(r, rt{"SF", math.Pow(10, lt)})
		}
	}
	L := 0.0
	for _, x := range r {
		L += 1 / x.t
	}
	o.HL = 1 / L
	for _, x := range r {
		f := 1 / x.t / L
		if f >= 1e-4 {
			o.Modes = append(o.Modes, Mode{x.m, f})
		}
	}
	sort.Slice(o.Modes, func(i, j int) bool { return o.Modes[i].F > o.Modes[j].F })
	return o
}

var anchors = [][3]int{{1, 1, 7}, {2, 3, 10}, {3, 4, 13}, {4, 5, 16}, {5, 7, 21}, {6, 8, 22}, {7, 10, 25}, {8, 12, 28}, {9, 14, 31}, {10, 16, 34}, {12, 19, 40}, {14, 22, 44}, {16, 26, 49}, {18, 29, 53}, {20, 34, 60}, {22, 38, 64}, {24, 42, 70}, {26, 45, 76}, {28, 48, 82}, {30, 54, 85}, {32, 59, 90}, {36, 67, 101}, {40, 77, 112}, {44, 85, 124}, {50, 99, 140}, {54, 108, 150}, {56, 113, 153}, {60, 124, 161}, {64, 133, 169}, {70, 148, 185}, {76, 160, 203}, {80, 170, 216}, {82, 178, 220}, {83, 184, 224}, {86, 193, 231}, {88, 201, 235}, {90, 207, 238}, {92, 214, 242}, {94, 226, 247}, {96, 232, 252}, {98, 237, 256}, {100, 241, 260}, {102, 248, 264}, {104, 252, 268}, {106, 258, 271}, {108, 263, 277}, {110, 267, 281}, {112, 276, 285}, {114, 284, 290}, {116, 288, 293}, {118, 293, 295}}

func rng(Z int) (int, int) {
	for i := 0; i < len(anchors)-1; i++ {
		a, b := anchors[i], anchors[i+1]
		if Z >= a[0] && Z <= b[0] {
			t := float64(Z-a[0]) / float64(b[0]-a[0])
			return int(math.Round(float64(a[1]) + t*float64(b[1]-a[1]))), int(math.Round(float64(a[2]) + t*float64(b[2]-a[2])))
		}
	}
	return 1, 0
}

func get(Z, N int) *Nuc {
	if Z < 0 || N < 0 || Z > 118 {
		return nil
	}
	if N <= NMAX && G[Z][N] != nil {
		return G[Z][N]
	}
	k := key(Z, N)
	if n, ok := xtra[k]; ok {
		return n
	}
	n := model(Z, N)
	xtra[k] = n
	return n
}

var DZ = map[string][2]int{"B-": {1, -1}, "B-N": {1, -2}, "2B-": {2, -2}, "EC": {-1, 1}, "2EC": {-2, 2}, "A": {-2, -2}, "P": {-1, 0}, "N": {0, -1}, "IT": {0, 0}}

func dau(n *Nuc, m string) *Nuc {
	d, ok := DZ[m]
	if !ok {
		return nil
	}
	return get(n.Z+d[0], n.N+d[1])
}

var ML = map[string]string{"B-": "β⁻", "B-N": "β⁻n", "2B-": "2β⁻", "EC": "EC/β⁺", "2EC": "2EC", "A": "α", "SF": "Fission", "P": "p", "N": "n", "IT": "IT"}
var GL = map[string]string{"A": "↙", "B-": "↖", "EC": "↘", "P": "↓", "N": "←", "2B-": "↖↖", "2EC": "↘↘", "B-N": "↖←", "SF": "✕", "IT": "•"}
var MX = map[string]string{
	"A":   "Alpha decay: the nucleus throws out a helium-4 nucleus (2 protons + 2 neutrons), so it drops 2 in Z and 4 in mass.",
	"B-":  "Beta-minus decay: a neutron turns into a proton and an electron flies out. Z goes up by 1; the mass number stays the same.",
	"EC":  "Electron capture / beta-plus: a proton turns into a neutron. Z goes down by 1; the mass number stays the same.",
	"SF":  "Spontaneous fission: the nucleus splits into two lighter nuclei plus a few neutrons.",
	"P":   "Proton emission: the nucleus spits out a single proton.",
	"N":   "Neutron emission: the nucleus spits out a single neutron.",
	"2B-": "Double beta-minus: two neutrons become protons in a single event. Extraordinarily slow.",
	"2EC": "Double electron capture: two protons become neutrons in a single event. Extraordinarily slow.",
	"B-N": "Beta-minus decay immediately followed by the emission of a neutron.",
	"IT":  "Isomeric transition: an excited nucleus settles to its ground state by giving off a gamma ray.",
}

func phys(n *Nuc) *Phys {
	if n.p != nil {
		return n.p
	}
	Z, N, A := n.Z, n.N, n.A
	bm := Bm(Z, A)
	p := &Phys{B: bm}
	if v, ok := BEX[fmt.Sprintf("%d-%d", Z, A)]; ok {
		p.B, p.Meas = v, true
	}
	if A > 0 {
		p.BA = p.B / float64(A)
	}
	p.Me = float64(Z)*7.28897 + float64(N)*8.07132 - p.B
	nan := math.NaN()
	p.Qb = 0.782 + Bm(Z+1, A) - bm
	p.Qe, p.Qa, p.Sn, p.Sp, p.S2n, p.S2p = nan, nan, nan, nan, nan, nan
	if Z > 0 {
		p.Qe = -0.782 + Bm(Z-1, A) - bm
		p.Sp = bm - Bm(Z-1, A-1)
	}
	if Z > 2 && N > 2 {
		p.Qa = Bm(Z-2, A-4) + 28.296 - bm
	}
	if N > 0 {
		p.Sn = bm - Bm(Z, A-1)
	}
	if N > 1 {
		p.S2n = bm - Bm(Z, A-2)
	}
	if Z > 1 {
		p.S2p = bm - Bm(Z-2, A-2)
	}
	n.p = p
	return p
}

/* ---------- formatting ---------- */

var supMap = map[rune]string{'-': "⁻", '0': "⁰", '1': "¹", '2': "²", '3': "³", '4': "⁴", '5': "⁵", '6': "⁶", '7': "⁷", '8': "⁸", '9': "⁹"}

func sup(s string) string {
	var b strings.Builder
	for _, r := range s {
		if v, ok := supMap[r]; ok {
			b.WriteString(v)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func prec(v float64, p int) string {
	s := strconv.FormatFloat(v, 'g', p, 64)
	if strings.Contains(s, "e") {
		f, _ := strconv.ParseFloat(s, 64)
		s = strconv.FormatFloat(f, 'f', -1, 64)
	}
	return s
}

func fmtHL(t float64, short bool) string {
	if math.IsInf(t, 1) {
		return tr("Stable")
	}
	p := 4
	dec := 2
	if short {
		p, dec = 3, 1
	}
	ex := func(v float64) string {
		e := int(math.Floor(math.Log10(v)))
		return strconv.FormatFloat(v/math.Pow(10, float64(e)), 'f', dec, 64) + "×10" + sup(strconv.Itoa(e))
	}
	y := t / YR
	switch {
	case y >= 1e5:
		return ex(y) + " y"
	case y >= 1:
		return prec(y, p) + " y"
	case t >= 86400:
		return prec(t/86400, p) + " d"
	case t >= 3600:
		return prec(t/3600, p) + " h"
	case t >= 60:
		return prec(t/60, p) + " min"
	case t >= 1:
		return prec(t, p) + " s"
	case t >= 1e-3:
		return prec(t*1e3, p) + " ms"
	case t >= 1e-6:
		return prec(t*1e6, p) + " µs"
	case t >= 1e-9:
		return prec(t*1e9, p) + " ns"
	}
	return ex(t) + " s"
}

func hlS(n *Nuc, short bool) string {
	s := fmtHL(n.HL, short)
	if n.Model && !math.IsInf(n.HL, 1) {
		return "≈" + s
	}
	return s
}

func hl1(n *Nuc) string {
	if n.h1 == "" {
		n.h1 = hlS(n, true)
	}
	return n.h1
}

func pct(f float64) string {
	v := f * 100
	if v < 0.001 {
		return strconv.FormatFloat(v, 'e', 1, 64) + "%"
	}
	return prec(v, 3) + "%"
}

func nm(n *Nuc) string {
	if n.Z == 0 {
		return tr("Neutron")
	}
	return fmt.Sprintf("%s-%d", SYM[n.Z], n.A)
}

func rel(t float64) string {
	if math.IsInf(t, 1) {
		return tr("never happens")
	}
	y := t / YR
	switch {
	case y > 1.38e10:
		return tr("takes longer than the age of the universe")
	case y > 1e9:
		return tr("takes about as long as the Earth has existed")
	case y > 3e5:
		return tr("takes longer than modern humans have existed")
	case y > 5000:
		return tr("takes longer than recorded history")
	case y > 80:
		return tr("outlasts a human lifetime")
	case y >= 1:
		return tr("plays out over years")
	case t >= 7*86400:
		return tr("plays out over weeks to months")
	case t >= 86400:
		return tr("plays out over days")
	case t >= 3600:
		return tr("plays out over hours")
	case t >= 60:
		return tr("is over in minutes")
	case t >= 1:
		return tr("is over in seconds")
	case t >= 1e-3:
		return tr("is over in a fraction of a second")
	}
	return tr("happens almost instantly")
}

func fmtE(m float64) string {
	if m < 1 {
		return prec(m*1000, 3) + " keV"
	}
	return strconv.FormatFloat(m, 'f', 2, 64) + " MeV"
}

func eo(n *Nuc) string {
	s := "e"
	if n.Z%2 == 1 {
		s = "o"
	}
	if n.N%2 == 1 {
		return s + "o"
	}
	return s + "e"
}

var EOL = map[string]string{"ee": "Even Z, even N", "eo": "Even Z, odd N", "oe": "Odd Z, even N", "oo": "Odd Z, odd N"}

/* ---------- radiation ---------- */

type Emit struct {
	Label, Mode, Text string
}

func hasMode(n *Nuc, m string) bool {
	for _, x := range n.Modes {
		if x.M == m && x.F >= 1e-4 {
			return true
		}
	}
	return false
}

func joinF(v []float64, f func(float64) string) string {
	var s []string
	for _, x := range v {
		s = append(s, f(x))
	}
	return strings.Join(s, ", ")
}

func emis(n *Nuc) ([]Emit, string) {
	if n.HL == INF {
		return nil, ""
	}
	r := rad(n)
	var out []Emit
	if hasMode(n, "A") {
		t := tr("alpha particles (helium-4 nuclei)")
		if r != nil && len(r.A) > 0 {
			t = tr("alpha particles (helium-4 nuclei) at {0}", joinF(r.A, func(e float64) string { return strconv.FormatFloat(e, 'f', 2, 64) + " MeV" }))
		}
		out = append(out, Emit{"α", "A", t})
	}
	if hasMode(n, "B-") || hasMode(n, "B-N") || hasMode(n, "2B-") {
		t := tr("electrons plus antineutrinos")
		if r != nil && len(r.B) > 0 {
			t = tr("electrons with energies up to {0}, plus antineutrinos", fmtE(r.B[0]))
		}
		out = append(out, Emit{"β⁻", "B-", t})
	}
	if hasMode(n, "EC") || hasMode(n, "2EC") {
		if r != nil && len(r.P) > 0 {
			out = append(out, Emit{"β⁺", "EC", tr("positrons up to {0}; each one annihilates into two 511 keV photons", fmtE(r.P[0]))})
		} else {
			out = append(out, Emit{"EC/β⁺", "EC", tr("electron capture (X-rays and a neutrino) and/or positrons")})
		}
	}
	if hasMode(n, "SF") {
		out = append(out, Emit{tr("fission"), "SF", tr("two fission fragments, prompt neutrons and gamma rays")})
	}
	if hasMode(n, "B-N") || hasMode(n, "N") {
		out = append(out, Emit{"n", "N", tr("free neutrons")})
	}
	if hasMode(n, "P") {
		out = append(out, Emit{"p", "P", tr("free protons")})
	}
	var gl []string
	if r != nil {
		for _, g := range r.G {
			if g[0] != 511 {
				gl = append(gl, tr("{0} keV ({1}% of decays)", prec(g[0], 6), prec(g[1], 4)))
			}
		}
	}
	var g string
	switch {
	case len(gl) > 0:
		g = strings.Join(gl, ", ")
	case r != nil && len(r.G) > 0:
		g = tr("only the 511 keV annihilation photons")
	case r != nil && r.X:
		g = tr("none significant: essentially a pure X-ray emitter")
		if hasMode(n, "A") {
			g = tr("none significant: essentially a pure alpha emitter")
		} else if hasMode(n, "B-") {
			g = tr("none significant: essentially a pure beta emitter")
		}
	case n.Model:
		g = tr("possible; no data in this chart")
	default:
		g = tr("likely, if the daughter is left excited (line data not included for this nuclide)")
	}
	return out, g
}

func relShort(n *Nuc) string {
	r := rad(n)
	var p []string
	for _, x := range n.Modes {
		if x.F < 1e-4 {
			continue
		}
		switch x.M {
		case "A":
			s := "α"
			if r != nil && len(r.A) > 0 {
				s += " " + strconv.FormatFloat(r.A[0], 'f', 2, 64) + " MeV"
			}
			p = append(p, s)
		case "B-":
			s := "β⁻"
			if r != nil && len(r.B) > 0 {
				s += " ≤" + fmtE(r.B[0])
			}
			p = append(p, s)
		case "EC":
			if r != nil && len(r.P) > 0 {
				p = append(p, "β⁺ + 511 keV γ")
			} else {
				p = append(p, "EC/β⁺")
			}
		case "SF":
			p = append(p, tr("fission"))
		}
	}
	if r != nil {
		k := 0
		for _, g := range r.G {
			if g[0] != 511 && k < 2 {
				p = append(p, "γ "+prec(g[0], 6)+" keV")
				k++
			}
		}
		if r.X {
			p = append(p, tr("no strong γ"))
		}
	}
	return strings.Join(p, " · ")
}

func cardLines(n *Nuc) []string {
	if n.cl != nil {
		return n.cl
	}
	r := rad(n)
	var L []string
	q := ""
	if n.Model {
		q = "?"
	}
	if n.HL == INF {
		L = append(L, tr("Stable"))
		if n.HasAb {
			L = append(L, prec(n.Ab, 6)+"%")
		}
	} else {
		L = append(L, hlS(n, true))
		for _, x := range n.Modes {
			if x.F < 1e-4 {
				continue
			}
			lb := ML[x.M]
			switch x.M {
			case "EC":
				lb = "ε"
				if r != nil && len(r.P) > 0 {
					lb = "β⁺"
				}
			case "B-N":
				lb = "βn"
			case "SF":
				lb = "sf"
			}
			e := ""
			if r != nil {
				if x.M == "A" && len(r.A) > 0 {
					e = " " + joinF(r.A, func(v float64) string { return strconv.FormatFloat(v, 'f', 3, 64) })
				} else if x.M == "B-" && len(r.B) > 0 {
					e = " " + joinF(r.B, func(v float64) string { return prec(v, 3) })
				} else if x.M == "EC" && len(r.P) > 0 {
					e = " " + prec(r.P[0], 4)
				}
			}
			s := lb + q + e
			if x.F < 0.995 {
				s += " (" + pct(x.F) + ")"
			}
			L = append(L, s)
		}
		if r != nil && len(r.G) > 0 {
			g := append([][2]float64{}, r.G...)
			sort.Slice(g, func(i, j int) bool { return g[i][1] > g[j][1] })
			var e []string
			for _, x := range g {
				if x[0] != 511 && len(e) < 4 {
					e = append(e, strconv.Itoa(int(math.Round(x[0]))))
				}
			}
			if len(e) > 0 {
				L = append(L, "γ "+strings.Join(e, ", "))
			} else {
				L = append(L, tr("γ 511 (annih.)"))
			}
		} else if r != nil && r.X {
			L = append(L, tr("no γ"))
		} else if !n.Model {
			L = append(L, "γ ?")
		}
		if n.HasAb {
			L = append(L, prec(n.Ab, 6)+"%")
		}
	}
	n.cl = L
	return L
}

/* ---------- chains ---------- */

type Edge struct {
	A, B *Nuc
	M    string
	F    float64
}

type Chain struct {
	Root  *Nuc
	Nodes []*Nuc
	Edges []Edge
	Fis   bool
	MP    []*Nuc
	MS    map[int]int // key -> index on main path
}

func kn(n *Nuc) int { return key(n.Z, n.N) }

func mainPath(n *Nuc) []*Nuc {
	p := []*Nuc{n}
	seen := map[int]bool{kn(n): true}
	c := n
	for !math.IsInf(c.HL, 1) && len(p) < 60 {
		if len(c.Modes) == 0 || c.Modes[0].M == "SF" {
			break
		}
		var m *Mode
		for i := range c.Modes {
			if c.Modes[i].M != "SF" {
				m = &c.Modes[i]
				break
			}
		}
		if m == nil {
			break
		}
		d := dau(c, m.M)
		if d == nil || seen[kn(d)] {
			break
		}
		seen[kn(d)] = true
		p = append(p, d)
		c = d
	}
	return p
}

func chainOf(r *Nuc) *Chain {
	ch := &Chain{Root: r, Nodes: []*Nuc{r}}
	idx := map[int]int{kn(r): 0}
	for i := 0; i < len(ch.Nodes) && len(ch.Nodes) < 160; i++ {
		n := ch.Nodes[i]
		for _, x := range n.Modes {
			if x.F < 1e-5 {
				continue
			}
			if x.M == "SF" {
				ch.Fis = true
				continue
			}
			d := dau(n, x.M)
			if d == nil {
				continue
			}
			k := kn(d)
			if _, ok := idx[k]; !ok {
				idx[k] = len(ch.Nodes)
				ch.Nodes = append(ch.Nodes, d)
			}
			ch.Edges = append(ch.Edges, Edge{n, ch.Nodes[idx[k]], x.M, x.F})
		}
	}
	ch.MP = mainPath(r)
	ch.MS = map[int]int{}
	for i, n := range ch.MP {
		ch.MS[kn(n)] = i
	}
	return ch
}

func stepMode(a, b *Nuc) *Mode {
	for i := range a.Modes {
		if a.Modes[i].M != "SF" && dau(a, a.Modes[i].M) == b {
			return &a.Modes[i]
		}
	}
	return nil
}

func branchText(d *Nuc, ms map[int]int) string {
	p := []*Nuc{d}
	c := d
	for {
		if _, on := ms[kn(c)]; on || math.IsInf(c.HL, 1) || len(p) >= 12 {
			break
		}
		var m string
		for _, x := range c.Modes {
			if x.M != "SF" {
				m = x.M
				break
			}
		}
		if m == "" {
			break
		}
		nx := dau(c, m)
		if nx == nil {
			break
		}
		p = append(p, nx)
		c = nx
	}
	var s []string
	for _, x := range p {
		s = append(s, nm(x))
	}
	out := strings.Join(s, " → ")
	if _, on := ms[kn(c)]; on {
		out += " " + tr("(rejoins the main path)")
	}
	return out
}

func parentsOf(r *Nuc) []*Nuc {
	if PAR == nil {
		PAR = map[int][]*Nuc{}
		for _, p := range ALL {
			for _, x := range p.Modes {
				d, ok := DZ[x.M]
				if x.M == "SF" || x.F < 1e-4 || !ok {
					continue
				}
				k := key(p.Z+d[0], p.N+d[1])
				PAR[k] = append(PAR[k], p)
			}
		}
	}
	l := append([]*Nuc{}, PAR[kn(r)]...)
	sort.Slice(l, func(i, j int) bool {
		if l[i].Model != l[j].Model {
			return !l[i].Model
		}
		return l[i].HL > l[j].HL
	})
	if len(l) > 12 {
		l = l[:12]
	}
	return l
}

func isotopes(z int) []*Nuc {
	var r []*Nuc
	for _, n := range G[z] {
		if n != nil {
			r = append(r, n)
		}
	}
	return r
}

var DEF = map[int]int{1: 3, 6: 14, 19: 40, 27: 60, 38: 90, 43: 99, 53: 131, 55: 137, 61: 147, 82: 210, 84: 210, 86: 222, 88: 226, 90: 232, 92: 238, 93: 237, 94: 239, 95: 241, 98: 252}

func defaultIso(z int) *Nuc {
	if a, ok := DEF[z]; ok && a-z <= NMAX && G[z][a-z] != nil {
		return G[z][a-z]
	}
	iso := isotopes(z)
	var best *Nuc
	for _, x := range iso {
		if !x.Model && !math.IsInf(x.HL, 1) && (best == nil || x.HL > best.HL) {
			best = x
		}
	}
	if best == nil {
		for _, x := range iso {
			if !math.IsInf(x.HL, 1) && (best == nil || x.HL > best.HL) {
				best = x
			}
		}
	}
	if best == nil && len(iso) > 0 {
		best = iso[0]
	}
	return best
}

func parseQuery(q string) *Nuc {
	q = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(q), " ", ""))
	q = strings.ReplaceAll(q, "-", "")
	i := 0
	for i < len(q) && (q[i] < '0' || q[i] > '9') {
		i++
	}
	var el, num string
	if i > 0 {
		el, num = q[:i], q[i:]
	} else {
		j := 0
		for j < len(q) && q[j] >= '0' && q[j] <= '9' {
			j++
		}
		num, el = q[:j], q[j:]
	}
	A, err := strconv.Atoi(num)
	if err != nil || el == "" {
		return nil
	}
	alias := map[string]int{"aluminium": 13, "caesium": 55, "sulphur": 16}
	z, ok := alias[el]
	if !ok {
		z = -1
		for k, s := range SYM {
			if strings.ToLower(s) == el {
				z = k
			}
		}
		if z < 0 {
			for k, s := range NAME {
				if strings.ToLower(strings.ReplaceAll(s, " ", "")) == el {
					z = k
				}
			}
			if z < 0 {
				for k, s := range NAME_EN {
					if strings.ToLower(s) == el {
						z = k
					}
				}
			}
		}
	}
	if z < 0 || A-z < 0 || A-z > NMAX {
		return nil
	}
	return G[z][A-z]
}
