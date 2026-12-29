package gestion

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// DansJours ajoute des jours à une date.
func DansJours(jour string, n int) string {
	t, err := time.Parse("2006-01-02", jour)
	if err != nil {
		return jour
	}
	return t.AddDate(0, 0, n).Format("2006-01-02")
}

var avantCodePostal = regexp.MustCompile(`,\s+(\d{5}\s)`)

func surDeuxLignes(adresse string) []string {
	return strings.Split(avantCodePostal.ReplaceAllString(adresse, "\n$1"), "\n")
}

// laSociete : « la SCI Les Tilleuls », ou « la société Dupont » si le nom ne dit pas SCI.
func (s SCI) laSociete() string {
	if strings.HasPrefix(strings.ToUpper(s.Nom), "SCI ") {
		return "la " + s.Nom
	}
	return "la société " + s.Nom
}

func (s SCI) entete() []string {
	return []string{s.Nom, "Société civile immobilière au capital de " + s.Capital, s.Siege, s.RCS}
}

func (d *Donnees) base(l *Ligne, jour string) Contenu {
	return Contenu{
		Expediteur:   d.SCI.entete(),
		Destinataire: append([]string{l.Locataire}, surDeuxLignes(l.Adresse)...),
		Lieu:         fmt.Sprintf("Fait à %s, le %s", d.SCI.Ville, NomJour(jour)),
		Signataire:   d.SCI.Gerant + ", pour " + d.SCI.laSociete(),
		Gerant:       d.SCI.Gerant,
		Signature:    d.SCI.Signature,
	}
}

// numeroLibre : le numéro du document, avec un rang si le précédent existe déjà.
func (d *Donnees) numeroLibre(base string) string {
	n := base
	for i := 2; ; i++ {
		if _, err := d.DocumentDe(n); err != nil {
			return n
		}
		n = fmt.Sprintf("%s-%d", base, i)
	}
}

