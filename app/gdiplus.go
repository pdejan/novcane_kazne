//go:build windows

package main

// Zaglađeno (anti-aliased) crtanje oblika preko GDI+ (gdiplus.dll, dio
// Windowsa od XP-a). Obični GDI ne zaglađuje zaobljene ivice pa značke i
// ikone izgledaju nazubljeno. Tekst i dalje crta GDI (ClearType).
// Ako GDI+ nije dostupan, platno se vraća na obični GDI.

import (
	"math"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	gdiplus = windows.NewLazySystemDLL("gdiplus.dll")

	pGdiplusStartup         = gdiplus.NewProc("GdiplusStartup")
	pGdipCreateFromHDC      = gdiplus.NewProc("GdipCreateFromHDC")
	pGdipDeleteGraphics     = gdiplus.NewProc("GdipDeleteGraphics")
	pGdipSetSmoothingMode   = gdiplus.NewProc("GdipSetSmoothingMode")
	pGdipSetPixelOffsetMode = gdiplus.NewProc("GdipSetPixelOffsetMode")
	pGdipSetClipRectI       = gdiplus.NewProc("GdipSetClipRectI")
	pGdipResetClip          = gdiplus.NewProc("GdipResetClip")
	pGdipCreatePath         = gdiplus.NewProc("GdipCreatePath")
	pGdipDeletePath         = gdiplus.NewProc("GdipDeletePath")
	pGdipAddPathArc         = gdiplus.NewProc("GdipAddPathArc")
	pGdipClosePathFigure    = gdiplus.NewProc("GdipClosePathFigure")
	pGdipCreateSolidFill    = gdiplus.NewProc("GdipCreateSolidFill")
	pGdipDeleteBrush        = gdiplus.NewProc("GdipDeleteBrush")
	pGdipFillPath           = gdiplus.NewProc("GdipFillPath")
	pGdipCreatePen1         = gdiplus.NewProc("GdipCreatePen1")
	pGdipDeletePen          = gdiplus.NewProc("GdipDeletePen")
	pGdipSetPenLineCap      = gdiplus.NewProc("GdipSetPenLineCap197819")
	pGdipDrawPath           = gdiplus.NewProc("GdipDrawPath")
	pGdipDrawLine           = gdiplus.NewProc("GdipDrawLine")
	pGdipDrawEllipse        = gdiplus.NewProc("GdipDrawEllipse")
)

const (
	smoothingAntiAlias = 4
	pixelOffsetHalf    = 4
	unitPixel          = 2
	lineCapRound       = 2
	combineReplace     = 0
)

type gdiplusStartupInput struct {
	GdiplusVersion           uint32
	DebugEventCallback       uintptr
	SuppressBackgroundThread int32
	SuppressExternalCodecs   int32
}

var gdiplusRadi bool

// pokreniGDIPlus se poziva jednom na početku; vraća false ako GDI+ nije dostupan.
func pokreniGDIPlus() bool {
	if gdiplus.Load() != nil || pGdiplusStartup.Find() != nil {
		return false
	}
	var token uintptr
	in := gdiplusStartupInput{GdiplusVersion: 1}
	r, _, _ := pGdiplusStartup.Call(uintptr(unsafe.Pointer(&token)), uintptr(unsafe.Pointer(&in)), 0)
	gdiplusRadi = r == 0
	return gdiplusRadi
}

// f pretvara float32 u argument za syscall (GDI+ "REAL").
func f(v float32) uintptr { return uintptr(math.Float32bits(v)) }

// argb pretvara GDI COLORREF (0x00BBGGRR) u GDI+ ARGB (0xFFRRGGBB).
func argb(c uint32) uintptr {
	r, g, b := c&0xFF, (c>>8)&0xFF, (c>>16)&0xFF
	return uintptr(0xFF000000 | r<<16 | g<<8 | b)
}

