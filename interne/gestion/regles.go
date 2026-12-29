package gestion

import (
	"errors"
	"fmt"
	"net/mail"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// montantMax : au-delà, c'est une faute de frappe.
const montantMax = 100_000_000 // un million d'euros, exclu

// Etat d'un mois de loyer.
type Etat string

const (
	Vide    Etat = "vide" // pas de locataire ce mois-là
	Paye    Etat = "paye"
	Partiel Etat = "partiel"
	Retard  Etat = "retard"
	Avenir  Etat = "avenir"
)

func refus(f string, a ...any) error { return fmt.Errorf(f, a...) }

// Trouve une ligne par son numéro.
func (d *Donnees) Trouve(id int) (*Ligne, error) {
	for i := range d.Lignes {
		if d.Lignes[i].ID == id {
			return &d.Lignes[i], nil
		}
	}
	return nil, errors.New("Cette ligne n'existe plus.")
}

func (d *Donnees) numero() int {
	d.Prochain++
	return d.Prochain
}

// LoyerDe : le loyer en vigueur ce mois-là.
func (l *Ligne) LoyerDe(mois string) Loyer {
	x := l.Loyers[0]
	for _, y := range l.Loyers {
		if y.Mois <= mois {
			x = y
		}
	}
	return x
}

// Occupe dit si le locataire est là ce mois-là.
func (l *Ligne) Occupe(mois string) bool {
	return mois >= l.Depuis && (l.Fin == "" || mois <= l.Fin)
}

// PaiementsDe : les paiements d'un mois, dans l'ordre de leur date.
func (d *Donnees) PaiementsDe(ligne int, mois string) []Paiement {
	r := []Paiement{}
	for _, p := range d.Paiements {
		if p.Ligne == ligne && p.Mois == mois {
			r = append(r, p)
		}
	}
	sort.SliceStable(r, func(i, j int) bool { return r[i].Date < r[j].Date })
	return r
}

// RecuDe : la somme reçue pour un mois.
func (d *Donnees) RecuDe(ligne int, mois string) int64 {
	var s int64
	for _, p := range d.PaiementsDe(ligne, mois) {
		s += p.Montant
	}
	return s
}

// EtatDe un mois de loyer, vu du jour donné. Un loyer n'est en retard qu'après son jour d'échéance.
func (d *Donnees) EtatDe(l *Ligne, mois, jour string) Etat {
	if !l.Occupe(mois) {
		return Vide
	}
	r, t := d.RecuDe(l.ID, mois), first(d.Du(l, mois))
	switch {
	case r >= t:
		return Paye
	case r > 0:
		return Partiel
	case mois+fmt.Sprintf("-%02d", l.Echeance) >= jour:
		return Avenir
	}
	return Retard
}

// QuittanceDe : la quittance en vigueur d'un mois, s'il y en a une.
func (d *Donnees) QuittanceDe(ligne int, mois string) *Document {
	return d.fait(Quittance, ligne, mois, 0)
}

// CourrierDe : le dernier courrier de taxe foncière d'une année.
func (d *Donnees) CourrierDe(ligne, annee int) *Document { return d.fait(Courrier, ligne, "", annee) }

func (d *Donnees) fait(g Genre, ligne int, mois string, annee int) *Document {
	for i := len(d.Documents) - 1; i >= 0; i-- {
		x := &d.Documents[i]
		if x.Genre == g && x.Ligne == ligne && x.Annule == "" && (mois == "" || x.Mois == mois) && (annee == 0 || x.Annee == annee) {
			return x
		}
	}
	return nil
}

// DocumentDe retrouve un document par son numéro.
func (d *Donnees) DocumentDe(numero string) (*Document, error) {
	for i := range d.Documents {
		if d.Documents[i].Numero == numero {
			return &d.Documents[i], nil
		}
	}
	return nil, errors.New("Ce document n'existe plus.")
}

// Libre : le premier mois où un nouveau loyer peut commencer, après la dernière quittance faite.
func (d *Donnees) Libre(l *Ligne) string {
	m := l.Depuis
	for _, x := range d.Documents {
		if x.Genre == Quittance && x.Ligne == l.ID && x.Annule == "" && x.Mois >= m {
			m = Decale(x.Mois, 1)
		}
	}
	return m
}

func propre(s string) string { return strings.Join(strings.Fields(s), " ") }

// adresseMail accepte une adresse nue, rien d'autre (ni nom, ni liste, ni retour à la ligne).
func adresseMail(s string) bool {
	a, err := mail.ParseAddress(s)
	return err == nil && a.Address == s && strings.Contains(s[strings.LastIndex(s, "@"):], ".")
}

func verifieLigne(l *Ligne) error {
	l.Locataire, l.Bien, l.Adresse, l.Mail = propre(l.Locataire), propre(l.Bien), propre(l.Adresse), strings.TrimSpace(l.Mail)
	switch {
	case l.Locataire == "":
		return errors.New("Le nom du locataire manque.")
	case l.Bien == "":
		return errors.New("Le nom du bien manque.")
	case l.Adresse == "":
		return errors.New("L'adresse du bien manque.")
	case !slices.Contains([]Bail{BailVide, BailMeuble, BailCommercial}, l.Bail):
		return errors.New("Le type de bail manque.")
	case l.Mail != "" && !adresseMail(l.Mail):
		return refus("L'adresse mail « %s » n'est pas complète.", l.Mail)
	case l.Echeance < 1 || l.Echeance > 28:
		return errors.New("Le jour de paiement doit être compris entre 1 et 28.")
	}
	return nil
}

func verifieLoyer(x Loyer) error {
	if x.Loyer <= 0 || x.Charges < 0 || x.Total() >= montantMax {
		return errors.New("Le loyer doit être supérieur à zéro, et les charges ne peuvent pas être négatives.")
	}
	if !moisValide(x.Mois) {
		return errors.New("Le mois choisi n'est pas valable.")
	}
	return nil
}

// AjouteLigne crée une ligne avec son premier loyer.
func (d *Donnees) AjouteLigne(l Ligne, loyer, charges int64) (*Ligne, error) {
	if err := verifieLigne(&l); err != nil {
		return nil, err
	}
	x := Loyer{l.Depuis, loyer, charges}
	if err := verifieLoyer(x); err != nil {
		return nil, err
	}
	l.ID, l.Fin, l.Loyers, l.Taxes = d.numero(), "", []Loyer{x}, nil
	d.Lignes = append(d.Lignes, l)
	return &d.Lignes[len(d.Lignes)-1], nil
}

// ModifieLigne change la fiche ; loyers, premier mois et documents déjà faits ne bougent pas.
func (d *Donnees) ModifieLigne(n Ligne) error {
	l, err := d.Trouve(n.ID)
	if err != nil {
		return err
	}
	if err := verifieLigne(&n); err != nil {
		return err
	}
	if n.Fin != "" {
		if !moisValide(n.Fin) || n.Fin < l.Depuis {
			return errors.New("Le dernier mois ne peut pas précéder le premier.")
		}
		for _, p := range d.Paiements {
			if p.Ligne == l.ID && p.Mois > n.Fin {
				return refus("Un paiement est enregistré pour %s : le dernier mois ne peut pas être avant.", NomMois(p.Mois))
			}
		}
		for _, x := range d.Documents {
			if x.Ligne == l.ID && x.Genre == Quittance && x.Annule == "" && x.Mois > n.Fin {
				return refus("Une quittance est faite pour %s : le dernier mois ne peut pas être avant.", NomMois(x.Mois))
			}
		}
	}
	n.Depuis, n.Loyers, n.Taxes = l.Depuis, l.Loyers, l.Taxes
	avant := *l
	*l = n
	// Changer de bail peut retirer la TVA : rien de déjà reçu ne doit dépasser le nouveau dû
	if n.Bail != avant.Bail {
		if err := d.tropRecu(l); err != nil {
			*l = avant
			return err
		}
	}
	return nil
}

// SupprimeLigne retire une ligne et ses paiements ; ses documents restent.
func (d *Donnees) SupprimeLigne(id int) error {
	if _, err := d.Trouve(id); err != nil {
		return err
	}
	d.Lignes = slices.DeleteFunc(d.Lignes, func(l Ligne) bool { return l.ID == id })
	d.Paiements = slices.DeleteFunc(d.Paiements, func(p Paiement) bool { return p.Ligne == id })
	return nil
}

// ChangeLoyer pose un nouveau loyer à partir d'un mois, jamais avant la dernière quittance faite.
func (d *Donnees) ChangeLoyer(id int, x Loyer) error {
	l, err := d.Trouve(id)
	if err != nil {
		return err
	}
	if err := verifieLoyer(x); err != nil {
		return err
	}
	if lib := d.Libre(l); x.Mois < lib {
		return refus("Les mois avant %s ont déjà leur quittance : le nouveau loyer ne peut pas commencer plus tôt.", NomMois(lib))
	}
	n := slices.DeleteFunc(slices.Clone(l.Loyers), func(y Loyer) bool { return y.Mois == x.Mois })
	n = append(n, x)
	sort.Slice(n, func(i, j int) bool { return n[i].Mois < n[j].Mois })
	return d.poseLoyers(l, n)
}

// RetireLoyer enlève un changement de loyer qui n'a encore aucune quittance.
func (d *Donnees) RetireLoyer(id int, mois string) error {
	l, err := d.Trouve(id)
	if err != nil {
		return err
	}
	if len(l.Loyers) < 2 || l.Loyers[0].Mois == mois {
		return errors.New("Le premier loyer ne se retire pas, il se remplace.")
	}
	if mois < d.Libre(l) {
		return errors.New("Ce loyer a déjà des quittances : il ne se retire plus.")
	}
	return d.poseLoyers(l, slices.DeleteFunc(slices.Clone(l.Loyers), func(y Loyer) bool { return y.Mois == mois }))
}

// poseLoyers refuse un loyer plus bas que ce qui est déjà reçu : la quittance serait fausse.
func (d *Donnees) poseLoyers(l *Ligne, n []Loyer) error {
	avant := l.Loyers
	l.Loyers = n
	for _, p := range d.Paiements {
		if p.Ligne != l.ID || d.QuittanceDe(l.ID, p.Mois) != nil {
			continue
		}
		if r, t := d.RecuDe(l.ID, p.Mois), first(d.Du(l, p.Mois)); r > t {
			l.Loyers = avant
			return refus("%s a déjà reçu %s, plus que ce loyer. Corriger d'abord ce paiement.", majuscule(NomMois(p.Mois)), Euros(r))
		}
	}
	return nil
}

// Moyens de paiement admis.
var Moyens = []string{"virement", "chèque", "espèces", "prélèvement"}

// AjoutePaiement enregistre une somme reçue, sans dépasser ce qui reste dû.
func (d *Donnees) AjoutePaiement(p Paiement, jour string) error {
	l, err := d.Trouve(p.Ligne)
	if err != nil {
		return err
	}
	if !moisValide(p.Mois) || !l.Occupe(p.Mois) {
		return errors.New("Pas de locataire ce mois-là.")
	}
	if d.QuittanceDe(l.ID, p.Mois) != nil {
		return errors.New("Ce mois a déjà sa quittance.")
	}
	if reste := first(d.Du(l, p.Mois)) - d.RecuDe(l.ID, p.Mois); p.Montant <= 0 || p.Montant > reste {
		if reste <= 0 {
			return errors.New("Ce mois est déjà payé en entier.")
		}
		return refus("Le montant doit être compris entre %s et %s.", Euros(1), Euros(reste))
	}
	if !jourValide(p.Date) {
		return errors.New("La date du paiement n'est pas valable.")
	}
	if p.Date > jour {
		return errors.New("La date du paiement est dans le futur.")
	}
	if !slices.Contains(Moyens, p.Moyen) {
		return errors.New("Le moyen de paiement manque.")
	}
	p.ID = d.numero()
	d.Paiements = append(d.Paiements, p)
	return nil
}

// SupprimePaiement corrige une erreur de saisie, tant que la quittance n'est pas faite.
func (d *Donnees) SupprimePaiement(id int) error {
	for i, p := range d.Paiements {
		if p.ID != id {
			continue
		}
		if d.QuittanceDe(p.Ligne, p.Mois) != nil {
			return errors.New("La quittance de ce mois est faite : l'annuler d'abord.")
		}
		d.Paiements = slices.Delete(d.Paiements, i, i+1)
		return nil
	}
	return errors.New("Ce paiement n'existe plus.")
}

// AnnuleDocument barre un document fait par erreur. Il reste dans la liste, son numéro ne ressert pas.
func (d *Donnees) AnnuleDocument(numero, jour string) error {
	x, err := d.DocumentDe(numero)
	if err != nil {
		return err
	}
	if x.Annule != "" {
		return errors.New("Ce document est déjà annulé.")
	}
	x.Annule = jour
	return nil
}

// Manque : ce qu'il faut remplir sur la SCI avant de faire un document.
func (s SCI) Manque() []string {
	r := []string{}
	for _, c := range [][2]string{{s.Nom, "le nom"}, {s.Capital, "le capital"}, {s.Siege, "le siège"}, {s.RCS, "le numéro RCS"}, {s.Ville, "la ville de signature"}, {s.Gerant, "le signataire"}} {
		if strings.TrimSpace(c[0]) == "" {
			r = append(r, c[1])
		}
	}
	return r
}

// SaisieDe : les montants déjà lus pour une année, sinon une feuille vierge pour les mois occupés.
func (l *Ligne) SaisieDe(annee int, jour string) Saisie {
	if s, ok := l.Taxes[annee]; ok {
		return s
	}
	var n int64
	for m := 1; m <= 12; m++ {
		if l.Occupe(fmt.Sprintf("%d-%02d", annee, m)) {
			n++
		}
	}
	return Saisie{Part: 10000, Mois: n, Avant: DansJours(jour, 30)}
}

// GardeSaisie retient les montants de l'avis pour la prochaine ouverture.
func (d *Donnees) GardeSaisie(id, annee int, s Saisie) error {
	l, err := d.Trouve(id)
	if err != nil {
		return err
	}
	if annee < 2000 || annee > 2099 {
		return errors.New("L'année n'est pas valable.")
	}
	if err := s.verifie(); err != nil {
		return err
	}
	n := map[int]Saisie{annee: s}
	for a, x := range l.Taxes {
		if a != annee {
			n[a] = x
		}
	}
	l.Taxes = n
	return nil
}

func (s Saisie) verifie() error {
	for _, m := range []int64{s.Fonciere, s.Ordures, s.Frais, s.Verse} {
		if m < 0 || m >= montantMax {
			return errors.New("Un montant de l'avis n'est pas valable.")
		}
	}
	switch {
	case s.Part <= 0 || s.Part > 10000:
		return errors.New("La part du bien doit être comprise entre 0 et 100 %.")
	case s.Mois < 1 || s.Mois > 12:
		return errors.New("Les mois d'occupation vont de 1 à 12.")
	case !jourValide(s.Avant):
		return errors.New("La date limite de paiement manque.")
	}
	return nil
}

// Calcul de ce que le locataire doit sur la taxe foncière.
type Calcul struct {
	Rangs []Rang
	Base  int64
	Part  int64 // hors taxes
	TVA   int64 // ajoutée à la part
	Reste int64 // négatif : trop versé
}

// Calcule applique la règle du bail. En habitation, seule la taxe d'ordures ménagères est demandée, sans les
// frais de gestion. En bail commercial, rien ne l'est sans une clause du bail.
func Calcule(b Bail, s Saisie, taux int64) Calcul {
	var c Calcul
	pose := func(nom string, m int64) {
		c.Rangs = append(c.Rangs, Rang{Libelle: nom, Valeur: Euros(m)})
		c.Base += m
	}
	if b == BailCommercial {
		if !s.Clause {
			return c
		}
		pose("Taxe foncière", s.Fonciere)
	}
	pose("Taxe d'enlèvement des ordures ménagères", s.Ordures)
	if b == BailCommercial && s.ClauseFrais {
		pose("Frais de gestion", s.Frais)
	}
	c.Part = (c.Base*s.Part*s.Mois + 60000) / 120000 // arrondi au centime le plus proche
	if b == BailCommercial {
		c.TVA = taxe(c.Part, taux)
	}
	c.Reste = c.Part + c.TVA - s.Verse
	return c
}

func pourcent(p int64) string {
	return strings.TrimSuffix(strings.TrimRight(strings.Replace(strconv.FormatFloat(float64(p)/100, 'f', 2, 64), ".", ",", 1), "0"), ",") + insecable + "%"
}
