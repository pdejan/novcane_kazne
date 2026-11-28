package azuriranje

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"testing"
	"time"

	"github.com/pdejan/novcane_kazne/baza"
	"github.com/pdejan/novcane_kazne/podaci"
)

type testKljuc struct {
	k   *rsa.PrivateKey
	pub string
}

func noviKljuc(t *testing.T) testKljuc {
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, _ := x509.MarshalPKIXPublicKey(&k.PublicKey)
	return testKljuc{k, base64.StdEncoding.EncodeToString(der)}
}

func (tk testKljuc) potpisi(b []byte) string {
	h := sha256.Sum256(b)
	s, _ := rsa.SignPKCS1v15(rand.Reader, tk.k, crypto.SHA256, h[:])
	return base64.StdEncoding.EncodeToString(s)
}

func (tk testKljuc) provjera() Provjera {
	return func(s []byte, p string) (*baza.Baza, error) { return baza.UcitajPotpisanuKljucem(s, p, tk.pub) }
}

var reVerzija = regexp.MustCompile(`"verzija": *\d+,`)

func bazaVerzije(v string) []byte {
	return reVerzija.ReplaceAll(podaci.BazaJSON, []byte(`"verzija": `+v+`,`))
}

func server(t *testing.T, sadrzaj []byte, potpis string) *httptest.Server {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/baza.json":
			w.Write(sadrzaj)
		case "/baza.json.sig":
			w.Write([]byte(potpis))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(s.Close)
	return s
}

func izvor(s *httptest.Server, p Provjera) Izvor {
	return Izvor{URLBaze: s.URL + "/baza.json", URLPotpisa: s.URL + "/baza.json.sig", Provjera: p,
		Proxy: func(*http.Request) (*url.URL, error) { return nil, nil }, Timeout: 5 * time.Second}
}

func TestNovijaBazaSePrihvata(t *testing.T) {
	tk := noviKljuc(t)
	b := bazaVerzije("7")
	s := server(t, b, tk.potpisi(b))
	r, err := izvor(s, tk.provjera()).Provjeri(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Nova || r.Baza.Verzija != 7 {
		t.Fatalf("očekivana nova verzija 7, dobijeno %+v", r.Baza.Verzija)
	}
}

func TestIstaIliStarijaNijeNova(t *testing.T) {
	tk := noviKljuc(t)
	b := bazaVerzije("3")
	s := server(t, b, tk.potpisi(b))
	r, err := izvor(s, tk.provjera()).Provjeri(context.Background(), 3)
	if err != nil || r.Nova {
		t.Fatalf("ista verzija ne smije biti nova (err=%v)", err)
	}
	r, err = izvor(s, tk.provjera()).Provjeri(context.Background(), 5)
	if err != nil || r.Nova {
		t.Fatalf("starija verzija ne smije biti nova (err=%v)", err)
	}
}

func TestPogresanPotpisSeOdbija(t *testing.T) {
	tk, drugi := noviKljuc(t), noviKljuc(t)
	b := bazaVerzije("9")
	s := server(t, b, drugi.potpisi(b))
	if _, err := izvor(s, tk.provjera()).Provjeri(context.Background(), 1); err == nil {
		t.Fatal("baza potpisana tuđim ključem je prihvaćena")
	}
	izmijenjena := append([]byte{}, b...)
	izmijenjena[len(izmijenjena)-3] = ' '
	s2 := server(t, izmijenjena, tk.potpisi(b))
	if _, err := izvor(s2, tk.provjera()).Provjeri(context.Background(), 1); err == nil {
		t.Fatal("izmijenjena baza je prihvaćena")
	}
}

func TestHTTPGreska(t *testing.T) {
	tk := noviKljuc(t)
	s := server(t, nil, "")
	iz := izvor(s, tk.provjera())
	iz.URLPotpisa = s.URL + "/nema"
	if _, err := iz.Provjeri(context.Background(), 1); err == nil {
		t.Fatal("očekivana greška za 404")
	}
}

func TestSkladiste(t *testing.T) {
	tk := noviKljuc(t)
	sk := Skladiste{Folder: t.TempDir() + "/pod/folder"}
	if _, err := sk.UcitajBazu(tk.provjera()); err == nil {
		t.Fatal("prazno skladište ne smije vratiti bazu")
	}
	b := bazaVerzije("4")
	if err := sk.SacuvajBazu(b, tk.potpisi(b)); err != nil {
		t.Fatal(err)
	}
	ucitana, err := sk.UcitajBazu(tk.provjera())
	if err != nil || ucitana.Verzija != 4 {
		t.Fatalf("učitavanje: %v", err)
	}
	// Ključ aplikacije (pravi) ne prihvata bazu potpisanu test ključem.
	if _, err := sk.UcitajBazu(baza.UcitajPotpisanu); err == nil {
		t.Fatal("baza potpisana drugim ključem prihvaćena iz keša")
	}

	st := sk.UcitajStanje()
	sada := time.Date(2026, 11, 28, 9, 0, 0, 0, time.Local)
	if !st.TrebaProvjera(sada) {
		t.Fatal("bez stanja treba provjera")
	}
	st.PosljednjaProvjera = "2026-11-28"
	st.Prozor = &Prozor{X: 1, Y: 2, Sirina: 1000, Visina: 700}
	if err := sk.SacuvajStanje(st); err != nil {
		t.Fatal(err)
	}
	st2 := sk.UcitajStanje()
	if st2.TrebaProvjera(sada) || st2.Prozor == nil || st2.Prozor.Sirina != 1000 {
		t.Fatalf("stanje nije sačuvano: %+v", st2)
	}
	if !st2.TrebaProvjera(sada.Add(24 * time.Hour)) {
		t.Fatal("sutradan treba nova provjera")
	}
}

func TestNajnovija(t *testing.T) {
	a := &baza.Baza{Verzija: 2}
	b := &baza.Baza{Verzija: 3}
	if Najnovija(a, b) != b || Najnovija(b, a) != b || Najnovija(nil, a) != a || Najnovija(a, nil) != a {
		t.Fatal("Najnovija")
	}
}
