package baza

import (
	"strings"
	"unicode"
)

// cirilica preslikava ćirilična slova u latinicu (srpski/bosanski azbuka),
// da bi pretraga radila bez obzira na pismo kojim službenik kuca.
var cirilica = map[rune]string{
	'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'ђ': "đ", 'е': "e", 'ж': "ž",
	'з': "z", 'и': "i", 'ј': "j", 'к': "k", 'л': "l", 'љ': "lj", 'м': "m", 'н': "n",
	'њ': "nj", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t", 'ћ': "ć", 'у': "u",
	'ф': "f", 'х': "h", 'ц': "c", 'ч': "č", 'џ': "dž", 'ш': "š",
}

var dijakritici = map[rune]string{
	'č': "c", 'ć': "c", 'š': "s", 'ž': "z", 'đ': "d",
	'á': "a", 'à': "a", 'ä': "a", 'é': "e", 'è': "e", 'ë': "e", 'í': "i", 'ó': "o",
	'ö': "o", 'ú': "u", 'ü': "u",
}

// Normalizuj pretvara tekst u oblik za poređenje: mala slova, latinica, bez
// dijakritika ("đ" i "dj" → "d"), sve što nije slovo ili cifra postaje razmak.
// Tako "Бања Лука", "banja luka" i "BANJA-LUKA" daju isto.
func Normalizuj(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	razmak := true
	pisi := func(t string) {
		b.WriteString(t)
		razmak = false
	}
	for _, r := range strings.ToLower(s) {
		if lat, ok := cirilica[r]; ok {
			for _, lr := range lat {
				if z, ok := dijakritici[lr]; ok {
					pisi(z)
				} else {
					pisi(string(lr))
				}
			}
			continue
		}
		if z, ok := dijakritici[r]; ok {
			pisi(z)
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			pisi(string(r))
			continue
		}
		if !razmak {
			b.WriteByte(' ')
			razmak = true
		}
	}
	out := strings.TrimSpace(b.String())
	return strings.ReplaceAll(out, "dj", "d")
}

// levenshtein računa udaljenost između a i b (umetanje, brisanje, zamjena i
// zamjena mjesta dva susjedna slova – "Tulza" je 1 od "Tuzla"). Vraća max+1
// čim je jasno da je razlika veća od max.
func levenshtein(a, b string, max int) int {
	ra, rb := []rune(a), []rune(b)
	if d := len(ra) - len(rb); d > max || -d > max {
		return max + 1
	}
	m := make([][]int, len(ra)+1)
	for i := range m {
		m[i] = make([]int, len(rb)+1)
		m[i][0] = i
	}
	for j := 0; j <= len(rb); j++ {
		m[0][j] = j
	}
	for i := 1; i <= len(ra); i++ {
		najmanji := m[i][0]
		for j := 1; j <= len(rb); j++ {
			cijena := 1
			if ra[i-1] == rb[j-1] {
				cijena = 0
			}
			v := m[i-1][j] + 1
			if m[i][j-1]+1 < v {
				v = m[i][j-1] + 1
			}
			if m[i-1][j-1]+cijena < v {
				v = m[i-1][j-1] + cijena
			}
			if i > 1 && j > 1 && ra[i-1] == rb[j-2] && ra[i-2] == rb[j-1] && m[i-2][j-2]+1 < v {
				v = m[i-2][j-2] + 1
			}
			m[i][j] = v
			if v < najmanji {
				najmanji = v
			}
		}
		if najmanji > max {
			return max + 1
		}
	}
	return m[len(ra)][len(rb)]
}
