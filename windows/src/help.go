package main

import (
	"fmt"
	"math"
	"strconv"
)

func nucNote(n *Nuc) [2]string {
	t := tr("{0} protons and {1} neutrons.", n.Z, n.N) + " "
	if n.HL == INF {
		if n.HasAb {
			t += tr("Stable, making up {0}% of natural {1}.", prec(n.Ab, 6), lower(NAME[n.Z]))
		} else {
			t += tr("Stable.")
		}
	} else {
		m := n.Modes[0].M
		if d := dau(n, m); d != nil {
			t += tr("Half-life {0}; decays mainly by {1} to {2}.", hlS(n, false), ML[m], nm(d))
		} else {
			t += tr("Half-life {0}; decays mainly by {1}.", hlS(n, false), ML[m])
		}
	}
	if contains(MAGIC, n.Z) && contains(MAGIC, n.N) {
		t += " " + tr("Doubly magic.")
	}
	t += " " + tr("The square's color shows its main decay mode.")
	return [2]string{nm(n) + " (" + NAME[n.Z] + ")", t}
}

func lower(s string) string {
	b := []byte(s)
	if len(b) > 0 && b[0] >= 'A' && b[0] <= 'Z' {
		b[0] += 32
	}
	return string(b)
}

// fig is a tiny scaled drawing context for the help pictures.
type fig struct {
	a      *App
	c      Canvas
	ox, oy float64
	k      float64
}

func (f fig) X(v float64) int { return int(f.ox + v*f.k) }
func (f fig) Y(v float64) int { return int(f.oy + v*f.k) }
func (f fig) S(v float64) int { return int(math.Round(v * f.k)) }
func (f fig) font(px float64, w int) Font {
	return Font{maxi(9, int(px*f.k)), w}
}

func (f fig) hot(x, y, w, h float64, key string) {
	a := f.a
	k := key
	a.addHit(f.X(x), f.Y(y), f.S(w), f.S(h), func() { a.fig = k })
	if a.fig == key {
		f.c.RoundFrame(f.X(x)-2, f.Y(y)-2, f.S(w)+4, f.S(h)+4, f.S(6), a.T.Acc, maxi(2, f.S(3)))
	}
}

func (f fig) text(x, y float64, s string, col uint32, fn Font, center bool) {
	xx := f.X(x)
	if center {
		xx -= f.c.TW(s, fn) / 2
	}
	f.c.Text(xx, f.Y(y)-fn.Px, s, col, fn)
}

func (f fig) arrow(x1, y1, x2, y2 float64, col uint32, wd float64, dash bool, key string) {
	a := f.a
	if a.fig == key {
		col = a.T.Acc
		wd += 2
	}
	a.arrow(f.c, f.ox+x1*f.k, f.oy+y1*f.k, f.ox+x2*f.k, f.oy+y2*f.k, col, maxi(1, f.S(wd)), dash, 11*f.k)
	// hit area: small boxes along the arrow
	for t := 0.15; t <= 0.85; t += 0.14 {
		x := x1 + (x2-x1)*t
		y := y1 + (y2-y1)*t
		k := key
		a.addHit(f.X(x-8), f.Y(y-8), f.S(16), f.S(16), func() { a.fig = k })
	}
}

