//go:build windows

package main

import (
	"unsafe"
)

// Paleta boja (COLORREF).
var (
	bojaPozadina   = rgb(0xEE, 0xF1, 0xF5)
	bojaPovrsina   = rgb(0xFF, 0xFF, 0xFF)
	bojaRub        = rgb(0xD8, 0xDE, 0xE7)
	bojaRubJaki    = rgb(0xB9, 0xC3, 0xD1)
	bojaTekst      = rgb(0x17, 0x20, 0x2E)
	bojaTekst2     = rgb(0x4E, 0x5A, 0x6C)
	bojaTekst3     = rgb(0x7D, 0x88, 0x99)
	bojaPolje      = rgb(0xF4, 0xF6, 0xF9)
	bojaPoljeHover = rgb(0xE3, 0xEC, 0xFA)
	bojaHover      = rgb(0xF2, 0xF5, 0xF9)
	bojaZaglavlje  = rgb(0x16, 0x24, 0x3A)
	bojaZaglTekst2 = rgb(0xA9, 0xB6, 0xC9)
	bojaUpozPoz    = rgb(0xFF, 0xF5, 0xE1)
	bojaUpozRub    = rgb(0xEE, 0xC2, 0x6A)
	bojaUpozTekst  = rgb(0x7A, 0x4A, 0x00)
	bojaLink       = rgb(0x1A, 0x5F, 0xB4)
	bojaUspjeh     = rgb(0x2E, 0x7D, 0x32)
	bojaGreska     = rgb(0xC6, 0x28, 0x28)
)

// Akcent boje po entitetu: tamna (tekst, trake) i svijetla (pozadina oznake).
type akcent struct{ jaka, svijetla uint32 }

var (
	akcentFBiH = akcent{rgb(0x1F, 0x5F, 0xAD), rgb(0xE4, 0xEE, 0xFA)}
	akcentRS   = akcent{rgb(0xB0, 0x2A, 0x2A), rgb(0xFB, 0xE9, 0xE9)}
	akcentBD   = akcent{rgb(0x23, 0x7A, 0x3B), rgb(0xE5, 0xF4, 0xE8)}
	akcentBiH  = akcent{rgb(0x4A, 0x4F, 0x9C), rgb(0xEC, 0xEC, 0xF8)}
)

// Fontovi. Visine su u pikselima pri 96 DPI i množe se faktorom skaliranja.
type fontSpec struct {
	lice   string
	visina int32
	tezina int32
}

var (
	fsPretraga   = fontSpec{"Segoe UI", 26, FW_NORMAL}
	fsAppNaslov  = fontSpec{"Segoe UI Semibold", 17, FW_SEMIBOLD}
	fsAppMali    = fontSpec{"Segoe UI", 13, FW_NORMAL}
	fsListaNaziv = fontSpec{"Segoe UI Semibold", 16, FW_SEMIBOLD}
	fsListaPod   = fontSpec{"Segoe UI", 13, FW_NORMAL}
	fsZnacka     = fontSpec{"Segoe UI Semibold", 12, FW_SEMIBOLD}
	fsNaslov     = fontSpec{"Segoe UI Semibold", 28, FW_SEMIBOLD}
	fsPodnaslov  = fontSpec{"Segoe UI", 15, FW_NORMAL}
	fsTekst      = fontSpec{"Segoe UI", 14, FW_NORMAL}
	fsKartNaslov = fontSpec{"Segoe UI Semibold", 18, FW_SEMIBOLD}
	fsMali       = fontSpec{"Segoe UI", 13, FW_NORMAL}
	fsOznakaPolj = fontSpec{"Segoe UI Semibold", 12, FW_SEMIBOLD}
	fsVrijednost = fontSpec{"Consolas", 21, FW_BOLD}
	fsVrijTekst  = fontSpec{"Segoe UI Semibold", 17, FW_SEMIBOLD}
	fsMono       = fontSpec{"Consolas", 15, FW_NORMAL}
	fsMonoBold   = fontSpec{"Consolas", 15, FW_BOLD}
	fsSekcija    = fontSpec{"Segoe UI Semibold", 16, FW_SEMIBOLD}
	fsToast      = fontSpec{"Segoe UI Semibold", 15, FW_SEMIBOLD}
)

// platno je DC sa kešom fontova i četkica, i faktorom skaliranja za DPI.
type platno struct {
	dc      uintptr
	g       uintptr // GDI+ Graphics za zaglađene oblike (0 = obični GDI)
	skala   float64
	fontovi map[fontSpec]uintptr
	cetke   map[uint32]uintptr
	olovke  map[[2]uint32]uintptr
}

