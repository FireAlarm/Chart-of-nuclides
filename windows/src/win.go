//go:build windows

package main

import (
	"runtime"
	"syscall"
	"unsafe"
)

var (
	user32        = syscall.NewLazyDLL("user32.dll")
	gdi32         = syscall.NewLazyDLL("gdi32.dll")
	kernel32      = syscall.NewLazyDLL("kernel32.dll")
	dwmapi        = syscall.NewLazyDLL("dwmapi.dll")
	advapi32      = syscall.NewLazyDLL("advapi32.dll")
	pRegGetValueW = advapi32.NewProc("RegGetValueW")

	pRegisterClassExW   = user32.NewProc("RegisterClassExW")
	pCreateWindowExW    = user32.NewProc("CreateWindowExW")
	pDefWindowProcW     = user32.NewProc("DefWindowProcW")
	pGetMessageW        = user32.NewProc("GetMessageW")
	pTranslateMessage   = user32.NewProc("TranslateMessage")
	pDispatchMessageW   = user32.NewProc("DispatchMessageW")
	pPostQuitMessage    = user32.NewProc("PostQuitMessage")
	pBeginPaint         = user32.NewProc("BeginPaint")
	pEndPaint           = user32.NewProc("EndPaint")
	pInvalidateRect     = user32.NewProc("InvalidateRect")
	pGetClientRect      = user32.NewProc("GetClientRect")
	pLoadCursorW        = user32.NewProc("LoadCursorW")
	pLoadIconW          = user32.NewProc("LoadIconW")
	pLoadImageW         = user32.NewProc("LoadImageW")
	pSetCursor          = user32.NewProc("SetCursor")
	pSetCapture         = user32.NewProc("SetCapture")
	pReleaseCapture     = user32.NewProc("ReleaseCapture")
	pCreateMenu         = user32.NewProc("CreateMenu")
	pCreatePopupMenu    = user32.NewProc("CreatePopupMenu")
	pAppendMenuW        = user32.NewProc("AppendMenuW")
	pSetMenu            = user32.NewProc("SetMenu")
	pDestroyMenu        = user32.NewProc("DestroyMenu")
	pDrawMenuBar        = user32.NewProc("DrawMenuBar")
	pTrackPopupMenu     = user32.NewProc("TrackPopupMenu")
	pClientToScreen     = user32.NewProc("ClientToScreen")
	pScreenToClient     = user32.NewProc("ScreenToClient")
	pSetTimer           = user32.NewProc("SetTimer")
	pShowWindow         = user32.NewProc("ShowWindow")
	pUpdateWindow       = user32.NewProc("UpdateWindow")
	pMoveWindow         = user32.NewProc("MoveWindow")
	pSendMessageW       = user32.NewProc("SendMessageW")
	pGetWindowTextW     = user32.NewProc("GetWindowTextW")
	pSetWindowLongPtrW  = user32.NewProc("SetWindowLongPtrW")
	pCallWindowProcW    = user32.NewProc("CallWindowProcW")
	pFillRect           = user32.NewProc("FillRect")
	pMessageBoxW        = user32.NewProc("MessageBoxW")
	pSetProcessDPIAware = user32.NewProc("SetProcessDPIAware")
	pGetDC              = user32.NewProc("GetDC")
	pReleaseDC          = user32.NewProc("ReleaseDC")
	pGetKeyState        = user32.NewProc("GetKeyState")
	pSetFocus           = user32.NewProc("SetFocus")
	pGetSystemMetrics   = user32.NewProc("GetSystemMetrics")

	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pDeleteDC               = gdi32.NewProc("DeleteDC")
	pBitBlt                 = gdi32.NewProc("BitBlt")
	pGetStockObject         = gdi32.NewProc("GetStockObject")
	pSetDCBrushColor        = gdi32.NewProc("SetDCBrushColor")
	pSetDCPenColor          = gdi32.NewProc("SetDCPenColor")
	pExtCreatePen           = gdi32.NewProc("ExtCreatePen")
	pMoveToEx               = gdi32.NewProc("MoveToEx")
	pLineTo                 = gdi32.NewProc("LineTo")
	pRectangle              = gdi32.NewProc("Rectangle")
	pRoundRect              = gdi32.NewProc("RoundRect")
	pEllipse                = gdi32.NewProc("Ellipse")
	pPolygon                = gdi32.NewProc("Polygon")
	pSetTextColor           = gdi32.NewProc("SetTextColor")
	pSetBkMode              = gdi32.NewProc("SetBkMode")
	pSetBkColor             = gdi32.NewProc("SetBkColor")
	pCreateFontW            = gdi32.NewProc("CreateFontW")
	pTextOutW               = gdi32.NewProc("TextOutW")
	pGetTextExtentPoint32W  = gdi32.NewProc("GetTextExtentPoint32W")
	pIntersectClipRect      = gdi32.NewProc("IntersectClipRect")
	pSelectClipRgn          = gdi32.NewProc("SelectClipRgn")
	pGetDeviceCaps          = gdi32.NewProc("GetDeviceCaps")
	pCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")

	pGetUserDefaultLocaleName = kernel32.NewProc("GetUserDefaultLocaleName")
	pGetModuleHandleW         = kernel32.NewProc("GetModuleHandleW")
	pGlobalAlloc              = kernel32.NewProc("GlobalAlloc")
	pGlobalLock               = kernel32.NewProc("GlobalLock")
	pGlobalUnlock             = kernel32.NewProc("GlobalUnlock")
	pOpenClipboard            = user32.NewProc("OpenClipboard")
	pEmptyClipboard           = user32.NewProc("EmptyClipboard")
	pSetClipboardData         = user32.NewProc("SetClipboardData")
	pCloseClipboard           = user32.NewProc("CloseClipboard")
	pSetWindowTextW           = user32.NewProc("SetWindowTextW")
	pDwmSetWindowAttribute    = dwmapi.NewProc("DwmSetWindowAttribute")
)