func (a *App) figChart(c Canvas, ox, oy, w int) int {
	f := fig{a, c, float64(ox), float64(oy), float64(w) / 410}
	cs, L, Tp := 58.0, 40.0, 10.0
	n0, z1, cols, rows := 124, 84, 5, 5
	X := func(N int) float64 { return L + float64(N-n0)*cs }
	Y := func(Z int) float64 { return Tp + float64(z1-Z)*cs }
	for Z := z1; Z > z1-rows; Z-- {
		for N := n0; N < n0+cols; N++ {
			n := G[Z][N]
			if n == nil {
				continue
			}
			col := a.colc(n)
			tc := n.ct
			if n.Model {
				col = mix(a.T.Card, col, 0.6)
				tc = a.T.Ink
			}
			key := "n:" + strconv.Itoa(Z) + "-" + strconv.Itoa(N)
			c.Round(f.X(X(N)+3), f.Y(Y(Z)+3), f.S(cs-6), f.S(cs-6), f.S(5), col)
			f.text(X(N)+cs/2, Y(Z)+cs*0.48, SYM[Z]+"-"+strconv.Itoa(n.A), tc, f.font(12, 600), true)
			f.text(X(N)+cs/2, Y(Z)+cs*0.75, hl1(n), tc, f.font(9.5, 400), true)
			f.hot(X(N)+3, Y(Z)+3, cs-6, cs-6, key)
		}
	}
	yr, xc := Y(82), X(126)
	right := X(n0 + cols)
	bot := Y(z1-rows+1) + cs
	lc := a.T.Ink
	for _, yy := range []float64{yr, yr + cs} {
		c.Line(f.X(L), f.Y(yy), f.X(right), f.Y(yy), lc, 1, true)
	}
	for _, xx := range []float64{xc, xc + cs} {
		c.Line(f.X(xx), f.Y(Tp), f.X(xx), f.Y(bot), lc, 1, true)
	}
	f.arrow(X(126)+cs*0.3, Y(84)+cs*0.75, X(124)+cs*0.72, Y(82)+cs*0.28, arrowC(a.MC["A"]), 3, false, "aarrow")
	f.arrow(X(127)+cs*0.25, Y(81)+cs*0.25, X(126)+cs*0.78, Y(82)+cs*0.78, arrowC(a.MC["B-"]), 3, false, "barrow")
	R := right + 6
	fl := f.font(12, 400)
	f.text(R+6, yr-8, tr("magic Z"), a.T.Mute, fl, false)
	f.hot(R-2, yr-24, 70, 22, "magic")
	c.Line(f.X(R), f.Y(yr+4), f.X(R), f.Y(yr+cs-4), lc, maxi(1, f.S(2)), false)
	f.text(R+6, yr+cs/2+5, tr("isotopes"), a.T.Ink, fl, false)
	f.hot(R-2, yr, 70, cs, "iso")
	c.Line(f.X(xc+4), f.Y(bot+12), f.X(xc+cs-4), f.Y(bot+12), lc, maxi(1, f.S(2)), false)
	f.text(xc+cs/2, bot+32, tr("isotones"), a.T.Ink, fl, true)
	f.hot(xc, bot+16, cs, 22, "isot")
	f.text(L+cs*1.2, bot+32, tr("N (neutrons) →"), a.T.Ink, fl, true)
	f.hot(L, bot+16, cs*2.4, 22, "n")
	f.text(4, Tp+float64(rows)*cs/2, "Z ↑", a.T.Ink, fl, false)
	f.hot(0, Tp+float64(rows)*cs/2-20, 34, 30, "z")
	return oy + f.S(bot+44)
}

