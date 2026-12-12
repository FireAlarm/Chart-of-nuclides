package main

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

var catZ = map[string][]int{"alkali": {3, 11, 19, 37, 55, 87}, "alkaline": {4, 12, 20, 38, 56, 88}, "noble": {2, 10, 18, 36, 54, 86, 118}, "halogen": {9, 17, 35, 53, 85, 117}, "nonmetal": {1, 6, 7, 8, 15, 16, 34}, "metalloid": {5, 14, 32, 33, 51, 52}, "post": {13, 31, 49, 50, 81, 82, 83, 84, 113, 114, 115, 116}}

func catOf(z int) Cat {
	k := "transition"
	switch {
	case z >= 57 && z <= 71:
		k = "lanthanide"
	case z >= 89 && z <= 103:
		k = "actinide"
	default:
		for kk, l := range catZ {
			if contains(l, z) {
				k = kk
			}
		}
	}
	for _, c := range CATS {
		if c.Key == k {
			return c
		}
	}
	return CATS[2]
}

func stabOf(z int) Cat {
	if STZ[z] {
		return STABS[0]
	}
	for _, n := range G[z] {
		if n != nil && n.HasAb {
			return STABS[1]
		}
	}
	return STABS[2]
}

func (a *App) elCol(z int) uint32 {
	if a.S.Scm == "stab" {
		return stabOf(z).C
	}
	return catOf(z).C
}

var simEl = 26

func (a *App) paintSimple(c Canvas, x0, y, cw int) int {
	c.Text(x0, y, tr("Elements"), a.Head, a.font(30, 700))
	bx := x0 + cw
	for _, o := range [][2]string{{"stab", tr("By stability")}, {"cat", tr("By group")}} {
		k := o[0]
		w := c.TW(o[1], a.font(14, 600)) + a.d(26)
		bx -= w
		a.button(c, bx, y+a.d(4), o[1], false, a.S.Scm == k, func() { a.S.Scm = k; saveSettings(a.S) })
	}
	y += a.d(52)
	// layout: table left, details right when wide
	wide := cw >= a.d(1000)
	tw := cw
	if wide {
		tw = cw * 64 / 100
	}
	cs := tw / 18
	fz := Font{maxi(a.d(9), cs/6), 400}
	fs := Font{maxi(a.d(12), cs*38/100), 700}
	fn := Font{maxi(a.d(8), cs/7), 400}
	for Z := 1; Z <= 118; Z++ {
		r, col := ptPos(Z)
		rr := float64(r - 1)
		if r >= 9 {
			rr = float64(r-2) + 0.35
		}
		tx := x0 + (col-1)*cs
		ty := y + int(rr*float64(cs))
		bg := a.elCol(Z)
		ink := inkOn(bg)
		c.Fill(tx+1, ty+1, cs-2, cs-2, bg)
		c.Frame(tx+1, ty+1, cs-2, cs-2, mix(bg, 0, 0.25), 1)
		pad := maxi(a.d(3), cs/14)
		c.Text(tx+pad, ty+pad, strconv.Itoa(Z), ink, fz)
		c.Text(tx+pad, ty+cs-pad-fs.Px-fn.Px-a.d(2), SYM[Z], ink, fs)
		if cs >= a.d(50) {
			c.Text(tx+pad, ty+cs-pad-fn.Px, fitT(c, NAME[Z], fn, cs-2*pad), ink, fn)
		}
		if Z == simEl {
			c.Frame(tx-1, ty-1, cs+2, cs+2, a.T.Ink, a.d(3))
		}
		zz := Z
		a.addHit(tx, ty, cs, cs, func() { simEl = zz })
	}
	tableEnd := y + int(9.45*float64(cs)) + a.d(10)
	// legend
	lx, ly := x0, tableEnd
	list := CATS
	if a.S.Scm == "stab" {
		list = STABS
	}
	fl := a.font(13, 400)
	for _, ct := range list {
		w := a.d(13) + a.d(6) + c.TW(ct.Name, fl) + a.d(16)
		if lx+w > x0+tw {
			lx = x0
			ly += a.d(22)
		}
		a.swatch(c, lx, ly, ct.C, ct.Name, fl)
		lx += w
	}
	ly += a.d(34)
	px, py, pw := x0, ly, cw
	if wide {
		px, py, pw = x0+tw+a.d(24), y, cw-tw-a.d(24)
	}
	end := a.simInfo(c, px, py, pw)
	return maxi(end, ly)
}