func novoPlatno(skala float64) *platno {
	return &platno{skala: skala, fontovi: map[fontSpec]uintptr{}, cetke: map[uint32]uintptr{}, olovke: map[[2]uint32]uintptr{}}
}

func (p *platno) s(v int32) int32 { return int32(float64(v)*p.skala + 0.5) }

func (p *platno) font(f fontSpec) uintptr {
	if h, ok := p.fontovi[f]; ok {
		return h
	}
	h, _, _ := pCreateFontW.Call(
		uintptr(-int(p.s(f.visina))), 0, 0, 0, uintptr(f.tezina), 0, 0, 0,
		DEFAULT_CHARSET, 0, 0, CLEARTYPE_QUALITY, 0,
		uintptr(unsafe.Pointer(utf16(f.lice))))
	p.fontovi[f] = h
	return h
}

func (p *platno) cetka(c uint32) uintptr {
	if h, ok := p.cetke[c]; ok {
		return h
	}
	h, _, _ := pCreateSolidBrush.Call(uintptr(c))
	p.cetke[c] = h
	return h
}

func (p *platno) olovka(c uint32, sirina int32) uintptr {
	k := [2]uint32{c, uint32(sirina)}
	if h, ok := p.olovke[k]; ok {
		return h
	}
	h, _, _ := pCreatePen.Call(PS_SOLID, uintptr(sirina), uintptr(c))
	p.olovke[k] = h
	return h
}

func (p *platno) oslobodi() {
	for _, h := range p.fontovi {
		pDeleteObject.Call(h)
	}
	for _, h := range p.cetke {
		pDeleteObject.Call(h)
	}
	for _, h := range p.olovke {
		pDeleteObject.Call(h)
	}
	p.fontovi, p.cetke, p.olovke = map[fontSpec]uintptr{}, map[uint32]uintptr{}, map[[2]uint32]uintptr{}
}

func (p *platno) popuni(r RECT, c uint32) {
	pFillRect.Call(p.dc, uintptr(unsafe.Pointer(&r)), p.cetka(c))
}

// kutija crta zaobljeni pravougaonik sa ispunom i (opcionalno) rubom.
func (p *platno) kutija(r RECT, radijus int32, ispuna uint32, rub uint32, saRubom bool) {
	if p.g != 0 {
		p.gpKutija(r, radijus, ispuna, rub, saRubom)
		return
	}
	var pen uintptr
	if saRubom {
		pen = p.olovka(rub, 1)
	} else {
		pen, _, _ = pGetStockObject.Call(NULL_PEN)
	}
	staraO, _, _ := pSelectObject.Call(p.dc, pen)
	staraC, _, _ := pSelectObject.Call(p.dc, p.cetka(ispuna))
	d := uintptr(radijus * 2)
	right, bottom := r.Right, r.Bottom
	if !saRubom {
		// NULL_PEN crta pravougaonik za 1px manji
		right++
		bottom++
	}
	pRoundRect.Call(p.dc, uintptr(r.Left), uintptr(r.Top), uintptr(right), uintptr(bottom), d, d)
	pSelectObject.Call(p.dc, staraO)
	pSelectObject.Call(p.dc, staraC)
}

func (p *platno) linija(x1, y1, x2, y2 int32, c uint32, sirina int32) {
	if p.g != 0 {
		p.gpLinija(x1, y1, x2, y2, c, sirina)
		return
	}
	stara, _, _ := pSelectObject.Call(p.dc, p.olovka(c, sirina))
	pMoveToEx.Call(p.dc, uintptr(x1), uintptr(y1), 0)
	pLineTo.Call(p.dc, uintptr(x2), uintptr(y2))
	pSelectObject.Call(p.dc, stara)
}

func (p *platno) krug(r RECT, c uint32, sirina int32) {
	if p.g != 0 {
		p.gpKrug(r, c, sirina)
		return
	}
	staraO, _, _ := pSelectObject.Call(p.dc, p.olovka(c, sirina))
	nb, _, _ := pGetStockObject.Call(NULL_BRUSH)
	staraC, _, _ := pSelectObject.Call(p.dc, nb)
	pEllipse.Call(p.dc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom))
	pSelectObject.Call(p.dc, staraO)
	pSelectObject.Call(p.dc, staraC)
}

