// Package baza sadrži model podataka o uplatama novčanih kazni u BiH,
// učitavanje i provjeru baze (JSON + RSA potpis), pretragu i pripremu
// prikaza koji GUI samo iscrtava.
package baza

// Baza je kompletan sadržaj fajla podaci/baza.json.
type Baza struct {
	Format     int      `json:"format"`
	Verzija    int      `json:"verzija"`
	Datum      string   `json:"datum"`
	Uskladjeno string   `json:"uskladjeno"`
	FBiH       FBiH     `json:"fbih"`
	RS         RS       `json:"rs"`
	Brcko      Brcko    `json:"brcko"`
	Napomene   Napomene `json:"napomene"`
	Izvori     []string `json:"izvori"`

	unosi []*Unos // indeks za pretragu, gradi se pri učitavanju
}

type FBiH struct {
	BudzetskaOrg string     `json:"budzetska_org"`
	PozivNaBroj  string     `json:"poziv_na_broj"`
	Federacija   Federacija `json:"federacija"`
	VrstaKanton  string     `json:"vrsta_kanton"`
	VrstaOpstina string     `json:"vrsta_opstina"`
	Kantoni      []Kanton   `json:"kantoni"`
}

type Federacija struct {
	Naziv        string   `json:"naziv"`
	VrstaPrihoda string   `json:"vrsta_prihoda"`
	Banka        string   `json:"banka"`
	Racun        string   `json:"racun"`
	Alias        []string `json:"alias"`
}

type Kanton struct {
	Oznaka  string        `json:"oznaka"`
	Naziv   string        `json:"naziv"`
	Alias   []string      `json:"alias"`
	Banka   string        `json:"banka"`
	Racun   string        `json:"racun"`
	Opstine []OpstinaFBiH `json:"opstine"`
}

type OpstinaFBiH struct {
	Naziv    string   `json:"naziv"`
	Sifra    string   `json:"sifra"`
	Banka    string   `json:"banka"`
	Racun    string   `json:"racun"`
	Alias    []string `json:"alias"`
	Napomena string   `json:"napomena"`
	// Sastav: za grad bez vlastite šifre (Grad Sarajevo) – opštine koje ga čine.
	Sastav []string `json:"sastav,omitempty"`
}

type RS struct {
	VrstaZakon   string         `json:"vrsta_zakon"`
	VrstaOpstina string         `json:"vrsta_opstina"`
	BudzetskaOrg string         `json:"budzetska_org"`
	PozivNaBroj  string         `json:"poziv_na_broj"`
	Alias        []string       `json:"alias"`
	Racuni       []BankaRacun   `json:"racuni"`
	VrstePrihoda []VrstaPrihoda `json:"vrste_prihoda"`
	Opstine      []OpstinaRS    `json:"opstine"`
}

type BankaRacun struct {
	Banka string `json:"banka"`
	Racun string `json:"racun"`
}

type VrstaPrihoda struct {
	Sifra        string `json:"sifra"`
	Opis         string `json:"opis"`
	BudzetskaOrg string `json:"budzetska_org,omitempty"`
}

type OpstinaRS struct {
	Naziv    string   `json:"naziv"`
	Grad     bool     `json:"grad"`
	Sifra    string   `json:"sifra"`
	Alias    []string `json:"alias"`
	Napomena string   `json:"napomena,omitempty"`
	// Sastav: za grad bez vlastite šifre (Istočno Sarajevo) – opštine koje ga čine.
	Sastav []string `json:"sastav,omitempty"`
}

type Brcko struct {
	Naziv           string         `json:"naziv"`
	Alias           []string       `json:"alias"`
	VrstaPrihoda    string         `json:"vrsta_prihoda"`
	VrstaOpis       string         `json:"vrsta_opis"`
	Opstina         string         `json:"opstina"`
	BudzetskaOrg    string         `json:"budzetska_org"`
	PozivNaBroj     string         `json:"poziv_na_broj"`
	Banka           string         `json:"banka"`
	Racun           string         `json:"racun"`
	RacunUpozorenje string         `json:"racun_upozorenje"`
	OstaleVrste     []VrstaPrihoda `json:"ostale_vrste"`
}

type Napomene struct {
	NivoFBiH         string `json:"nivo_fbih"`
	OpstinaFBiH      string `json:"opstina_fbih"`
	OpstinaRS        string `json:"opstina_rs"`
	RSSifarnik       string `json:"rs_sifarnik"`
	RSOpstinskiRacun string `json:"rs_opstinski_racun"`
	Zaostale         string `json:"zaostale"`
	NalogVazi        string `json:"nalog_vazi"`
}
