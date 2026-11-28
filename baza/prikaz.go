package baza

import (
	"fmt"
	"strings"
)

// Prikaz je sve što GUI treba da iscrta za jedan izabrani unos. Sva logika
// "šta ide u koje polje uplatnice" je ovdje, a GUI je samo crta.
type Prikaz struct {
	Naslov    string
	Podnaslov string
	Entitet   Entitet
	Oznake    []string // značke ispod naslova (entitet, kanton, šifra)
	Uvod      []Napomena
	Kartice   []Kartica
	Tabele    []Tabela
	Dodatak   []Napomena
}

// Napomena je pasus teksta; Upozorenje se crta naglašeno.
type Napomena struct {
	Tekst      string
	Upozorenje bool
}

// Kartica je jedna kompletna uplatnica za jedan slučaj (ko je izdao nalog).
type Kartica struct {
	Naslov   string // ko je izdao nalog, npr. "Kantonalni organ"
	Opis     string // primjeri organa
	Primalac string
	Polja    []Polje
	// Ostali računi na koje se može uplatiti isto (RS: bilo koja od 8 banaka).
	OstaliNaslov string
	Ostali       []Polje
	Napomene     []Napomena
}

// Polje je jedno polje uplatnice. Ako je Kopija prazna, vrijednost je samo
// uputa (npr. "sa naloga") i ne kopira se.
type Polje struct {
	Oznaka     string
	Vrijednost string
	Opis       string
	Kopija     string
	Upozorenje bool
}

// Tabela je pomoćni pregled (npr. opštine u kantonu).
type Tabela struct {
	Naslov string
	Kolone []string
	Sirine []int // relativne širine kolona
	Redovi [][]Celija
}

// Celija tabele; Kopija = tekst za klipbord, Idi = upit za pretragu (link).
type Celija struct {
	Tekst  string
	Kopija string
	Idi    string
	Mono   bool
}

const (
	oznRacun     = "Račun primaoca"
	oznVrsta     = "Vrsta prihoda"
	oznOpstina   = "Opština"
	oznBudzetska = "Budžetska organizacija"
	oznPoziv     = "Poziv na broj"
)

// KopijaRacuna je tekst koji ide na klipbord za račun: samo 16 cifara, jer
// ga tako prihvataju polja za unos u aplikacijama za plaćanje.
func KopijaRacuna(r string) string { return Cifre(r) }

// Prikazi priprema prikaz za unos.
func (b *Baza) Prikazi(u *Unos) Prikaz {
	switch u.Vrsta {
	case UnosFederacija:
		return b.prikazFederacija()
	case UnosRSOpste:
		return b.prikazRSOpste()
	case UnosBrcko:
		return b.prikazBrcko()
	case UnosKanton:
		return b.prikazKanton(u.kanton)
	case UnosOpstinaFBiH:
		return b.prikazOpstinaFBiH(u.kanton, u.opstina)
	case UnosOpstinaRS:
		return b.prikazOpstinaRS(u.rsOp)
	}
	return b.prikazVodic()
}

func poljeRacun(racun, banka string) Polje {
	return Polje{Oznaka: oznRacun, Vrijednost: racun, Opis: banka, Kopija: KopijaRacuna(racun)}
}

func poljeKod(oznaka, vrijednost, opis string) Polje {
	return Polje{Oznaka: oznaka, Vrijednost: vrijednost, Opis: opis, Kopija: vrijednost}
}

func poljeUputa(oznaka, vrijednost, opis string) Polje {
	return Polje{Oznaka: oznaka, Vrijednost: vrijednost, Opis: opis}
}

func (b *Baza) poljeBudzetskaFBiH() Polje {
	// "0000000 ili 9999999" → kopira se prva vrijednost, ostatak je opis.
	vr, opis := b.FBiH.BudzetskaOrg, ""
	if i := strings.Index(vr, " "); i > 0 {
		vr, opis = vr[:i], strings.TrimSpace(vr[i:])+" (oba su ispravna)"
	}
	return poljeKod(oznBudzetska, vr, opis)
}

