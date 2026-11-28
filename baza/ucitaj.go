package baza

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// PodrzaniFormat je najveća verzija formata baze koju ova verzija aplikacije
// razumije. Polje "format" u JSON-u se povećava samo kad se struktura
// promijeni tako da je stare aplikacije ne mogu ispravno prikazati.
const PodrzaniFormat = 1

// ErrNoviFormat znači da je baza novijeg formata nego što aplikacija podržava.
type ErrNoviFormat struct{ Format int }

func (e ErrNoviFormat) Error() string {
	return fmt.Sprintf("baza je u formatu %d, a ova verzija aplikacije podržava format %d – potrebna je novija verzija aplikacije", e.Format, PodrzaniFormat)
}

// Ucitaj parsira i provjerava JSON baze (bez provjere potpisa).
func Ucitaj(sadrzaj []byte) (*Baza, error) {
	var b Baza
	if err := json.Unmarshal(sadrzaj, &b); err != nil {
		return nil, fmt.Errorf("neispravan JSON: %w", err)
	}
	if b.Format > PodrzaniFormat {
		return nil, ErrNoviFormat{b.Format}
	}
	if greske := b.Provjeri(); len(greske) > 0 {
		return nil, fmt.Errorf("baza nije ispravna:\n  %s", strings.Join(greske, "\n  "))
	}
	b.izgradiIndeks()
	return &b, nil
}

// UcitajPotpisanu provjerava potpis pa učitava bazu.
func UcitajPotpisanu(sadrzaj []byte, potpis string) (*Baza, error) {
	if err := ProvjeriPotpis(sadrzaj, potpis); err != nil {
		return nil, err
	}
	return Ucitaj(sadrzaj)
}

// Provjeri vraća listu svih grešaka u sadržaju baze (prazna lista = ispravno).
// Provjeravaju se kontrolni brojevi svih računa, format šifri i obavezna polja,
// tako da se greška u kucanju uhvati prije potpisivanja i objave.
func (b *Baza) Provjeri() []string {
	var g []string
	dodaj := func(format string, a ...interface{}) { g = append(g, fmt.Sprintf(format, a...)) }
	racun := func(gdje, r string) {
		if !ValidanRacun(r) {
			dodaj("%s: račun %q nije ispravan (16 cifara, kontrolni broj MOD 97)", gdje, r)
		}
	}
	vrsta := func(gdje, v string) {
		if len(v) != 6 || Cifre(v) != v {
			dodaj("%s: vrsta prihoda %q mora imati 6 cifara", gdje, v)
		}
	}
	sifra := func(gdje, s string, praznaDozvoljena bool) {
		if s == "" && praznaDozvoljena {
			return
		}
		if len(s) != 3 || Cifre(s) != s {
			dodaj("%s: šifra opštine %q mora imati 3 cifre", gdje, s)
		}
	}
	obavezno := func(gdje, polje, v string) {
		if strings.TrimSpace(v) == "" {
			dodaj("%s: polje %q je prazno", gdje, polje)
		}
	}

	if b.Format < 1 {
		dodaj("format mora biti >= 1")
	}
	if b.Verzija < 1 {
		dodaj("verzija mora biti >= 1")
	}
	if _, err := time.Parse("2006-01-02", b.Datum); err != nil {
		dodaj("datum %q nije u formatu GGGG-MM-DD", b.Datum)
	}

	f := b.FBiH
	obavezno("FBiH", "budzetska_org", f.BudzetskaOrg)
	obavezno("FBiH", "poziv_na_broj", f.PozivNaBroj)
	obavezno("FBiH federacija", "naziv", f.Federacija.Naziv)
	obavezno("FBiH federacija", "banka", f.Federacija.Banka)
	vrsta("FBiH federacija", f.Federacija.VrstaPrihoda)
	racun("FBiH federacija", f.Federacija.Racun)
	vrsta("FBiH vrsta_kanton", f.VrstaKanton)
	vrsta("FBiH vrsta_opstina", f.VrstaOpstina)
	if len(f.Kantoni) == 0 {
		dodaj("FBiH: nema kantona")
	}
	sifreFBiH := map[string]string{}
	for _, k := range f.Kantoni {
		gdje := "kanton " + k.Naziv
		obavezno(gdje, "oznaka", k.Oznaka)
		obavezno(gdje, "naziv", k.Naziv)
		obavezno(gdje, "banka", k.Banka)
		racun(gdje, k.Racun)
		if len(k.Opstine) == 0 {
			dodaj("%s: nema opština", gdje)
		}
		for _, o := range k.Opstine {
			gdje := "FBiH opština " + o.Naziv
			obavezno(gdje, "naziv", o.Naziv)
			obavezno(gdje, "banka", o.Banka)
			sifra(gdje, o.Sifra, true)
			racun(gdje, o.Racun)
			if o.Sifra != "" {
				if prva, ok := sifreFBiH[o.Sifra]; ok {
					dodaj("%s: šifra %s je već dodijeljena opštini %s", gdje, o.Sifra, prva)
				}
				sifreFBiH[o.Sifra] = o.Naziv
			}
		}
	}

	r := b.RS
	vrsta("RS vrsta_zakon", r.VrstaZakon)
	vrsta("RS vrsta_opstina", r.VrstaOpstina)
	obavezno("RS", "budzetska_org", r.BudzetskaOrg)
	obavezno("RS", "poziv_na_broj", r.PozivNaBroj)
	if len(r.Racuni) == 0 {
		dodaj("RS: nema računa javnih prihoda")
	}
	for _, br := range r.Racuni {
		obavezno("RS račun", "banka", br.Banka)
		racun("RS račun "+br.Banka, br.Racun)
	}
	for _, v := range r.VrstePrihoda {
		vrsta("RS vrste_prihoda", v.Sifra)
	}
	if len(r.Opstine) == 0 {
		dodaj("RS: nema opština")
	}
	sifreRS := map[string]string{}
	for _, o := range r.Opstine {
		gdje := "RS opština " + o.Naziv
		obavezno(gdje, "naziv", o.Naziv)
		sifra(gdje, o.Sifra, false)
		if prva, ok := sifreRS[o.Sifra]; ok {
			dodaj("%s: šifra %s je već dodijeljena opštini %s", gdje, o.Sifra, prva)
		}
		sifreRS[o.Sifra] = o.Naziv
	}

	d := b.Brcko
	obavezno("Brčko", "naziv", d.Naziv)
	vrsta("Brčko", d.VrstaPrihoda)
	sifra("Brčko", d.Opstina, false)
	obavezno("Brčko", "budzetska_org", d.BudzetskaOrg)
	obavezno("Brčko", "poziv_na_broj", d.PozivNaBroj)
	if d.Racun != "" {
		racun("Brčko", d.Racun)
	}
	for _, v := range d.OstaleVrste {
		vrsta("Brčko ostale_vrste", v.Sifra)
	}
	return g
}
