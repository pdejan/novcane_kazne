//go:build windows

package main

import (
	"fmt"
	"strings"
	"time"
	"unsafe"

	"github.com/pdejan/novcane_kazne/baza"
)

func (a *aplikacija) crtaj() {
	var ps PAINTSTRUCT
	hdc, _, _ := pBeginPaint.Call(a.hwnd, uintptr(unsafe.Pointer(&ps)))
	defer pEndPaint.Call(a.hwnd, uintptr(unsafe.Pointer(&ps)))
	c := clientRect(a.hwnd)
	if c.W() <= 0 || c.H() <= 0 {
		return
	}
	mem, _, _ := pCreateCompatibleDC.Call(hdc)
	bmp, _, _ := pCreateCompatibleBitmap.Call(hdc, uintptr(c.W()), uintptr(c.H()))
	stari, _, _ := pSelectObject.Call(mem, bmp)
	a.p.dc = mem
	a.p.gpPocni()
	a.zone = a.zone[:0]
	a.klipR = c

	a.p.popuni(c, bojaPozadina)
	a.crtajZaglavlje()
	a.crtajPretragu()
	if a.infoOtvoren {
		a.crtajInformacije()
	} else {
		a.crtajListu()
		a.crtajDetalje()
	}
	a.crtajPodnozje()
	a.crtajToast()

	a.p.gpZavrsi()
	pBitBlt.Call(hdc, 0, 0, uintptr(c.W()), uintptr(c.H()), mem, 0, 0, SRCCOPY)
	pSelectObject.Call(mem, stari)
	pDeleteObject.Call(bmp)
	pDeleteDC.Call(mem)
	a.p.dc = 0
}

// dodajZonu pamti klikabilan dio (samo vidljivi dio unutar trenutnog klipa).
func (a *aplikacija) dodajZonu(r RECT, v vrstaZone, indeks int, tekst, opis string) bool {
	k := a.klipR
	if r.Left < k.Left {
		r.Left = k.Left
	}
	if r.Top < k.Top {
		r.Top = k.Top
	}
	if r.Right > k.Right {
		r.Right = k.Right
	}
	if r.Bottom > k.Bottom {
		r.Bottom = k.Bottom
	}
	if r.W() <= 0 || r.H() <= 0 {
		return false
	}
	a.zone = append(a.zone, zona{r: r, vrsta: v, indeks: indeks, tekst: tekst, opis: opis})
	return r.sadrzi(a.mis.X, a.mis.Y)
}

func (a *aplikacija) postaviKlip(r RECT) {
	a.p.bezKlipa()
	a.p.klip(r)
	a.klipR = r
}

func (a *aplikacija) skiniKlip() {
	a.p.bezKlipa()
	a.klipR = clientRect(a.hwnd)
}

func (a *aplikacija) crtajZaglavlje() {
	p, r := a.p, a.rZagl
	p.popuni(r, bojaZaglavlje)
	m := p.s(20)

	// mala "uplatnica" kao logo
	lr := RECT{m, r.Top + p.s(14), m + p.s(30), r.Top + p.s(38)}
	p.kutija(lr, p.s(4), rgb(0xF2, 0xC2, 0x3A), 0, false)
	p.linija(lr.Left+p.s(6), lr.Top+p.s(8), lr.Right-p.s(6), lr.Top+p.s(8), bojaZaglavlje, p.s(2))
	p.linija(lr.Left+p.s(6), lr.Top+p.s(14), lr.Right-p.s(12), lr.Top+p.s(14), bojaZaglavlje, p.s(2))

	x := lr.Right + p.s(12)

	// Desno nalijevo: "Ažuriraj bazu", status baze, "Informacije".
	b := a.trenutnaBaza()
	dugme := "Ažuriraj bazu"
	if a.azUToku {
		dugme = "Ažuriranje…"
	}
	dr := a.dugmeZaglavlja(r.Right-m, dugme, zonaAzuriraj, false)

	poruka, boja := a.statusPoruka()
	status := fmt.Sprintf("Baza od %s  ·  verzija %d", baza.FormatDatuma(b.Datum), b.Verzija)
	infoW := p.sirinaTeksta("Informacije", fsZnacka) + p.s(28)
	naslov := "Šifrarnik za uplate novčanih kazni u Bosni i Hercegovini"
	// Na uskom prozoru status se skraćuje da naslov ostane čitljiv.
	potrebno := p.sirinaTeksta(naslov, fsAppNaslov) + p.s(24) + infoW + p.s(16) +
		p.sirinaTeksta(status, fsAppMali) + p.s(36) + p.sirinaTeksta(poruka, fsAppMali) + p.s(16)
	if x+potrebno > dr.Left {
		status = fmt.Sprintf("v%d", b.Verzija)
	}
	sx := dr.Left - p.s(16)
	pw := p.sirinaTeksta(poruka, fsAppMali)
	p.tekst(poruka, RECT{sx - pw, r.Top, sx, r.Bottom}, fsAppMali, bojaZaglTekst2, DT_SINGLELINE|DT_VCENTER|DT_RIGHT)
	tx := sx - pw - p.s(14)
	d := p.s(8)
	tacka := RECT{tx - d, r.Top + (r.H()-d)/2, tx, r.Top + (r.H()-d)/2 + d}
	p.kutija(tacka, d/2, boja, 0, false)
	sw := p.sirinaTeksta(status, fsAppMali)
	sx2 := tacka.Left - p.s(14)
	p.tekst(status, RECT{sx2 - sw, r.Top, sx2, r.Bottom}, fsAppMali, bojaPovrsina, DT_SINGLELINE|DT_VCENTER|DT_RIGHT)

	ir := a.dugmeZaglavlja(sx2-sw-p.s(16), "Informacije", zonaInfo, a.infoOtvoren)

	p.tekst(naslov, RECT{x, r.Top, ir.Left - p.s(20), r.Bottom}, fsAppNaslov, bojaPovrsina, DT_SINGLELINE|DT_VCENTER|DT_END_ELLIPSIS)
}