func (b *Baza) poljePozivFBiH() Polje {
	return poljeUputa(oznPoziv, "Sa naloga", b.FBiH.PozivNaBroj)
}

func (b *Baza) poljeOpstinaFBiH(o *OpstinaFBiH) Polje {
	if o == nil || o.Sifra == "" {
		return Polje{Oznaka: oznOpstina, Vrijednost: "Mjesto prekršaja",
			Opis: "Šifra opštine u kojoj je prekršaj učinjen", Upozorenje: true}
	}
	return poljeKod(oznOpstina, o.Sifra, o.Naziv+" · mjesto prekršaja")
}

func (b *Baza) karticaKanton(k *Kanton, o *OpstinaFBiH) Kartica {
	return Kartica{
		Naslov:   "Kantonalni organ",
		Opis:     "Kantonalna policija (MUP), kantonalne inspekcije i službe",
		Primalac: "Budžet: " + k.Naziv,
		Polja: []Polje{
			poljeRacun(k.Racun, k.Banka),
			poljeKod(oznVrsta, b.FBiH.VrstaKanton, ""),
			b.poljeOpstinaFBiH(o),
			b.poljeBudzetskaFBiH(),
			b.poljePozivFBiH(),
		},
	}
}

func (b *Baza) karticaFederacija(o *OpstinaFBiH) Kartica {
	f := b.FBiH.Federacija
	return Kartica{
		Naslov:   "Federalni organ",
		Opis:     "Federalna uprava policije (FUP), federalne inspekcije",
		Primalac: f.Naziv,
		Polja: []Polje{
			poljeRacun(f.Racun, f.Banka),
			poljeKod(oznVrsta, f.VrstaPrihoda, ""),
			b.poljeOpstinaFBiH(o),
			b.poljeBudzetskaFBiH(),
			b.poljePozivFBiH(),
		},
	}
}

func (b *Baza) karticaOpstinaFBiH(o *OpstinaFBiH) Kartica {
	return Kartica{
		Naslov:   "Opštinski organ",
		Opis:     "Komunalna policija, opštinske inspekcije i službe",
		Primalac: "Budžet: " + o.Naziv,
		Polja: []Polje{
			poljeRacun(o.Racun, o.Banka),
			poljeKod(oznVrsta, b.FBiH.VrstaOpstina, ""),
			b.poljeOpstinaFBiH(o),
			b.poljeBudzetskaFBiH(),
			b.poljePozivFBiH(),
		},
	}
}

func (b *Baza) tabelaOpstinaKantona(k *Kanton) Tabela {
	t := Tabela{
		Naslov: "Opštine – " + k.Naziv + " (opštinske kazne " + b.FBiH.VrstaOpstina + ")",
		Kolone: []string{"Opština / grad", "Šifra", "Račun opštine", "Banka"},
		Sirine: []int{26, 10, 30, 34},
	}
	for _, o := range k.Opstine {
		sifra := Celija{Tekst: "—"}
		if o.Sifra != "" {
			sifra = Celija{Tekst: o.Sifra, Kopija: o.Sifra, Mono: true}
		}
		t.Redovi = append(t.Redovi, []Celija{
			{Tekst: o.Naziv, Idi: o.Naziv},
			sifra,
			{Tekst: o.Racun, Kopija: KopijaRacuna(o.Racun), Mono: true},
			{Tekst: o.Banka},
		})
	}
	return t
}