func (a *App) figCard(c Canvas, ox, oy, w int) int {
	gap := a.d(10)
	bw := int(float64(w-gap) * 0.58)
	sw := w - gap - bw
	card := func(n *Nuc, x, y, cw int, big bool) int {
		lines := cardLines(n)
		fh := a.font(15, 700)
		fl := a.font(12, 400)
		if big {
			fh, fl = a.font(22, 700), a.font(16, 400)
		}
		lh := int(float64(fl.Px) * 1.4)
		h := a.d(16) + int(float64(fh.Px)*1.4) + len(lines)*lh + a.d(10)
		if big && h < cw {
			h = cw
		}
		col := a.colc(n)
		tc := n.ct
		if n.Model {
			col = mix(a.T.Card, col, 0.7)
			tc = a.T.Ink
		}
		bg := "c-col"
		if n.Model {
			bg = "c-model"
		} else if n.HL == INF {
			bg = "c-stable"
		}
		c.Round(x, y, cw, h, a.d(8), col)
		a.addHit(x, y, cw, h, func() { a.fig = bg })
		if a.fig == bg {
			c.RoundFrame(x-3, y-3, cw+6, h+6, a.d(9), a.T.Acc, a.d(3))
		}
		px := x + a.d(12)
		yy := y + a.d(10)
		hd := SYM[n.Z] + " " + strconv.Itoa(n.A)
		a.figLine(c, px, yy, hd, fh, tc, "c-head")
		yy += int(float64(fh.Px) * 1.4)
		for i, t := range lines {
			k := "c-hl"
			switch {
			case i == 0 && n.Model:
				k = "c-model"
			case i == 0 && n.HL != INF:
				k = "c-hl"
			case t == tr("Stable") || (n.HL == INF):
				k = "c-stable"
			case len(t) > 0 && (t[0] >= '0' && t[0] <= '9'):
				k = "c-ab"
			case (len(t) >= 2 && t[:2] == "γ") || t == tr("no γ"):
				k = "c-g"
			default:
				k = "c-dec"
				if n.Model {
					k = "c-model"
				}
			}
			ff := fl
			if i == 0 {
				ff = Font{fl.Px, 600}
			}
			a.figLine(c, px, yy, t, ff, tc, k)
			yy += lh
		}
		return y + h
	}
	e1 := card(G[92][143], ox, oy, bw, true)
	y2 := card(G[82][126], ox+bw+gap, oy, sw, false)
	y3 := card(G[91][144], ox+bw+gap, y2+gap, sw, false)
	return maxi(e1, y3)
}

func (a *App) figLine(c Canvas, x, y int, t string, f Font, col uint32, key string) {
	w := c.TW(t, f)
	c.Text(x, y, t, col, f)
	k := key
	a.addHit(x-a.d(3), y-a.d(2), w+a.d(6), f.Px+a.d(6), func() { a.fig = k })
	if a.fig == key {
		c.RoundFrame(x-a.d(4), y-a.d(3), w+a.d(8), f.Px+a.d(8), a.d(4), a.T.Acc, a.d(2))
	}
}