// dugmeZaglavlja crta dugme u plavoj traci čija je desna ivica na x.
func (a *aplikacija) dugmeZaglavlja(desno int32, tekst string, v vrstaZone, aktivno bool) RECT {
	p, r := a.p, a.rZagl
	w := p.sirinaTeksta(tekst, fsZnacka) + p.s(28)
	dr := RECT{desno - w, r.Top + p.s(12), desno, r.Bottom - p.s(12)}
	hover := a.dodajZonu(dr, v, 0, "", "")
	ispuna := rgb(0x22, 0x36, 0x54)
	switch {
	case aktivno:
		ispuna = akcentFBiH.jaka
	case hover:
		ispuna = rgb(0x2E, 0x48, 0x6E)
	}
	p.kutija(dr, p.s(6), ispuna, rgb(0x3A, 0x52, 0x76), true)
	p.tekst(tekst, dr, fsZnacka, bojaPovrsina, DT_SINGLELINE|DT_VCENTER|DT_CENTER)
	return dr
}

func (a *aplikacija) statusPoruka() (string, uint32) {
	switch a.azStanje {
	case azProvjeraUToku:
		return "provjera…", rgb(0x9E, 0xB4, 0xD6)
	case azAzurno:
		return "ažurno", rgb(0x5C, 0xC2, 0x6E)
	case azPreuzetaNova:
		return "ažurirano danas", rgb(0x5C, 0xC2, 0x6E)
	case azGreska:
		if strings.Contains(a.azPoruka, "novij") {
			return "potrebna novija aplikacija", rgb(0xF2, 0xA9, 0x3B)
		}
		return "bez veze – sačuvana baza", rgb(0xF2, 0xA9, 0x3B)
	}
	if a.stanje.PosljednjaProvjera == time.Now().Format("2006-01-02") {
		return "ažurno", rgb(0x5C, 0xC2, 0x6E)
	}
	return "nije provjereno", rgb(0x9E, 0xB4, 0xD6)
}

func (a *aplikacija) crtajPretragu() {
	p, r := a.p, a.rPretraga
	p.kutija(r, p.s(12), akcentFBiH.jaka, 0, false)
	unutra := RECT{r.Left + p.s(2), r.Top + p.s(2), r.Right - p.s(2), r.Bottom - p.s(2)}
	p.kutija(unutra, p.s(10), bojaPovrsina, 0, false)
	p.lupa(r.Left+p.s(30), r.Top+r.H()/2-p.s(2), akcentFBiH.jaka)

	desno := r.Right - p.s(18)
	if trimiraj(a.upit) != "" {
		// dugme × za brisanje pretrage
		xr := RECT{desno - p.s(30), r.Top + (r.H()-p.s(30))/2, desno, r.Top + (r.H()-p.s(30))/2 + p.s(30)}
		boja := bojaTekst3
		if a.dodajZonu(xr, zonaObrisi, 0, "", "") {
			p.kutija(xr, p.s(15), bojaHover, 0, false)
			boja = bojaTekst
		}
		cx, cy, d := xr.Left+xr.W()/2, xr.Top+xr.H()/2, p.s(6)
		p.linija(cx-d, cy-d, cx+d, cy+d, boja, p.s(2))
		p.linija(cx+d, cy-d, cx-d, cy+d, boja, p.s(2))
		desno = xr.Left - p.s(12)
	}
	n := len(a.rezultati)
	var t string
	if trimiraj(a.upit) == "" {
		t = fmt.Sprintf("svi unosi (%d)", n)
	} else {
		t = fmt.Sprintf("%d %s", n, mnozina(n, "rezultat", "rezultata", "rezultata"))
	}
	p.tekst(t, RECT{desno - p.s(160), r.Top, desno, r.Bottom}, fsMali, bojaTekst3, DT_SINGLELINE|DT_VCENTER|DT_RIGHT)
}

