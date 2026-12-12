package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
)

type Theme struct {
	Key, Name                                                     string
	Dark                                                          bool
	Bg, Ink, Mute, Line, Card, Band, BandInk, Acc, Acc2, Pink, St uint32
}

var THEMES = []Theme{
	{"auto", "Match Windows", true, 0x11161d, 0xe8ecf1, 0x9aa6b2, 0x2b3440, 0x18202a, 0x0e1a2e, 0xe8ecf1, 0xff6b5e, 0xffd166, 0x3a2428, 0xe8ecf1},
	{"night", "Night", true, 0x11161d, 0xe8ecf1, 0x9aa6b2, 0x2b3440, 0x18202a, 0x0e1a2e, 0xe8ecf1, 0xff6b5e, 0xffd166, 0x3a2428, 0xe8ecf1},
	{"wall", "Wall chart", false, 0xffffff, 0x16191d, 0x5d6670, 0xd9dde2, 0xf3f4f6, 0x1f3a68, 0xffffff, 0xc8322a, 0xffd166, 0xfbe1e3, 0x16191d},
	{"plain", "Plain paper", false, 0xffffff, 0x111111, 0x666666, 0xe2e2e2, 0xf5f5f5, 0xffffff, 0x111111, 0x0057d9, 0x0057d9, 0xfde2e2, 0x111111},
	{"notebook", "Lab notebook", false, 0xf4f6f3, 0x1d2420, 0x5f6b63, 0xd5dbd4, 0xe9ede8, 0x234d3c, 0xf4f6f3, 0x1f6fb2, 0xe9c46a, 0xf6dede, 0x1d2420},
	{"blueprint", "Blueprint", true, 0x0f2747, 0xe8f0fb, 0x9fb4d0, 0x2a4670, 0x15315a, 0x0a1d36, 0xe8f0fb, 0x5cc8ff, 0x5cc8ff, 0x3a2a4a, 0xe8f0fb},
	{"graphite", "Graphite", true, 0x1b1c1e, 0xecebe8, 0x9a9a96, 0x34363a, 0x242528, 0x2c2e32, 0xecebe8, 0xf0b429, 0xf0b429, 0x3a2626, 0xecebe8},
	{"contrast", "High contrast", true, 0x000000, 0xffffff, 0xd6d6d6, 0x8a8a8a, 0x121212, 0x000000, 0xffffff, 0xffd400, 0xffd400, 0x4a0018, 0xffffff},
	{"terminal", "Terminal", true, 0x07130c, 0xd2f8dc, 0x7fb592, 0x1d3a28, 0x0e2016, 0x0b1f13, 0x3ddc84, 0x3ddc84, 0x3ddc84, 0x2a1d14, 0xd2f8dc},
}

type Opt struct {
	Key, Name string
	L, D      uint32
	Set       bool
}

var TEXTCOLS = []Opt{
	{Key: "theme", Name: "Theme default"},
	{"max", "Black / white", 0x000000, 0xffffff, true},
	{"navy", "Navy", 0x1b2a4a, 0xa9c2ee, true},
	{"forest", "Forest green", 0x1d4a35, 0x97d6b2, true},
	{"burgundy", "Burgundy", 0x5a1a2a, 0xf2a9ba, true},
	{"slate", "Slate", 0x3f4b59, 0xc0cad6, true},
	{"brown", "Brown", 0x4a3222, 0xe3c3a5, true},
}

var HEADCOLS = []Opt{
	{Key: "theme", Name: "Same as text"},
	{Key: "accent", Name: "Theme accent"},
	{"navy", "Navy", 0x1b2a4a, 0xa9c2ee, true},
	{"red", "Red", 0xb3261e, 0xff8a80, true},
	{"blue", "Blue", 0x1f5fbf, 0x8ab4ff, true},
	{"forest", "Forest green", 0x1d4a35, 0x97d6b2, true},
	{"burgundy", "Burgundy", 0x5a1a2a, 0xf2a9ba, true},
}

var FONTS = [][3]string{
	{"eng", "Engineering", "Bahnschrift"},
	{"hum", "Humanist", "Segoe UI"},
	{"serif", "Serif", "Cambria"},
	{"mono", "Monospace", "Consolas"},
	{"read", "Readable", "Verdana"},
}

type Cat struct {
	Key, Name string
	C         uint32
}

