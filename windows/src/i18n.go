package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"strings"
)

// Translations live in lang/<code>.json (the same files the web version uses).
// Each file has "m": a map from the English text to the translated text, and
// "el": the 119 element names (index 0 is the neutron). English text that has
// no entry is shown as it is.

//go:embed lang/*.json
var langFS embed.FS

var LANGS = [][2]string{
	{"en", "English (US)"}, {"en-GB", "English (UK)"}, {"fr", "Français"}, {"de", "Deutsch"},
	{"es", "Español"}, {"pt", "Português (Brasil)"}, {"it", "Italiano"}, {"nl", "Nederlands"},
	{"pl", "Polski"}, {"ru", "Русский"}, {"uk", "Українська"}, {"ja", "日本語"},
	{"zh", "简体中文"}, {"ko", "한국어"},
}

// SysLang is set by the platform layer from the user's Windows language (e.g. "de-DE").
var SysLang = "en-US"

var (
	curLang = "en"
	trM     = map[string]string{}
	NAME_EN = append([]string(nil), NAME...)
	mlEN    = copyMap(ML)
	mxEN    = copyMap(MX)
	eolEN   = copyMap(EOL)
)

func copyMap(m map[string]string) map[string]string {
	o := map[string]string{}
	for k, v := range m {
		o[k] = v
	}
	return o
}

// langFor turns a setting ("auto" or a code) into one of the LANGS codes.
func langFor(set string) string {
	if set != "" && set != "auto" {
		for _, l := range LANGS {
			if l[0] == set {
				return set
			}
		}
	}
	c := strings.ToLower(SysLang)
	for _, p := range []string{"en-gb", "en-au", "en-nz", "en-ie", "en-in", "en-za"} {
		if strings.HasPrefix(c, p) {
			return "en-GB"
		}
	}
	p := strings.SplitN(c, "-", 2)[0]
	for _, l := range LANGS {
		if l[0] == p {
			return p
		}
	}
	return "en"
}

func setLang(code string) {
	curLang, trM = "en", map[string]string{}
	NAME = NAME_EN
	if code != "en" {
		if b, err := langFS.ReadFile("lang/" + code + ".json"); err == nil {
			var j struct {
				M  map[string]string `json:"m"`
				El []string          `json:"el"`
			}
			if json.Unmarshal(b, &j) == nil {
				curLang, trM = code, j.M
				if trM == nil {
					trM = map[string]string{}
				}
				if len(j.El) == len(NAME_EN) {
					NAME = j.El
				}
			}
		}
	}
	for k, v := range mlEN {
		ML[k] = tr(v)
	}
	for k, v := range mxEN {
		MX[k] = tr(v)
	}
	for k, v := range eolEN {
		EOL[k] = tr(v)
	}
	for _, n := range ALL {
		n.cl, n.vt, n.h1 = nil, nil, ""
	}
	for _, n := range xtra {
		n.cl, n.vt, n.h1 = nil, nil, ""
	}
}

// isCJK reports whether the current language needs a CJK font.
func isCJK() bool { return curLang == "ja" || curLang == "zh" || curLang == "ko" }

func fillA(t string, a []any) string {
	if len(a) == 0 || !strings.Contains(t, "{") {
		return t
	}
	var b strings.Builder
	for i := 0; i < len(t); i++ {
		if t[i] == '{' && i+2 < len(t) && t[i+1] >= '0' && t[i+1] <= '9' && t[i+2] == '}' {
			k := int(t[i+1] - '0')
			if k < len(a) {
				b.WriteString(fmt.Sprint(a[k]))
			}
			i += 2
			continue
		}
		b.WriteByte(t[i])
	}
	return b.String()
}

// recKeys, when not nil, records every key looked up (used by the tests to list strings).
var recKeys map[string]bool

// tr translates s and fills {0}, {1}, ... with a.
func tr(s string, a ...any) string {
	if recKeys != nil {
		recKeys[s] = true
	}
	t, ok := trM[s]
	if !ok || t == "" {
		t = s
	}
	return fillA(t, a)
}