// gpPocni pravi GDI+ Graphics nad DC-om za jedno crtanje.
func (p *platno) gpPocni() {
	if !gdiplusRadi {
		return
	}
	var g uintptr
	if r, _, _ := pGdipCreateFromHDC.Call(p.dc, uintptr(unsafe.Pointer(&g))); r != 0 {
		return
	}
	pGdipSetSmoothingMode.Call(g, smoothingAntiAlias)
	pGdipSetPixelOffsetMode.Call(g, pixelOffsetHalf)
	p.g = g
}

func (p *platno) gpZavrsi() {
	if p.g != 0 {
		pGdipDeleteGraphics.Call(p.g)
		p.g = 0
	}
}

func gpPutanjaZaobljena(x, y, w, h, r float32) uintptr {
	var path uintptr
	pGdipCreatePath.Call(0, uintptr(unsafe.Pointer(&path)))
	d := 2 * r
	if d > w {
		d = w
	}
	if d > h {
		d = h
	}
	if d <= 0.5 {
		d = 0.5
	}
	pGdipAddPathArc.Call(path, f(x), f(y), f(d), f(d), f(180), f(90))
	pGdipAddPathArc.Call(path, f(x+w-d), f(y), f(d), f(d), f(270), f(90))
	pGdipAddPathArc.Call(path, f(x+w-d), f(y+h-d), f(d), f(d), f(0), f(90))
	pGdipAddPathArc.Call(path, f(x), f(y+h-d), f(d), f(d), f(90), f(90))
	pGdipClosePathFigure.Call(path)
	return path
}

func (p *platno) gpOlovka(c uint32, sirina float32) uintptr {
	var pen uintptr
	pGdipCreatePen1.Call(argb(c), f(sirina), unitPixel, uintptr(unsafe.Pointer(&pen)))
	pGdipSetPenLineCap.Call(pen, lineCapRound, lineCapRound, 0)
	return pen
}

func (p *platno) gpKutija(r RECT, radijus int32, ispuna, rub uint32, saRubom bool) {
	x, y, w, h := float32(r.Left), float32(r.Top), float32(r.W()), float32(r.H())
	path := gpPutanjaZaobljena(x, y, w, h, float32(radijus))
	var brush uintptr
	pGdipCreateSolidFill.Call(argb(ispuna), uintptr(unsafe.Pointer(&brush)))
	pGdipFillPath.Call(p.g, brush, path)
	pGdipDeleteBrush.Call(brush)
	pGdipDeletePath.Call(path)
	if saRubom {
		// rub ide po sredini piksela unutar pravougaonika
		path = gpPutanjaZaobljena(x+0.5, y+0.5, w-1, h-1, float32(radijus)-0.5)
		pen := p.gpOlovka(rub, 1)
		pGdipDrawPath.Call(p.g, pen, path)
		pGdipDeletePen.Call(pen)
		pGdipDeletePath.Call(path)
	}
}

func (p *platno) gpLinija(x1, y1, x2, y2 int32, c uint32, sirina int32) {
	pen := p.gpOlovka(c, float32(sirina))
	pGdipDrawLine.Call(p.g, pen, f(float32(x1)), f(float32(y1)), f(float32(x2)), f(float32(y2)))
	pGdipDeletePen.Call(pen)
}

func (p *platno) gpKrug(r RECT, c uint32, sirina int32) {
	pen := p.gpOlovka(c, float32(sirina))
	pola := float32(sirina) / 2
	pGdipDrawEllipse.Call(p.g, pen, f(float32(r.Left)+pola), f(float32(r.Top)+pola),
		f(float32(r.W())-float32(sirina)), f(float32(r.H())-float32(sirina)))
	pGdipDeletePen.Call(pen)
}

func (p *platno) gpKlip(r RECT) {
	if p.g != 0 {
		pGdipSetClipRectI.Call(p.g, uintptr(r.Left), uintptr(r.Top), uintptr(r.W()), uintptr(r.H()), combineReplace)
	}
}

func (p *platno) gpBezKlipa() {
	if p.g != 0 {
		pGdipResetClip.Call(p.g)
	}
}