const (
	WM_CREATE        = 0x0001
	WM_DESTROY       = 0x0002
	WM_SIZE          = 0x0005
	WM_PAINT         = 0x000F
	WM_ERASEBKGND    = 0x0014
	WM_SETCURSOR     = 0x0020
	WM_GETMINMAXINFO = 0x0024
	WM_SETFONT       = 0x0030
	WM_KEYDOWN       = 0x0100
	WM_CHAR          = 0x0102
	WM_COMMAND       = 0x0111
	WM_TIMER         = 0x0113
	WM_CTLCOLOREDIT  = 0x0133
	WM_MOUSEMOVE     = 0x0200
	WM_LBUTTONDOWN   = 0x0201
	WM_LBUTTONUP     = 0x0202
	WM_MOUSEWHEEL    = 0x020A

	WS_OVERLAPPEDWINDOW = 0x00CF0000
	WS_CHILD            = 0x40000000
	WS_VISIBLE          = 0x10000000
	WS_TABSTOP          = 0x00010000
	WS_CLIPCHILDREN     = 0x02000000
	WS_EX_CLIENTEDGE    = 0x00000200
	ES_AUTOHSCROLL      = 0x0080
	BS_PUSHBUTTON       = 0x0000
	CS_HREDRAW          = 0x0002
	CS_VREDRAW          = 0x0001
	CW_USEDEFAULT       = 0x80000000

	MF_STRING    = 0x0000
	MF_CHECKED   = 0x0008
	MF_POPUP     = 0x0010
	MF_SEPARATOR = 0x0800

	TPM_RETURNCMD = 0x0100
	TPM_NONOTIFY  = 0x0080

	DC_BRUSH   = 18
	DC_PEN     = 19
	NULL_BRUSH = 5
	NULL_PEN   = 8

	PS_GEOMETRIC    = 0x00010000
	PS_DASH         = 1
	PS_ENDCAP_FLAT  = 0x00000200
	PS_JOIN_MITER   = 0x00002000
	SRCCOPY         = 0x00CC0020
	TRANSPARENT     = 1
	LOGPIXELSY      = 90
	IDC_ARROW       = 32512
	IDC_HAND        = 32649
	IDC_SIZEALL     = 32646
	IDI_APPLICATION = 32512
	VK_RETURN       = 0x0D
	VK_CONTROL      = 0x11
	MK_LBUTTON      = 0x0001
	HTCLIENT        = 1

	ID_EDIT   = 101
	ID_FIND   = 102
	ID_FIELD  = 200
	EN_CHANGE = 0x0300
)

