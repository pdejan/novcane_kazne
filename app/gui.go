//go:build windows

package main

import (
	"fmt"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/pdejan/novcane_kazne/baza"
)

const (
	wmAzuriranje = WM_APP + 1

	tajmerToast   = 1
	tajmerDnevno  = 2
	tajmerPocetna = 3
	idPretraga    = 100
	nazivKlase    = "NovcaneKazneProzor"
)

type vrstaZone int

const (
	zonaLista vrstaZone = iota
	zonaKopija
	zonaIdi
	zonaAzuriraj
	zonaObrisi
	zonaInfo
	zonaZatvoriInfo
	zonaOstali
)

// zona je dio prozora na koji se može kliknuti (zapamćen pri crtanju).
type zona struct {
	r      RECT
	vrsta  vrstaZone
	indeks int
	tekst  string
	opis   string
}

type gui struct {
	hwnd, edit, origEdit uintptr
	instanca             uintptr
	skala                float64
	p                    *platno
	cetkaEdit            uintptr

	rezultati []*baza.Unos
	izabran   int
	prikaz    baza.Prikaz
	imaPrikaz bool
	upit      string

	listaScroll, detaljScroll   int32
	listaSadrzaj, detaljSadrzaj int32

	zone      []zona
	klipR     RECT
	mis       POINT
	misUnutra bool

	// Ostali računi javnih prihoda RS su skriveni dok se ne klikne dugme.
	ostaliOtvoreni bool

	// Panel "Informacije" (preko liste i detalja).
	infoOtvoren             bool
	infoPrikaz              baza.Prikaz
	infoScroll, infoSadrzaj int32

	toast       string
	toastGreska bool
	toastRucno  bool

	rZagl, rPretraga, rLista, rDetalji, rPodn RECT
}

var app *aplikacija