func (a *aplikacija) crtajListu() {
	p, r := a.p, a.rLista
	p.kutija(r, p.s(10), bojaPovrsina, bojaRub, true)
	unutra := RECT{r.Left + 1, r.Top + 1, r.Right - 1, r.Bottom - 1}
	a.postaviKlip(unutra)
	defer a.skiniKlip()

	rh := a.visinaRedaListe()
	a.listaSadrzaj = int32(len(a.rezultati))*rh + p.s(12)
	a.ogranicScroll()

	if len(a.rezultati) == 0 {
		y := r.Top + p.s(40)
		p.tekst("Nema rezultata", RECT{r.Left + p.s(20), y, r.Right - p.s(20), y + p.s(26)}, fsListaNaziv, bojaTekst, DT_SINGLELINE|DT_CENTER)
		y += p.s(30)
		p.tekst("Pokušajte sa nazivom opštine ili grada, kantonom (npr. TK, KS), šifrom opštine ili dijelom računa.",
			RECT{r.Left + p.s(24), y, r.Right - p.s(24), y + p.s(120)}, fsMali, bojaTekst2, DT_WORDBREAK|DT_CENTER)
		return
	}

	y := r.Top + p.s(6) - a.listaScroll
	for i, u := range a.rezultati {
		red := RECT{r.Left + p.s(6), y, r.Right - p.s(6), y + rh - p.s(2)}
		y += rh
		if red.Bottom < r.Top || red.Top > r.Bottom {
			continue
		}
		akc := akcentZa(u.Entitet)
		hover := a.dodajZonu(red, zonaLista, i, "", "")
		izabran := i == a.izabran
		switch {
		case izabran:
			p.kutija(red, p.s(8), akc.svijetla, 0, false)
			p.kutija(RECT{red.Left, red.Top + p.s(10), red.Left + p.s(4), red.Bottom - p.s(10)}, p.s(2), akc.jaka, 0, false)
		case hover:
			p.kutija(red, p.s(8), bojaHover, 0, false)
		}
		// oznaka entiteta desno
		zn := kratkoEntitet(u.Entitet)
		zw := p.sirinaTeksta(zn, fsZnacka) + p.s(14)
		zy := red.Top + p.s(11)
		if u.Podnaslov == "" {
			zy = red.Top + (red.H()-p.s(22))/2
		}
		zr := RECT{red.Right - p.s(10) - zw, zy, red.Right - p.s(10), zy + p.s(22)}
		zisp := akc.svijetla
		if izabran {
			zisp = bojaPovrsina
		}
		p.kutija(zr, p.s(11), zisp, 0, false)
		p.tekst(zn, zr, fsZnacka, akc.jaka, DT_SINGLELINE|DT_VCENTER|DT_CENTER)

		tx := red.Left + p.s(16)
		// Dugi nazivi (kantoni) se prvo malo smanje, pa tek onda skraćuju.
		fn := fsListaNaziv
		for fn.visina > 14 && p.sirinaTeksta(u.Naziv, fn) > zr.Left-p.s(8)-tx {
			fn.visina--
		}
		if u.Podnaslov == "" {
			p.tekst(u.Naziv, RECT{tx, red.Top, zr.Left - p.s(8), red.Bottom}, fn, bojaTekst, DT_SINGLELINE|DT_VCENTER|DT_END_ELLIPSIS)
		} else {
			p.tekst(u.Naziv, RECT{tx, red.Top + p.s(8), zr.Left - p.s(8), red.Top + p.s(32)}, fn, bojaTekst, DT_SINGLELINE|DT_VCENTER|DT_END_ELLIPSIS)
			p.tekst(u.Podnaslov, RECT{tx, red.Top + p.s(32), red.Right - p.s(10), red.Bottom - p.s(6)}, fsListaPod, bojaTekst2, DT_SINGLELINE|DT_VCENTER|DT_END_ELLIPSIS)
		}
	}
	a.crtajKlizac(r, a.listaScroll, a.listaSadrzaj)
}

