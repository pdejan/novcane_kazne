//go:build windows

package main

// Minimalan sloj prema Win32 API-ju (user32/gdi32/kernel32/comctl32).
// Koriste se samo funkcije koje postoje od Windowsa 7 (većina od XP-a),
// tako da .exe nema nikakvih zavisnosti osim samog Windowsa.

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	comctl32 = windows.NewLazySystemDLL("comctl32.dll")

	pRegisterClassExW     = user32.NewProc("RegisterClassExW")
	pCreateWindowExW      = user32.NewProc("CreateWindowExW")
	pDefWindowProcW       = user32.NewProc("DefWindowProcW")
	pCallWindowProcW      = user32.NewProc("CallWindowProcW")
	pGetMessageW          = user32.NewProc("GetMessageW")
	pTranslateMessage     = user32.NewProc("TranslateMessage")
	pDispatchMessageW     = user32.NewProc("DispatchMessageW")
	pPostQuitMessage      = user32.NewProc("PostQuitMessage")
	pPostMessageW         = user32.NewProc("PostMessageW")
	pSendMessageW         = user32.NewProc("SendMessageW")
	pShowWindow           = user32.NewProc("ShowWindow")
	pUpdateWindow         = user32.NewProc("UpdateWindow")
	pInvalidateRect       = user32.NewProc("InvalidateRect")
	pBeginPaint           = user32.NewProc("BeginPaint")
	pEndPaint             = user32.NewProc("EndPaint")
	pGetClientRect        = user32.NewProc("GetClientRect")
	pMoveWindow           = user32.NewProc("MoveWindow")
	pLoadCursorW          = user32.NewProc("LoadCursorW")
	pSetCursor            = user32.NewProc("SetCursor")
	pLoadImageW           = user32.NewProc("LoadImageW")
	pSetTimer             = user32.NewProc("SetTimer")
	pKillTimer            = user32.NewProc("KillTimer")
	pSetFocus             = user32.NewProc("SetFocus")
	pOpenClipboard        = user32.NewProc("OpenClipboard")
	pEmptyClipboard       = user32.NewProc("EmptyClipboard")
	pSetClipboardData     = user32.NewProc("SetClipboardData")
	pCloseClipboard       = user32.NewProc("CloseClipboard")
	pSetWindowLongW       = user32.NewProc("SetWindowLongW")
	pSetWindowLongPtrW    = user32.NewProc("SetWindowLongPtrW")
	pGetWindowTextW       = user32.NewProc("GetWindowTextW")
	pGetWindowTextLengthW = user32.NewProc("GetWindowTextLengthW")
	pSetWindowTextW       = user32.NewProc("SetWindowTextW")
	pTrackMouseEvent      = user32.NewProc("TrackMouseEvent")
	pScreenToClient       = user32.NewProc("ScreenToClient")
	pGetCursorPos         = user32.NewProc("GetCursorPos")
	pFillRect             = user32.NewProc("FillRect")
	pDrawTextW            = user32.NewProc("DrawTextW")
	pGetSystemMetrics     = user32.NewProc("GetSystemMetrics")
	pSystemParametersInfo = user32.NewProc("SystemParametersInfoW")
	pGetWindowPlacement   = user32.NewProc("GetWindowPlacement")
	pSetWindowPlacement   = user32.NewProc("SetWindowPlacement")
	pMessageBoxW          = user32.NewProc("MessageBoxW")
	pGetDC                = user32.NewProc("GetDC")
	pReleaseDC            = user32.NewProc("ReleaseDC")
	pSetProcessDPIAware   = user32.NewProc("SetProcessDPIAware")
	pGetKeyState          = user32.NewProc("GetKeyState")
	pSetWindowPos         = user32.NewProc("SetWindowPos")

	pCreateFontW            = gdi32.NewProc("CreateFontW")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pSetTextColor           = gdi32.NewProc("SetTextColor")
	pSetBkMode              = gdi32.NewProc("SetBkMode")
	pSetBkColor             = gdi32.NewProc("SetBkColor")
	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pBitBlt                 = gdi32.NewProc("BitBlt")
	pDeleteDC               = gdi32.NewProc("DeleteDC")
	pRoundRect              = gdi32.NewProc("RoundRect")
	pEllipse                = gdi32.NewProc("Ellipse")
	pCreatePen              = gdi32.NewProc("CreatePen")
	pCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	pGetStockObject         = gdi32.NewProc("GetStockObject")
	pGetDeviceCaps          = gdi32.NewProc("GetDeviceCaps")
	pMoveToEx               = gdi32.NewProc("MoveToEx")
	pLineTo                 = gdi32.NewProc("LineTo")
	pIntersectClipRect      = gdi32.NewProc("IntersectClipRect")
	pSelectClipRgn          = gdi32.NewProc("SelectClipRgn")
	pGetTextExtentPoint32W  = gdi32.NewProc("GetTextExtentPoint32W")

	pGetModuleHandleW = kernel32.NewProc("GetModuleHandleW")
	pGlobalAlloc      = kernel32.NewProc("GlobalAlloc")
	pGlobalLock       = kernel32.NewProc("GlobalLock")
	pGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
	pGlobalFree       = kernel32.NewProc("GlobalFree")

	pInitCommonControlsEx = comctl32.NewProc("InitCommonControlsEx")
)

