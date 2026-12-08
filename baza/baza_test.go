package baza_test

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"os"
	"strings"
	"testing"

	"github.com/pdejan/novcane_kazne/baza"
	"github.com/pdejan/novcane_kazne/podaci"
)

func ucitaj(t *testing.T) *baza.Baza {
	t.Helper()
	b, err := baza.Ucitaj(podaci.BazaJSON)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestUgradjenaBazaJePotpisana(t *testing.T) {
	if _, err := baza.UcitajPotpisanu(podaci.BazaJSON, podaci.BazaPotpis); err != nil {
		t.Fatalf("ugrađena baza: %v (potpišite je: go run ./alati/potpis potpisi)", err)
	}
}

func TestPromijenjenaBazaNeprolaziPotpis(t *testing.T) {
	izmijenjeno := strings.Replace(string(podaci.BazaJSON), "102-050-0000106-698", "102-050-0000106-699", 1)
	if err := baza.ProvjeriPotpis([]byte(izmijenjeno), podaci.BazaPotpis); err == nil {
		t.Fatal("izmijenjena baza je prošla provjeru potpisa")
	}
	if err := baza.ProvjeriPotpis(podaci.BazaJSON, "nije-base64!!"); err == nil {
		t.Fatal("neispravan potpis je prošao")
	}
	// potpis tuđim ključem
	k, _ := rsa.GenerateKey(rand.Reader, 2048)
	h := sha256.Sum256(podaci.BazaJSON)
	s, _ := rsa.SignPKCS1v15(rand.Reader, k, crypto.SHA256, h[:])
	if err := baza.ProvjeriPotpis(podaci.BazaJSON, base64.StdEncoding.EncodeToString(s)); err == nil {
		t.Fatal("potpis tuđim ključem je prošao")
	}
}

func TestPotpisSaCRLF(t *testing.T) {
	if err := baza.ProvjeriPotpis(podaci.BazaJSON, podaci.BazaPotpis+"\r\n"); err != nil {
		t.Fatal(err)
	}
}

func TestBrojUnosa(t *testing.T) {
	b := ucitaj(t)
	// 10 kantona + Brčko + 80 FBiH + 64 RS
	if got, want := len(b.Unosi()), 10+1+80+64; got != want {
		t.Fatalf("unosa: %d, očekivano %d", got, want)
	}
}

func TestValidanRacun(t *testing.T) {
	for _, r := range []string{"102-050-0000106-698", "562-099-00000556-87", "1414555320028667"} {
		if !baza.ValidanRacun(r) {
			t.Errorf("%s bi trebao biti ispravan", r)
		}
	}
	for _, r := range []string{"102-050-0000106-699", "338-000-2210005-87", ""} {
		if baza.ValidanRacun(r) {
			t.Errorf("%s ne bi trebao biti ispravan", r)
		}
	}
}

func TestProvjeraHvataGreske(t *testing.T) {
	s := strings.Replace(string(podaci.BazaJSON), "132-100-0185060-197", "132-100-0185060-198", 1)
	s = strings.Replace(s, `"sifra": "01094"`, `"sifra": "00094"`, 1) // pogrešan prefiks entiteta
	_, err := baza.Ucitaj([]byte(s))
	if err == nil || !strings.Contains(err.Error(), "Tuzla") {
		t.Fatalf("očekivana greška za Tuzlu, dobijeno: %v", err)
	}
	if !strings.Contains(err.Error(), "račun") || !strings.Contains(err.Error(), "šifra") {
		t.Fatalf("obje greške trebaju biti prijavljene: %v", err)
	}
}

func TestInformacije(t *testing.T) {
	b := ucitaj(t)
	p := b.Informacije()
	if len(p.Kartice) != 3 {
		t.Fatalf("Informacije: očekivane 3 kartice (FBiH, RS, Brčko), dobijeno %d", len(p.Kartice))
	}
	want := []baza.Entitet{baza.EntitetFBiH, baza.EntitetRS, baza.EntitetBD}
	for i, k := range p.Kartice {
		if k.Entitet != want[i] {
			t.Errorf("kartica %d (%s): entitet %v, očekivano %v", i, k.Naslov, k.Entitet, want[i])
		}
	}
	if p.Kartice[0].Polja[0].Vrijednost != "102-050-0000106-698" || p.Kartice[2].Polja[2].Vrijednost != "02099" {
		t.Fatalf("Informacije: neočekivani podaci %+v", p.Kartice)
	}
	if len(p.Dodatak) != len(b.Izvori)+1 {
		t.Fatalf("Informacije: izvori na dnu nedostaju (%d)", len(p.Dodatak))
	}
}

func TestPodnasloviListe(t *testing.T) {
	b := ucitaj(t)
	for upit, want := range map[string]string{
		"tuzlanski kanton": "Kantonalne kazne · K3",
		"tuzla":            "Tuzlanski kanton",
		"banja luka":       "",
		"brcko":            "Policija BD i organi Distrikta",
	} {
		if got := prvi(t, b, upit).Podnaslov; got != want {
			t.Errorf("%q: podnaslov %q, očekivano %q", upit, got, want)
		}
	}
}

func TestPrimjeriNaKarticama(t *testing.T) {
	b := ucitaj(t)
	for _, upit := range []string{"tuzla", "banja luka", "brcko"} {
		for _, k := range b.Prikazi(prvi(t, b, upit)).Kartice {
			if !strings.HasPrefix(k.Opis, "Npr.") {
				t.Errorf("%s / %s: opis bi trebao davati primjere kazni, a glasi %q", upit, k.Naslov, k.Opis)
			}
		}
	}
}

func TestBudzetskaOrgKantona(t *testing.T) {
	b := ucitaj(t)
	ocekivano := map[string]struct{ vr, opis string }{
		"bihac":         {"1201001", ""},
		"orasje":        {"1301001", ""},
		"tuzla":         {"0000000", ""},
		"zenica":        {"1501001", "ili 1502001"},
		"gorazde":       {"1401001", ""},
		"travnik":       {"1201001", ""},
		"grad mostar":   {"1401001", ""},
		"siroki brijeg": {"1301001", ""},
		"centar":        {"9999999", ""},
		"livno":         {"1201001", ""},
	}
	for upit, o := range ocekivano {
		p := b.Prikazi(prvi(t, b, upit))
		kant, fed, opst := p.Kartice[0], p.Kartice[1], p.Kartice[2]
		if kant.Polja[3].Vrijednost != o.vr || kant.Polja[3].Kopija != o.vr {
			t.Errorf("%s: kantonalna budžetska org. %q, očekivano %q", upit, kant.Polja[3].Vrijednost, o.vr)
		}
		if kant.Polja[3].Opis != o.opis {
			t.Errorf("%s: opis %q, očekivano %q", upit, kant.Polja[3].Opis, o.opis)
		}
		// federalni i opštinski organ i dalje po opštem pravilu
		if fed.Polja[3].Vrijednost != "0000000" || opst.Polja[3].Vrijednost != "0000000" {
			t.Errorf("%s: federalna/opštinska budžetska org. se ne smije mijenjati", upit)
		}
	}
	// stranica kantona koristi istu šifru
	if v := b.Prikazi(prvi(t, b, "k4")).Kartice[0].Polja[3].Vrijednost; v != "1501001" {
		t.Errorf("K4: %q", v)
	}
	// pogrešan format se ne prihvata
	s := strings.Replace(string(podaci.BazaJSON), `"budzetska_org": "1301001"`, `"budzetska_org": "13010"`, 1)
	if _, err := baza.Ucitaj([]byte(s)); err == nil || !strings.Contains(err.Error(), "budzetska_org") {
		t.Fatalf("očekivana greška za neispravnu budzetska_org, dobijeno %v", err)
	}
}

func TestDatum(t *testing.T) {
	for in, want := range map[string]string{"28-11-2026": "28.11.2026.", "2026-11-27": "27.11.2026.", "x": "x"} {
		if got := baza.FormatDatuma(in); got != want {
			t.Errorf("FormatDatuma(%q) = %q, očekivano %q", in, got, want)
		}
	}
}

func TestPrazanSastavGradaSeOdbija(t *testing.T) {
	s := strings.Replace(string(podaci.BazaJSON), `"Istočna Ilidža",
          "Istočno Novo Sarajevo"`, `"Nepostojeća opština",
          "Istočno Novo Sarajevo"`, 1)
	if _, err := baza.Ucitaj([]byte(s)); err == nil || !strings.Contains(err.Error(), "Nepostojeća") {
		t.Fatalf("očekivana greška za nepostojeću opštinu u sastavu, dobijeno %v", err)
	}
}

func TestNoviFormatSeOdbija(t *testing.T) {
	s := strings.Replace(string(podaci.BazaJSON), `"format": 1`, `"format": 99`, 1)
	_, err := baza.Ucitaj([]byte(s))
	if _, ok := err.(baza.ErrNoviFormat); !ok {
		t.Fatalf("očekivano ErrNoviFormat, dobijeno %v", err)
	}
}

func TestNormalizuj(t *testing.T) {
	cases := map[string]string{
		"Бања Лука":       "banja luka",
		"BANJA-LUKA":      "banja luka",
		"Široki Brijeg":   "siroki brijeg",
		"Međugorje":       "medugorje",
		"Medjugorje":      "medugorje",
		"  Doboj–Istok  ": "doboj istok",
		"Шамац":           "samac",
		"Ђурђевик":        "durdevik",
		"338-000-2210005": "338 000 2210005",
	}
	for in, want := range cases {
		if got := baza.Normalizuj(in); got != want {
			t.Errorf("Normalizuj(%q) = %q, očekivano %q", in, got, want)
		}
	}
}

func prvi(t *testing.T, b *baza.Baza, upit string) *baza.Unos {
	t.Helper()
	r := b.Trazi(upit)
	if len(r) == 0 {
		t.Fatalf("%q: nema rezultata", upit)
	}
	return r[0]
}

func TestPretraga(t *testing.T) {
	b := ucitaj(t)
	cases := []struct {
		upit, naziv string
		entitet     baza.Entitet
	}{
		{"tuzla", "Tuzla", baza.EntitetFBiH},
		{"Тузла", "Tuzla", baza.EntitetFBiH},
		{"banja luka", "Banja Luka", baza.EntitetRS},
		{"banjaluka", "Banja Luka", baza.EntitetRS},
		{"бања", "Banja Luka", baza.EntitetRS},
		{"BL", "Banja Luka", baza.EntitetRS},
		{"brcko", "Brčko distrikt BiH", baza.EntitetBD},
		{"Brčko", "Brčko distrikt BiH", baza.EntitetBD},
		{"mostar", "Grad Mostar", baza.EntitetFBiH},
		{"siroki", "Široki Brijeg", baza.EntitetFBiH},
		{"tk", "Tuzlanski kanton", baza.EntitetFBiH},
		{"ks", "Kanton Sarajevo", baza.EntitetFBiH},
		{"k10", "Kanton 10 / Hercegbosanski", baza.EntitetFBiH},
		{"132-100-0185", "Tuzla", baza.EntitetFBiH},
		{"1321000185", "Tuzla", baza.EntitetFBiH},
		{"tulza", "Tuzla", baza.EntitetFBiH},
		{"bijeljna", "Bijeljina", baza.EntitetRS},
		{"istocno sarajevo", "Istočno Sarajevo", baza.EntitetRS},
		{"novi grad sarajevo", "Novi Grad", baza.EntitetFBiH},
		{"medjugorje", "Čitluk", baza.EntitetFBiH},
		{"kanton 9", "Kanton Sarajevo", baza.EntitetFBiH},
		{"kan 1", "Unsko-sanski kanton", baza.EntitetFBiH},
		{"kant 2", "Posavski kanton", baza.EntitetFBiH},
		{"Kanton 10", "Kanton 10 / Hercegbosanski", baza.EntitetFBiH},
		{"k 7", "Hercegovačko-neretvanski kanton", baza.EntitetFBiH},
		{"kanton7", "Hercegovačko-neretvanski kanton", baza.EntitetFBiH},
		{"kanto 3", "Tuzlanski kanton", baza.EntitetFBiH},
		{"01028", "Tomislavgrad", baza.EntitetFBiH},
		{"1028", "Tomislavgrad", baza.EntitetFBiH},
		{"00028", "Doboj", baza.EntitetRS},
		{"02099", "Brčko distrikt BiH", baza.EntitetBD},
		{"istocno sarajevo", "Istočno Sarajevo", baza.EntitetRS},
		{"grad sarajevo", "Grad Sarajevo", baza.EntitetFBiH},
		{"kupres", "Kupres", baza.EntitetFBiH},
		{"zen", "Zenica", baza.EntitetFBiH},
		{"doboj", "Doboj", baza.EntitetRS},
	}
	for _, c := range cases {
		u := prvi(t, b, c.upit)
		if u.Naziv != c.naziv || u.Entitet != c.entitet {
			t.Errorf("%q → %q (%v), očekivano %q (%v)", c.upit, u.Naziv, u.Entitet, c.naziv, c.entitet)
		}
	}
}

func TestPretragaIstoImeUObaEntiteta(t *testing.T) {
	b := ucitaj(t)
	for _, upit := range []string{"kupres", "novi grad", "trnovo"} {
		r := b.Trazi(upit)
		var fbih, rs bool
		for _, u := range r[:min(len(r), 4)] {
			if u.Entitet == baza.EntitetFBiH && u.Vrsta == baza.UnosOpstinaFBiH {
				fbih = true
			}
			if u.Entitet == baza.EntitetRS && u.Vrsta == baza.UnosOpstinaRS {
				rs = true
			}
		}
		if !fbih || !rs {
			t.Errorf("%q: očekivani i FBiH i RS rezultat među prvima", upit)
		}
	}
	// Kratka šifra 028 postoji u oba šifarnika: Tomislavgrad (01028) i Doboj (00028).
	if r := b.Trazi("028"); len(r) != 2 {
		t.Fatalf("028: očekivana 2 rezultata, dobijeno %d", len(r))
	}
	// Šifra 094 postoji u oba šifarnika: Tuzla (FBiH) i Sokolac (RS).
	for _, upit := range []string{"094", "94"} {
		r := b.Trazi(upit)
		if len(r) != 2 {
			t.Fatalf("%s: očekivana 2 rezultata, dobijeno %d", upit, len(r))
		}
		nazivi := r[0].Naziv + "+" + r[1].Naziv
		if nazivi != "Sokolac+Tuzla" && nazivi != "Tuzla+Sokolac" {
			t.Fatalf("%s: %s", upit, nazivi)
		}
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func TestBrojKantonaSamoKanton(t *testing.T) {
	b := ucitaj(t)
	// "k10", "k 10", "kan 10", "kanton 10" daju isto: kanton pa njegove opštine.
	nazivi := func(r []*baza.Unos) string {
		var s []string
		for _, u := range r {
			s = append(s, u.Naziv)
		}
		return strings.Join(s, ", ")
	}
	for _, grupa := range [][]string{
		{"k10", "k 10", "kan 10", "kanton 10", "Kanton 10"},
		{"k9", "k 9", "kant 9", "kanton 9", "kanton09"},
		{"k1", "k 1", "kan 1", "kanton 1"},
	} {
		prvi := b.Trazi(grupa[0])
		for _, upit := range grupa[1:] {
			if got := nazivi(b.Trazi(upit)); got != nazivi(prvi) {
				t.Errorf("%q daje %q, a %q daje %q", upit, got, grupa[0], nazivi(prvi))
			}
		}
		if len(prvi) < 2 || prvi[0].Vrsta != baza.UnosKanton {
			t.Fatalf("%s: očekivan kanton pa opštine, dobijeno %q", grupa[0], nazivi(prvi))
		}
		for _, u := range prvi[1:] {
			if u.Vrsta != baza.UnosOpstinaFBiH {
				t.Errorf("%s: neočekivan unos %s", grupa[0], u.Naziv)
			}
		}
	}
	// Kanton Sarajevo: 9 opština + Grad Sarajevo; "k1" ne smije povući i Kanton 10.
	if r := b.Trazi("kanton 9"); len(r) != 11 {
		t.Fatalf("kanton 9: očekivano 11 unosa (kanton + 10), dobijeno %d: %s", len(r), nazivi(r))
	}
	for _, u := range b.Trazi("k1") {
		if u.Naziv == "Kanton 10 / Hercegbosanski" || u.Naziv == "Livno" {
			t.Fatalf("k1 ne smije prikazati %s", u.Naziv)
		}
	}
	// Sam broj: prvo opštine sa tom šifrom, pa kanton i sve njegove opštine
	// (kraj liste je identičan pretrazi "k1"/"kanton 1").
	for upit, k := range map[string]string{"1": "k1", "9": "k9", "10": "k10", "01": "k1"} {
		r, kant := b.Trazi(upit), b.Trazi(k)
		if len(r) <= len(kant) || r[0].Vrsta == baza.UnosKanton {
			t.Fatalf("%s: očekivane opštine sa šifrom na vrhu, pa kanton; dobijeno %s", upit, nazivi(r))
		}
		if got, want := nazivi(r[len(r)-len(kant):]), nazivi(kant); got != want {
			t.Errorf("%s: kraj liste %q, očekivano %q", upit, got, want)
		}
	}
	// Tri cifre su samo šifra opštine.
	for _, u := range b.Trazi("010") {
		if u.Vrsta == baza.UnosKanton {
			t.Fatalf("010 ne smije prikazati kanton")
		}
	}
}

func TestNemaRezultata(t *testing.T) {
	b := ucitaj(t)
	if r := b.Trazi("xyzxyz"); len(r) != 0 {
		t.Fatalf("očekivano 0 rezultata, dobijeno %d (%s)", len(r), r[0].Naziv)
	}
}

func TestPrikazOpstineFBiH(t *testing.T) {
	b := ucitaj(t)
	p := b.Prikazi(prvi(t, b, "tuzla"))
	if len(p.Kartice) != 3 {
		t.Fatalf("Tuzla: očekivane 3 kartice, dobijeno %d", len(p.Kartice))
	}
	ocekivano := []struct{ racun, vrsta string }{
		{"132-100-0256000-080", "723123"}, // kanton
		{"102-050-0000106-698", "723117"}, // Federacija
		{"132-100-0185060-197", "723133"}, // opština
	}
	for i, o := range ocekivano {
		k := p.Kartice[i]
		if k.Polja[0].Vrijednost != o.racun || k.Polja[1].Vrijednost != o.vrsta || k.Polja[2].Vrijednost != "01094" {
			t.Errorf("kartica %d (%s): %s / %s / %s", i, k.Naslov, k.Polja[0].Vrijednost, k.Polja[1].Vrijednost, k.Polja[2].Vrijednost)
		}
		if k.Polja[0].Kopija != baza.Cifre(o.racun) {
			t.Errorf("kopija računa: %s", k.Polja[0].Kopija)
		}
		if k.Polja[3].Kopija != "0000000" {
			t.Errorf("budžetska: %s", k.Polja[3].Kopija)
		}
	}
}

func TestPrikazOstalih(t *testing.T) {
	b := ucitaj(t)
	for _, u := range b.Unosi() {
		p := b.Prikazi(u)
		if p.Naslov == "" {
			t.Errorf("%s: prazan naslov", u.Naziv)
		}
	}
	rs := b.Prikazi(prvi(t, b, "banja luka"))
	if len(rs.Kartice) != 2 || rs.Kartice[0].Polja[2].Vrijednost != "00002" || len(rs.Kartice[0].Ostali) != 7 {
		t.Fatalf("Banja Luka: neočekivan prikaz %+v", rs.Kartice)
	}
	bd := b.Prikazi(prvi(t, b, "brcko"))
	// Brčko prema uputstvu uz prekršajni nalog Policije BD (04.12.2026.)
	bk := bd.Kartice[0]
	if bk.Polja[0].Vrijednost != "132-020-20304803-87" || bk.Polja[0].Kopija != "1320202030480387" ||
		bk.Polja[1].Vrijednost != "723119" || bk.Polja[2].Vrijednost != "02099" || bk.Polja[2].Opis != "" ||
		bk.Polja[3].Vrijednost != "1301001" || bk.Polja[3].Kopija != "1301001" {
		t.Fatalf("Brčko: neočekivan prikaz %+v", bk)
	}
	gs := b.Prikazi(prvi(t, b, "grad sarajevo"))
	if len(gs.Kartice) != 1 || gs.Kartice[0].Polja[2].Kopija != "" {
		t.Fatalf("Grad Sarajevo: neočekivan prikaz %+v", gs.Kartice)
	}
	if len(gs.Tabele) != 1 || len(gs.Tabele[0].Redovi) != 4 {
		t.Fatalf("Grad Sarajevo: očekivana tabela sa 4 opštine, dobijeno %+v", gs.Tabele)
	}
	is := b.Prikazi(prvi(t, b, "istocno sarajevo"))
	if len(is.Kartice) != 2 || is.Kartice[0].Polja[2].Kopija != "" || is.Kartice[1].Polja[2].Kopija != "" {
		t.Fatalf("Istočno Sarajevo: šifra opštine se ne smije nuditi za kopiranje: %+v", is.Kartice)
	}
	if len(is.Tabele) != 1 || len(is.Tabele[0].Redovi) != 6 || is.Tabele[0].Redovi[1][1].Tekst != "00088" {
		t.Fatalf("Istočno Sarajevo: očekivana tabela sa 6 opština (Istočno Novo Sarajevo 00088), dobijeno %+v", is.Tabele)
	}
	// Opštine grada se nalaze i pretragom po nazivu grada.
	nadjeno := false
	for _, u := range b.Trazi("istocno sarajevo") {
		if u.Naziv == "Pale" {
			nadjeno = true
		}
	}
	if !nadjeno {
		t.Fatal("pretraga 'istocno sarajevo' treba da prikaže i Pale")
	}
}

func TestPodaciSuLF(t *testing.T) {
	// .gitattributes mora čuvati baza.json bajt-po-bajt (potpis je nad bajtovima).
	g, err := os.ReadFile("../.gitattributes")
	if err != nil {
		t.Skip("nema .gitattributes")
	}
	if !strings.Contains(string(g), "podaci/baza.json") {
		t.Fatal(".gitattributes mora označiti podaci/baza.json kao binarni/-text")
	}
}
