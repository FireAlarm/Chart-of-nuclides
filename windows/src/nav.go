package main

import (
	"fmt"
	"strings"
)

func (a *App) isFav(n *Nuc) bool {
	k := fmt.Sprintf("%d-%d", n.Z, n.N)
	for _, x := range a.S.Favs {
		if x == k {
			return true
		}
	}
	return false
}

func (a *App) toggleFav(n *Nuc) {
	k := fmt.Sprintf("%d-%d", n.Z, n.N)
	var out []string
	found := false
	for _, x := range a.S.Favs {
		if x == k {
			found = true
		} else {
			out = append(out, x)
		}
	}
	if !found {
		out = append([]string{k}, out...)
	}
	a.S.Favs = out
	saveSettings(a.S)
}

func fromKey(k string) *Nuc {
	var z, n int
	if _, err := fmt.Sscanf(k, "%d-%d", &z, &n); err != nil || z < 0 || z > 118 || n < 0 || n > NMAX {
		return nil
	}
	return G[z][n]
}

func (a *App) copyText(n *Nuc) string {
	l := []string{nm(n) + " (" + NAME[n.Z] + ")", fmt.Sprintf("Z = %d, N = %d, A = %d", n.Z, n.N, n.A), tr("Half-life: {0}", hlS(n, false))}
	for _, m := range n.Modes {
		s := tr("Decay:") + " " + ML[m.M] + " " + pct(m.F)
		if d := dau(n, m.M); d != nil && m.M != "SF" {
			s += " → " + nm(d)
		}
		l = append(l, s)
	}
	ems, g := emis(n)
	for _, e := range ems {
		l = append(l, e.Label+": "+e.Text)
	}
	if g != "" {
		l = append(l, "γ: "+g)
	}
	return strings.Join(l, "\r\n")
}

func (a *App) paintDrawer(c Canvas) {
	// backdrop closes the drawer
	c.Fill(0, 0, 0, 0, 0)
	a.addHit(0, 0, a.W, a.H, func() { a.drawer = false })
	w := mini(a.d(320), a.W*85/100)
	c.Fill(0, 0, w, a.H, a.T.Bg)
	c.Fill(w, 0, a.d(3), a.H, a.T.Ink)
	a.addHit(0, 0, w, a.H, func() {})
	hh := a.tb()
	c.Fill(0, 0, w, hh, a.T.Band)
	ft := a.font(18, 700)
	c.Text(a.d(18), (hh-ft.Px)/2, tr("Chart of nuclides"), a.T.BandInk, ft)
	f := a.font(17, 600)
	y := hh
	items := append(append([]string{}, TABNAMES...), tr("Simple view"))
	for i, l := range items {
		i := i
		ih := a.d(48)
		if a.tab == i {
			c.Fill(0, y, a.d(4), ih, a.T.Acc)
		}
		c.Text(a.d(20), y+(ih-f.Px)/2, l, a.T.Ink, f)
		c.Line(0, y+ih, w, y+ih, a.T.Line, 1, false)
		a.addHit(0, y, w, ih, func() { a.drawer = false; a.setTab(i) })
		y += ih
	}
	chips := func(title string, keys []string) {
		y += a.d(16)
		c.Text(a.d(18), y, title, a.T.Mute, a.font(14, 600))
		y += a.d(26)
		x := a.d(18)
		fc := a.font(14, 600)
		any := false
		for _, k := range keys {
			n := fromKey(k)
			if n == nil {
				continue
			}
			any = true
			l := nm(n)
			cw := c.TW(l, fc) + a.d(20)
			if x+cw > w-a.d(12) {
				x = a.d(18)
				y += a.d(40)
			}
			c.Frame(x, y, cw, a.d(34), mix(a.T.Bg, a.T.Ink, 0.4), 1)
			c.Text(x+a.d(10), y+(a.d(34)-fc.Px)/2-1, l, a.T.Ink, fc)
			nn := n
			a.addHit(x, y, cw, a.d(34), func() { a.drawer = false; a.setTab(TabChart); a.pick(nn, true) })
			x += cw + a.d(6)
		}
		if !any {
			c.Text(a.d(18), y+a.d(6), tr("None yet"), a.T.Mute, a.font(14, 400))
		}
		y += a.d(42)
	}
	chips(tr("Saved"), a.S.Favs)
	chips(tr("Recent"), a.S.Recent)
	y += a.d(4)
	c.Line(0, y, w, y, a.T.Line, 1, false)
	ih := a.d(48)
	c.Text(a.d(20), y+(ih-f.Px)/2, tr("Settings…"), a.T.Ink, f)
	a.addHit(0, y, w, ih, func() {
		a.drawer = false
		m := a.Menus()
		a.popup, a.popX, a.popY = append(append([]MenuItem{}, m[2].Sub...), MenuItem{Sep: true}, MenuItem{Label: tr("View options"), Sub: m[1].Sub}, MenuItem{Label: tr("Language"), Sub: m[3].Sub}), a.d(20), y+ih
	})
}