var CATS = []Cat{
	{"alkali", "Alkali metal", 0xe4572e},
	{"alkaline", "Alkaline earth metal", 0xf3a712},
	{"transition", "Transition metal", 0xa8c686},
	{"post", "Post-transition metal", 0x669bbc},
	{"metalloid", "Metalloid", 0xc9b79c},
	{"nonmetal", "Nonmetal", 0x2ec4b6},
	{"halogen", "Halogen", 0xf6d55c},
	{"noble", "Noble gas", 0xb8a1d9},
	{"lanthanide", "Lanthanide", 0xf4a6c1},
	{"actinide", "Actinide", 0xc06c84},
}

var STABS = []Cat{
	{"stable", "Has stable isotopes", 0x5b8fb9},
	{"primordial", "Radioactive, found in nature", 0xe9c46a},
	{"synthetic", "Radioactive, not primordial", 0xe76f51},
}

type Pal struct {
	Key, Name string
	C         map[string]uint32
}

var PALS = []Pal{
	{"classic", "Classic", map[string]uint32{"B-": 0x3d85d6, "EC": 0xe65c78, "A": 0xf4c20d, "SF": 0x36a852, "P": 0xf08a24, "N": 0x9466d6, "2B-": 0x93c0ef, "2EC": 0xf3a6b6, "IT": 0xcccccc}},
	{"cb", "Color-blind safe", map[string]uint32{"B-": 0x0072b2, "EC": 0xd55e00, "A": 0xf0e442, "SF": 0x009e73, "P": 0xe69f00, "N": 0xcc79a7, "2B-": 0x56b4e9, "2EC": 0xf2b48c, "IT": 0xbbbbbb}},
	{"pastel", "Pastel", map[string]uint32{"B-": 0x8db8e8, "EC": 0xf2a5b4, "A": 0xf7e08a, "SF": 0x9fd8a8, "P": 0xf7c08e, "N": 0xc3a8ea, "2B-": 0xc4dcf5, "2EC": 0xf8cfd8, "IT": 0xdddddd}},
	{"vivid", "Vivid", map[string]uint32{"B-": 0x0057ff, "EC": 0xff1f5a, "A": 0xffd000, "SF": 0x00b34a, "P": 0xff7a00, "N": 0x8a2be2, "2B-": 0x66a3ff, "2EC": 0xff8fab, "IT": 0xcccccc}},
}

type HPal struct {
	Key, Name string
	C         []uint32
}

var HPALS = []HPal{
	{"viridis", "Viridis", []uint32{0xfde725, 0xc2df23, 0x86d549, 0x52c569, 0x2ab07f, 0x1e9b8a, 0x25858e, 0x2d708e, 0x38588c, 0x433e85, 0x482173}},
	{"inferno", "Inferno", []uint32{0xfcffa4, 0xf6d746, 0xfca50a, 0xf37819, 0xdd513a, 0xbc3754, 0x932667, 0x6a176e, 0x420a68, 0x2c0a5a, 0x1b0c41}},
	{"rainbow", "Rainbow", []uint32{0xe41a1c, 0xff6a00, 0xffb300, 0xffe600, 0xb5e61d, 0x22b14c, 0x00a2a8, 0x1e7fd6, 0x3f48cc, 0x6a2ea8, 0x8b1a8b}},
}

var HB = []struct {
	T float64
	L string
}{{1e-6, "< 1 µs"}, {1e-3, "< 1 ms"}, {1, "< 1 s"}, {60, "< 1 min"}, {3600, "< 1 h"}, {86400, "< 1 d"}, {31556926, "< 1 y"}, {3.1556926e10, "< 1 ky"}, {3.1556926e13, "< 1 My"}, {3.1556926e17, "< 10 Gy"}, {math.Inf(1), "longer"}}

func hbin(t float64) int {
	for i, b := range HB {
		if t < b.T {
			return i
		}
	}
	return len(HB) - 1
}

type CMode struct {
	Key, Name     string
	F             func(*Nuc) (float64, bool)
	Lo, Hi        float64
	Unit          string
	Log, Div, Mdl bool
}

