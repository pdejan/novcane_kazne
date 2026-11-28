package baza

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"strings"
)

// JavniKljuc je javni RSA ključ (SubjectPublicKeyInfo, DER, base64) kojim se
// provjerava potpis baze. Par ključeva se pravi alatom: go run ./alati/potpis kljuc
// Ako se ključ zamijeni, svi stari potpisi prestaju važiti i baza se mora
// ponovo potpisati novim privatnim ključem.
const JavniKljuc = "MIIBojANBgkqhkiG9w0BAQEFAAOCAY8AMIIBigKCAYEAqJ/hB61Pz4XHWDX85guvJXVZzPrLBZJM0li3Y9lkLGwsrq+dcbMeIzQYyDp+zdn2wYJNpwVFdZOQKKH40SMFpKMoZ8JW5tDlTHCW1B949vrDlBgSgncaS/wT7mpIjeGHV9u9JWwp2arVgb1haq/PNaA7v6h3vhmME98CBPt0MZbK59QMlus/fcRjKPsnQpxNLOLEVh90ewcO8LG6ZtC1gpfYtfhf7QslnD/whYShU8SSJAFgFcCc8XlJBTzzpNRgjZ9gStCXnkQ9awZpymaqGBPMK/TPHInKozGmTxMb/HjNx5PKRv58fwYOgyM/p0hgE6243sG2KwcNejYOhXldoXs89HdvHIIh2OUNgOKn1tSc4JICu37HzUq++W5JfzYNCcyO8Z+P4enZlAibcsyVHt1IU3Z7+I1DRIhNVGjM78N2P/VfLcDl8y6eXN/KHqJv8EEAbAKf/ljggf/nZXJ6V6PMpr5be7REDVxGgV7fBSw8AeftnOt+8mD93whoYskjAgMBAAE="

// ErrPotpis znači da potpis ne odgovara sadržaju baze.
var ErrPotpis = errors.New("potpis baze nije ispravan")

// ProvjeriPotpis provjerava RSA PKCS#1 v1.5 / SHA-256 potpis (base64) nad
// tačnim bajtovima JSON fajla.
func ProvjeriPotpis(sadrzaj []byte, potpisBase64 string) error {
	return provjeriPotpisKljucem(sadrzaj, potpisBase64, JavniKljuc)
}

// UcitajPotpisanuKljucem je kao UcitajPotpisana, ali sa zadatim javnim
// ključem (za testove i alate).
func UcitajPotpisanuKljucem(sadrzaj []byte, potpis, kljucBase64 string) (*Baza, error) {
	if err := provjeriPotpisKljucem(sadrzaj, potpis, kljucBase64); err != nil {
		return nil, err
	}
	return Ucitaj(sadrzaj)
}

func provjeriPotpisKljucem(sadrzaj []byte, potpisBase64, kljucBase64 string) error {
	kljucDER, err := base64.StdEncoding.DecodeString(kljucBase64)
	if err != nil {
		return err
	}
	pub, err := x509.ParsePKIXPublicKey(kljucDER)
	if err != nil {
		return err
	}
	rsaKljuc, ok := pub.(*rsa.PublicKey)
	if !ok {
		return errors.New("javni ključ nije RSA")
	}
	potpis, err := base64.StdEncoding.DecodeString(ocistiBase64(potpisBase64))
	if err != nil {
		return ErrPotpis
	}
	h := sha256.Sum256(sadrzaj)
	if rsa.VerifyPKCS1v15(rsaKljuc, crypto.SHA256, h[:], potpis) != nil {
		return ErrPotpis
	}
	return nil
}

// ocistiBase64 uklanja razmake i prelome redova (npr. CRLF koji git na
// Windowsu može dodati u .sig fajl).
func ocistiBase64(s string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\t', '\r', '\n':
			return -1
		}
		return r
	}, s)
}
