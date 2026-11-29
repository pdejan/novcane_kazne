package baza

import (
	"regexp"
	"sort"
	"strings"
)

// Entitet označava kome pripada unos (za boju oznake u prikazu).
type Entitet int

const (
	EntitetBiH Entitet = iota
	EntitetFBiH
	EntitetRS
	EntitetBD
)

func (e Entitet) String() string {
	switch e {
	case EntitetFBiH:
		return "FBiH"
	case EntitetRS:
		return "RS"
	case EntitetBD:
		return "Brčko distrikt"
	}
	return "BiH"
}

// VrstaUnosa određuje kako se unos prikazuje.
type VrstaUnosa int

const (
	UnosBrcko VrstaUnosa = iota
	UnosKanton
	UnosOpstinaFBiH
	UnosOpstinaRS
)

// Unos je jedan red u listi rezultata pretrage.
type Unos struct {
	Vrsta     VrstaUnosa
	Entitet   Entitet
	Naziv     string
	Podnaslov string
	Sifra     string

	kanton  *Kanton
	opstina *OpstinaFBiH
	rsOp    *OpstinaRS

	nazivN     string
	rijeci     []string // riječi naziva
	alias      []string // normalizovani aliasi (cijeli)
	aliasRij   []string // riječi aliasa
	kontekst   []string // riječi konteksta: kanton, entitet...
	racuni     []string // cifre vlastitih računa unosa
	tudji      []string // cifre računa koji se pojavljuju u unosu, a pripadaju višem nivou
	brojKant   string   // redni broj kantona ("9" za K9), da pretraga "9" / "kanton 9" nađe kanton
	vrste      []string // vrste prihoda koje se pojavljuju u unosu
	redoslijed int
}

func rijeciOd(tekstovi ...string) []string {
	var out []string
	for _, t := range tekstovi {
		out = append(out, strings.Fields(Normalizuj(t))...)
	}
	return out
}