func (a *aplikacija) pokreni() error {
	app = a
	if pSetProcessDPIAware.Find() == nil {
		pSetProcessDPIAware.Call()
	}
	icc := INITCOMMONCONTROLSEX{DwSize: uint32(unsafe.Sizeof(INITCOMMONCONTROLSEX{})), DwICC: ICC_STANDARD_CLASSES | ICC_WIN95_CLASSES}
	pInitCommonControlsEx.Call(uintptr(unsafe.Pointer(&icc)))

	sdc, _, _ := pGetDC.Call(0)
	dpi, _, _ := pGetDeviceCaps.Call(sdc, LOGPIXELSY)
	pReleaseDC.Call(0, sdc)
	a.skala = 1
	if dpi > 0 {
		a.skala = float64(dpi) / 96
	}
	a.p = novoPlatno(a.skala)
	pokreniGDIPlus()
	a.cetkaEdit, _, _ = pCreateSolidBrush.Call(uintptr(bojaPovrsina))

	a.instanca, _, _ = pGetModuleHandleW.Call(0)
	velikaIkona, _, _ := pLoadImageW.Call(a.instanca, 1, IMAGE_ICON, uintptr(systemMetric(SM_CXICON)), uintptr(systemMetric(SM_CYICON)), LR_DEFAULTCOLOR)
	malaIkona, _, _ := pLoadImageW.Call(a.instanca, 1, IMAGE_ICON, uintptr(systemMetric(SM_CXSMICON)), uintptr(systemMetric(SM_CYSMICON)), LR_DEFAULTCOLOR)
	kursor, _, _ := pLoadCursorW.Call(0, IDC_ARROW)

	wc := WNDCLASSEXW{
		CbSize:        uint32(unsafe.Sizeof(WNDCLASSEXW{})),
		Style:         CS_HREDRAW | CS_VREDRAW | CS_DBLCLKS,
		LpfnWndProc:   windows.NewCallback(wndProc),
		HInstance:     a.instanca,
		HIcon:         velikaIkona,
		HCursor:       kursor,
		LpszClassName: utf16(nazivKlase),
		HIconSm:       malaIkona,
	}
	if r, _, err := pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return fmt.Errorf("RegisterClassEx: %v", err)
	}

	// Početna veličina: 1360×860 (skalirano), ali ne veća od radne površine.
	var radna RECT
	pSystemParametersInfo.Call(SPI_GETWORKAREA, 0, uintptr(unsafe.Pointer(&radna)), 0)
	w, h := a.p.s(1360), a.p.s(860)
	if radna.W() > 0 {
		if w > radna.W() {
			w = radna.W()
		}
		if h > radna.H() {
			h = radna.H()
		}
	}
	x := radna.Left + (radna.W()-w)/2
	y := radna.Top + (radna.H()-h)/2

	hwnd, _, err := pCreateWindowExW.Call(0,
		uintptr(unsafe.Pointer(utf16(nazivKlase))),
		uintptr(unsafe.Pointer(utf16(nazivAplikacije))),
		WS_OVERLAPPEDWINDOW|WS_CLIPCHILDREN,
		uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0, 0, a.instanca, 0)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowEx: %v", err)
	}
	a.hwnd = hwnd

	a.edit, _, err = pCreateWindowExW.Call(0,
		uintptr(unsafe.Pointer(utf16("EDIT"))), 0,
		WS_CHILD|WS_VISIBLE|WS_TABSTOP|ES_AUTOHSCROLL,
		0, 0, 100, 30, hwnd, idPretraga, a.instanca, 0)
	if a.edit == 0 {
		return fmt.Errorf("CreateWindowEx(EDIT): %v", err)
	}
	sendMessage(a.edit, WM_SETFONT, a.p.font(fsPretraga), 1)
	sendMessage(a.edit, EM_SETMARGINS, EC_LEFTMARGIN|EC_RIGHTMARGIN, 0)
	sendMessage(a.edit, EM_SETCUEBANNER, 1, uintptr(unsafe.Pointer(utf16("Upišite opštinu, grad, kanton, šifru ili račun…"))))
	a.origEdit = setWndProc(a.edit, windows.NewCallback(editProc))

	a.rezultati = a.trenutnaBaza().Trazi("")
	a.azurirajPrikaz()
	a.rasporedi()

	prikaz := uintptr(SW_SHOWNORMAL)
	if pr := a.stanje.Prozor; pr != nil && pr.Sirina >= int(a.p.s(600)) && pr.Visina >= int(a.p.s(400)) && naEkranu(pr.X, pr.Y, pr.Sirina) {
		wp := WINDOWPLACEMENT{Length: uint32(unsafe.Sizeof(WINDOWPLACEMENT{})), ShowCmd: SW_SHOWNORMAL,
			RcNormalPosition: RECT{int32(pr.X), int32(pr.Y), int32(pr.X + pr.Sirina), int32(pr.Y + pr.Visina)}}
		if pr.Maksimizovan {
			wp.ShowCmd = SW_SHOWMAXIMIZED
		}
		pSetWindowPlacement.Call(hwnd, uintptr(unsafe.Pointer(&wp)))
		prikaz = uintptr(wp.ShowCmd)
	}
	pShowWindow.Call(hwnd, prikaz)
	pUpdateWindow.Call(hwnd)
	pSetFocus.Call(a.edit)

	if a.stanje.TrebaProvjera(time.Now()) {
		// Kratko odlaganje da se prozor prvo prikaže.
		pSetTimer.Call(hwnd, tajmerPocetna, 800, 0)
	} else {
		a.azStanje = azAzurno
		a.azPoruka = "Baza je danas provjerena"
	}
	// Ako aplikacija ostane otvorena danima, provjera se ponavlja jednom dnevno.
	pSetTimer.Call(hwnd, tajmerDnevno, 30*60*1000, 0)

	var msg MSG
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
	return nil
}