// tabelaSastavaFBiH prikazuje opštine koje čine grad bez vlastite šifre.
func (b *Baza) tabelaSastavaFBiH(k *Kanton, grad *OpstinaFBiH) Tabela {
	t := Tabela{
		Naslov: "Opštine – " + grad.Naziv + " (upisati šifru opštine)",
		Kolone: []string{"Opština", "Šifra", "Račun opštine", "Banka"},
		Sirine: []int{26, 12, 30, 32},
	}
	for _, ime := range grad.Sastav {
		o := k.opstina(ime)
		if o == nil {
			continue
		}
		t.Redovi = append(t.Redovi, []Celija{
			{Tekst: o.Naziv, Idi: o.Naziv},
			{Tekst: o.Sifra, Kopija: o.Sifra, Mono: true},
			{Tekst: o.Racun, Kopija: KopijaRacuna(o.Racun), Mono: true},
			{Tekst: o.Banka},
		})
	}
	return t
}

func (b *Baza) prikazOpstinaFBiH(k *Kanton, o *OpstinaFBiH) Prikaz {
	p := Prikaz{
		Naslov:  o.Naziv,
		Entitet: EntitetFBiH,
		Oznake:  []string{"FBiH", k.Oznaka + " · " + k.Naziv},
	}
	if o.Sifra != "" {
		p.Oznake = append(p.Oznake, "Šifra opštine "+o.Sifra)
	}
	p.Uvod = []Napomena{{Tekst: b.Napomene.OpstinaFBiH}}
	if o.Sifra == "" {
		// Grad Sarajevo: nema šifru, samo opštinske kazne Grada idu na njegov račun.
		kart := b.karticaOpstinaFBiH(o)
		kart.Naslov = "Organ grada"
		kart.Opis = "Kazne koje izriču službe grada"
		p.Kartice = []Kartica{kart}
		if o.Napomena != "" {
			p.Uvod = append(p.Uvod, Napomena{Tekst: o.Napomena, Upozorenje: true})
		}
		if len(o.Sastav) > 0 {
			p.Tabele = []Tabela{b.tabelaSastavaFBiH(k, o)}
		} else {
			p.Tabele = []Tabela{b.tabelaOpstinaKantona(k)}
		}
	} else {
		p.Kartice = []Kartica{b.karticaKanton(k, o), b.karticaFederacija(o), b.karticaOpstinaFBiH(o)}
		if o.Napomena != "" {
			p.Uvod = append(p.Uvod, Napomena{Tekst: o.Napomena, Upozorenje: true})
		}
	}
	p.Dodatak = []Napomena{{Tekst: b.Napomene.NivoFBiH}, {Tekst: b.Napomene.NalogVazi, Upozorenje: true}}
	return p
}

func (b *Baza) prikazKanton(k *Kanton) Prikaz {
	return Prikaz{
		Naslov:    k.Naziv,
		Podnaslov: "Federacija BiH · budžet kantona",
		Entitet:   EntitetFBiH,
		Oznake:    []string{"FBiH", "Kanton " + k.Oznaka},
		Uvod: []Napomena{{Tekst: "Kazne po nalozima kantonalnih organa (kantonalni MUP, kantonalne inspekcije). " +
			b.Napomene.OpstinaFBiH}},
		Kartice: []Kartica{b.karticaKanton(k, nil)},
		Tabele:  []Tabela{b.tabelaOpstinaKantona(k)},
		Dodatak: []Napomena{{Tekst: b.Napomene.NivoFBiH}, {Tekst: b.Napomene.NalogVazi, Upozorenje: true}},
	}
}

func (b *Baza) prikazFederacija() Prikaz {
	return Prikaz{
		Naslov:    b.FBiH.Federacija.Naziv,
		Podnaslov: "Nalog izdao federalni organ (FUP, federalne inspekcije)",
		Entitet:   EntitetFBiH,
		Oznake:    []string{"FBiH", "Vrsta prihoda " + b.FBiH.Federacija.VrstaPrihoda},
		Uvod:      []Napomena{{Tekst: b.Napomene.OpstinaFBiH}},
		Kartice:   []Kartica{b.karticaFederacija(nil)},
		Dodatak:   []Napomena{{Tekst: b.Napomene.NivoFBiH}, {Tekst: b.Napomene.NalogVazi, Upozorenje: true}},
	}
}