func (b *Baza) izgradiIndeks() {
	var u []*Unos
	nov := func(x *Unos, alias []string, kontekst ...string) {
		x.nazivN = Normalizuj(x.Naziv)
		x.rijeci = strings.Fields(x.nazivN)
		for _, a := range alias {
			n := Normalizuj(a)
			x.alias = append(x.alias, n)
			x.aliasRij = append(x.aliasRij, strings.Fields(n)...)
		}
		x.kontekst = rijeciOd(kontekst...)
		x.redoslijed = len(u)
		u = append(u, x)
	}

	// Kantoni prvi, zatim sva mjesta (opštine FBiH i RS, Brčko) abecedno.
	f := b.FBiH.Federacija
	for i := range b.FBiH.Kantoni {
		k := &b.FBiH.Kantoni[i]
		nov(&Unos{Vrsta: UnosKanton, Entitet: EntitetFBiH, Naziv: k.Naziv, kanton: k, brojKant: brojKantona(k.Oznaka),
			Podnaslov: "Kantonalne kazne · " + k.Oznaka,
			racuni:    []string{Cifre(k.Racun)}, vrste: []string{b.FBiH.VrstaKanton}},
			append([]string{k.Oznaka}, k.Alias...), "FBiH Federacija kanton")
	}

	type opUnos struct {
		x      *Unos
		alias  []string
		kontek []string
	}
	var opstine []opUnos
	d := b.Brcko
	opstine = append(opstine, opUnos{
		x: &Unos{Vrsta: UnosBrcko, Entitet: EntitetBD, Naziv: d.Naziv, Sifra: d.Opstina,
			Podnaslov: "Policija BD i organi Distrikta",
			racuni:    []string{Cifre(d.Racun)}, vrste: append([]string{d.VrstaPrihoda}, sifreVrsta(d.OstaleVrste)...)},
		alias: d.Alias, kontek: []string{"BD Brcko distrikt"},
	})
	// Opštine koje čine grad bez vlastite šifre dobijaju naziv grada kao
	// kontekst, pa ih pretraga "Istočno Sarajevo" / "Grad Sarajevo" prikazuje.
	gradoviFBiH := map[string][]string{}
	for _, k := range b.FBiH.Kantoni {
		for _, g := range k.Opstine {
			for _, ime := range g.Sastav {
				gradoviFBiH[k.Naziv+"/"+ime] = append(gradoviFBiH[k.Naziv+"/"+ime], g.Naziv)
			}
		}
	}
	gradoviRS := map[string][]string{}
	for _, g := range b.RS.Opstine {
		for _, ime := range g.Sastav {
			gradoviRS[ime] = append(gradoviRS[ime], g.Naziv)
		}
	}
	for i := range b.FBiH.Kantoni {
		k := &b.FBiH.Kantoni[i]
		for j := range k.Opstine {
			o := &k.Opstine[j]
			pod := k.Naziv
			kont := append([]string{k.Naziv, k.Oznaka, "FBiH Federacija"}, k.Alias...)
			kont = append(kont, gradoviFBiH[k.Naziv+"/"+o.Naziv]...)
			opstine = append(opstine, opUnos{
				x: &Unos{Vrsta: UnosOpstinaFBiH, Entitet: EntitetFBiH, Naziv: o.Naziv, Sifra: o.Sifra,
					Podnaslov: pod, kanton: k, opstina: o,
					racuni: []string{Cifre(o.Racun)}, tudji: []string{Cifre(k.Racun), Cifre(f.Racun)},
					vrste: []string{b.FBiH.VrstaOpstina, b.FBiH.VrstaKanton, f.VrstaPrihoda}},
				alias: o.Alias, kontek: kont,
			})
		}
	}
	for i := range b.RS.Opstine {
		o := &b.RS.Opstine[i]
		opstine = append(opstine, opUnos{
			x: &Unos{Vrsta: UnosOpstinaRS, Entitet: EntitetRS, Naziv: o.Naziv, Sifra: o.Sifra, rsOp: o,
				tudji: racuniRS(b), vrste: []string{b.RS.VrstaZakon, b.RS.VrstaOpstina}},
			alias: o.Alias, kontek: append([]string{"RS Republika Srpska"}, gradoviRS[o.Naziv]...),
		})
	}
	sort.SliceStable(opstine, func(i, j int) bool {
		return Normalizuj(opstine[i].x.Naziv) < Normalizuj(opstine[j].x.Naziv)
	})
	for _, o := range opstine {
		nov(o.x, o.alias, o.kontek...)
	}
	b.unosi = u
}

// reKanton prepoznaje upit oblika "k 7", "kan7", "kanton 7" (normalizovan).
var reKanton = regexp.MustCompile(`^k(a(n(t(o(n)?)?)?)?)? ?0*(\d{1,2})$`)

// reBrojKantona: upit od jedne ili dvije cifre ("1", "09", "10"); tri cifre
// ("010", "094") su uvijek pretraga po šifri opštine.
var reBrojKantona = regexp.MustCompile(`^(?:0([1-9])|([1-9][0-9]?))$`)

// kantonUpit vraća broj kantona ako je upit "k/kan/kanton + broj", inače "".
func kantonUpit(q string) string {
	if m := reKanton.FindStringSubmatch(q); m != nil {
		return m[len(m)-1]
	}
	return ""
}

// kantonIOpstine vraća kanton sa datim brojem i sve njegove opštine.
func (b *Baza) kantonIOpstine(broj string) []*Unos {
	var kanton *Unos
	var opstine []*Unos
	for _, u := range b.unosi {
		switch {
		case u.Vrsta == UnosKanton && u.brojKant == broj:
			kanton = u
		case u.Vrsta == UnosOpstinaFBiH && u.kanton != nil && brojKantona(u.kanton.Oznaka) == broj:
			opstine = append(opstine, u)
		}
	}
	if kanton == nil {
		return nil
	}
	return append([]*Unos{kanton}, opstine...)
}