// crtajKlizac crta tanki indikator pomjeranja (točkić miša pomjera sadržaj).
func (a *aplikacija) crtajKlizac(r RECT, scroll, sadrzaj int32) {
	p := a.p
	pogled := r.H()
	if sadrzaj <= pogled || sadrzaj <= 0 {
		return
	}
	trak := pogled - p.s(16)
	h := trak * pogled / sadrzaj
	if h < p.s(30) {
		h = p.s(30)
	}
	y := r.Top + p.s(8) + (trak-h)*scroll/(sadrzaj-pogled)
	x := r.Right - p.s(7)
	p.kutija(RECT{x, y, x + p.s(4), y + h}, p.s(2), bojaRubJaki, 0, false)
}

func (a *aplikacija) crtajDetalje() {
	p, r := a.p, a.rDetalji
	p.kutija(r, p.s(10), bojaPovrsina, bojaRub, true)
	if !a.imaPrikaz {
		p.tekst("Izaberite unos sa lijeve strane.", r, fsPodnaslov, bojaTekst3, DT_SINGLELINE|DT_VCENTER|DT_CENTER)
		return
	}
	a.crtajPrikaz(r, &a.prikaz, &a.detaljScroll, &a.detaljSadrzaj)
}

// crtajInformacije crta panel "Informacije" preko liste i detalja.
func (a *aplikacija) crtajInformacije() {
	p, r := a.p, a.rInfo()
	p.kutija(r, p.s(10), bojaPovrsina, bojaRub, true)
	a.crtajPrikaz(r, &a.infoPrikaz, &a.infoScroll, &a.infoSadrzaj)
	// dugme × za zatvaranje (Esc ili kucanje također zatvara)
	xr := RECT{r.Right - p.s(46), r.Top + p.s(14), r.Right - p.s(14), r.Top + p.s(46)}
	boja := bojaTekst3
	if a.dodajZonu(xr, zonaZatvoriInfo, 0, "", "") {
		p.kutija(xr, p.s(16), bojaHover, 0, false)
		boja = bojaTekst
	}
	cx, cy, d := xr.Left+xr.W()/2, xr.Top+xr.H()/2, p.s(7)
	p.linija(cx-d, cy-d, cx+d, cy+d, boja, p.s(2))
	p.linija(cx+d, cy-d, cx-d, cy+d, boja, p.s(2))
}

