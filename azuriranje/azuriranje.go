// Package azuriranje preuzima potpisanu bazu sa GitHuba i čuva je lokalno.
//
// Bezbjednost ne zavisi od HTTPS-a nego od RSA potpisa: aplikacija prihvata
// samo bazu potpisanu privatnim ključem čiji je javni par ugrađen u .exe, i
// samo ako je verzija veća od one koju već ima (nema vraćanja na stariju).
package azuriranje

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/pdejan/novcane_kazne/baza"
)

// Podrazumijevane adrese baze (grana main repozitorija).
const (
	URLBaze    = "https://raw.githubusercontent.com/pdejan/novcane_kazne/main/podaci/baza.json"
	URLPotpisa = URLBaze + ".sig"
)

const maxVelicina = 4 << 20 // 4 MB – baza je ~30 KB, ovo je samo zaštita

// Provjera učitava bazu i provjerava potpis (u aplikaciji baza.UcitajPotpisanu).
type Provjera func(sadrzaj []byte, potpis string) (*baza.Baza, error)

// Izvor opisuje odakle se baza preuzima.
type Izvor struct {
	URLBaze    string
	URLPotpisa string
	Proxy      func(*http.Request) (*url.URL, error)
	Provjera   Provjera
	Timeout    time.Duration
	UserAgent  string
}

// Rezultat provjere ažuriranja.
type Rezultat struct {
	Nova    bool       // preuzeta baza je novija od trenutne
	Baza    *baza.Baza // preuzeta baza (i kad nije novija)
	Sadrzaj []byte
	Potpis  string
}

// Provjeri preuzima bazu i potpis i vraća rezultat. Greška znači da
// provjera nije uspjela (nema interneta, pogrešan potpis...).
func (iz Izvor) Provjeri(ctx context.Context, trenutnaVerzija int) (Rezultat, error) {
	potpis, err := iz.preuzmi(ctx, iz.URLPotpisa)
	if err != nil {
		return Rezultat{}, err
	}
	sadrzaj, err := iz.preuzmi(ctx, iz.URLBaze)
	if err != nil {
		return Rezultat{}, err
	}
	b, err := iz.Provjera(sadrzaj, string(potpis))
	if err != nil {
		return Rezultat{}, fmt.Errorf("preuzeta baza odbijena: %w", err)
	}
	return Rezultat{Nova: b.Verzija > trenutnaVerzija, Baza: b, Sadrzaj: sadrzaj, Potpis: string(potpis)}, nil
}

func (iz Izvor) preuzmi(ctx context.Context, adresa string) ([]byte, error) {
	podaci, err := iz.preuzmiKlijentom(ctx, adresa, false)
	var certErr *tls.CertificateVerificationError
	var unknown x509.UnknownAuthorityError
	if err != nil && (errors.As(err, &certErr) || errors.As(err, &unknown)) {
		// Stari Windows 7 često nema ažurne korijenske certifikate. Pošto je
		// sadržaj ionako potpisan (i provjerava se potpis + verzija), tada se
		// pokušava ponovo bez provjere certifikata umjesto da ažuriranje
		// nikad ne radi. Napadač na mreži može najviše spriječiti ažuriranje.
		podaci, err = iz.preuzmiKlijentom(ctx, adresa, true)
	}
	return podaci, err
}