// brojKantona iz oznake "K9" vraća "9" (prazno ako oznaka nije tog oblika).
func brojKantona(oznaka string) string {
	n := strings.TrimLeft(strings.TrimPrefix(strings.ToUpper(oznaka), "K"), "0")
	if n == "" || Cifre(n) != n {
		return ""
	}
	return n
}

func racuniRS(b *Baza) []string {
	var r []string
	for _, x := range b.RS.Racuni {
		r = append(r, Cifre(x.Racun))
	}
	return r
}

func sifreVrsta(v []VrstaPrihoda) []string {
	var s []string
	for _, x := range v {
		s = append(s, x.Sifra)
	}
	return s
}

// Unosi vraća sve unose u osnovnom redoslijedu (prikaz kad je pretraga prazna).
func (b *Baza) Unosi() []*Unos { return b.unosi }

// Trazi vraća unose koji odgovaraju upitu, sortirane po relevantnosti.
// Svaka riječ upita mora se poklopiti sa nečim u unosu (naziv, alias,
// kanton/entitet, šifra opštine, cifre računa ili vrsta prihoda).
func (b *Baza) Trazi(upit string) []*Unos {
	q := Normalizuj(upit)
	if q == "" {
		return b.unosi
	}
	tokeni := strings.Fields(q)
	// Račun ukucan sa crticama ("338-000-22") daje više tokena od cifara;
	// spajamo ih da bi pretraga po računu radila i tada.
	if spojeno := strings.ReplaceAll(q, " ", ""); len(tokeni) > 1 && Cifre(spojeno) == spojeno && len(spojeno) >= 4 {
		tokeni = []string{spojeno}
	}

	// "k10", "k 10", "kan 10", "kanton 10" – svi daju isto: kanton pa
	// njegove opštine (abecedno).
	if kant := kantonUpit(q); kant != "" {
		if r := b.kantonIOpstine(kant); len(r) > 0 {
			return r
		}
	}
	type pogodak struct {
		u     *Unos
		bodov int
	}
	var rez []pogodak
	for _, u := range b.unosi {
		ukupno := 0
		ok := true
		for _, t := range tokeni {
			s := bodujToken(u, t)
			if s == 0 {
				ok = false
				break
			}
			ukupno += s
		}
		if !ok {
			continue
		}
		// Bonus za poklapanje cijelog upita; uzima se samo najveći, da alias
		// ("Kupres" za "Kupres (RS)") ne pretekne pravi naziv.
		bonus := 0
		switch {
		case u.nazivN == q:
			bonus = 300
		case strings.HasPrefix(u.nazivN, q):
			bonus = 150
		}
		for _, a := range u.alias {
			if a == q && bonus < 280 {
				bonus = 280
			}
		}
		rez = append(rez, pogodak{u, ukupno + bonus})
	}
	sort.SliceStable(rez, func(i, j int) bool {
		if rez[i].bodov != rez[j].bodov {
			return rez[i].bodov > rez[j].bodov
		}
		// Kod istog broja bodova kraći naziv je bliži upitu ("zen" → Zenica
		// prije Zeničko-dobojskog kantona).
		if li, lj := len(rez[i].u.nazivN), len(rez[j].u.nazivN); li != lj {
			return li < lj
		}
		return rez[i].u.redoslijed < rez[j].u.redoslijed
	})
	out := make([]*Unos, len(rez))
	for i, p := range rez {
		out[i] = p.u
	}
	// Sam broj kantona ("1", "10"): opštine sa tom šifrom ostaju na vrhu,
	// a ispod njih kanton i sve njegove opštine – isto kao "k1"/"kanton 1".
	if m := reBrojKantona.FindStringSubmatch(q); m != nil {
		if kant := b.kantonIOpstine(m[1] + m[2]); len(kant) > 0 {
			u := map[*Unos]bool{}
			for _, k := range kant {
				u[k] = true
			}
			var vrh []*Unos
			for _, x := range out {
				if !u[x] {
					vrh = append(vrh, x)
				}
			}
			out = append(vrh, kant...)
		}
	}
	return out
}