var CMODES = []CMode{
	{Key: "mode", Name: "Decay mode"},
	{Key: "hl", Name: "Half-life"},
	{Key: "ab", Name: "Natural abundance", F: func(n *Nuc) (float64, bool) { return n.Ab, n.HasAb }, Lo: -4, Hi: 2, Unit: "%", Log: true},
	{Key: "eo", Name: "Even/odd Z and N"},
	{Key: "nz", Name: "Neutron excess N − Z", F: func(n *Nuc) (float64, bool) { return float64(n.N - n.Z), true }, Lo: -10, Hi: 60},
	{Key: "ba", Name: "Binding energy per nucleon", F: func(n *Nuc) (float64, bool) { return phys(n).BA, true }, Lo: 5, Hi: 8.8, Unit: " MeV", Mdl: true},
	{Key: "qb", Name: "Qβ⁻ value", F: func(n *Nuc) (float64, bool) { v := phys(n).Qb; return v, !math.IsNaN(v) }, Lo: -15, Hi: 15, Unit: " MeV", Div: true, Mdl: true},
	{Key: "qa", Name: "Qα value", F: func(n *Nuc) (float64, bool) { v := phys(n).Qa; return v, !math.IsNaN(v) }, Lo: -10, Hi: 10, Unit: " MeV", Div: true, Mdl: true},
	{Key: "sn", Name: "Neutron separation Sn", F: func(n *Nuc) (float64, bool) { v := phys(n).Sn; return v, !math.IsNaN(v) }, Lo: -2, Hi: 20, Unit: " MeV", Mdl: true},
	{Key: "sp", Name: "Proton separation Sp", F: func(n *Nuc) (float64, bool) { v := phys(n).Sp; return v, !math.IsNaN(v) }, Lo: -2, Hi: 20, Unit: " MeV", Mdl: true},
}

var EOC = map[string]uint32{"ee": 0x3d85d6, "eo": 0x36a852, "oe": 0xf4c20d, "oo": 0xe65c78}

type Settings struct {
	Theme  string   `json:"theme"`
	Pal    string   `json:"pal"`
	HPal   string   `json:"hpal"`
	CMode  string   `json:"cmode"`
	Hlt    string   `json:"hlt"`
	Labels bool     `json:"labels"`
	Magic  bool     `json:"magic"`
	Gaps   bool     `json:"gaps"`
	Fade   bool     `json:"fade"`
	Font   string   `json:"font"`
	Text   string   `json:"text"`
	Head   string   `json:"head"`
	Scm    string   `json:"scm"`
	Simple bool     `json:"simple"`
	Nav    string   `json:"nav"`
	Flt    string   `json:"flt"`
	Lang   string   `json:"lang"`
	Favs   []string `json:"favs"`
	Recent []string `json:"recent"`
}

var DEFS = Settings{"night", "classic", "viridis", "mode", "none", true, true, true, true, "eng", "theme", "theme", "cat", false, "tabs", "all", "auto", nil, nil}

func cfgPath() string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "ChartOfNuclides", "settings.json")
}

func loadSettings() Settings {
	s := DEFS
	if p := cfgPath(); p != "" {
		if b, err := os.ReadFile(p); err == nil {
			_ = json.Unmarshal(b, &s)
		}
	}
	return s
}

func saveSettings(s Settings) {
	p := cfgPath()
	if p == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	b, _ := json.MarshalIndent(s, "", "  ")
	_ = os.WriteFile(p, b, 0o644)
}

/* ---------- color helpers ---------- */

func rgb(c uint32) (float64, float64, float64) {
	return float64(c >> 16 & 255), float64(c >> 8 & 255), float64(c & 255)
}

func lum(c uint32) float64 { r, g, b := rgb(c); return 0.299*r + 0.587*g + 0.114*b }

func inkOn(c uint32) uint32 {
	if lum(c) > 150 {
		return 0x111111
	}
	return 0xffffff
}

func mix(a, b uint32, t float64) uint32 {
	ar, ag, ab := rgb(a)
	br, bg, bb := rgb(b)
	f := func(x, y float64) uint32 { return uint32(math.Round(x + (y-x)*t)) }
	return f(ar, br)<<16 | f(ag, bg)<<8 | f(ab, bb)
}

func ramp(st []uint32, t float64) uint32 {
	t = math.Max(0, math.Min(1, t))
	k := t * float64(len(st)-1)
	i := int(math.Floor(k))
	if i > len(st)-2 {
		i = len(st) - 2
	}
	return mix(st[i], st[i+1], k-float64(i))
}

func arrowC(c uint32) uint32 {
	if lum(c) < 170 {
		return c
	}
	return mix(c, 0, 0.28)
}