// crtajPrikaz crta jedan prikaz (naslov, značke, napomene, kartice, tabele)
// u panelu r sa zadatim pomakom; pamti visinu sadržaja za klizanje.
func (a *aplikacija) crtajPrikaz(r RECT, pr *baza.Prikaz, scroll, sadrzaj *int32) {
	p := a.p
	unutra := RECT{r.Left + 1, r.Top + 1, r.Right - 1, r.Bottom - 1}
	a.postaviKlip(unutra)
	defer a.skiniKlip()

	akc := akcentZa(pr.Entitet)
	pad := p.s(26)
	x := r.Left + pad
	w := r.W() - 2*pad
	y := r.Top + p.s(20) - *scroll

	// Naslov + značke u istom redu (ako stanu).
	th := p.visinaReda(fsNaslov)
	nw := p.sirinaTeksta(pr.Naslov, fsNaslov)
	if nw > w {
		nw = w
	}
	p.tekst(pr.Naslov, RECT{x, y, x + nw, y + th}, fsNaslov, bojaTekst, DT_SINGLELINE|DT_END_ELLIPSIS)
	zh := p.s(24)
	znackeW := int32(0)
	for _, z := range pr.Oznake {
		znackeW += p.sirinaTeksta(z, fsZnacka) + p.s(20) + p.s(8)
	}
	zx, zy := x+nw+p.s(16), y+(th-zh)/2+p.s(2)
	if zx+znackeW > x+w-p.s(40) {
		zx, zy = x, y+th+p.s(6)
		y += zh + p.s(8)
	}
	for i, z := range pr.Oznake {
		zw := p.sirinaTeksta(z, fsZnacka) + p.s(20)
		zr := RECT{zx, zy, zx + zw, zy + zh}
		if i == 0 {
			p.kutija(zr, p.s(12), akc.jaka, 0, false)
			p.tekst(z, zr, fsZnacka, bojaPovrsina, DT_SINGLELINE|DT_VCENTER|DT_CENTER)
		} else {
			p.kutija(zr, p.s(12), akc.svijetla, 0, false)
			p.tekst(z, zr, fsZnacka, akc.jaka, DT_SINGLELINE|DT_VCENTER|DT_CENTER)
		}
		zx += zw + p.s(8)
	}
	y += th + p.s(2)
	if pr.Podnaslov != "" {
		y += p.tekst(pr.Podnaslov, RECT{x, y, x + w, y + p.s(60)}, fsPodnaslov, bojaTekst2, DT_WORDBREAK)
	}
	y += p.s(14)

	for _, n := range pr.Uvod {
		y += a.crtajNapomenu(x, y, w, n, true) + p.s(8)
	}
	y += p.s(8)

	if len(pr.Kartice) > 1 && pr.Entitet != baza.EntitetBiH {
		p.tekst("KO JE IZDAO PREKRŠAJNI NALOG?", RECT{x, y, x + w, y + p.s(20)}, fsOznakaPolj, bojaTekst3, DT_SINGLELINE)
		y += p.s(24)
	}
	y = a.crtajKartice(x, y, w, pr.Kartice, akc)

	for _, t := range pr.Tabele {
		y += p.s(26)
		y += a.crtajTabelu(x, y, w, t)
	}
	if len(pr.Dodatak) > 0 {
		y += p.s(24)
		p.linija(x, y, x+w, y, bojaRub, 1)
		y += p.s(16)
		for _, n := range pr.Dodatak {
			if n.Upozorenje {
				y += a.crtajNapomenu(x, y, w, n, true) + p.s(8)
			} else {
				y += p.tekst(n.Tekst, RECT{x, y, x + w, y + p.s(400)}, fsMali, bojaTekst3, DT_WORDBREAK) + p.s(8)
			}
		}
	}
	y += p.s(20)
	*sadrzaj = y + *scroll - r.Top
	if max := *sadrzaj - r.H(); *scroll > max && max >= 0 {
		// sadržaj se smanjio (npr. širi prozor) – vrati pomak u granice
		*scroll = max
		invalidate(a.hwnd)
	}
	a.crtajKlizac(r, *scroll, *sadrzaj)
}

// crtajNapomenu crta pasus; upozorenja u žutoj kutiji. Vraća visinu.
func (a *aplikacija) crtajNapomenu(x, y, w int32, n baza.Napomena, crtaj bool) int32 {
	p := a.p
	if !n.Upozorenje {
		h := p.mjeri(n.Tekst, w, fsTekst)
		if crtaj {
			p.tekst(n.Tekst, RECT{x, y, x + w, y + h}, fsTekst, bojaTekst2, DT_WORDBREAK)
		}
		return h
	}
	pad := p.s(10)
	ikona := p.s(26)
	th := p.mjeri(n.Tekst, w-2*pad-ikona, fsTekst)
	h := th + 2*pad
	if crtaj {
		p.kutija(RECT{x, y, x + w, y + h}, p.s(8), bojaUpozPoz, bojaUpozRub, true)
		p.upozorenjeIkona(x+pad, y+pad+p.s(2), bojaUpozTekst)
		p.tekst(n.Tekst, RECT{x + pad + ikona, y + pad, x + w - pad, y + pad + th}, fsTekst, bojaUpozTekst, DT_WORDBREAK)
	}
	return h
}

// crtajKartice raspoređuje kartice u kolone (koliko stane) i vraća novo y.
func (a *aplikacija) crtajKartice(x, y, w int32, kartice []baza.Kartica, akc akcent) int32 {
	if len(kartice) == 0 {
		return y
	}
	p := a.p
	razmak := p.s(14)
	kolone := len(kartice)
	for kolone > 1 && (w-int32(kolone-1)*razmak)/int32(kolone) < p.s(285) {
		kolone--
	}
	kw := (w - int32(kolone-1)*razmak) / int32(kolone)
	if kw > p.s(560) {
		kw = p.s(560) // jedna kartica preko cijele širine se teško čita
	}
	for i := 0; i < len(kartice); i += kolone {
		kraj := i + kolone
		if kraj > len(kartice) {
			kraj = len(kartice)
		}
		var vis int32
		for j := i; j < kraj; j++ {
			if h := a.crtajKarticu(0, 0, kw, 0, &kartice[j], akcentKartice(&kartice[j], akc), false); h > vis {
				vis = h
			}
		}
		for j := i; j < kraj; j++ {
			kx := x + int32(j-i)*(kw+razmak)
			a.crtajKarticu(kx, y, kw, vis, &kartice[j], akcentKartice(&kartice[j], akc), true)
		}
		y += vis + razmak
	}
	return y - razmak
}