func bodujToken(u *Unos, t string) int {
	if Cifre(t) == t {
		return bodujBroj(u, t)
	}
	naj := 0
	uzmi := func(v int) {
		if v > naj {
			naj = v
		}
	}
	for i, r := range u.rijeci {
		switch {
		case r == t:
			uzmi(100)
		case strings.HasPrefix(r, t):
			if i == 0 {
				uzmi(80)
			} else {
				uzmi(70)
			}
		}
	}
	if naj == 0 && len(t) >= 3 && strings.Contains(u.nazivN, t) {
		uzmi(35)
	}
	for _, r := range u.aliasRij {
		switch {
		case r == t:
			uzmi(85)
		case strings.HasPrefix(r, t):
			uzmi(60)
		}
	}
	for _, r := range u.kontekst {
		switch {
		case r == t:
			uzmi(30)
		case len(t) >= 2 && strings.HasPrefix(r, t):
			uzmi(20)
		}
	}
	if naj == 0 && len([]rune(t)) >= 4 {
		// Tolerancija na grešku u kucanju ("Tulza", "Bijeljna").
		dozvoljeno := 1
		if len([]rune(t)) >= 7 {
			dozvoljeno = 2
		}
		for _, r := range append(append([]string{}, u.rijeci...), u.aliasRij...) {
			if len([]rune(r)) >= 4 && levenshtein(t, r, dozvoljeno) <= dozvoljeno {
				uzmi(40)
				break
			}
			// i za prefiks duže riječi ("Bijeljn" → "bijeljina")
			if rr := []rune(r); len(rr) > len([]rune(t)) {
				if levenshtein(t, string(rr[:len([]rune(t))]), 1) <= 1 {
					uzmi(30)
				}
			}
		}
	}
	return naj
}

func bodujBroj(u *Unos, t string) int {
	naj := 0
	// Broj kantona: sam broj ("9") prikazuje kanton iza opština sa tom
	// šifrom (85 < 90); uz "k/kan/kanton" kanton ide prvi (vidi kantonUpit).
	if u.brojKant != "" && len(t) <= 2 && strings.TrimLeft(t, "0") == u.brojKant {
		naj = 85
	}
	// Šifre su 5-cifrene (00 RS, 01 FBiH, 02 BD + šifra iz šifarnika).
	// Puna šifra (01028, ili 1028 bez vodeće nule) pogađa tačno jednu opštinu;
	// kratka (028, 28) pogađa šifarnik u svim entitetima.
	if s := u.Sifra; s != "" {
		switch {
		case len(t) >= 4 && len(t) <= 5 && s == strings.Repeat("0", 5-len(t))+t:
			naj = 95
		case len(t) <= 3 && len(s) == 5 && s[2:] == strings.Repeat("0", 3-len(t))+t:
			naj = 90
		}
	}
	if len(t) == 6 {
		// Prva vrsta prihoda je "vlastita" za unos (npr. 723117 za Federaciju),
		// ostale se samo pojavljuju na nekoj od kartica.
		for i, v := range u.vrste {
			bod := 35
			if i == 0 {
				bod = 45
			}
			if v == t && naj < bod {
				naj = bod
			}
		}
	}
	if len(t) >= 4 {
		// Vlastiti račun unosa je važniji od računa kantona/Federacije/RS
		// koji se samo pojavljuje na kartici.
		for _, r := range u.racuni {
			if v := bodujRacun(r, t, 60); v > naj {
				naj = v
			}
		}
		for _, r := range u.tudji {
			if v := bodujRacun(r, t, 25); v > naj {
				naj = v
			}
		}
	}
	return naj
}

func bodujRacun(racun, t string, osnova int) int {
	if !strings.Contains(racun, t) {
		return 0
	}
	if strings.HasPrefix(racun, t) {
		return osnova + 10
	}
	return osnova
}
