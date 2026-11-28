// Package podaci sadrži bazu koja je ugrađena u .exe (koristi se kad nema
// novije preuzete verzije). Isti fajlovi se objavljuju na GitHubu i
// aplikacija ih jednom dnevno provjerava.
package podaci

import _ "embed"

//go:embed baza.json
var BazaJSON []byte

//go:embed baza.json.sig
var BazaPotpis string