type POINT struct{ X, Y int32 }
type RECT struct{ Left, Top, Right, Bottom int32 }
type SIZE struct{ CX, CY int32 }

type MSG struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
	Private uint32
}

type WNDCLASSEXW struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type PAINTSTRUCT struct {
	Hdc       uintptr
	Erase     int32
	RcPaint   RECT
	Restore   int32
	IncUpdate int32
	Reserved  [32]byte
}

type MINMAXINFO struct {
	Reserved, MaxSize, MaxPosition, MinTrackSize, MaxTrackSize POINT
}

type LOGBRUSH struct {
	Style uint32
	Color uint32
	Hatch uintptr
}

func colref(c uint32) uintptr {
	return uintptr((c>>16)&0xff | c&0xff00 | (c&0xff)<<16)
}

func u16(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

/* ---------- GDI canvas ---------- */

type penKey struct {
	c    uint32
	w    int
	dash bool
}

type fontKey struct {
	f    Font
	face string
}

type gdi struct {
	dc                          uintptr
	face                        string
	pens                        map[penKey]uintptr
	fonts                       map[fontKey]uintptr
	dcBrush, dcPen, nPen, nBrsh uintptr
	curFont                     uintptr
}

func newGDI() *gdi {
	g := &gdi{pens: map[penKey]uintptr{}, fonts: map[fontKey]uintptr{}, face: "Segoe UI"}
	g.dcBrush, _, _ = pGetStockObject.Call(DC_BRUSH)
	g.dcPen, _, _ = pGetStockObject.Call(DC_PEN)
	g.nPen, _, _ = pGetStockObject.Call(NULL_PEN)
	g.nBrsh, _, _ = pGetStockObject.Call(NULL_BRUSH)
	return g
}

func (g *gdi) begin(dc uintptr) {
	g.dc = dc
	g.curFont = 0
	pSetBkMode.Call(dc, TRANSPARENT)
}

func (g *gdi) pen(c uint32, w int, dash bool) uintptr {
	if w <= 1 && !dash {
		pSetDCPenColor.Call(g.dc, colref(c))
		return g.dcPen
	}
	k := penKey{c, w, dash}
	if p, ok := g.pens[k]; ok {
		return p
	}
	style := uintptr(PS_GEOMETRIC | PS_ENDCAP_FLAT | PS_JOIN_MITER)
	if dash {
		style |= PS_DASH
	}
	lb := LOGBRUSH{0, uint32(colref(c)), 0}
	p, _, _ := pExtCreatePen.Call(style, uintptr(maxi(1, w)), uintptr(unsafe.Pointer(&lb)), 0, 0)
	g.pens[k] = p
	return p
}

func (g *gdi) Face(name string) {
	if name != g.face {
		g.face = name
		g.curFont = 0
	}
}

func (g *gdi) font(f Font) uintptr {
	k := fontKey{f, g.face}
	if h, ok := g.fonts[k]; ok {
		return h
	}
	h, _, _ := pCreateFontW.Call(uintptr(int64(-maxi(6, f.Px))), 0, 0, 0, uintptr(f.W), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(u16(g.face))))
	g.fonts[k] = h
	return h
}

func (g *gdi) useFont(f Font) {
	h := g.font(f)
	if h != g.curFont {
		pSelectObject.Call(g.dc, h)
		g.curFont = h
	}
}

func iv(v int) uintptr { return uintptr(int64(v)) }

func (g *gdi) Fill(x, y, w, h int, c uint32) {
	if w <= 0 || h <= 0 {
		return
	}
	pSetDCBrushColor.Call(g.dc, colref(c))
	r := RECT{int32(x), int32(y), int32(x + w), int32(y + h)}
	pFillRect.Call(g.dc, uintptr(unsafe.Pointer(&r)), g.dcBrush)
}

