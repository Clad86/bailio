package gestion

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// insecable : une somme ne se coupe jamais en fin de ligne.
const insecable = "\u00a0"

var nomsMois = []string{"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"}

// Euros écrit des centimes à la française : « 1 025,00 € ».
func Euros(c int64) string {
	signe := ""
	if c < 0 {
		signe, c = "− ", -c
	}
	n := strconv.FormatInt(c/100, 10)
	for i := len(n) - 3; i > 0; i -= 3 {
		n = n[:i] + insecable + n[i:]
	}
	return fmt.Sprintf("%s%s,%02d%s€", signe, n, c%100, insecable)
}

var petits = strings.Fields("zéro un deux trois quatre cinq six sept huit neuf dix onze douze treize quatorze quinze seize")
var dizaines = []string{"", "", "vingt", "trente", "quarante", "cinquante", "soixante"}

func enLettres(n int64) string {
	switch {
	case n < 17:
		return petits[n]
	case n < 20:
		return "dix-" + petits[n-10]
	case n < 100:
		d, u := n/10, n%10
		switch {
		case d == 7 || d == 9:
			base, lien := "quatre-vingt", "-"
			if d == 7 {
				base = "soixante"
			}
			if n == 71 {
				lien = "-et-"
			}
			return base + lien + enLettres(u+10)
		case d == 8 && u == 0:
			return "quatre-vingts"
		case d == 8:
			return "quatre-vingt-" + petits[u]
		case u == 0:
			return dizaines[d]
		case u == 1:
			return dizaines[d] + "-et-un"
		}
		return dizaines[d] + "-" + petits[u]
	case n < 1000:
		c, r := n/100, n%100
		s := "cent"
		if c > 1 {
			s = petits[c] + "-cent"
		}
		if r > 0 {
			return s + "-" + enLettres(r)
		}
		if c > 1 {
			return s + "s"
		}
		return s
	}
	m, r := n/1000, n%1000
	s := "mille"
	if m > 1 {
		t := enLettres(m)
		// « quatre-vingt-mille », « deux-cent-mille » : pas de s devant mille
		if strings.HasSuffix(t, "cents") || strings.HasSuffix(t, "vingts") {
			t = strings.TrimSuffix(t, "s")
		}
		s = t + "-mille"
	}
	if r > 0 {
		s += "-" + enLettres(r)
	}
	return s
}

// Lettres écrit une somme en toutes lettres (moins d'un million d'euros).
func Lettres(c int64) string {
	e, r := c/100, c%100
	s := enLettres(e) + " euro"
	if e > 1 {
		s += "s"
	}
	if r > 0 {
		s += " et " + enLettres(r) + " centime"
		if r > 1 {
			s += "s"
		}
	}
	return s
}

// NomMois écrit « décembre 2026 » pour « 2026-12 ».
func NomMois(m string) string {
	n, err := strconv.Atoi(m[5:])
	if err != nil || n < 1 || n > 12 {
		return m
	}
	return nomsMois[n-1] + " " + m[:4]
}

// NomJour écrit « 28 décembre 2026 » pour « 2026-12-28 ».
func NomJour(d string) string {
	t, err := time.Parse("2006-01-02", d)
	if err != nil {
		return d
	}
	j := strconv.Itoa(t.Day())
	if j == "1" {
		j = "1er"
	}
	return fmt.Sprintf("%s %s %d", j, nomsMois[t.Month()-1], t.Year())
}

// JourCourt écrit « 28/12/2026 ».
func JourCourt(d string) string {
	if len(d) != 10 {
		return d
	}
	return d[8:] + "/" + d[5:7] + "/" + d[:4]
}

// Decale avance (ou recule) un mois.
func Decale(m string, n int) string {
	t, err := time.Parse("2006-01", m)
	if err != nil {
		return m
	}
	return t.AddDate(0, n, 0).Format("2006-01")
}

func dernierJour(m string) int {
	t, _ := time.Parse("2006-01", m)
	return t.AddDate(0, 1, -1).Day()
}

func moisValide(m string) bool {
	_, err := time.Parse("2006-01", m)
	return err == nil && m >= "2000-01" && m <= "2099-12"
}

func jourValide(d string) bool {
	_, err := time.Parse("2006-01-02", d)
	return err == nil && d >= "2000-01-01" && d <= "2099-12-31"
}

func majuscule(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	return strings.ToUpper(string(r[0])) + string(r[1:])
}
