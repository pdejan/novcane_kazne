package baza

import "strings"

// Cifre vraća samo cifre iz teksta (npr. "338-000-2210005-877" → "3380002210005877").
func Cifre(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ValidanRacun provjerava da li je transakcijski račun u BiH ispravan:
// 16 cifara, a posljednje dvije su kontrolni broj po ISO 7064 (MOD 97-10),
// tj. cijeli broj daje ostatak 1 pri dijeljenju sa 97.
func ValidanRacun(racun string) bool {
	c := Cifre(racun)
	if len(c) != 16 {
		return false
	}
	ostatak := 0
	for _, r := range c {
		ostatak = (ostatak*10 + int(r-'0')) % 97
	}
	return ostatak == 1
}