func naEkranu(x, y, w int) bool {
	vx, vy := int(systemMetric(SM_XVIRTUALSCREEN)), int(systemMetric(SM_YVIRTUALSCREEN))
	vw, vh := int(systemMetric(SM_CXVIRTUALSCREEN)), int(systemMetric(SM_CYVIRTUALSCREEN))
	return x+w/2 > vx && x+w/2 < vx+vw && y >= vy-10 && y < vy+vh-50
}

func wndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	a := app
	switch uint32(msg) {
	case WM_SIZE:
		if a.edit != 0 {
			a.rasporedi()
			invalidate(hwnd)
		}
		return 0
	case WM_GETMINMAXINFO:
		// lParam je pokazivač koji je dao Windows (oblik koji go vet prihvata)
		mmi := *(**MINMAXINFO)(unsafe.Pointer(&lParam))
		s := a.skala
		if s == 0 {
			s = 1
		}
		mmi.PtMinTrackSize = POINT{int32(900 * s), int32(600 * s)}
		return 0
	case WM_ERASEBKGND:
		return 1
	case WM_PAINT:
		a.crtaj()
		return 0
	case WM_CTLCOLOREDIT:
		pSetTextColor.Call(wParam, uintptr(bojaTekst))
		pSetBkColor.Call(wParam, uintptr(bojaPovrsina))
		return a.cetkaEdit
	case WM_COMMAND:
		if loword(wParam) == idPretraga && hiword(wParam) == EN_CHANGE {
			a.infoOtvoren = false // kucanje vraća na pretragu
			a.osvjeziPretragu(false)
		}
		return 0
	case WM_SETFOCUS:
		if a.edit != 0 {
			pSetFocus.Call(a.edit)
		}
		return 0
	case WM_MOUSEMOVE:
		novi := POINT{loword(lParam), hiword(lParam)}
		if !a.misUnutra {
			tme := TRACKMOUSEEVENT{CbSize: uint32(unsafe.Sizeof(TRACKMOUSEEVENT{})), DwFlags: TME_LEAVE, HwndTrack: hwnd}
			pTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tme)))
			a.misUnutra = true
		}
		stara := a.zonaNa(a.mis.X, a.mis.Y)
		a.mis = novi
		if a.zonaNa(novi.X, novi.Y) != stara {
			invalidate(hwnd)
		}
		return 0
	case WM_MOUSELEAVE:
		a.misUnutra = false
		a.mis = POINT{-1, -1}
		invalidate(hwnd)
		return 0
	case WM_SETCURSOR:
		if loword(lParam) == HTCLIENT && wParam == hwnd {
			var pt POINT
			pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
			pScreenToClient.Call(hwnd, uintptr(unsafe.Pointer(&pt)))
			id := uintptr(IDC_ARROW)
			if a.zonaNa(pt.X, pt.Y) >= 0 {
				id = IDC_HAND
			}
			k, _, _ := pLoadCursorW.Call(0, id)
			pSetCursor.Call(k)
			return 1
		}
	case WM_LBUTTONDOWN, WM_LBUTTONDBLCLK:
		a.klik(loword(lParam), hiword(lParam))
		pSetFocus.Call(a.edit)
		return 0
	case WM_MOUSEWHEEL:
		pt := POINT{loword(lParam), hiword(lParam)}
		pScreenToClient.Call(hwnd, uintptr(unsafe.Pointer(&pt)))
		a.tockic(pt, hiword(wParam))
		return 0
	case WM_TIMER:
		switch wParam {
		case tajmerToast:
			pKillTimer.Call(hwnd, tajmerToast)
			a.toast = ""
			invalidate(hwnd)
		case tajmerPocetna:
			pKillTimer.Call(hwnd, tajmerPocetna)
			a.pokreniProvjeru(false)
		case tajmerDnevno:
			if a.stanje.TrebaProvjera(time.Now()) {
				a.pokreniProvjeru(false)
			}
		}
		return 0
	case wmAzuriranje:
		a.zavrsiProvjeru()
		return 0
	case WM_CLOSE:
		a.sacuvajProzor()
	case WM_DESTROY:
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return r
}