func (a *App) simInfo(c Canvas, x, y, w int) int {
	z := simEl
	iso := isotopes(z)
	var st, nat []*Nuc
	ev := 0
	var longest *Nuc
	for _, n := range iso {
		if n.HL == INF {
			st = append(st, n)
		}
		if !n.Model {
			ev++
			if !math.IsInf(n.HL, 1) && (longest == nil || n.HL > longest.HL) {
				longest = n
			}
		}
		if n.HasAb {
			nat = append(nat, n)
		}
	}
	sort.Slice(nat, func(i, j int) bool { return nat[i].Ab > nat[j].Ab })
	top := y
	c.Fill(x, y, w, a.d(3), a.T.Ink)
	y += a.d(16)
	ts := a.d(78)
	col := a.elCol(z)
	c.Fill(x+a.d(14), y, ts, ts, col)
	c.Frame(x+a.d(14), y, ts, ts, mix(col, 0, 0.25), 1)
	fz := a.font(13, 500)
	fs := a.font(30, 700)
	ink := inkOn(col)
	zs := strconv.Itoa(z)
	c.Text(x+a.d(14)+(ts-c.TW(zs, fz))/2, y+a.d(10), zs, ink, fz)
	c.Text(x+a.d(14)+(ts-c.TW(SYM[z], fs))/2, y+a.d(30), SYM[z], ink, fs)
	c.Text(x+a.d(14)+ts+a.d(16), y+a.d(14), NAME[z], a.Head, a.font(28, 700))
	c.Text(x+a.d(14)+ts+a.d(16), y+a.d(52), stabOf(z).Name, a.T.Mute, a.font(14, 400))
	y += ts + a.d(16)
	stl := tr("none")
	if len(st) > 0 {
		var as []string
		for _, n := range st {
			as = append(as, strconv.Itoa(n.A))
		}
		stl = fmt.Sprintf("%d (%s)", len(st), strings.Join(as, ", "))
	}
	common := "—"
	lab := tr("Longest-lived isotope")
	if len(nat) > 0 {
		lab = tr("Most common isotope")
		common = fmt.Sprintf("%s (%s%%)", nm(nat[0]), prec(nat[0].Ab, 6))
	} else if longest != nil {
		common = nm(longest) + " (" + hlS(longest, false) + ")"
	}
	avg := "— " + tr("(not found in nature)")
	if len(nat) > 0 {
		s, t := 0.0, 0.0
		for _, n := range nat {
			s += float64(n.A) * n.Ab
			t += n.Ab
		}
		avg = strconv.FormatFloat(s/t, 'f', 2, 64) + " " + tr("(weighted by natural abundance)")
	}
	rows := [][2]string{{tr("Atomic number"), zs}, {tr("Group"), catOf(z).Name}, {tr("Stable isotopes"), stl}, {tr("Isotopes with measured data"), strconv.Itoa(ev)}, {tr("Isotopes in this chart"), strconv.Itoa(len(iso)) + " " + tr("(incl. estimates)")}, {lab, common}, {tr("Average mass number"), avg}}
	f := a.font(15, 400)
	fl := a.font(14, 500)
	lw := w * 42 / 100
	ix := x + a.d(14)
	iw := w - a.d(28)
	for _, r := range rows {
		h1 := a.paraH(c, r[0], fl, lw-a.d(10))
		h2 := a.paraH(c, r[1], f, iw-lw)
		a.para(c, ix, y+a.d(6), lw-a.d(10), r[0], fl, a.T.Mute)
		a.para(c, ix+lw, y+a.d(6), iw-lw, r[1], f, a.T.Ink)
		y += maxi(h1, h2) + a.d(12)
		c.Line(ix, y, ix+iw, y, a.T.Line, 1, false)
	}
	y += a.d(14)
	if len(nat) > 0 {
		y = a.section(c, ix, y, iw, tr("Natural mix"), 18)
		for _, n := range nat {
			st := tr("stable")
			if n.HL != INF {
				st = hlS(n, true)
			}
			y = a.barRow(c, ix, y, iw, nm(n), math.Max(0.01, n.Ab/100), col, prec(n.Ab, 6)+"%", st)
		}
		y += a.d(8)
	}
	best := longest
	if len(nat) > 0 {
		best = nat[0]
	}
	if best == nil && len(iso) > 0 {
		best = iso[0]
	}
	bb := best
	bx := ix
	bx += a.button(c, bx, y, tr("Open in full chart"), true, false, func() { a.setTab(TabChart); a.pick(bb, true) }) + a.d(8)
	a.button(c, bx, y, tr("Decay chain"), false, false, func() { a.setTab(TabChains); a.chooseEl(z, bb) })
	y += a.d(48)
	c.Frame(x, top, w, y-top, a.T.Line, 1)
	return y
}