func plIdx(n int) int {
	if n < 0 {
		n = -n
	}
	t, h := n%10, n%100
	switch curLang {
	case "ja", "zh", "ko":
		return 0
	case "fr", "pt":
		if n < 2 {
			return 0
		}
		return 1
	case "ru", "uk":
		if t == 1 && h != 11 {
			return 0
		}
		if t >= 2 && t <= 4 && (h < 12 || h > 14) {
			return 1
		}
		return 2
	case "pl":
		if n == 1 {
			return 0
		}
		if t >= 2 && t <= 4 && (h < 12 || h > 14) {
			return 1
		}
		return 2
	}
	if n == 1 {
		return 0
	}
	return 1
}

// trn picks a plural form. s holds the English forms "one|other"; {0} is n.
func trn(s string, n int, a ...any) string {
	if recKeys != nil {
		recKeys[s] = true
	}
	t, ok := trM[s]
	idx := plIdx(n)
	if !ok || t == "" {
		t = s
		idx = 1
		if n == 1 {
			idx = 0
		}
	}
	f := strings.Split(t, "|")
	if idx >= len(f) {
		idx = len(f) - 1
	}
	return fillA(f[idx], append([]any{n}, a...))
}

// andList joins items as "a, b and c".
func andList(l []string) string {
	if len(l) < 2 {
		return strings.Join(l, "")
	}
	return strings.Join(l[:len(l)-1], ", ") + " " + tr("and") + " " + l[len(l)-1]
}

// untag removes <b>…</b> style markup that the shared (web) strings carry.
func untag(s string) string {
	if !strings.Contains(s, "<") {
		return s
	}
	var b strings.Builder
	in := false
	for _, r := range s {
		switch {
		case r == '<':
			in = true
		case r == '>' && in:
			in = false
		case !in:
			b.WriteRune(r)
		}
	}
	return b.String()
}

var tabEN map[*string]string

// tablePtrs lists the display names held in the option tables, so they can be
// switched to the current language in place.
func tablePtrs() []*string {
	var p []*string
	for i := range THEMES {
		p = append(p, &THEMES[i].Name)
	}
	for i := range TEXTCOLS {
		p = append(p, &TEXTCOLS[i].Name)
	}
	for i := range HEADCOLS {
		p = append(p, &HEADCOLS[i].Name)
	}
	for i := range FONTS {
		p = append(p, &FONTS[i][1])
	}
	for i := range CATS {
		p = append(p, &CATS[i].Name)
	}
	for i := range STABS {
		p = append(p, &STABS[i].Name)
	}
	for i := range PALS {
		p = append(p, &PALS[i].Name)
	}
	for i := range HPALS {
		p = append(p, &HPALS[i].Name)
	}
	for i := range CMODES {
		p = append(p, &CMODES[i].Name)
	}
	p = append(p, &HB[len(HB)-1].L)
	for _, t := range [][][2]string{FLTS, HLTS, FMODES, FDATA, FSORT} {
		for i := range t {
			p = append(p, &t[i][1])
		}
	}
	for i := range PRESETS {
		p = append(p, &PRESETS[i].Name)
	}
	for i := range TABNAMES {
		p = append(p, &TABNAMES[i])
	}
	return p
}

func retranslateTables() {
	ps := tablePtrs()
	if tabEN == nil {
		tabEN = map[*string]string{}
		for _, p := range ps {
			tabEN[p] = *p
		}
	}
	for _, p := range ps {
		*p = tr(tabEN[p])
	}
}

// applyLang switches the whole app to the language chosen in the settings.
func (a *App) applyLang() {
	setLang(langFor(a.S.Lang))
	retranslateTables()
	a.applyTheme()
}

func (a *App) langMenu() []MenuItem {
	set := a.S.Lang
	if set == "" {
		set = "auto"
	}
	it := []MenuItem{{Label: tr("Automatic (Windows language)"), ID: 4100, Checked: set == "auto"}, {Sep: true}}
	for i, l := range LANGS {
		it = append(it, MenuItem{Label: l[1], ID: 4101 + i, Checked: set == l[0]})
	}
	return it
}