// editProc presreće tastere u polju za pretragu: strelice biraju rezultat,
// Esc zatvara Informacije ili briše pretragu, F5 ažurira bazu.
func editProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	a := app
	switch uint32(msg) {
	case WM_KEYDOWN:
		if a.infoOtvoren {
			korak := int32(0)
			switch wParam {
			case VK_UP:
				korak = -a.p.s(60)
			case VK_DOWN:
				korak = a.p.s(60)
			case VK_PRIOR:
				korak = -a.rInfo().H() * 8 / 10
			case VK_NEXT:
				korak = a.rInfo().H() * 8 / 10
			case VK_ESCAPE:
				a.zatvoriInfo()
				return 0
			}
			if korak != 0 {
				a.infoScroll += korak
				a.ogranicScroll()
				invalidate(a.hwnd)
				return 0
			}
		}
		switch wParam {
		case VK_UP:
			a.pomjeri(-1)
			return 0
		case VK_DOWN:
			a.pomjeri(1)
			return 0
		case VK_PRIOR:
			a.pomjeri(-a.redovaNaStrani())
			return 0
		case VK_NEXT:
			a.pomjeri(a.redovaNaStrani())
			return 0
		case VK_ESCAPE:
			setWindowText(a.edit, "")
			return 0
		case VK_F1:
			if a.infoOtvoren {
				a.zatvoriInfo()
			} else {
				a.otvoriInfo()
			}
			return 0
		case VK_F5:
			a.toastRucno = true
			a.pokreniProvjeru(true)
			return 0
		}
	case WM_CHAR:
		switch wParam {
		case VK_RETURN, VK_ESCAPE:
			return 0 // bez "beep" zvuka
		case 1: // Ctrl+A – Windows 7 ga ne podržava u EDIT kontroli
			sendMessage(hwnd, EM_SETSEL, 0, ^uintptr(0))
			return 0
		case 127: // Ctrl+Backspace – briše cijelu pretragu
			setWindowText(a.edit, "")
			return 0
		}
	case WM_MOUSEWHEEL:
		return sendMessage(a.hwnd, uint32(msg), wParam, lParam)
	}
	r, _, _ := pCallWindowProcW.Call(a.origEdit, hwnd, msg, wParam, lParam)
	return r
}

func (a *aplikacija) sacuvajProzor() {
	wp := WINDOWPLACEMENT{Length: uint32(unsafe.Sizeof(WINDOWPLACEMENT{}))}
	if r, _, _ := pGetWindowPlacement.Call(a.hwnd, uintptr(unsafe.Pointer(&wp))); r == 0 {
		return
	}
	n := wp.RcNormalPosition
	a.stanje.Prozor = &azuriranjeProzor{X: int(n.Left), Y: int(n.Top), Sirina: int(n.W()), Visina: int(n.H()),
		Maksimizovan: wp.ShowCmd == SW_SHOWMAXIMIZED}
	_ = a.skladiste.SacuvajStanje(a.stanje)
}

func (a *aplikacija) rasporedi() {
	c := clientRect(a.hwnd)
	p := a.p
	m := p.s(20)
	a.rZagl = RECT{0, 0, c.Right, p.s(52)}
	a.rPretraga = RECT{m, a.rZagl.Bottom + p.s(18), c.Right - m, a.rZagl.Bottom + p.s(18) + p.s(62)}
	a.rPodn = RECT{0, c.Bottom - p.s(30), c.Right, c.Bottom}
	vrh := a.rPretraga.Bottom + p.s(16)
	dno := a.rPodn.Top - p.s(6)
	sirinaListe := c.Right * 22 / 100
	if sirinaListe < p.s(250) {
		sirinaListe = p.s(250)
	}
	if sirinaListe > p.s(300) {
		sirinaListe = p.s(300)
	}
	a.rLista = RECT{m, vrh, m + sirinaListe, dno}
	a.rDetalji = RECT{a.rLista.Right + p.s(16), vrh, c.Right - m, dno}

	eh := p.s(38)
	ex := a.rPretraga.Left + p.s(56)
	ew := a.rPretraga.W() - p.s(56) - p.s(190)
	ey := a.rPretraga.Top + (a.rPretraga.H()-eh)/2
	pMoveWindow.Call(a.edit, uintptr(ex), uintptr(ey), uintptr(ew), uintptr(eh), 1)
	a.ogranicScroll()
}