func (b *Baza) ostaliRacuniRS(osim int) []Polje {
	var o []Polje
	for i, r := range b.RS.Racuni {
		if i == osim {
			continue
		}
		o = append(o, Polje{Oznaka: r.Banka, Vrijednost: r.Racun, Kopija: KopijaRacuna(r.Racun)})
	}
	return o
}

func (b *Baza) karticaRSZakon(o *OpstinaRS) Kartica {
	r := b.RS
	prvi := r.Racuni[0]
	opst := Polje{Oznaka: oznOpstina, Vrijednost: "Prebivalište uplatioca",
		Opis: "Šifra opštine prebivališta/sjedišta uplatioca (vidi tabelu)", Upozorenje: true}
	if o != nil {
		opst = Polje{Oznaka: oznOpstina, Vrijednost: o.Sifra, Kopija: o.Sifra, Upozorenje: true,
			Opis: o.Naziv + " · prebivalište/sjedište uplatioca. Ako je šifra odštampana na nalogu, upisati nju."}
	}
	racun := poljeRacun(prvi.Racun, prvi.Banka)
	racun.Opis = prvi.Banka + " – ili bilo koji račun ispod"
	return Kartica{
		Naslov:   "Republički organ",
		Opis:     "MUP RS, republičke inspekcije i drugi republički organi (prekršaji propisani zakonom)",
		Primalac: "Budžet Republike Srpske",
		Polja: []Polje{
			racun,
			poljeKod(oznVrsta, r.VrstaZakon, ""),
			opst,
			poljeKod(oznBudzetska, r.BudzetskaOrg, ""),
			poljeUputa(oznPoziv, "Sa naloga", r.PozivNaBroj),
		},
		OstaliNaslov: "Ostali računi javnih prihoda RS (svi su ispravni)",
		Ostali:       b.ostaliRacuniRS(0),
	}
}

func (b *Baza) karticaRSOpstina(o *OpstinaRS) Kartica {
	r := b.RS
	opst := poljeKod(oznOpstina, o.Sifra, o.Naziv)
	return Kartica{
		Naslov:   "Opštinski / gradski organ",
		Opis:     "Prekršaji propisani aktom skupštine opštine ili grada",
		Primalac: "Budžet: " + o.Naziv,
		Polja: []Polje{
			{Oznaka: oznRacun, Vrijednost: "Sa naloga", Opis: "Račun javnih prihoda opštine/grada – objavljuje ga opština", Upozorenje: true},
			poljeKod(oznVrsta, r.VrstaOpstina, ""),
			opst,
			poljeKod(oznBudzetska, r.BudzetskaOrg, ""),
			poljeUputa(oznPoziv, "Sa naloga", r.PozivNaBroj),
		},
	}
}

func (b *Baza) tabelaSifreRS() Tabela {
	t := Tabela{
		Naslov: "Šifre opština i gradova u RS",
		Kolone: []string{"Opština / grad", "Šifra"},
		Sirine: []int{70, 30},
	}
	for _, o := range b.RS.Opstine {
		naziv := o.Naziv
		if o.Grad {
			naziv += " (grad)"
		}
		t.Redovi = append(t.Redovi, []Celija{{Tekst: naziv, Idi: o.Naziv}, {Tekst: o.Sifra, Kopija: o.Sifra, Mono: true}})
	}
	return t
}

func (b *Baza) tabelaVrsteRS() Tabela {
	t := Tabela{
		Naslov: "Vrste prihoda – Republika Srpska",
		Kolone: []string{"Vrsta", "Naziv", "Budžetska org."},
		Sirine: []int{14, 60, 26},
	}
	for _, v := range b.RS.VrstePrihoda {
		t.Redovi = append(t.Redovi, []Celija{{Tekst: v.Sifra, Kopija: v.Sifra, Mono: true}, {Tekst: v.Opis}, {Tekst: v.BudzetskaOrg}})
	}
	return t
}