// Case donne le document d'un mois : celui déjà fait, sinon celui que Bailio ferait maintenant.
// Tout est payé : quittance ; une partie : reçu ; rien : le brouillon de la quittance.
func (d *Donnees) Case(id int, mois, jour string) (doc Document, fait bool, err error) {
	l, err := d.Trouve(id)
	if err != nil {
		return doc, false, err
	}
	if !moisValide(mois) || !l.Occupe(mois) {
		return doc, false, errors.New("Pas de locataire ce mois-là.")
	}
	if q := d.QuittanceDe(id, mois); q != nil {
		return *q, true, nil
	}
	x, ps, r := l.LoyerDe(mois), d.PaiementsDe(id, mois), d.RecuDe(id, mois)
	du, tva := d.Du(l, mois)
	taux := d.TauxDe(l, mois)
	partiel := r > 0 && r < du
	if partiel {
		if c := d.fait(Recu, id, mois, 0); c != nil && c.Montant == r {
			return *c, true, nil
		}
	}
	c := d.base(l, jour)
	bien := "logement"
	if l.Bail == BailCommercial {
		bien = "local"
	}
	c.Titre, doc.Genre = "Quittance de loyer", Quittance
	lettre, fin, tot := "Q", ", et lui en donne quittance, sous réserve de tous ses droits.", "Total pour "
	if partiel {
		c.Titre, doc.Genre = "Reçu de paiement partiel", Recu
		lettre, fin, tot = "R", ".", "Total dû pour "
	}
	doc.Numero = d.numeroLibre(fmt.Sprintf("%s-%s-%d", lettre, mois, id))
	c.Reference = fmt.Sprintf("%s, période du 1er au %d %s, n° %s", majuscule(NomMois(mois)), dernierJour(mois), NomMois(mois), doc.Numero)
	somme := r
	if r == 0 {
		somme = du
	}
	c.Avant = []Texte{{
		{T: fmt.Sprintf("%s, propriétaire du %s situé %s, déclare avoir reçu de %s la somme de ", majuscule(d.SCI.laSociete()), bien, l.Adresse, l.Locataire)},
		{T: Euros(somme), Gras: true},
		{T: " (" + Lettres(somme) + ") au titre du loyer et des charges de cette période" + fin},
	}}
	ht := ""
	if tva > 0 {
		ht = " (HT)"
	}
	c.Tableau = []Rang{
		{Libelle: "Loyer hors charges" + ht, Valeur: Euros(x.Loyer)},
		{Libelle: "Provisions pour charges" + ht, Valeur: Euros(x.Charges)},
	}
	if tva > 0 {
		c.Tableau = append(c.Tableau, Rang{Libelle: "Total hors taxes", Valeur: Euros(x.Total())}, Rang{Libelle: pourTVA(taux), Valeur: Euros(tva)})
		tot = strings.Replace(tot, "Total ", "Total TTC ", 1)
		c.Expediteur = append(c.Expediteur, "TVA intracommunautaire : "+d.TVA.Numero)
	}
	c.Tableau = append(c.Tableau, Rang{Libelle: tot + NomMois(mois), Valeur: Euros(du), Total: true})
	for _, p := range ps {
		c.Tableau = append(c.Tableau, Rang{Libelle: fmt.Sprintf("Reçu le %s, par %s", NomJour(p.Date), p.Moyen), Valeur: Euros(p.Montant)})
	}
	c.Mentions = []string{"Nom, forme, capital, siège et RCS de la SCI", "Nom du locataire", "Adresse du bien loué", "Période exacte", "Loyer et charges séparés", "Total, en chiffres et en lettres", "Date et moyen du paiement", "Date, lieu et signature"}
	if tva > 0 {
		c.Mentions = append(c.Mentions, "Numéro de TVA de la SCI", "Montant hors taxes, taux et montant de la TVA")
	}
	doc.TVA = part(somme, tva, du)
	switch {
	case r == 0:
		c.Brouillon = true
		c.Tableau = append(c.Tableau, Rang{Libelle: "Paiement", Valeur: "à enregistrer"})
	case partiel:
		c.Tampon = &Tampon{Texte: "Reçu partiel", Date: "le " + JourCourt(ps[len(ps)-1].Date), Partiel: true}
		c.Tableau = append(c.Tableau, Rang{Libelle: "Reste à payer", Valeur: Euros(du - r), Total: true})
		if tva > 0 {
			c.Tableau = append(c.Tableau, Rang{Libelle: "TVA comprise dans la somme reçue", Valeur: Euros(doc.TVA)})
		}
		c.Pied = "Ce reçu ne vaut pas quittance : le loyer de la période reste dû pour le solde."
		c.Mentions = append(c.Mentions, "« Ne vaut pas quittance » et reste à payer")
	default:
		c.Tampon = &Tampon{Texte: "Payé", Date: "le " + JourCourt(ps[len(ps)-1].Date)}
		c.Mentions = append(c.Mentions, "Loyer payé en entier")
	}
	if !partiel {
		c.Pied = "Cette quittance annule les reçus déjà donnés pour la même période."
	}
	if l.Bail != BailCommercial {
		c.Pied += " Document gratuit, article 21 de la loi n° 89-462 du 6 juillet 1989."
	}
	doc.Ligne, doc.Mois, doc.Date, doc.Locataire, doc.Montant, doc.Contenu = id, mois, jour, l.Locataire, somme, c
	fmt.Sscanf(mois, "%d", &doc.Annee)
	return doc, false, nil
}

// ErrRien : aucune somme à demander au locataire avec cette saisie.
var ErrRien = errors.New("Rien à demander au locataire.")

