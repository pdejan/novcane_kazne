package baza

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Prefiksi 5-cifrenih šifri opština po entitetu.
const (
	PrefiksRS   = "00"
	PrefiksFBiH = "01"
	PrefiksBD   = "02"
)

// opstinaRS vraća RS opštinu po nazivu (nil ako je nema).
func (b *Baza) opstinaRS(naziv string) *OpstinaRS {
	for i := range b.RS.Opstine {
		if b.RS.Opstine[i].Naziv == naziv {
			return &b.RS.Opstine[i]
		}
	}
	return nil
}

// opstinaFBiH vraća FBiH opštinu po nazivu unutar kantona (nil ako je nema).
func (k *Kanton) opstina(naziv string) *OpstinaFBiH {
	for i := range k.Opstine {
		if k.Opstine[i].Naziv == naziv {
			return &k.Opstine[i]
		}
	}
	return nil
}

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
	// Šifre opština su 5-cifrene, kao u softveru pošte: prefiks entiteta
	// (00 RS, 01 FBiH, 02 Brčko) + 3-cifrena šifra iz šifarnika.
	sifra := func(gdje, s, prefiks string, praznaDozvoljena bool) {
		if s == "" && praznaDozvoljena {
			return
		}
		if len(s) != 5 || Cifre(s) != s || s[:2] != prefiks {
			dodaj("%s: šifra opštine %q mora imati 5 cifara i počinjati sa %s", gdje, s, prefiks)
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
	if _, ok := ParsirajDatum(b.Datum); !ok {
		dodaj("datum %q nije u formatu DD-MM-GGGG", b.Datum)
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
		if k.BudzetskaOrg != "" {
			for _, dio := range strings.Split(k.BudzetskaOrg, " ili ") {
				if len(dio) != 7 || Cifre(dio) != dio {
					dodaj("%s: budzetska_org %q mora biti 7 cifara (ili \"X ili Y\")", gdje, k.BudzetskaOrg)
					break
				}
			}
		}
		if len(k.Opstine) == 0 {
			dodaj("%s: nema opština", gdje)
		}
		for _, o := range k.Opstine {
			gdje := "FBiH opština " + o.Naziv
			obavezno(gdje, "naziv", o.Naziv)
			obavezno(gdje, "banka", o.Banka)
			sifra(gdje, o.Sifra, PrefiksFBiH, len(o.Sastav) > 0)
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
		sifra(gdje, o.Sifra, PrefiksRS, len(o.Sastav) > 0)
		if o.Sifra == "" {
			continue
		}
		if prva, ok := sifreRS[o.Sifra]; ok {
			dodaj("%s: šifra %s je već dodijeljena opštini %s", gdje, o.Sifra, prva)
		}
		sifreRS[o.Sifra] = o.Naziv
	}

	// Sastav grada mora navoditi postojeće opštine (sa šifrom) istog entiteta.
	for _, k := range f.Kantoni {
		imena := map[string]bool{}
		for _, o := range k.Opstine {
			if o.Sifra != "" {
				imena[o.Naziv] = true
			}
		}
		for _, o := range k.Opstine {
			for _, s := range o.Sastav {
				if !imena[s] {
					dodaj("FBiH opština %s: sastav navodi %q, a te opštine (sa šifrom) nema u kantonu %s", o.Naziv, s, k.Naziv)
				}
			}
		}
	}
	for _, o := range r.Opstine {
		for _, s := range o.Sastav {
			if b.opstinaRS(s) == nil || b.opstinaRS(s).Sifra == "" {
				dodaj("RS opština %s: sastav navodi %q, a te opštine (sa šifrom) nema u RS", o.Naziv, s)
			}
		}
	}

	d := b.Brcko
	obavezno("Brčko", "naziv", d.Naziv)
	vrsta("Brčko", d.VrstaPrihoda)
	sifra("Brčko", d.Opstina, PrefiksBD, false)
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