func (a *aplikacija) ogranicScroll() {
	if max := a.listaSadrzaj - a.rLista.H(); a.listaScroll > max {
		a.listaScroll = max
	}
	if a.listaScroll < 0 {
		a.listaScroll = 0
	}
	if max := a.detaljSadrzaj - a.rDetalji.H(); a.detaljScroll > max {
		a.detaljScroll = max
	}
	if a.detaljScroll < 0 {
		a.detaljScroll = 0
	}
	if max := a.infoSadrzaj - a.rInfo().H(); a.infoScroll > max {
		a.infoScroll = max
	}
	if a.infoScroll < 0 {
		a.infoScroll = 0
	}
}

// rInfo je prostor panela "Informacije": lista i detalji zajedno.
func (a *aplikacija) rInfo() RECT {
	return RECT{a.rLista.Left, a.rLista.Top, a.rDetalji.Right, a.rDetalji.Bottom}
}

func (a *aplikacija) otvoriInfo() {
	a.ostaliOtvoreni = false
	a.infoPrikaz = a.trenutnaBaza().Informacije()
	a.infoOtvoren = true
	a.infoScroll = 0
	invalidate(a.hwnd)
}

func (a *aplikacija) zatvoriInfo() {
	a.infoOtvoren = false
	invalidate(a.hwnd)
}

func (a *aplikacija) visinaRedaListe() int32 { return a.p.s(60) }

func (a *aplikacija) redovaNaStrani() int {
	n := int(a.rLista.H() / a.visinaRedaListe())
	if n < 1 {
		n = 1
	}
	return n - 1
}

// osvjeziPretragu ponovo pretražuje bazu (nakon kucanja ili nove baze).
func (a *aplikacija) osvjeziPretragu(zadrziIzbor bool) {
	upit := windowText(a.edit)
	var prije *baza.Unos
	if zadrziIzbor && a.izabran < len(a.rezultati) {
		prije = a.rezultati[a.izabran]
	}
	a.upit = upit
	a.rezultati = a.trenutnaBaza().Trazi(upit)
	a.izabran = 0
	if prije != nil {
		for i, u := range a.rezultati {
			if u.Naziv == prije.Naziv && u.Entitet == prije.Entitet && u.Vrsta == prije.Vrsta {
				a.izabran = i
				break
			}
		}
	}
	a.listaScroll, a.detaljScroll = 0, 0
	a.azurirajPrikaz()
	a.osigurajVidljivo()
	invalidate(a.hwnd)
}

func (a *aplikacija) azurirajPrikaz() {
	a.ostaliOtvoreni = false
	if a.izabran < len(a.rezultati) {
		a.prikaz = a.trenutnaBaza().Prikazi(a.rezultati[a.izabran])
		a.imaPrikaz = true
	} else {
		a.imaPrikaz = false
	}
}

func (a *aplikacija) pomjeri(d int) {
	if len(a.rezultati) == 0 {
		return
	}
	n := a.izabran + d
	if n < 0 {
		n = 0
	}
	if n >= len(a.rezultati) {
		n = len(a.rezultati) - 1
	}
	if n == a.izabran {
		return
	}
	a.izabran = n
	a.detaljScroll = 0
	a.azurirajPrikaz()
	a.osigurajVidljivo()
	invalidate(a.hwnd)
}