func (g *gdi) Round(x, y, w, h, r int, c uint32) {
	if w <= 0 || h <= 0 {
		return
	}
	if r <= 1 {
		g.Fill(x, y, w, h, c)
		return
	}
	pSelectObject.Call(g.dc, g.nPen)
	pSelectObject.Call(g.dc, g.dcBrush)
	pSetDCBrushColor.Call(g.dc, colref(c))
	pRoundRect.Call(g.dc, iv(x), iv(y), iv(x+w+1), iv(y+h+1), iv(2*r), iv(2*r))
}

func (g *gdi) Frame(x, y, w, h int, c uint32, wd int) {
	pSelectObject.Call(g.dc, g.pen(c, wd, false))
	pSelectObject.Call(g.dc, g.nBrsh)
	o := wd / 2
	pRectangle.Call(g.dc, iv(x+o), iv(y+o), iv(x+w-o+1-wd%2), iv(y+h-o+1-wd%2))
}

func (g *gdi) RoundFrame(x, y, w, h, r int, c uint32, wd int) {
	pSelectObject.Call(g.dc, g.pen(c, wd, false))
	pSelectObject.Call(g.dc, g.nBrsh)
	pRoundRect.Call(g.dc, iv(x), iv(y), iv(x+w), iv(y+h), iv(2*r), iv(2*r))
}

func (g *gdi) Line(x1, y1, x2, y2 int, c uint32, wd int, dash bool) {
	pSelectObject.Call(g.dc, g.pen(c, wd, dash))
	pMoveToEx.Call(g.dc, iv(x1), iv(y1), 0)
	pLineTo.Call(g.dc, iv(x2), iv(y2))
}

func (g *gdi) Poly(p []int, c uint32) {
	pts := make([]POINT, len(p)/2)
	for i := range pts {
		pts[i] = POINT{int32(p[2*i]), int32(p[2*i+1])}
	}
	pSelectObject.Call(g.dc, g.dcPen)
	pSetDCPenColor.Call(g.dc, colref(c))
	pSelectObject.Call(g.dc, g.dcBrush)
	pSetDCBrushColor.Call(g.dc, colref(c))
	pPolygon.Call(g.dc, uintptr(unsafe.Pointer(&pts[0])), uintptr(len(pts)))
}

func (g *gdi) Circle(cx, cy, r int, fill, stroke uint32) {
	pSelectObject.Call(g.dc, g.dcPen)
	pSetDCPenColor.Call(g.dc, colref(stroke))
	pSelectObject.Call(g.dc, g.dcBrush)
	pSetDCBrushColor.Call(g.dc, colref(fill))
	pEllipse.Call(g.dc, iv(cx-r), iv(cy-r), iv(cx+r+1), iv(cy+r+1))
}

func (g *gdi) Text(x, y int, s string, c uint32, f Font) {
	if s == "" {
		return
	}
	g.useFont(f)
	pSetTextColor.Call(g.dc, colref(c))
	u, _ := syscall.UTF16FromString(s)
	pTextOutW.Call(g.dc, iv(x), iv(y), uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1))
}

func (g *gdi) TW(s string, f Font) int {
	if s == "" {
		return 0
	}
	g.useFont(f)
	u, _ := syscall.UTF16FromString(s)
	var sz SIZE
	pGetTextExtentPoint32W.Call(g.dc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)-1), uintptr(unsafe.Pointer(&sz)))
	return int(sz.CX)
}

func (g *gdi) Clip(x, y, w, h int) {
	pSelectClipRgn.Call(g.dc, 0)
	pIntersectClipRect.Call(g.dc, iv(x), iv(y), iv(x+w), iv(y+h))
}

func (g *gdi) NoClip() { pSelectClipRgn.Call(g.dc, 0) }

/* ---------- window ---------- */

var (
	app                  *App
	hwnd, hEdit, hBtn    uintptr
	origEdit             uintptr
	curMenu              uintptr
	editBrush            uintptr
	ctlFont              uintptr
	cArrow, cHand, cMove uintptr
	canvas               *gdi
	lastTheme            string
	fieldW               [NFields]uintptr
	origField            uintptr
	instance             uintptr
	fieldCB              uintptr
)

func init() { runtime.LockOSThread() }

func lo(v uintptr) int { return int(int16(v & 0xffff)) }
func hi(v uintptr) int { return int(int16((v >> 16) & 0xffff)) }

