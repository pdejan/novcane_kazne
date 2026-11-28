// Alat za održavanje baze: pravljenje ključeva, provjera i potpisivanje
// podaci/baza.json.
//
//	go run ./alati/potpis kljuc                  – novi par ključeva (jednom)
//	go run ./alati/potpis potpisi                – provjeri bazu i napravi baza.json.sig
//	go run ./alati/potpis provjeri [-prethodna f] – provjeri potpis i sadržaj (CI)
//
// Privatni ključ se po defaultu čita iz
// %USERPROFILE%\.novcane-kazne-signing\baza_private_key.pem (ili
// ~/.novcane-kazne-signing/… na Linuxu/macOS-u), ili iz varijable
// okruženja BAZA_PRIVATNI_KLJUC (sadržaj PEM-a, npr. iz GitHub secreta).
package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/pdejan/novcane_kazne/baza"
)

const (
	defaultBaza = "podaci/baza.json"
	nazivKljuca = "baza_private_key.pem"
)

func main() {
	if len(os.Args) < 2 {
		uputstvo()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "kljuc":
		err = kljuc(os.Args[2:])
	case "potpisi":
		err = potpisi(os.Args[2:])
	case "provjeri":
		err = provjeri(os.Args[2:])
	default:
		uputstvo()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "GREŠKA:", err)
		os.Exit(1)
	}
}

func uputstvo() {
	fmt.Fprint(os.Stderr, `Upotreba:
  potpis kljuc    [-izlaz folder]                    napravi novi par RSA ključeva
  potpis potpisi  [-kljuc fajl] [baza.json]          provjeri i potpiši bazu
  potpis provjeri [-prethodna stara.json] [baza.json] provjeri potpis i sadržaj
`)
}

func folderKljuca() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "."
	}
	return filepath.Join(home, ".novcane-kazne-signing")
}

func kljuc(args []string) error {
	fs := flag.NewFlagSet("kljuc", flag.ExitOnError)
	izlaz := fs.String("izlaz", folderKljuca(), "folder za privatni ključ")
	fs.Parse(args)

	put := filepath.Join(*izlaz, nazivKljuca)
	if _, err := os.Stat(put); err == nil {
		return fmt.Errorf("ključ već postoji: %s (obrišite ga ručno ako zaista želite novi)", put)
	}
	k, err := rsa.GenerateKey(rand.Reader, 3072)
	if err != nil {
		return err
	}
	der, err := x509.MarshalPKCS8PrivateKey(k)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*izlaz, 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(put, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), 0o600); err != nil {
		return err
	}
	pub, err := x509.MarshalPKIXPublicKey(&k.PublicKey)
	if err != nil {
		return err
	}
	fmt.Println("Privatni ključ:", put)
	fmt.Println("ČUVAJTE GA i nikad ga ne stavljajte u repozitorij.")
	fmt.Println()
	fmt.Println("Javni ključ – zamijenite konstantu JavniKljuc u baza/potpis.go, pa ponovo potpišite bazu:")
	fmt.Println(base64.StdEncoding.EncodeToString(pub))
	return nil
}

func ucitajPrivatni(put string) (*rsa.PrivateKey, error) {
	var sadrzaj []byte
	if env := os.Getenv("BAZA_PRIVATNI_KLJUC"); env != "" && put == "" {
		sadrzaj = []byte(env)
	} else {
		if put == "" {
			put = filepath.Join(folderKljuca(), nazivKljuca)
		}
		var err error
		if sadrzaj, err = os.ReadFile(put); err != nil {
			return nil, fmt.Errorf("privatni ključ nije pronađen (%w)", err)
		}
	}
	blok, _ := pem.Decode(sadrzaj)
	if blok == nil {
		return nil, errors.New("privatni ključ nije u PEM formatu")
	}
	if k, err := x509.ParsePKCS8PrivateKey(blok.Bytes); err == nil {
		if rk, ok := k.(*rsa.PrivateKey); ok {
			return rk, nil
		}
		return nil, errors.New("ključ nije RSA")
	}
	return x509.ParsePKCS1PrivateKey(blok.Bytes)
}

func putBaze(fs *flag.FlagSet) string {
	if fs.NArg() > 0 {
		return fs.Arg(0)
	}
	return defaultBaza
}

func potpisi(args []string) error {
	fs := flag.NewFlagSet("potpisi", flag.ExitOnError)
	kljucPut := fs.String("kljuc", "", "putanja do privatnog ključa (PEM)")
	fs.Parse(args)
	put := putBaze(fs)

	sadrzaj, err := os.ReadFile(put)
	if err != nil {
		return err
	}
	b, err := baza.Ucitaj(sadrzaj)
	if err != nil {
		return err
	}
	k, err := ucitajPrivatni(*kljucPut)
	if err != nil {
		return err
	}
	h := sha256.Sum256(sadrzaj)
	s, err := rsa.SignPKCS1v15(rand.Reader, k, crypto.SHA256, h[:])
	if err != nil {
		return err
	}
	potpis := base64.StdEncoding.EncodeToString(s)
	if err := baza.ProvjeriPotpis(sadrzaj, potpis); err != nil {
		return fmt.Errorf("potpis ne odgovara javnom ključu u aplikaciji (baza/potpis.go) – pogrešan privatni ključ?")
	}
	if err := os.WriteFile(put+".sig", []byte(potpis+"\n"), 0o644); err != nil {
		return err
	}
	fmt.Printf("Baza verzija %d (%s) je ispravna i potpisana → %s.sig\n", b.Verzija, b.Datum, put)
	fmt.Println("Ne mijenjajte baza.json nakon potpisivanja (ni razmak) – potpis će prestati važiti.")
	return nil
}

func provjeri(args []string) error {
	fs := flag.NewFlagSet("provjeri", flag.ExitOnError)
	prethodna := fs.String("prethodna", "", "prethodna verzija baze; nova mora imati veću 'verzija'")
	fs.Parse(args)
	put := putBaze(fs)

	sadrzaj, err := os.ReadFile(put)
	if err != nil {
		return err
	}
	potpis, err := os.ReadFile(put + ".sig")
	if err != nil {
		return fmt.Errorf("nema potpisa: %w", err)
	}
	b, err := baza.Ucitaj(sadrzaj)
	if err != nil {
		return err
	}
	if err := baza.ProvjeriPotpis(sadrzaj, string(potpis)); err != nil {
		return fmt.Errorf("%w – bazu treba ponovo potpisati: go run ./alati/potpis potpisi", err)
	}
	if *prethodna != "" {
		stara, err := os.ReadFile(*prethodna)
		if err != nil {
			return err
		}
		if string(stara) != string(sadrzaj) {
			var s struct {
				Verzija int `json:"verzija"`
			}
			if err := json.Unmarshal(stara, &s); err == nil && b.Verzija <= s.Verzija {
				return fmt.Errorf("baza je promijenjena, ali verzija (%d) nije veća od prethodne (%d) – aplikacije je neće preuzeti", b.Verzija, s.Verzija)
			}
		}
	}
	fmt.Printf("OK: baza verzija %d (%s), potpis ispravan, %d unosa za pretragu.\n", b.Verzija, b.Datum, len(b.Unosi()))
	return nil
}