func (a *aplikacija) osigurajVidljivo() {
	rh := a.visinaRedaListe()
	vrh := int32(a.izabran)*rh + a.p.s(6)
	pogled := a.rLista.H()
	if vrh < a.listaScroll {
		a.listaScroll = vrh - a.p.s(6)
	} else if vrh+rh > a.listaScroll+pogled {
		a.listaScroll = vrh + rh - pogled + a.p.s(6)
	}
	if a.listaScroll < 0 {
		a.listaScroll = 0
	}
}

func (a *aplikacija) tockic(pt POINT, delta int32) {
	korak := int32(float64(delta) / 120 * float64(a.p.s(80)))
	if a.infoOtvoren {
		a.infoScroll -= korak
	} else if a.rLista.sadrzi(pt.X, pt.Y) {
		a.listaScroll -= korak
	} else {
		a.detaljScroll -= korak
	}
	a.ogranicScroll()
	invalidate(a.hwnd)
}

func (a *aplikacija) zonaNa(x, y int32) int {
	for i := len(a.zone) - 1; i >= 0; i-- {
		if a.zone[i].r.sadrzi(x, y) {
			return i
		}
	}
	return -1
}

func (a *aplikacija) klik(x, y int32) {
	i := a.zonaNa(x, y)
	if i < 0 {
		return
	}
	z := a.zone[i]
	switch z.vrsta {
	case zonaLista:
		if z.indeks != a.izabran && z.indeks < len(a.rezultati) {
			a.izabran = z.indeks
			a.detaljScroll = 0
			a.azurirajPrikaz()
			invalidate(a.hwnd)
		}
	case zonaKopija:
		if copyToClipboard(a.hwnd, z.tekst) {
			poruka := "Kopirano: " + z.tekst
			if z.opis != "" {
				poruka += "   (" + z.opis + ")"
			}
			a.prikaziToast(poruka, false)
		} else {
			a.prikaziToast("Kopiranje nije uspjelo – pokušajte ponovo.", true)
		}
	case zonaIdi:
		setWindowText(a.edit, z.tekst)
		n := uintptr(len(utf16Slice(z.tekst)))
		sendMessage(a.edit, EM_SETSEL, n, n)
	case zonaAzuriraj:
		a.toastRucno = true
		a.pokreniProvjeru(true)
	case zonaObrisi:
		setWindowText(a.edit, "")
	case zonaInfo:
		if a.infoOtvoren {
			a.zatvoriInfo()
		} else {
			a.otvoriInfo()
		}
	case zonaZatvoriInfo:
		a.zatvoriInfo()
	case zonaOstali:
		a.ostaliOtvoreni = !a.ostaliOtvoreni
		invalidate(a.hwnd)
	}
}

func (a *aplikacija) prikaziToast(tekst string, greska bool) {
	a.toast = tekst
	a.toastGreska = greska
	trajanje := uintptr(2200)
	if greska {
		trajanje = 4000
	}
	pSetTimer.Call(a.hwnd, tajmerToast, trajanje, 0)
	invalidate(a.hwnd)
}

func akcentZa(e baza.Entitet) akcent {
	switch e {
	case baza.EntitetFBiH:
		return akcentFBiH
	case baza.EntitetRS:
		return akcentRS
	case baza.EntitetBD:
		return akcentBD
	}
	return akcentBiH
}

func kratkoEntitet(e baza.Entitet) string {
	switch e {
	case baza.EntitetFBiH:
		return "FBiH"
	case baza.EntitetRS:
		return "RS"
	case baza.EntitetBD:
		return "BD"
	}
	return "Info"
}

// mnozina bira oblik riječi za broj (1 rezultat, 2 rezultata, 5 rezultata).
func mnozina(n int, jedan, dva, pet string) string {
	if n%10 == 1 && n%100 != 11 {
		return jedan
	}
	if d := n % 10; d >= 2 && d <= 4 && (n%100 < 12 || n%100 > 14) {
		return dva
	}
	return pet
}

func trimiraj(s string) string { return strings.TrimSpace(s) }