func invalidate() { pInvalidateRect.Call(hwnd, 0, 0) }

func buildMenu(items []MenuItem, popup bool) uintptr {
	var m uintptr
	if popup {
		m, _, _ = pCreatePopupMenu.Call()
	} else {
		m, _, _ = pCreateMenu.Call()
	}
	for _, it := range items {
		switch {
		case it.Sep:
			pAppendMenuW.Call(m, MF_SEPARATOR, 0, 0)
		case it.Sub != nil:
			sub := buildMenu(it.Sub, true)
			pAppendMenuW.Call(m, MF_POPUP|MF_STRING, sub, uintptr(unsafe.Pointer(u16(it.Label))))
		default:
			f := uintptr(MF_STRING)
			if it.Checked {
				f |= MF_CHECKED
			}
			pAppendMenuW.Call(m, f, uintptr(it.ID), uintptr(unsafe.Pointer(u16(it.Label))))
		}
	}
	return m
}

func rebuildMenu() {
	m := buildMenu(app.Menus(), false)
	pSetMenu.Call(hwnd, m)
	if curMenu != 0 {
		pDestroyMenu.Call(curMenu)
	}
	curMenu = m
	pDrawMenuBar.Call(hwnd)
	app.MenuDirty = false
	if hBtn != 0 && lastLang != curLang {
		lastLang = curLang
		pSetWindowTextW.Call(hBtn, uintptr(unsafe.Pointer(u16(tr("Find")))))
		pSendMessageW.Call(hEdit, 0x1501, 1, uintptr(unsafe.Pointer(u16(tr("Find e.g. U-235"))))) // EM_SETCUEBANNER
		pSetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(u16(tr("Chart of nuclides")))))
	}
}

var lastLang string

// readSysLang asks Windows for the user's language, e.g. "de-DE".
func readSysLang() {
	buf := make([]uint16, 85)
	if n, _, _ := pGetUserDefaultLocaleName.Call(uintptr(unsafe.Pointer(&buf[0])), 85); n > 1 {
		SysLang = syscall.UTF16ToString(buf)
	}
}

func themeChanged() {
	sig := app.T.Key + "|" + app.FaceName() + "|" + app.S.Text
	if sig == lastTheme {
		return
	}
	lastTheme = sig
	nf, _, _ := pCreateFontW.Call(uintptr(int64(-app.d(15))), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(u16(app.FaceName()))))
	pSendMessageW.Call(hEdit, WM_SETFONT, nf, 1)
	pSendMessageW.Call(hBtn, WM_SETFONT, nf, 1)
	for _, fw := range fieldW {
		if fw != 0 {
			pSendMessageW.Call(fw, WM_SETFONT, nf, 1)
		}
	}
	if ctlFont != 0 {
		pDeleteObject.Call(ctlFont)
	}
	ctlFont = nf
	if editBrush != 0 {
		pDeleteObject.Call(editBrush)
	}
	editBrush, _, _ = pCreateSolidBrush.Call(colref(app.T.Bg))
	v := int32(0)
	if app.T.Dark {
		v = 1
	}
	if pDwmSetWindowAttribute.Find() == nil {
		pDwmSetWindowAttribute.Call(hwnd, 20, uintptr(unsafe.Pointer(&v)), 4)
	}
	pInvalidateRect.Call(hEdit, 0, 1)
}

func layoutCtl() {
	x, y, w, h, bw, show := app.SearchRect()
	pMoveWindow.Call(hEdit, iv(x), iv(y), iv(w), iv(h), 1)
	pMoveWindow.Call(hBtn, iv(x+w+app.d(6)), iv(y), iv(bw), iv(h), 1)
	s := uintptr(0)
	if show {
		s = 5
	}
	pShowWindow.Call(hEdit, s)
	pShowWindow.Call(hBtn, s)
}