const (
	WS_OVERLAPPEDWINDOW = 0x00CF0000
	WS_CLIPCHILDREN     = 0x02000000
	WS_CHILD            = 0x40000000
	WS_VISIBLE          = 0x10000000
	WS_TABSTOP          = 0x00010000
	ES_AUTOHSCROLL      = 0x0080
	CS_HREDRAW          = 0x0002
	CS_VREDRAW          = 0x0001
	CS_DBLCLKS          = 0x0008

	WM_CREATE            = 0x0001
	WM_DESTROY           = 0x0002
	WM_SIZE              = 0x0005
	WM_SETFOCUS          = 0x0007
	WM_PAINT             = 0x000F
	WM_CLOSE             = 0x0010
	WM_ERASEBKGND        = 0x0014
	WM_SETCURSOR         = 0x0020
	WM_GETMINMAXINFO     = 0x0024
	WM_SETFONT           = 0x0030
	WM_KEYDOWN           = 0x0100
	WM_CHAR              = 0x0102
	WM_SYSKEYDOWN        = 0x0104
	WM_COMMAND           = 0x0111
	WM_TIMER             = 0x0113
	WM_CTLCOLOREDIT      = 0x0133
	WM_MOUSEMOVE         = 0x0200
	WM_LBUTTONDOWN       = 0x0201
	WM_LBUTTONDBLCLK     = 0x0203
	WM_MOUSEWHEEL        = 0x020A
	WM_MOUSELEAVE        = 0x02A3
	WM_APP               = 0x8000
	EM_SETSEL            = 0x00B1
	EM_SETMARGINS        = 0x00D3
	EM_SETCUEBANNER      = 0x1501
	EN_CHANGE            = 0x0300
	EC_LEFTMARGIN        = 0x0001
	EC_RIGHTMARGIN       = 0x0002
	SW_SHOWNORMAL        = 1
	SW_SHOWMAXIMIZED     = 3
	SW_SHOW              = 5
	HTCLIENT             = 1
	TME_LEAVE            = 0x00000002
	IDC_ARROW            = 32512
	IDC_HAND             = 32649
	IDC_IBEAM            = 32513
	IMAGE_ICON           = 1
	LR_DEFAULTCOLOR      = 0
	LR_SHARED            = 0x8000
	CF_UNICODETEXT       = 13
	GMEM_MOVEABLE        = 0x0002
	TRANSPARENT          = 1
	SRCCOPY              = 0x00CC0020
	PS_SOLID             = 0
	NULL_PEN             = 8
	NULL_BRUSH           = 5
	LOGPIXELSY           = 90
	SPI_GETWORKAREA      = 0x0030
	SM_CXSMICON          = 49
	SM_CYSMICON          = 50
	SM_CXICON            = 11
	SM_CYICON            = 12
	SM_XVIRTUALSCREEN    = 76
	SM_YVIRTUALSCREEN    = 77
	SM_CXVIRTUALSCREEN   = 78
	SM_CYVIRTUALSCREEN   = 79
	MB_OK                = 0x0
	MB_ICONERROR         = 0x10
	VK_RETURN            = 0x0D
	VK_ESCAPE            = 0x1B
	VK_PRIOR             = 0x21
	VK_NEXT              = 0x22
	VK_END               = 0x23
	VK_HOME              = 0x24
	VK_UP                = 0x26
	VK_DOWN              = 0x28
	VK_F1                = 0x70
	VK_F5                = 0x74
	VK_CONTROL           = 0x11
	GWLP_WNDPROC         = -4
	ICC_STANDARD_CLASSES = 0x00004000
	ICC_WIN95_CLASSES    = 0x000000FF

	DT_LEFT         = 0x0000
	DT_CENTER       = 0x0001
	DT_RIGHT        = 0x0002
	DT_VCENTER      = 0x0004
	DT_WORDBREAK    = 0x0010
	DT_SINGLELINE   = 0x0020
	DT_NOCLIP       = 0x0100
	DT_CALCRECT     = 0x0400
	DT_NOPREFIX     = 0x0800
	DT_END_ELLIPSIS = 0x8000

	FW_NORMAL   = 400
	FW_SEMIBOLD = 600
	FW_BOLD     = 700

	CLEARTYPE_QUALITY = 5
	DEFAULT_CHARSET   = 1
)