// akcentKartice: kartica sa vlastitim entitetom (Informacije) ima njegovu boju.
func akcentKartice(k *baza.Kartica, podrazumijevani akcent) akcent {
	if k.Entitet != baza.EntitetBiH {
		return akcentZa(k.Entitet)
	}
	return podrazumijevani
}

// crtajKarticu crta jednu uplatnicu. Sa crtaj=false samo mjeri visinu.
func (a *aplikacija) crtajKarticu(x, y, w, h int32, k *baza.Kartica, akc akcent, crtaj bool) int32 {
	p := a.p
	pad := p.s(16)
	if crtaj {
		p.kutija(RECT{x, y, x + w, y + h}, p.s(10), akc.jaka, 0, false)
		p.kutija(RECT{x, y + p.s(5), x + w, y + h}, p.s(10), bojaPovrsina, bojaRub, true)
	}
	iw := w - 2*pad
	cx := x + pad
	cy := y + p.s(5) + pad

	nh := p.mjeri(k.Naslov, iw, fsKartNaslov)
	if crtaj {
		p.tekst(k.Naslov, RECT{cx, cy, cx + iw, cy + nh}, fsKartNaslov, akc.jaka, DT_WORDBREAK)
	}
	cy += nh + p.s(2)
	if k.Opis != "" {
		oh := p.mjeri(k.Opis, iw, fsMali)
		if crtaj {
			p.tekst(k.Opis, RECT{cx, cy, cx + iw, cy + oh}, fsMali, bojaTekst2, DT_WORDBREAK)
		}
		cy += oh
	}
	if k.Primalac != "" {
		cy += p.s(8)
		ph := p.mjeri(k.Primalac, iw, fsTekst)
		if crtaj {
			p.tekst(k.Primalac, RECT{cx, cy, cx + iw, cy + ph}, fsTekst, bojaTekst, DT_WORDBREAK)
		}
		cy += ph
	}
	cy += p.s(12)
	if crtaj {
		p.linija(cx, cy, cx+iw, cy, bojaRub, 1)
	}
	cy += p.s(12)

	lh := p.visinaReda(fsOznakaPolj)
	vh := p.s(38)
	for _, f := range k.Polja {
		if crtaj {
			p.tekst(strings.ToUpper(f.Oznaka), RECT{cx, cy, cx + iw, cy + lh}, fsOznakaPolj, bojaTekst3, DT_SINGLELINE)
		}
		cy += lh + p.s(3)
		if crtaj {
			a.crtajVrijednost(RECT{cx, cy, cx + iw, cy + vh}, f)
		}
		cy += vh
		if f.Opis != "" {
			oh := p.mjeri(f.Opis, iw, fsMali)
			if crtaj {
				boja := bojaTekst2
				if f.Upozorenje {
					boja = bojaUpozTekst
				}
				p.tekst(f.Opis, RECT{cx, cy + p.s(4), cx + iw, cy + p.s(4) + oh}, fsMali, boja, DT_WORDBREAK)
			}
			cy += oh + p.s(3)
		}
		cy += p.s(10)
	}

	if len(k.Ostali) > 0 {
		// Dugme koje otvara/zatvara ostale račune (po defaultu zatvoreno –
		// u praksi se koristi prvi račun).
		cy += p.s(2)
		bh := p.s(34)
		if crtaj {
			br := RECT{cx, cy, cx + iw, cy + bh}
			ispuna, rub := bojaPolje, bojaRub
			if a.dodajZonu(br, zonaOstali, 0, "", "") {
				ispuna, rub = bojaPoljeHover, akcentFBiH.jaka
			}
			p.kutija(br, p.s(6), ispuna, rub, true)
			naslov := fmt.Sprintf("%s (%d)", strings.ToUpper(k.OstaliNaslov), len(k.Ostali))
			p.tekst(naslov, RECT{cx + p.s(12), cy, cx + iw - p.s(34), cy + bh}, fsOznakaPolj, bojaTekst2, DT_SINGLELINE|DT_VCENTER|DT_END_ELLIPSIS)
			// strelica: dolje kad je zatvoreno, gore kad je otvoreno
			sx, sy, d := cx+iw-p.s(20), cy+bh/2, p.s(5)
			if a.ostaliOtvoreni {
				p.linija(sx-d, sy+d/2, sx, sy-d/2, bojaTekst2, p.s(2))
				p.linija(sx, sy-d/2, sx+d, sy+d/2, bojaTekst2, p.s(2))
			} else {
				p.linija(sx-d, sy-d/2, sx, sy+d/2, bojaTekst2, p.s(2))
				p.linija(sx, sy+d/2, sx+d, sy-d/2, bojaTekst2, p.s(2))
			}
		}
		cy += bh + p.s(6)
		rh := p.s(40)
		ostali := k.Ostali
		if !a.ostaliOtvoreni {
			ostali = nil
		}
		for _, o := range ostali {
			if crtaj {
				rr := RECT{cx - p.s(6), cy, cx + iw + p.s(6), cy + rh}
				if a.dodajZonu(rr, zonaKopija, 0, o.Kopija, o.Oznaka) {
					p.kutija(rr, p.s(6), bojaPoljeHover, 0, false)
				}
				p.tekst(o.Vrijednost, RECT{cx, cy + p.s(2), cx + iw, cy + p.s(22)}, fsMonoBold, bojaTekst, DT_SINGLELINE|DT_VCENTER)
				p.tekst(o.Oznaka, RECT{cx, cy + p.s(21), cx + iw, cy + rh - p.s(2)}, fsMali, bojaTekst2, DT_SINGLELINE|DT_VCENTER|DT_END_ELLIPSIS)
			}
			cy += rh
		}
		cy += p.s(10)
	}
	for _, n := range k.Napomene {
		cy += a.crtajNapomenu(cx, cy, iw, n, crtaj) + p.s(8)
	}
	cy += pad - p.s(12)
	return cy - y
}