// tekst crta tekst u pravougaoniku; vraća visinu iscrtanog teksta.
func (p *platno) tekst(s string, r RECT, f fontSpec, c uint32, flags uint32) int32 {
	if s == "" {
		return 0
	}
	stari, _, _ := pSelectObject.Call(p.dc, p.font(f))
	pSetTextColor.Call(p.dc, uintptr(c))
	pSetBkMode.Call(p.dc, TRANSPARENT)
	h, _, _ := pDrawTextW.Call(p.dc, uintptr(unsafe.Pointer(utf16(s))), ^uintptr(0),
		uintptr(unsafe.Pointer(&r)), uintptr(flags|DT_NOPREFIX))
	pSelectObject.Call(p.dc, stari)
	return int32(h)
}

// mjeri vraća visinu teksta prelomljenog na datu širinu.
func (p *platno) mjeri(s string, sirina int32, f fontSpec) int32 {
	if s == "" {
		return 0
	}
	r := RECT{0, 0, sirina, 0}
	stari, _, _ := pSelectObject.Call(p.dc, p.font(f))
	pDrawTextW.Call(p.dc, uintptr(unsafe.Pointer(utf16(s))), ^uintptr(0),
		uintptr(unsafe.Pointer(&r)), DT_CALCRECT|DT_WORDBREAK|DT_NOPREFIX)
	pSelectObject.Call(p.dc, stari)
	return r.Bottom
}

// sirinaTeksta vraća širinu jednog reda teksta.
func (p *platno) sirinaTeksta(s string, f fontSpec) int32 {
	if s == "" {
		return 0
	}
	stari, _, _ := pSelectObject.Call(p.dc, p.font(f))
	u := utf16Slice(s)
	var sz SIZE
	pGetTextExtentPoint32W.Call(p.dc, uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)), uintptr(unsafe.Pointer(&sz)))
	pSelectObject.Call(p.dc, stari)
	return sz.CX
}

// visinaReda vraća visinu jednog reda teksta u datom fontu.
func (p *platno) visinaReda(f fontSpec) int32 {
	return p.mjeri("Ag", 10000, f)
}

func utf16Slice(s string) []uint16 {
	var out []uint16
	for _, r := range s {
		if r >= 0x10000 {
			r -= 0x10000
			out = append(out, uint16(0xD800+(r>>10)), uint16(0xDC00+(r&0x3FF)))
		} else {
			out = append(out, uint16(r))
		}
	}
	if len(out) == 0 {
		out = []uint16{0}
	}
	return out
}

func (p *platno) klip(r RECT) {
	pIntersectClipRect.Call(p.dc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right), uintptr(r.Bottom))
	p.gpKlip(r)
}

func (p *platno) bezKlipa() {
	pSelectClipRgn.Call(p.dc, 0)
	p.gpBezKlipa()
}

// lupa crta ikonu lupe (pretraga).
func (p *platno) lupa(cx, cy int32, c uint32) {
	r := p.s(9)
	deb := p.s(2) + 1
	p.krug(RECT{cx - r, cy - r, cx + r, cy + r}, c, deb)
	d := int32(float64(r) * 0.72)
	p.linija(cx+d, cy+d, cx+d+p.s(7), cy+d+p.s(7), c, deb+1)
}

// ikonaKopiraj crta dva preklopljena lista (kopiraj).
func (p *platno) ikonaKopiraj(x, y int32, c uint32) {
	w, h := p.s(10), p.s(12)
	o := p.s(4)
	p.kutija(RECT{x + o, y, x + o + w, y + h}, p.s(2), bojaPovrsina, c, true)
	p.kutija(RECT{x, y + o, x + w, y + o + h}, p.s(2), bojaPovrsina, c, true)
}

// kvacica crta znak ✓.
func (p *platno) kvacica(x, y int32, c uint32) {
	d := p.s(2)
	p.linija(x, y+p.s(5), x+p.s(4), y+p.s(9), c, d)
	p.linija(x+p.s(4), y+p.s(9), x+p.s(11), y+p.s(1), c, d)
}

// upozorenjeIkona crta mali trougao sa uskličnikom.
func (p *platno) upozorenjeIkona(x, y int32, c uint32) {
	s := p.s(14)
	p.linija(x+s/2, y, x, y+s, c, p.s(2))
	p.linija(x, y+s, x+s, y+s, c, p.s(2))
	p.linija(x+s, y+s, x+s/2, y, c, p.s(2))
	p.linija(x+s/2, y+p.s(5), x+s/2, y+p.s(9), c, p.s(2))
	p.linija(x+s/2, y+p.s(11), x+s/2, y+p.s(12), c, p.s(2))
}