// Taxe prépare le courrier de taxe foncière d'une année.
func (d *Donnees) Taxe(id, annee int, s Saisie, jour string) (doc Document, err error) {
	l, err := d.Trouve(id)
	if err != nil {
		return doc, err
	}
	if !l.occupeAnnee(annee) {
		return doc, errors.New("Pas de locataire cette année-là.")
	}
	if err := s.verifie(); err != nil {
		return doc, err
	}
	// La TVA est celle du jour du courrier : la somme est demandée maintenant
	taux := d.TauxDe(l, jour[:7])
	k := Calcule(l.Bail, s, taux)
	com := l.Bail == BailCommercial
	nom, regle := "taxe d'enlèvement des ordures ménagères", "La taxe d'enlèvement des ordures ménagères qui y figure fait partie des charges récupérables (décret n° 87-713 du 26 août 1987). La taxe foncière et les frais de gestion restent à la charge du propriétaire."
	preuve := "L'avis de taxe foncière et le détail du calcul sont à votre disposition pendant six mois."
	if com {
		nom, regle, preuve = "taxe foncière", "Votre bail met cette taxe à votre charge.", "La copie de l'avis de taxe foncière vous est envoyée sur simple demande."
	}
	c := d.base(l, jour)
	doc.Genre, doc.Ligne, doc.Annee, doc.Date, doc.Locataire, doc.Montant = Courrier, id, annee, jour, l.Locataire, k.Reste
	doc.Numero = d.numeroLibre(fmt.Sprintf("T-%d-%d", annee, id))
	c.Titre = fmt.Sprintf("%s %d : reste à votre charge", majuscule(nom), annee)
	total, suite := "Reste à payer", fmt.Sprintf("Merci de régler %s avant le %s, de la même façon que votre loyer. ", Euros(k.Reste), NomJour(s.Avant))
	switch {
	case k.Reste < 0:
		c.Titre = fmt.Sprintf("%s %d : trop-versé en votre faveur", majuscule(nom), annee)
		total, suite = "À vous rembourser", "Cette somme sera déduite de votre prochain loyer. "
	case k.Reste == 0:
		c.Titre = fmt.Sprintf("%s %d : rien à régler", majuscule(nom), annee)
		suite = "Vos versements couvrent exactement cette somme : vous n'avez rien à régler. "
	}
	c.Reference = fmt.Sprintf("%s, le %s, courrier n° %s", d.SCI.Ville, NomJour(jour), doc.Numero)
	c.Avant = []Texte{{{T: "Madame, Monsieur,"}}, {{T: fmt.Sprintf("%s a reçu l'avis de taxe foncière %d pour le bien que vous louez, %s. %s", majuscule(d.SCI.laSociete()), annee, l.Adresse, regle)}}}
	c.Tableau = k.Rangs
	if s.Part != 10000 || s.Mois != 12 {
		c.Tableau = append(c.Tableau, Rang{Libelle: fmt.Sprintf("Votre part : %s, %d mois sur 12", pourcent(s.Part), s.Mois), Valeur: Euros(k.Part)})
	}
	reste := k.Reste
	if reste < 0 {
		reste = -reste
	}
	verse := "Déjà versé"
	if k.TVA != 0 {
		c.Tableau = append(c.Tableau, Rang{Libelle: "Total hors taxes", Valeur: Euros(k.Part)}, Rang{Libelle: pourTVA(taux), Valeur: Euros(k.TVA)}, Rang{Libelle: "Total TTC", Valeur: Euros(k.Part + k.TVA)})
		c.Expediteur = append(c.Expediteur, "TVA intracommunautaire : "+d.TVA.Numero)
		verse = "Déjà versé, TVA comprise"
		doc.TVA = part(k.Reste, k.TVA, k.Part+k.TVA)
	}
	c.Tableau = append(c.Tableau, Rang{Libelle: verse, Valeur: Euros(-s.Verse)}, Rang{Libelle: total, Valeur: Euros(reste), Total: true})
	c.Apres = []Texte{{{T: suite + preuve}}, {{T: "Veuillez agréer, Madame, Monsieur, nos salutations distinguées."}}}
	c.Mentions = []string{"Nom, forme, capital, siège et RCS de la SCI", "Locataire et adresse du bien", "Année de la taxe", "Détail du calcul, ligne par ligne", "Déjà versé et reste à payer", "Date limite", "Justificatif tenu à disposition", "Date, lieu et signature"}
	if k.TVA != 0 {
		c.Mentions = append(c.Mentions, "Numéro de TVA de la SCI", "Montant hors taxes, taux et montant de la TVA")
	}
	doc.Contenu = c
	if k.Base == 0 {
		return doc, ErrRien
	}
	return doc, nil
}

func (l *Ligne) occupeAnnee(a int) bool {
	return l.Depuis <= fmt.Sprintf("%d-12", a) && (l.Fin == "" || l.Fin >= fmt.Sprintf("%d-01", a))
}

// Fige garde un document fait. Il faut une SCI complète et, pour un loyer, un paiement.
func (d *Donnees) Fige(doc Document) error {
	if m := d.SCI.Manque(); len(m) > 0 {
		return refus("Il manque %s dans « La SCI ».", strings.Join(m, ", "))
	}
	if doc.Contenu.Brouillon {
		return errors.New("Aucun paiement n'est enregistré pour ce mois.")
	}
	if _, err := d.DocumentDe(doc.Numero); err == nil {
		return errors.New("Ce document est déjà fait.")
	}
	if doc.Genre == Courrier {
		if x := d.CourrierDe(doc.Ligne, doc.Annee); x != nil {
			x.Annule = doc.Date // le nouveau courrier remplace l'ancien
		}
	}
	d.Documents = append(d.Documents, doc)
	return nil
}
