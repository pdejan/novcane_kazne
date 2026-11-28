//go:build windows

// Uplate novčanih kazni BiH – pretraga podataka za popunjavanje uplatnice
// za novčane kazne po prekršajnim nalozima (FBiH, RS, Brčko distrikt).
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/pdejan/novcane_kazne/azuriranje"
	"github.com/pdejan/novcane_kazne/baza"
	"github.com/pdejan/novcane_kazne/podaci"
)

// verzijaAplikacije se postavlja pri buildu: -ldflags "-X main.verzijaAplikacije=1.2.3"
var verzijaAplikacije = "razvojna"

const nazivAplikacije = "Uplate novčanih kazni BiH"

func init() {
	// Win32 GUI mora raditi na jednoj OS niti.
	runtime.LockOSThread()
}

// stanjeAzuriranja opisuje šta se desilo sa posljednjom provjerom baze.
type stanjeAzuriranja int

const (
	azNijeProvjereno stanjeAzuriranja = iota
	azProvjeraUToku
	azAzurno
	azPreuzetaNova
	azGreska
)

type rezultatAzuriranja struct {
	rez azuriranje.Rezultat
	err error
}

type aplikacija struct {
	gui

	mu        sync.Mutex
	baza      *baza.Baza
	skladiste azuriranje.Skladiste
	stanje    azuriranje.Stanje

	azStanje   stanjeAzuriranja
	azPoruka   string
	azUToku    bool
	azRezultat *rezultatAzuriranja // popunjava gorutina, čita GUI nit
}

func main() {
	app := &aplikacija{}
	app.skladiste = azuriranje.Skladiste{Folder: folderPodataka()}
	app.stanje = app.skladiste.UcitajStanje()
	app.baza = ucitajBazu(app.skladiste)
	if app.baza == nil {
		messageBox(0, nazivAplikacije, "Ugrađena baza nije ispravna. Preuzmite ponovo aplikaciju.", MB_OK|MB_ICONERROR)
		os.Exit(1)
	}
	if err := app.pokreni(); err != nil {
		messageBox(0, nazivAplikacije, "Greška pri pokretanju: "+err.Error(), MB_OK|MB_ICONERROR)
		os.Exit(1)
	}
}

// folderPodataka vraća %LOCALAPPDATA%\NovcaneKazne (postoji od Viste),
// a ako ga nema, folder pored .exe-a.
func folderPodataka() string {
	if d := os.Getenv("LOCALAPPDATA"); d != "" {
		return filepath.Join(d, "NovcaneKazne")
	}
	if d := os.Getenv("APPDATA"); d != "" {
		return filepath.Join(d, "NovcaneKazne")
	}
	if exe, err := os.Executable(); err == nil {
		return filepath.Join(filepath.Dir(exe), "NovcaneKazne-podaci")
	}
	return "NovcaneKazne-podaci"
}

// ucitajBazu bira noviju od ugrađene i lokalno sačuvane (preuzete) baze.
// Sačuvana baza se koristi samo ako joj je potpis ispravan.
func ucitajBazu(sk azuriranje.Skladiste) *baza.Baza {
	ugradjena, err := baza.UcitajPotpisanu(podaci.BazaJSON, podaci.BazaPotpis)
	if err != nil {
		// Ne bi se smjelo desiti (CI provjerava potpis), ali bez potpisa
		// ugrađena baza je i dalje dio samog .exe-a pa joj se može vjerovati.
		ugradjena, _ = baza.Ucitaj(podaci.BazaJSON)
	}
	sacuvana, _ := sk.UcitajBazu(baza.UcitajPotpisanu)
	return azuriranje.Najnovija(ugradjena, sacuvana)
}

func (a *aplikacija) trenutnaBaza() *baza.Baza {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.baza
}

// pokreniProvjeru pokreće provjeru nove baze u pozadini. Rezultat se javlja
// GUI niti porukom wmAzuriranje.
func (a *aplikacija) pokreniProvjeru(rucno bool) {
	if a.azUToku {
		return
	}
	a.azUToku = true
	a.azStanje = azProvjeraUToku
	a.azPoruka = "Provjera nove baze…"
	if rucno {
		a.prikaziToast("Provjeravam da li postoji nova baza…", false)
	}
	invalidate(a.hwnd)

	trenutna := a.trenutnaBaza().Verzija
	hwnd := a.hwnd
	go func() {
		iz := azuriranje.Izvor{
			URLBaze:    azuriranje.URLBaze,
			URLPotpisa: azuriranje.URLPotpisa,
			Proxy:      proxySistema(),
			Provjera:   baza.UcitajPotpisanu,
			UserAgent:  "NovcaneKazne/" + verzijaAplikacije,
		}
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		rez, err := iz.Provjeri(ctx, trenutna)
		a.mu.Lock()
		a.azRezultat = &rezultatAzuriranja{rez, err}
		a.mu.Unlock()
		pPostMessageW.Call(hwnd, wmAzuriranje, 0, 0)
	}()
}

// zavrsiProvjeru se poziva na GUI niti kad gorutina završi.
func (a *aplikacija) zavrsiProvjeru() {
	a.mu.Lock()
	r := a.azRezultat
	a.azRezultat = nil
	a.mu.Unlock()
	a.azUToku = false
	if r == nil {
		return
	}
	danas := time.Now().Format("2006-01-02")
	switch {
	case r.err != nil:
		a.azStanje = azGreska
		a.azPoruka = "Provjera nije uspjela – koristi se sačuvana baza"
		if a.toastRucno {
			a.prikaziToast("Provjera nije uspjela (nema veze sa internetom?) – koristi se postojeća baza.", true)
		}
		var nf baza.ErrNoviFormat
		if errors.As(r.err, &nf) {
			a.azPoruka = "Nova baza zahtijeva noviju verziju aplikacije"
			a.prikaziToast("Dostupna je nova baza, ali zahtijeva noviju verziju aplikacije.", true)
		}
	case r.rez.Nova:
		if err := a.skladiste.SacuvajBazu(r.rez.Sadrzaj, r.rez.Potpis); err != nil {
			a.azStanje = azGreska
			a.azPoruka = "Nova baza preuzeta, ali nije sačuvana: " + err.Error()
		} else {
			a.azStanje = azPreuzetaNova
			a.azPoruka = fmt.Sprintf("Preuzeta nova baza (%s)", baza.FormatDatuma(r.rez.Baza.Datum))
		}
		a.mu.Lock()
		a.baza = r.rez.Baza
		a.mu.Unlock()
		a.stanje.PosljednjaProvjera = danas
		a.prikaziToast(fmt.Sprintf("Baza je ažurirana – podaci od %s", baza.FormatDatuma(r.rez.Baza.Datum)), false)
		a.osvjeziPretragu(true)
		if a.infoOtvoren {
			a.infoPrikaz = r.rez.Baza.Informacije()
		}
	default:
		a.azStanje = azAzurno
		a.azPoruka = "Baza je ažurna"
		a.stanje.PosljednjaProvjera = danas
		if a.toastRucno {
			a.prikaziToast("Baza je ažurna – nema novijih podataka.", false)
		}
	}
	a.toastRucno = false
	_ = a.skladiste.SacuvajStanje(a.stanje)
	invalidate(a.hwnd)
}

type azuriranjeProzor = azuriranje.Prozor