func (a *App) figChain(c Canvas, ox, oy, w int) int {
	f := fig{a, c, float64(ox), float64(oy), float64(w) / 300}
	cs, L, Tp := 64.0, 34.0, 10.0
	n0, z1 := 126, 84
	X := func(N int) float64 { return L + float64(N-n0)*cs }
	Y := func(Z int) float64 { return Tp + float64(z1-Z)*cs }
	ins := 9.0
	for Z := z1; Z >= 81; Z-- {
		for N := n0; N < n0+4; N++ {
			c.Frame(f.X(X(N)), f.Y(Y(Z)), f.S(cs), f.S(cs), a.T.Line, 1)
		}
	}
	c.RoundFrame(f.X(X(129)+ins-5), f.Y(Y(83)+ins-5), f.S(cs-2*ins+10), f.S(cs-2*ins+10), f.S(9), a.T.Acc, maxi(2, f.S(3)))
	f.hot(X(129)+ins-7, Y(83)+ins-7, cs-2*ins+14, 6, "ch-ring")
	type nd struct {
		Z, N, i int
		k       string
	}
	nodes := []nd{{83, 129, 1, ""}, {84, 128, 2, ""}, {82, 126, 3, "ch-end"}, {81, 127, 0, ""}}
	ctr := func(Z, N int) (float64, float64) { return X(N) + cs/2, Y(Z) + cs/2 }
	sh := func(z1_, n1_, z2_, n2_ int) (float64, float64, float64, float64) {
		ax, ay := ctr(z1_, n1_)
		bx, by := ctr(z2_, n2_)
		dx, dy := bx-ax, by-ay
		l := math.Hypot(dx, dy)
		o := (cs/2-ins)*1.42 + 2
		return ax + dx/l*o, ay + dy/l*o, bx - dx/l*o, by - dy/l*o
	}
	for _, n := range nodes {
		nu := G[n.Z][n.N]
		col := a.colc(nu)
		c.Round(f.X(X(n.N)+ins), f.Y(Y(n.Z)+ins), f.S(cs-2*ins), f.S(cs-2*ins), f.S(6), col)
		f.text(X(n.N)+cs/2, Y(n.Z)+cs*0.5, nm(nu), nu.ct, f.font(11, 600), true)
		f.text(X(n.N)+cs/2, Y(n.Z)+cs*0.72, hl1(nu), nu.ct, f.font(9, 400), true)
		k := n.k
		if k == "" {
			k = "n:" + strconv.Itoa(n.Z) + "-" + strconv.Itoa(n.N)
		}
		f.hot(X(n.N)+ins, Y(n.Z)+ins, cs-2*ins, cs-2*ins, k)
	}
	x1, y1, x2, y2 := sh(83, 129, 84, 128)
	f.arrow(x1, y1, x2, y2, arrowC(a.MC["B-"]), 4, false, "ch-main")
	x1, y1, x2, y2 = sh(84, 128, 82, 126)
	f.arrow(x1, y1, x2, y2, arrowC(a.MC["A"]), 4, false, "ch-main")
	x1, y1, x2, y2 = sh(83, 129, 81, 127)
	f.arrow(x1, y1, x2, y2, arrowC(a.MC["A"]), 2, true, "ch-branch")
	x1, y1, x2, y2 = sh(81, 127, 82, 126)
	f.arrow(x1, y1, x2, y2, arrowC(a.MC["B-"]), 2, true, "ch-branch")
	lab := func(x, y float64, t string) {
		c.Round(f.X(x-24), f.Y(y-9), f.S(48), f.S(18), f.S(4), a.T.Bg)
		c.RoundFrame(f.X(x-24), f.Y(y-9), f.S(48), f.S(18), f.S(4), a.T.Mute, 1)
		f.text(x, y+5, t, a.T.Ink, f.font(10.5, 500), true)
		f.hot(x-24, y-9, 48, 18, "ch-pct")
	}
	m1x, m1y := ctr(83, 129)
	m2x, m2y := ctr(84, 128)
	m3x, m3y := ctr(81, 127)
	lab((m1x+m2x)/2+42, (m1y+m2y)/2-22, "64.1%")
	lab((m1x+m3x)/2+20, (m1y+m3y)/2+8, "35.9%")
	for _, n := range nodes {
		if n.i == 0 {
			continue
		}
		bx, by := X(n.N)+ins, Y(n.Z)+ins
		c.Circle(f.X(bx), f.Y(by), f.S(9), a.T.Bg, a.T.Ink)
		f.text(bx, by+4, strconv.Itoa(n.i), a.T.Ink, f.font(10, 700), true)
		f.hot(bx-9, by-9, 18, 18, "ch-badge")
	}
	return oy + f.S(Tp+4*cs+10)
}