// crtajVrijednost crta "kućicu" uplatnice sa vrijednošću.
func (a *aplikacija) crtajVrijednost(r RECT, f baza.Polje) {
	p := a.p
	kopira := f.Kopija != ""
	hover := false
	if kopira {
		hover = a.dodajZonu(r, zonaKopija, 0, f.Kopija, f.Oznaka)
	}
	ispuna, rub, saRubom := bojaPolje, bojaRub, false
	tekstBoja := bojaTekst
	switch {
	case hover:
		ispuna, rub, saRubom = bojaPoljeHover, akcentFBiH.jaka, true
	case f.Upozorenje:
		ispuna, rub, saRubom = bojaUpozPoz, bojaUpozRub, true
	}
	if !kopira {
		tekstBoja = bojaTekst2
		if f.Upozorenje {
			tekstBoja = bojaUpozTekst
		}
	}
	p.kutija(r, p.s(6), ispuna, rub, saRubom)
	font := fsVrijTekst
	numericko := kopira && baza.Cifre(f.Vrijednost) != ""
	if numericko {
		font = fsVrijednost
	}
	desno := r.Right - p.s(12)
	if kopira {
		ix := r.Right - p.s(30)
		boja := bojaTekst3
		if hover {
			boja = akcentFBiH.jaka
		}
		p.ikonaKopiraj(ix, r.Top+(r.H()-p.s(16))/2, boja)
		desno = ix - p.s(6)
	}
	lijevo := r.Left + p.s(12)
	if numericko {
		// Račun se nikad ne skraćuje: font se smanjuje dok ne stane cijeli.
		for font.visina > 13 && p.sirinaTeksta(f.Vrijednost, font) > desno-lijevo {
			font.visina--
		}
	}
	p.tekst(f.Vrijednost, RECT{lijevo, r.Top, desno, r.Bottom}, font, tekstBoja, DT_SINGLELINE|DT_VCENTER|DT_END_ELLIPSIS)
}