func aboutBox() {
	t := tr("Chart of nuclides — offline desktop edition") + "\n\n" +
		tr("Evaluated data for the stable nuclides and about 510 important radionuclides, natural abundances and key gamma lines are built in.") + " " +
		tr("All other nuclides, and the Q-values and separation energies, are liquid-drop model estimates and only indicative.") + "\n\n" +
		tr("Settings are saved in your user profile (AppData\\Roaming\\ChartOfNuclides).") + "\n\n" +
		tr("The translations were made with the help of AI and may contain mistakes.")
	pMessageBoxW.Call(hwnd, uintptr(unsafe.Pointer(u16(t))), uintptr(unsafe.Pointer(u16(tr("About")))), 0x40)
}

func afterInput() {
	if items, x, y := app.TakePopup(); items != nil {
		pReleaseCapture.Call()
		app.dragging = false
		m := buildMenu(items, true)
		pt := POINT{int32(x), int32(y)}
		pClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&pt)))
		id, _, _ := pTrackPopupMenu.Call(m, TPM_RETURNCMD|TPM_NONOTIFY, uintptr(int64(pt.X)), uintptr(int64(pt.Y)), 0, hwnd, 0)
		pDestroyMenu.Call(m)
		if id != 0 && app.Command(int(id)) {
			aboutBox()
		}
	}
	if app.MenuDirty {
		rebuildMenu()
	}
	if app.Clip != "" {
		setClipboard(app.Clip)
		app.Clip = ""
	}
	themeChanged()
	layoutCtl()
	invalidate()
}

func setClipboard(s string) {
	u, _ := syscall.UTF16FromString(s)
	n := len(u) * 2
	h, _, _ := pGlobalAlloc.Call(0x0002, uintptr(n))
	if h == 0 {
		return
	}
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		return
	}
	copy(unsafe.Slice((*uint16)(unsafe.Pointer(p)), len(u)), u)
	pGlobalUnlock.Call(h)
	if r, _, _ := pOpenClipboard.Call(hwnd); r == 0 {
		return
	}
	pEmptyClipboard.Call()
	pSetClipboardData.Call(13, h)
	pCloseClipboard.Call()
}

func fieldProc(h, msg, wp, lp uintptr) uintptr {
	if (msg == WM_KEYDOWN && wp == VK_RETURN) || (msg == WM_CHAR && (wp == 13 || wp == 10)) {
		return 0
	}
	r, _, _ := pCallWindowProcW.Call(origField, h, msg, wp, lp)
	return r
}

func layoutFields() {
	for i, f := range app.Fields {
		if fieldW[i] == 0 {
			fieldW[i], _, _ = pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("EDIT"))), uintptr(unsafe.Pointer(u16(f.Text))),
				WS_CHILD|WS_TABSTOP|ES_AUTOHSCROLL, 0, 0, 10, 10, hwnd, uintptr(ID_FIELD+i), instance, 0)
			pSendMessageW.Call(fieldW[i], WM_SETFONT, ctlFont, 1)
			if fieldCB == 0 {
				fieldCB = syscall.NewCallback(fieldProc)
			}
			origField, _, _ = pSetWindowLongPtrW.Call(fieldW[i], ^uintptr(3), fieldCB)
			f.Dirty = false
		}
		if f.Dirty {
			f.Dirty = false
			pSetWindowTextW.Call(fieldW[i], uintptr(unsafe.Pointer(u16(f.Text))))
		}
		if f.Show {
			pMoveWindow.Call(fieldW[i], iv(f.X), iv(f.Y), iv(f.W), iv(f.H), 1)
			pShowWindow.Call(fieldW[i], 5)
		} else {
			pShowWindow.Call(fieldW[i], 0)
		}
	}
}

func doSearch() {
	buf := make([]uint16, 64)
	pGetWindowTextW.Call(hEdit, uintptr(unsafe.Pointer(&buf[0])), 64)
	app.Search(syscall.UTF16ToString(buf))
	afterInput()
}

func editProc(h, msg, wp, lp uintptr) uintptr {
	if msg == WM_KEYDOWN && wp == VK_RETURN {
		doSearch()
		return 0
	}
	if msg == WM_CHAR && (wp == 13 || wp == 10) {
		return 0
	}
	r, _, _ := pCallWindowProcW.Call(origEdit, h, msg, wp, lp)
	return r
}

