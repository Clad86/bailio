package gestion

import (
	"errors"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// La TVA ne touche que les baux commerciaux : un loyer d'habitation en est exonéré (CGI, article 261 D).
// Loyers et charges se saisissent hors taxes, la TVA s'ajoute à ce que le locataire doit.

var numeroTVA = regexp.MustCompile(`^FR[0-9A-Z]{2}[0-9]{9}$`)

// TauxDe : le taux d'une ligne pour un mois, 0 si elle ne porte pas la TVA.
func (d *Donnees) TauxDe(l *Ligne, mois string) int64 {
	var t int64
	if l.Bail != BailCommercial {
		return 0
	}
	for _, p := range d.TVA.Periodes {
		if p.Mois <= mois {
			t = p.Taux
		}
	}
	return t
}

// taxe : la TVA sur une somme hors taxes, arrondie au centime le plus proche.
func taxe(ht, taux int64) int64 {
	if ht < 0 {
		return -taxe(-ht, taux)
	}
	return (ht*taux + 5000) / 10000
}

// part : la TVA comprise dans une somme reçue, à proportion de celle du mois entier.
func part(somme, tva, du int64) int64 {
	if du == 0 {
		return 0
	}
	return (2*somme*tva + du) / (2 * du)
}

// Du : ce que le locataire doit pour un mois, et la TVA qui y est comprise. Une quittance faite fige les deux.
func (d *Donnees) Du(l *Ligne, mois string) (du, tva int64) {
	if q := d.QuittanceDe(l.ID, mois); q != nil {
		return q.Montant, q.TVA
	}
	ht := l.LoyerDe(mois).Total()
	tva = taxe(ht, d.TauxDe(l, mois))
	return ht + tva, tva
}

// tropRecu refuse un réglage qui rendrait le dû plus petit que ce qui est déjà reçu.
func (d *Donnees) tropRecu(l *Ligne) error {
	for _, p := range d.Paiements {
		if p.Ligne != l.ID || d.QuittanceDe(l.ID, p.Mois) != nil {
			continue
		}
		if r, t := d.RecuDe(l.ID, p.Mois), first(d.Du(l, p.Mois)); r > t {
			return refus("%s : %s a déjà reçu %s, plus que ce qui serait dû. Corriger d'abord ce paiement.", l.Locataire, NomMois(p.Mois), Euros(r))
		}
	}
	return nil
}

func first(a, _ int64) int64 { return a }

// RegleTVA pose un taux à partir d'un mois, avec le numéro de TVA de la SCI.
func (d *Donnees) RegleTVA(numero string, x TauxTVA) error {
	numero = strings.ToUpper(strings.Join(strings.Fields(numero), ""))
	switch {
	case x.Taux < 0 || x.Taux > 3000:
		return errors.New("Le taux de TVA doit être compris entre 0 et 30 %.")
	case !moisValide(x.Mois):
		return errors.New("Le mois choisi n'est pas valable.")
	case x.Taux > 0 && !numeroTVA.MatchString(numero):
		return errors.New("Le numéro de TVA manque ou n'est pas complet. Exemple : FR 40 900 000 000.")
	}
	n := slices.DeleteFunc(slices.Clone(d.TVA.Periodes), func(y TauxTVA) bool { return y.Mois == x.Mois })
	n = append(n, x)
	sort.Slice(n, func(i, j int) bool { return n[i].Mois < n[j].Mois })
	if numero != "" {
		d.TVA.Numero = numero
	}
	return d.poseTVA(n)
}

// RetireTVA enlève un changement de taux. Les documents déjà faits ne bougent pas.
func (d *Donnees) RetireTVA(mois string) error {
	n := slices.DeleteFunc(slices.Clone(d.TVA.Periodes), func(y TauxTVA) bool { return y.Mois == mois })
	if len(n) == len(d.TVA.Periodes) {
		return errors.New("Ce taux n'existe plus.")
	}
	return d.poseTVA(n)
}

func (d *Donnees) poseTVA(n []TauxTVA) error {
	avant := d.TVA.Periodes
	d.TVA.Periodes = n
	for i := range d.Lignes {
		if err := d.tropRecu(&d.Lignes[i]); err != nil {
			d.TVA.Periodes = avant
			return err
		}
	}
	d.Version = Version
	return nil
}

// pourTVA : « TVA 20 % ».
func pourTVA(taux int64) string { return "TVA " + pourcent(taux) }
