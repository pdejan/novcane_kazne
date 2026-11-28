package baza

import "time"

// Formati datuma koje baza prihvata: DD-MM-GGGG (preporučeno) i GGGG-MM-DD.
var formatiDatuma = []string{"02-01-2006", "2006-01-02", "02.01.2006"}

// ParsirajDatum čita datum iz baze u bilo kojem od podržanih formata.
func ParsirajDatum(s string) (time.Time, bool) {
	for _, f := range formatiDatuma {
		if t, err := time.Parse(f, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// FormatDatuma pretvara datum iz baze u "27.11.2026.".
func FormatDatuma(s string) string {
	t, ok := ParsirajDatum(s)
	if !ok {
		return s
	}
	return t.Format("02.01.2006.")
}