type RECT struct{ Left, Top, Right, Bottom int32 }

func (r RECT) W() int32 { return r.Right - r.Left }
func (r RECT) H() int32 { return r.Bottom - r.Top }
func (r RECT) sadrzi(x, y int32) bool {
	return x >= r.Left && x < r.Right && y >= r.Top && y < r.Bottom
}

type POINT struct{ X, Y int32 }

type MSG struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
}

type WNDCLASSEXW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type PAINTSTRUCT struct {
	Hdc         uintptr
	FErase      int32
	RcPaint     RECT
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

type TRACKMOUSEEVENT struct {
	CbSize      uint32
	DwFlags     uint32
	HwndTrack   uintptr
	DwHoverTime uint32
}

type MINMAXINFO struct {
	PtReserved, PtMaxSize, PtMaxPosition, PtMinTrackSize, PtMaxTrackSize POINT
}

type WINDOWPLACEMENT struct {
	Length           uint32
	Flags            uint32
	ShowCmd          uint32
	PtMinPosition    POINT
	PtMaxPosition    POINT
	RcNormalPosition RECT
}

type INITCOMMONCONTROLSEX struct {
	DwSize uint32
	DwICC  uint32
}

type SIZE struct{ CX, CY int32 }

func utf16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func rgb(r, g, b uint32) uint32 { return r | g<<8 | b<<16 }

func loword(v uintptr) int32 { return int32(int16(v & 0xFFFF)) }
func hiword(v uintptr) int32 { return int32(int16((v >> 16) & 0xFFFF)) }

func invalidate(hwnd uintptr) { pInvalidateRect.Call(hwnd, 0, 0) }

func clientRect(hwnd uintptr) RECT {
	var r RECT
	pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return r
}

func sendMessage(hwnd uintptr, msg uint32, w, l uintptr) uintptr {
	r, _, _ := pSendMessageW.Call(hwnd, uintptr(msg), w, l)
	return r
}

func windowText(hwnd uintptr) string {
	n, _, _ := pGetWindowTextLengthW.Call(hwnd)
	if n == 0 {
		return ""
	}
	buf := make([]uint16, n+1)
	pGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), n+1)
	return syscall.UTF16ToString(buf)
}

func setWindowText(hwnd uintptr, s string) {
	pSetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(utf16(s))))
}

// setWndProc zamjenjuje proceduru prozora (subclassing). Na 32-bitnom
// Windowsu SetWindowLongPtrW ne postoji kao funkcija, pa se koristi SetWindowLongW.
func setWndProc(hwnd, proc uintptr) uintptr {
	idx := GWLP_WNDPROC
	if unsafe.Sizeof(uintptr(0)) == 8 {
		r, _, _ := pSetWindowLongPtrW.Call(hwnd, uintptr(idx), proc)
		return r
	}
	r, _, _ := pSetWindowLongW.Call(hwnd, uintptr(idx), proc)
	return r
}

func copyToClipboard(hwnd uintptr, s string) bool {
	u, err := syscall.UTF16FromString(s)
	if err != nil {
		return false
	}
	if r, _, _ := pOpenClipboard.Call(hwnd); r == 0 {
		return false
	}
	defer pCloseClipboard.Call()
	pEmptyClipboard.Call()
	size := uintptr(len(u) * 2)
	h, _, _ := pGlobalAlloc.Call(GMEM_MOVEABLE, size)
	if h == 0 {
		return false
	}
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		pGlobalFree.Call(h)
		return false
	}
	dst := unsafe.Slice(*(**uint16)(unsafe.Pointer(&p)), len(u))
	copy(dst, u)
	pGlobalUnlock.Call(h)
	if r, _, _ := pSetClipboardData.Call(CF_UNICODETEXT, h); r == 0 {
		pGlobalFree.Call(h)
		return false
	}
	return true
}

func messageBox(hwnd uintptr, naslov, tekst string, flags uintptr) {
	pMessageBoxW.Call(hwnd, uintptr(unsafe.Pointer(utf16(tekst))), uintptr(unsafe.Pointer(utf16(naslov))), flags)
}

func systemMetric(i int) int32 {
	r, _, _ := pGetSystemMetrics.Call(uintptr(i))
	return int32(r)
}

func ctrlDown() bool {
	r, _, _ := pGetKeyState.Call(VK_CONTROL)
	return int16(r) < 0
}