func paint() {
	var ps PAINTSTRUCT
	hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	var rc RECT
	pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	w, h := int(rc.Right), int(rc.Bottom)
	if w > 0 && h > 0 {
		mem, _, _ := pCreateCompatibleDC.Call(hdc)
		bmp, _, _ := pCreateCompatibleBitmap.Call(hdc, iv(w), iv(h))
		old, _, _ := pSelectObject.Call(mem, bmp)
		canvas.begin(mem)
		app.Paint(canvas)
		pBitBlt.Call(hdc, 0, 0, iv(w), iv(h), mem, 0, 0, SRCCOPY)
		pSelectObject.Call(mem, old)
		pDeleteObject.Call(bmp)
		pDeleteDC.Call(mem)
	}
	pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	layoutFields()
}

func wndProc(h, msg, wp, lp uintptr) uintptr {
	if hwnd == 0 {
		hwnd = h
	}
	switch msg {
	case WM_SIZE:
		app.Resize(int(lp&0xffff), int((lp>>16)&0xffff))
		if hEdit != 0 {
			layoutCtl()
		}
		invalidate()
		return 0
	case WM_GETMINMAXINFO:
		mm := (*MINMAXINFO)(unsafe.Pointer(lp))
		mm.MinTrackSize = POINT{int32(app.d(960)), int32(app.d(640))}
		return 0
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		paint()
		return 0
	case WM_LBUTTONDOWN:
		pSetFocus.Call(hwnd)
		pSetCapture.Call(hwnd)
		app.MouseDown(lo(lp), hi(lp))
		afterInput()
		return 0
	case WM_MOUSEMOVE:
		app.MouseMove(lo(lp), hi(lp), wp&MK_LBUTTON != 0)
		if app.dragging {
			invalidate()
		}
		return 0
	case WM_LBUTTONUP:
		pReleaseCapture.Call()
		app.MouseUp(lo(lp), hi(lp))
		afterInput()
		return 0
	case WM_MOUSEWHEEL:
		pt := POINT{int32(lo(lp)), int32(hi(lp))}
		pScreenToClient.Call(hwnd, uintptr(unsafe.Pointer(&pt)))
		app.Wheel(int(pt.X), int(pt.Y), hi(wp))
		invalidate()
		return 0
	case WM_KEYDOWN:
		ks, _, _ := pGetKeyState.Call(VK_CONTROL)
		app.Key(int(wp), ks&0x8000 != 0)
		afterInput()
		return 0
	case WM_COMMAND:
		id := int(wp & 0xffff)
		if id >= ID_FIELD && id < ID_FIELD+NFields {
			if (wp>>16)&0xffff == EN_CHANGE {
				buf := make([]uint16, 128)
				pGetWindowTextW.Call(lp, uintptr(unsafe.Pointer(&buf[0])), 128)
				app.Fields[id-ID_FIELD].Text = syscall.UTF16ToString(buf)
				invalidate()
			}
			return 0
		}
		if id == ID_FIND {
			doSearch()
			pSetFocus.Call(hwnd)
			return 0
		}
		if lp == 0 {
			if app.Command(id) {
				aboutBox()
			}
			afterInput()
		}
		return 0
	case 0x001A: // WM_SETTINGCHANGE
		if d := readSysDark(); d != SysDark {
			SysDark = d
			app.applyTheme()
			afterInput()
		}
	case WM_TIMER:
		if app.Tick() {
			invalidate()
		}
		return 0
	case WM_SETCURSOR:
		if lp&0xffff == HTCLIENT {
			switch {
			case app.hand:
				pSetCursor.Call(cHand)
			case app.dragging:
				pSetCursor.Call(cMove)
			default:
				pSetCursor.Call(cArrow)
			}
			return 1
		}
	case WM_CTLCOLOREDIT:
		pSetTextColor.Call(wp, colref(app.T.Ink))
		pSetBkColor.Call(wp, colref(app.T.Bg))
		return editBrush
	case WM_DESTROY:
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(h, msg, wp, lp)
	return r
}

// readSysDark reads Windows' "app mode" (light or dark) from the registry.
func readSysDark() bool {
	var v, sz uint32 = 1, 4
	r, _, _ := pRegGetValueW.Call(0x80000001, uintptr(unsafe.Pointer(u16(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`))),
		uintptr(unsafe.Pointer(u16("AppsUseLightTheme"))), 0x10, 0, uintptr(unsafe.Pointer(&v)), uintptr(unsafe.Pointer(&sz)))
	if r != 0 {
		return true
	}
	return v == 0
}

func main() {
	SysDark = readSysDark()
	if pSetProcessDPIAware.Find() == nil {
		pSetProcessDPIAware.Call()
	}
	sdc, _, _ := pGetDC.Call(0)
	dpi, _, _ := pGetDeviceCaps.Call(sdc, LOGPIXELSY)
	pReleaseDC.Call(0, sdc)
	if dpi == 0 {
		dpi = 96
	}
	initData()
	readSysLang()
	app = NewApp(float64(dpi) / 96)
	canvas = newGDI()

	inst, _, _ := pGetModuleHandleW.Call(0)
	instance = inst
	cArrow, _, _ = pLoadCursorW.Call(0, IDC_ARROW)
	cHand, _, _ = pLoadCursorW.Call(0, IDC_HAND)
	cMove, _, _ = pLoadCursorW.Call(0, IDC_SIZEALL)
	// icon resource 1 comes from rsrc_windows_amd64.syso (radiation symbol)
	icon, _, _ := pLoadImageW.Call(inst, 1, 1, iv(app.d(32)), iv(app.d(32)), 0)
	iconSm, _, _ := pLoadImageW.Call(inst, 1, 1, iv(app.d(16)), iv(app.d(16)), 0)
	if icon == 0 {
		icon, _, _ = pLoadIconW.Call(0, IDI_APPLICATION)
	}
	if iconSm == 0 {
		iconSm = icon
	}
	cls := u16("ChartOfNuclidesWnd")
	wc := WNDCLASSEXW{
		Style:     CS_HREDRAW | CS_VREDRAW,
		WndProc:   syscall.NewCallback(wndProc),
		Instance:  inst,
		Icon:      icon,
		Cursor:    cArrow,
		ClassName: cls,
		IconSm:    iconSm,
	}
	wc.Size = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	sw, _, _ := pGetSystemMetrics.Call(0)
	sh, _, _ := pGetSystemMetrics.Call(1)
	w := mini(app.d(1440), int(float64(sw)*0.92))
	h := mini(app.d(920), int(float64(sh)*0.88))
	hwnd, _, _ = pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16("Chart of nuclides"))),
		WS_OVERLAPPEDWINDOW|WS_CLIPCHILDREN, iv((int(sw)-w)/2), iv((int(sh)-h)/2), iv(w), iv(h), 0, 0, inst, 0)

	ctlFont, _, _ = pCreateFontW.Call(uintptr(int64(-app.d(15))), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(u16("Segoe UI"))))
	hEdit, _, _ = pCreateWindowExW.Call(WS_EX_CLIENTEDGE, uintptr(unsafe.Pointer(u16("EDIT"))), uintptr(unsafe.Pointer(u16(""))),
		WS_CHILD|WS_VISIBLE|WS_TABSTOP|ES_AUTOHSCROLL, 0, 0, 100, 24, hwnd, ID_EDIT, inst, 0)
	hBtn, _, _ = pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("BUTTON"))), uintptr(unsafe.Pointer(u16("Find"))),
		WS_CHILD|WS_VISIBLE|WS_TABSTOP|BS_PUSHBUTTON, 0, 0, 60, 24, hwnd, ID_FIND, inst, 0)
	pSendMessageW.Call(hEdit, WM_SETFONT, ctlFont, 1)
	pSendMessageW.Call(hBtn, WM_SETFONT, ctlFont, 1)
	pSendMessageW.Call(hEdit, 0x1501, 1, uintptr(unsafe.Pointer(u16("Find e.g. U-235"))))       // EM_SETCUEBANNER
	origEdit, _, _ = pSetWindowLongPtrW.Call(hEdit, ^uintptr(3), syscall.NewCallback(editProc)) // GWLP_WNDPROC = -4

	rebuildMenu()
	themeChanged()
	layoutCtl()
	pSetTimer.Call(hwnd, 1, 1800, 0)
	pShowWindow.Call(hwnd, 1)
	pUpdateWindow.Call(hwnd)

	var m MSG
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}