func (iz Izvor) preuzmiKlijentom(ctx context.Context, adresa string, bezProvjereCertifikata bool) ([]byte, error) {
	timeout := iz.Timeout
	if timeout == 0 {
		timeout = 20 * time.Second
	}
	proxy := iz.Proxy
	if proxy == nil {
		proxy = http.ProxyFromEnvironment
	}
	tr := &http.Transport{
		Proxy:               proxy,
		TLSHandshakeTimeout: 15 * time.Second,
		TLSClientConfig:     &tls.Config{MinVersion: tls.VersionTLS12, InsecureSkipVerify: bezProvjereCertifikata}, //nolint:gosec // vidi preuzmi()
	}
	defer tr.CloseIdleConnections()
	klijent := &http.Client{Transport: tr, Timeout: timeout}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, adresa, nil)
	if err != nil {
		return nil, err
	}
	if iz.UserAgent != "" {
		req.Header.Set("User-Agent", iz.UserAgent)
	}
	req.Header.Set("Cache-Control", "no-cache")
	resp, err := klijent.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", adresa, resp.StatusCode)
	}
	podaci, err := io.ReadAll(io.LimitReader(resp.Body, maxVelicina+1))
	if err != nil {
		return nil, err
	}
	if len(podaci) > maxVelicina {
		return nil, errors.New("preuzeti fajl je prevelik")
	}
	return podaci, nil
}

// Skladiste čuva preuzetu bazu i stanje aplikacije u lokalnom folderu.
type Skladiste struct{ Folder string }

func (s Skladiste) putBaze() string    { return filepath.Join(s.Folder, "baza.json") }
func (s Skladiste) putPotpisa() string { return filepath.Join(s.Folder, "baza.json.sig") }
func (s Skladiste) putStanja() string  { return filepath.Join(s.Folder, "stanje.json") }

// UcitajBazu vraća lokalno sačuvanu bazu (ako postoji i potpis je ispravan).
func (s Skladiste) UcitajBazu(provjera Provjera) (*baza.Baza, error) {
	sadrzaj, err := os.ReadFile(s.putBaze())
	if err != nil {
		return nil, err
	}
	potpis, err := os.ReadFile(s.putPotpisa())
	if err != nil {
		return nil, err
	}
	return provjera(sadrzaj, string(potpis))
}

// SacuvajBazu upisuje bazu i potpis (preko privremenih fajlova, da prekid
// usred upisa ne ostavi polovičan fajl; neusklađen par ionako ne prolazi
// provjeru potpisa pa se tada koristi ugrađena baza).
func (s Skladiste) SacuvajBazu(sadrzaj []byte, potpis string) error {
	if err := os.MkdirAll(s.Folder, 0o755); err != nil {
		return err
	}
	if err := upisi(s.putBaze(), sadrzaj); err != nil {
		return err
	}
	return upisi(s.putPotpisa(), []byte(potpis))
}

func upisi(put string, sadrzaj []byte) error {
	tmp := put + ".tmp"
	if err := os.WriteFile(tmp, sadrzaj, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, put)
}

// Stanje se pamti između pokretanja.
type Stanje struct {
	PosljednjaProvjera string  `json:"posljednja_provjera"` // GGGG-MM-DD uspješne provjere
	Prozor             *Prozor `json:"prozor,omitempty"`
}

// Prozor je posljednja pozicija i veličina glavnog prozora.
type Prozor struct {
	X, Y, Sirina, Visina int
	Maksimizovan         bool
}

// UcitajStanje vraća sačuvano stanje (prazno ako ga nema).
func (s Skladiste) UcitajStanje() Stanje {
	var st Stanje
	if b, err := os.ReadFile(s.putStanja()); err == nil {
		_ = json.Unmarshal(b, &st)
	}
	return st
}

// SacuvajStanje upisuje stanje.
func (s Skladiste) SacuvajStanje(st Stanje) error {
	if err := os.MkdirAll(s.Folder, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return upisi(s.putStanja(), b)
}

// TrebaProvjera kaže da li je danas već bila uspješna provjera.
func (st Stanje) TrebaProvjera(sada time.Time) bool {
	return st.PosljednjaProvjera != sada.Format("2006-01-02")
}

// Najnovija vraća noviju od dvije baze (nil se preskače).
func Najnovija(a, b *baza.Baza) *baza.Baza {
	if a == nil {
		return b
	}
	if b != nil && b.Verzija > a.Verzija {
		return b
	}
	return a
}