// tabelaSastavaRS prikazuje opštine koje čine RS grad bez vlastite šifre.
func (b *Baza) tabelaSastavaRS(grad *OpstinaRS) Tabela {
	t := Tabela{
		Naslov: "Opštine – " + grad.Naziv + " (upisati šifru opštine prebivališta uplatioca)",
		Kolone: []string{"Opština", "Šifra"},
		Sirine: []int{70, 30},
	}
	for _, ime := range grad.Sastav {
		if o := b.opstinaRS(ime); o != nil {
			t.Redovi = append(t.Redovi, []Celija{{Tekst: o.Naziv, Idi: o.Naziv}, {Tekst: o.Sifra, Kopija: o.Sifra, Mono: true}})
		}
	}
	return t
}

func (b *Baza) prikazGradRS(o *OpstinaRS) Prikaz {
	zakon := b.karticaRSZakon(nil)
	grad := b.karticaRSOpstina(o)
	grad.Naslov = "Gradski organ"
	grad.Opis = "Prekršaji propisani aktom skupštine grada"
	grad.Polja[2] = Polje{Oznaka: oznOpstina, Vrijednost: "Prebivalište uplatioca",
		Opis: "Šifra opštine prebivališta/sjedišta uplatioca (vidi tabelu)", Upozorenje: true}
	uvod := []Napomena{{Tekst: b.Napomene.OpstinaRS, Upozorenje: true}}
	if o.Napomena != "" {
		uvod = append(uvod, Napomena{Tekst: o.Napomena, Upozorenje: true})
	}
	return Prikaz{
		Naslov:  o.Naziv,
		Entitet: EntitetRS,
		Oznake:  []string{"RS", "Grad", "Bez vlastite šifre"},
		Uvod:    uvod,
		Kartice: []Kartica{zakon, grad},
		Tabele:  []Tabela{b.tabelaSastavaRS(o)},
		Dodatak: []Napomena{
			{Tekst: b.Napomene.RSSifarnik},
			{Tekst: b.Napomene.RSOpstinskiRacun},
			{Tekst: b.Napomene.NalogVazi, Upozorenje: true},
		},
	}
}

func (b *Baza) prikazOpstinaRS(o *OpstinaRS) Prikaz {
	if o.Sifra == "" {
		return b.prikazGradRS(o)
	}
	oznake := []string{"RS", "Šifra opštine " + o.Sifra}
	if o.Grad {
		oznake = []string{"RS", "Grad", "Šifra opštine " + o.Sifra}
	}
	return Prikaz{
		Naslov:  o.Naziv,
		Entitet: EntitetRS,
		Oznake:  oznake,
		Uvod:    []Napomena{{Tekst: b.Napomene.OpstinaRS, Upozorenje: true}},
		Kartice: []Kartica{b.karticaRSZakon(o), b.karticaRSOpstina(o)},
		Dodatak: []Napomena{
			{Tekst: b.Napomene.RSSifarnik},
			{Tekst: b.Napomene.RSOpstinskiRacun},
			{Tekst: b.Napomene.NalogVazi, Upozorenje: true},
		},
	}
}

func (b *Baza) prikazRSOpste() Prikaz {
	return Prikaz{
		Naslov:    "Budžet Republike Srpske",
		Podnaslov: "Kazne po nalozima MUP-a RS, inspekcija i drugih republičkih organa",
		Entitet:   EntitetRS,
		Oznake:    []string{"RS", "Vrsta prihoda " + b.RS.VrstaZakon},
		Uvod: []Napomena{
			{Tekst: "U RS nema posebnih računa po opštinama za ove kazne: može se uplatiti na bilo koji od računa javnih prihoda RS."},
			{Tekst: b.Napomene.OpstinaRS, Upozorenje: true},
		},
		Kartice: []Kartica{b.karticaRSZakon(nil)},
		Tabele:  []Tabela{b.tabelaVrsteRS(), b.tabelaSifreRS()},
		Dodatak: []Napomena{
			{Tekst: b.Napomene.RSSifarnik},
			{Tekst: b.Napomene.RSOpstinskiRacun},
			{Tekst: b.Napomene.NalogVazi, Upozorenje: true},
		},
	}
}