func (a *App) paintHelp(c Canvas, x0, y, cw int) int {
	fb := a.font(16, 400)
	tw := mini(cw, a.d(860))
	i := 0
	// title + intro
	for ; i < len(HELP) && HELP[i].K != "h3"; i++ {
		b := HELP[i]
		if b.K == "h2" {
			c.Text(x0, y, untag(tr(b.A)), a.Head, a.font(30, 700))
			y += a.d(50)
		} else {
			y = a.para(c, x0, y, tw, untag(tr(b.A)), fb, a.T.Ink) + a.d(10)
		}
	}
	// pictures
	y = a.section(c, x0, y, cw, tr("Click to explore"), 22)
	y = a.para(c, x0, y, cw, tr("Click any square, arrow, label or line in these pictures to see what it is."), a.font(14, 400), a.T.Mute) + a.d(8)
	cols := 3
	if cw < a.d(980) {
		cols = 1
	}
	gap := a.d(12)
	fw := (cw - (cols-1)*gap) / cols
	if cols == 1 {
		fw = mini(cw, a.d(560))
	}
	titles := []string{tr("A piece of the chart"), tr("Anatomy of a card (zoomed-in view)"), tr("Reading a decay chain")}
	draws := []func(Canvas, int, int, int) int{a.figChart, a.figCard, a.figChain}
	rowY := y
	maxY := y
	pad := a.d(12)
	for k := 0; k < 3; k++ {
		fx := x0 + (k%cols)*(fw+gap)
		fy := rowY
		if cols == 1 {
			fy = maxY
		}
		// measure by drawing onto the card after the background: draw bg large, then content
		h := a.figHeight(k, fw-2*pad) + a.d(40) + pad
		a.box(c, fx, fy, fw, h)
		c.Text(fx+pad, fy+pad, titles[k], a.T.Ink, a.font(15, 700))
		draws[k](c, fx+pad, fy+pad+a.d(28), fw-2*pad)
		if fy+h > maxY {
			maxY = fy + h + gap
		}
	}
	y = maxY + a.d(4)
	// explanation box
	var ex [2]string
	if a.fig == "" {
		ex = [2]string{tr("Click something above"), tr("to see what it means.")}
	} else if len(a.fig) > 2 && a.fig[:2] == "n:" {
		var z, n int
		fmt.Sscanf(a.fig[2:], "%d-%d", &z, &n)
		ex = nucNote(G[z][n])
	} else {
		ex = HK[a.fig]
		ex = [2]string{tr(ex[0]), tr(ex[1])}
	}
	inner := cw - a.d(32)
	eh := a.d(20) + a.d(26) + a.paraH(c, ex[1], fb, inner) + a.d(6)
	c.Fill(x0, y, cw, eh, a.T.Bg)
	c.Frame(x0, y, cw, eh, a.T.Ink, a.d(2))
	c.Text(x0+a.d(16), y+a.d(12), ex[0], a.T.Ink, a.font(16, 700))
	a.para(c, x0+a.d(16), y+a.d(38), inner, ex[1], fb, a.T.Ink)
	y += eh + a.d(20)

	// rest of the help text
	termW := a.d(210)
	if cw < a.d(700) {
		termW = 0
	}
	var shields []string
	flush := func() {
		if len(shields) == 0 {
			return
		}
		n := len(shields)
		bw := (cw - (n-1)*a.d(8)) / n
		for j, s := range shields {
			bx := x0 + j*(bw+a.d(8))
			a.box(c, bx, y, bw, a.d(46))
			a.para(c, bx+a.d(10), y+a.d(6), bw-a.d(20), s, a.font(13, 500), a.T.Ink)
		}
		y += a.d(56)
		shields = nil
	}
	for ; i < len(HELP); i++ {
		b := HELP[i]
		if b.K != "shield" {
			flush()
		}
		switch b.K {
		case "h3":
			y += a.d(20)
			y = a.section(c, x0, y, cw, untag(tr(b.A)), 22) + a.d(4)
		case "h4":
			y += a.d(6)
			c.Text(x0, y, untag(tr(b.A)), a.Head, a.font(17, 700))
			y += a.d(28)
		case "p":
			y = a.para(c, x0, y, tw, untag(tr(b.A)), fb, a.T.Ink) + a.d(10)
		case "dt":
			ft := a.font(16, 600)
			if termW > 0 {
				y1 := a.para(c, x0, y, termW-a.d(16), untag(tr(b.A)), ft, a.T.Ink)
				y2 := a.para(c, x0+termW, y, tw-termW, untag(tr(b.B)), fb, a.T.Ink)
				y = maxi(y1, y2) + a.d(10)
			} else {
				y = a.para(c, x0, y, tw, untag(tr(b.A)), ft, a.T.Ink)
				y = a.para(c, x0, y, tw, untag(tr(b.B)), fb, a.T.Ink) + a.d(10)
			}
		case "shield":
			shields = append(shields, untag(tr(b.A)))
		}
	}
	flush()
	return y
}

func (a *App) figHeight(k, w int) int {
	switch k {
	case 0:
		return int(float64(w) / 410 * 344)
	case 1:
		bw := int(float64(w-a.d(10)) * 0.58)
		return maxi(bw, a.d(250))
	}
	return int(float64(w) / 300 * (10 + 4*64 + 10))
}