func (a *aplikacija) crtajTabelu(x, y, w int32, t baza.Tabela) int32 {
	p := a.p
	y0 := y
	if t.Naslov != "" {
		y += p.tekst(t.Naslov, RECT{x, y, x + w, y + p.s(60)}, fsSekcija, bojaTekst, DT_WORDBREAK) + p.s(10)
	}
	// širine kolona
	ukupno := 0
	for _, s := range t.Sirine {
		ukupno += s
	}
	sirine := make([]int32, len(t.Kolone))
	for i := range sirine {
		if len(t.Sirine) == len(t.Kolone) && ukupno > 0 {
			sirine[i] = w * int32(t.Sirine[i]) / int32(ukupno)
		} else {
			sirine[i] = w / int32(len(t.Kolone))
		}
	}
	rh := p.s(32)
	p.kutija(RECT{x, y, x + w, y + rh}, p.s(6), bojaPolje, 0, false)
	cx := x
	for i, k := range t.Kolone {
		p.tekst(strings.ToUpper(k), RECT{cx + p.s(10), y, cx + sirine[i] - p.s(6), y + rh}, fsOznakaPolj, bojaTekst3, DT_SINGLELINE|DT_VCENTER|DT_END_ELLIPSIS)
		cx += sirine[i]
	}
	y += rh
	for _, red := range t.Redovi {
		if y+rh >= a.klipR.Top && y <= a.klipR.Bottom {
			cx = x
			for i, c := range red {
				if i >= len(sirine) {
					break
				}
				cr := RECT{cx + p.s(2), y + p.s(2), cx + sirine[i] - p.s(2), y + rh - p.s(2)}
				boja := bojaTekst
				font := fsTekst
				if c.Mono {
					font = fsMono
				}
				switch {
				case c.Kopija != "":
					if a.dodajZonu(cr, zonaKopija, 0, c.Kopija, t.Kolone[i]) {
						p.kutija(cr, p.s(5), bojaPoljeHover, 0, false)
						boja = akcentFBiH.jaka
					}
					if c.Mono {
						font = fsMonoBold
					}
				case c.Idi != "":
					boja = bojaLink
					if a.dodajZonu(cr, zonaIdi, 0, c.Idi, "") {
						p.kutija(cr, p.s(5), bojaPoljeHover, 0, false)
					}
				}
				p.tekst(c.Tekst, RECT{cx + p.s(10), y, cx + sirine[i] - p.s(6), y + rh}, font, boja, DT_SINGLELINE|DT_VCENTER|DT_END_ELLIPSIS)
				cx += sirine[i]
			}
		}
		y += rh
		p.linija(x, y, x+w, y, bojaRub, 1)
	}
	return y - y0
}

// upozorenjeNalog stoji u donjoj traci, uvijek vidljivo.
const upozorenjeNalog = "Ako se podaci na prekršajnom nalogu razlikuju od ovih podataka, uvijek važi nalog."

func (a *aplikacija) crtajPodnozje() {
	p, r := a.p, a.rPodn
	m := p.s(22)
	verzija := "Aplikacija " + verzijaAplikacije
	desno := r.Right - m - p.sirinaTeksta(verzija, fsMali) - p.s(24)
	p.tekst(verzija, RECT{desno, r.Top, r.Right - m, r.Bottom}, fsMali, bojaTekst3, DT_SINGLELINE|DT_VCENTER|DT_RIGHT)

	savjet := "↑ ↓  izbor   ·   Esc  briše pretragu   ·   klik na vrijednost = kopiraj   ·   F1  informacije   ·   F5  ažuriraj bazu"
	ikona := p.s(22)
	uw := p.sirinaTeksta(upozorenjeNalog, fsZnacka)
	if m+p.sirinaTeksta(savjet, fsMali)+p.s(24)+ikona+uw > desno {
		savjet = "↑ ↓   ·   Esc   ·   klik = kopiraj   ·   F1   ·   F5"
	}
	sw := p.sirinaTeksta(savjet, fsMali)
	p.tekst(savjet, RECT{m, r.Top, m + sw, r.Bottom}, fsMali, bojaTekst3, DT_SINGLELINE|DT_VCENTER)
	x := m + sw + p.s(24)
	p.upozorenjeIkona(x, r.Top+(r.H()-p.s(14))/2, bojaUpozTekst)
	p.tekst(upozorenjeNalog, RECT{x + ikona, r.Top, desno - p.s(12), r.Bottom}, fsZnacka, bojaUpozTekst, DT_SINGLELINE|DT_VCENTER|DT_END_ELLIPSIS)
}

func (a *aplikacija) crtajToast() {
	if a.toast == "" {
		return
	}
	p := a.p
	c := clientRect(a.hwnd)
	tw := p.sirinaTeksta(a.toast, fsToast)
	maxW := c.W() - p.s(80)
	w := tw + p.s(64)
	if w > maxW {
		w = maxW
	}
	h := p.s(46)
	x := (c.W() - w) / 2
	y := a.rPodn.Top - h - p.s(18)
	ispuna := bojaZaglavlje
	if a.toastGreska {
		ispuna = bojaGreska
	}
	p.kutija(RECT{x, y, x + w, y + h}, p.s(23), ispuna, 0, false)
	if a.toastGreska {
		p.upozorenjeIkona(x+p.s(20), y+(h-p.s(14))/2, bojaPovrsina)
	} else {
		p.kvacica(x+p.s(20), y+(h-p.s(10))/2, rgb(0x7E, 0xE0, 0x8E))
	}
	p.tekst(a.toast, RECT{x + p.s(44), y, x + w - p.s(20), y + h}, fsToast, bojaPovrsina, DT_SINGLELINE|DT_VCENTER|DT_END_ELLIPSIS)
}