func (b *Baza) prikazBrcko() Prikaz {
	d := b.Brcko
	racun := Polje{Oznaka: oznRacun, Vrijednost: "Sa naloga", Opis: "Depozitni račun Trezora za neporezne prihode", Upozorenje: true}
	if d.Racun != "" {
		racun = poljeRacun(d.Racun, d.Banka)
		if d.RacunUpozorenje != "" {
			// Upozorenje odmah ispod računa, ne na dnu kartice.
			racun.Upozorenje = true
			racun.Opis = d.Banka + ". " + d.RacunUpozorenje
		}
	}
	k := Kartica{
		Naslov:   "Policija BD i organi Distrikta",
		Opis:     "Sve kazne su prihod budžeta Distrikta",
		Primalac: "Budžet Brčko distrikta BiH",
		Polja: []Polje{
			racun,
			poljeKod(oznVrsta, d.VrstaPrihoda, d.VrstaOpis),
			poljeKod(oznOpstina, d.Opstina, "Operativni broj Distrikta (uvijek isti)"),
			poljeUputa(oznBudzetska, "Sa naloga", d.BudzetskaOrg),
			poljeUputa(oznPoziv, "Sa naloga", d.PozivNaBroj),
		},
	}
	t := Tabela{Naslov: "Ostale vrste prihoda – Brčko distrikt", Kolone: []string{"Vrsta", "Opis"}, Sirine: []int{20, 80}}
	for _, v := range d.OstaleVrste {
		t.Redovi = append(t.Redovi, []Celija{{Tekst: v.Sifra, Kopija: v.Sifra, Mono: true}, {Tekst: v.Opis}})
	}
	return Prikaz{
		Naslov:    d.Naziv,
		Podnaslov: "Depozitni račun Trezora za prikupljanje neporeznih prihoda",
		Entitet:   EntitetBD,
		Oznake:    []string{"Brčko distrikt", "Opština " + d.Opstina},
		Kartice:   []Kartica{k},
		Tabele:    []Tabela{t},
		Dodatak:   []Napomena{{Tekst: b.Napomene.NalogVazi, Upozorenje: true}},
	}
}

func (b *Baza) prikazVodic() Prikaz {
	n := b.Napomene
	p := Prikaz{
		Naslov:    "Kako popuniti uplatnicu",
		Podnaslov: b.Uskladjeno,
		Entitet:   EntitetBiH,
		Oznake:    []string{"Baza " + FormatDatuma(b.Datum), fmt.Sprintf("Verzija %d", b.Verzija)},
		Uvod: []Napomena{
			{Tekst: "Upišite opštinu, grad, kanton, šifru opštine ili dio računa u polje za pretragu. " +
				"Za svaku opštinu dobijate gotove uplatnice za svaki organ koji može izdati nalog. Klik na vrijednost je kopira."},
			{Tekst: "Federacija BiH: " + n.NivoFBiH},
			{Tekst: n.OpstinaFBiH, Upozorenje: true},
			{Tekst: "Republika Srpska: " + n.OpstinaRS, Upozorenje: true},
			{Tekst: n.RSSifarnik},
			{Tekst: n.RSOpstinskiRacun},
			{Tekst: n.Zaostale},
			{Tekst: n.NalogVazi, Upozorenje: true},
		},
	}
	for _, iz := range b.Izvori {
		p.Dodatak = append(p.Dodatak, Napomena{Tekst: iz})
	}
	return p
}
