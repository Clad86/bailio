package gestion

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const jour = "2026-12-28"

func doit(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func refuse(t *testing.T, err error, mot string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), mot) {
		t.Fatalf("refus attendu avec « %s », reçu : %v", mot, err)
	}
}

func texte(c Contenu) string {
	s := strings.Join(c.Expediteur, "\n") + "\n" + strings.Join(c.Destinataire, "\n") + "\n" + c.Titre + "\n" + c.Reference + "\n"
	for _, p := range append(append([]Texte{}, c.Avant...), c.Apres...) {
		for _, m := range p {
			s += m.T
		}
		s += "\n"
	}
	for _, r := range c.Tableau {
		s += r.Libelle + " | " + r.Valeur + "\n"
	}
	return strings.ReplaceAll(s+c.Lieu+"\n"+c.Signataire+"\n"+c.Pied, insecable, " ")
}

func contient(t *testing.T, s string, mots ...string) {
	t.Helper()
	for _, m := range mots {
		if !strings.Contains(s, m) {
			t.Errorf("« %s » absent de :\n%s", m, s)
		}
	}
}

func TestLettres(t *testing.T) {
	for c, s := range map[int64]string{
		0: "zéro euro", 100: "un euro", 101: "un euro et un centime", 2100: "vingt-et-un euros", 7100: "soixante-et-onze euros",
		8000: "quatre-vingts euros", 8100: "quatre-vingt-un euros", 9100: "quatre-vingt-onze euros", 9900: "quatre-vingt-dix-neuf euros",
		10000: "cent euros", 20000: "deux-cents euros", 77200: "sept-cent-soixante-douze euros", 100000: "mille euros",
		102550: "mille-vingt-cinq euros et cinquante centimes", 8000000: "quatre-vingt-mille euros", 20000000: "deux-cent-mille euros",
		99999999: "neuf-cent-quatre-vingt-dix-neuf-mille-neuf-cent-quatre-vingt-dix-neuf euros et quatre-vingt-dix-neuf centimes",
	} {
		if r := Lettres(c); r != s {
			t.Errorf("%d : %s, attendu %s", c, r, s)
		}
	}
}

func TestEcriture(t *testing.T) {
	for c, s := range map[int64]string{0: "0,00 €", 5: "0,05 €", 102500: "1 025,00 €", 99999999: "999 999,99 €", -4500: "− 45,00 €"} {
		if r := strings.ReplaceAll(Euros(c), insecable, " "); r != s {
			t.Errorf("%d : %s, attendu %s", c, r, s)
		}
	}
	if r := NomJour("2027-02-01"); r != "1er février 2027" {
		t.Error(r)
	}
	if r := Decale("2026-12", 1); r != "2027-01" {
		t.Error(r)
	}
	if dernierJour("2028-02") != 29 || dernierJour("2026-02") != 28 {
		t.Error("fin de février")
	}
}

func TestQuittance(t *testing.T) {
	d := Exemple()
	x, fait, err := d.Case(1, "2026-12", jour)
	doit(t, err)
	if fait || x.Genre != Quittance || x.Numero != "Q-2026-12-1" {
		t.Fatalf("%v %+v", fait, x)
	}
	contient(t, texte(x.Contenu), "SCI Les Tilleuls", "Société civile immobilière au capital de 1 000 €", "14 rue des Tilleuls, 38999 Saint-Aubry", "900 000 000 RCS",
		"M. Karim Lefort", "14 rue des Tilleuls, 2e étage\n38999 Saint-Aubry", "période du 1er au 31 décembre 2026", "772,00 € (sept-cent-soixante-douze euros)",
		"donne quittance", "Loyer hors charges | 712,00 €", "Provisions pour charges | 60,00 €", "Total pour décembre 2026 | 772,00 €", "Reçu le 3 décembre 2026, par virement | 772,00 €",
		"Fait à Saint-Aubry, le 28 décembre 2026", "Camille Aubert, pour la SCI Les Tilleuls", "article 21 de la loi n° 89-462")
}

func TestPaiementPartielDonneUnRecuJamaisUneQuittance(t *testing.T) {
	d := Exemple()
	x, _, err := d.Case(2, "2026-12", jour)
	doit(t, err)
	if x.Genre != Recu || x.Montant != 30000 {
		t.Fatalf("%+v", x)
	}
	s := texte(x.Contenu)
	contient(t, s, "Reçu de paiement partiel", "Reste à payer | 200,00 €", "ne vaut pas quittance")
	if strings.Contains(s, "donne quittance") {
		t.Error("un reçu ne donne pas quittance")
	}
	doit(t, d.Fige(x))
	// Le reçu fait est rendu tel quel ; un second versement en fait un autre, puis la quittance
	if y, fait, _ := d.Case(2, "2026-12", jour); !fait || y.Numero != x.Numero {
		t.Error("le reçu fait doit être rendu tel quel")
	}
	doit(t, d.AjoutePaiement(Paiement{Ligne: 2, Mois: "2026-12", Date: jour, Montant: 5000, Moyen: "espèces"}, jour))
	y, fait, _ := d.Case(2, "2026-12", jour)
	if fait || y.Numero != "R-2026-12-2-2" {
		t.Errorf("%v %s", fait, y.Numero)
	}
	doit(t, d.AjoutePaiement(Paiement{Ligne: 2, Mois: "2026-12", Date: jour, Montant: 15000, Moyen: "virement"}, jour))
	y, _, _ = d.Case(2, "2026-12", jour)
	if y.Genre != Quittance {
		t.Error("tout est payé : quittance")
	}
	contient(t, texte(y.Contenu), "par chèque | 300,00 €", "par espèces | 50,00 €", "par virement | 150,00 €", "annule les reçus")
}

func TestSansPaiementRienNeSeFige(t *testing.T) {
	d := Exemple()
	x, _, err := d.Case(4, "2026-12", jour)
	doit(t, err)
	if !x.Contenu.Brouillon || x.Contenu.Tampon != nil {
		t.Error("brouillon attendu")
	}
	refuse(t, d.Fige(x), "Aucun paiement")
}

func TestUneQuittanceFaiteNeBougePlus(t *testing.T) {
	d := Exemple()
	avant, _, _ := d.Case(1, "2026-11", jour)
	refuse(t, d.ChangeLoyer(1, Loyer{"2026-11", 90000, 6000}), "déjà leur quittance")
	doit(t, d.ChangeLoyer(1, Loyer{"2027-01", 72500, 6000}))
	l, _ := d.Trouve(1)
	n := *l
	n.Locataire, n.Adresse, n.Bail = "Mme Autre Personne", "1 rue Neuve, 38999 Saint-Aubry", BailCommercial
	doit(t, d.ModifieLigne(n))
	d.SCI.Nom, d.SCI.Gerant = "SCI Renommée", "Quelqu'un"
	apres, fait, _ := d.Case(1, "2026-11", jour)
	if !fait || !reflect.DeepEqual(avant, apres) {
		t.Error("la quittance faite a changé")
	}
	if l.LoyerDe("2026-12").Total() != 77200 || l.LoyerDe("2027-01").Total() != 78500 || l.LoyerDe("2026-06").Total() != 76000 {
		t.Error("loyers datés")
	}
	doit(t, d.SupprimeLigne(1))
	if y, err := d.DocumentDe("Q-2026-11-1"); err != nil || !reflect.DeepEqual(*y, avant) {
		t.Error("le document doit survivre à la ligne")
	}
	if len(d.PaiementsDe(1, "2026-11")) != 0 {
		t.Error("paiements encore là")
	}
}

func TestLoyers(t *testing.T) {
	d := Exemple()
	l, _ := d.Trouve(1)
	if d.Libre(l) != "2026-12" {
		t.Error(d.Libre(l))
	}
	// Décembre est payé 772 € sans quittance : un loyer plus bas rendrait le reçu supérieur au dû
	refuse(t, d.ChangeLoyer(1, Loyer{"2026-12", 60000, 6000}), "a déjà reçu")
	if l.LoyerDe("2026-12").Total() != 77200 {
		t.Error("un refus ne change rien")
	}
	doit(t, d.ChangeLoyer(1, Loyer{"2027-03", 73000, 6000}))
	doit(t, d.ChangeLoyer(1, Loyer{"2027-03", 74000, 6000}))
	if len(l.Loyers) != 3 {
		t.Error("même mois : remplacé")
	}
	refuse(t, d.RetireLoyer(1, "2026-07"), "quittances")
	refuse(t, d.RetireLoyer(1, "2025-01"), "premier loyer")
	doit(t, d.RetireLoyer(1, "2027-03"))
	for _, x := range []Loyer{{"2027-01", 0, 0}, {"2027-01", 100, -1}, {"2027-13", 100, 0}, {"2027-01", montantMax, 0}} {
		if d.ChangeLoyer(1, x) == nil {
			t.Errorf("accepté : %+v", x)
		}
	}
}

func TestPaiements(t *testing.T) {
	d := Exemple()
	p := Paiement{Ligne: 4, Mois: "2026-12", Date: jour, Montant: 102500, Moyen: "virement"}
	for _, c := range []struct {
		f   func(*Paiement)
		mot string
	}{
		{func(p *Paiement) { p.Montant = 102501 }, "compris entre"}, {func(p *Paiement) { p.Montant = 0 }, "compris entre"}, {func(p *Paiement) { p.Montant = -5 }, "compris entre"},
		{func(p *Paiement) { p.Date = "2026-12-29" }, "futur"}, {func(p *Paiement) { p.Date = "" }, "date"}, {func(p *Paiement) { p.Moyen = "<b>" }, "moyen"},
		{func(p *Paiement) { p.Mois = "2026-03" }, "Pas de locataire"}, {func(p *Paiement) { p.Mois = "2026-11" }, "déjà sa quittance"}, {func(p *Paiement) { p.Ligne = 99 }, "n'existe plus"},
		{func(p *Paiement) { p.Ligne = 1 }, "déjà payé"},
	} {
		q := p
		c.f(&q)
		refuse(t, d.AjoutePaiement(q, jour), c.mot)
	}
	doit(t, d.AjoutePaiement(p, jour))
	id := d.PaiementsDe(4, "2026-12")[0].ID
	x, _, _ := d.Case(4, "2026-12", jour)
	doit(t, d.Fige(x))
	refuse(t, d.Fige(x), "déjà fait")
	refuse(t, d.SupprimePaiement(id), "quittance")
	// Erreur : la quittance s'annule, reste dans la liste, et la suivante prend un autre numéro
	doit(t, d.AnnuleDocument(x.Numero, jour))
	refuse(t, d.AnnuleDocument(x.Numero, jour), "déjà annulé")
	y, fait, _ := d.Case(4, "2026-12", jour)
	if fait || y.Numero != "Q-2026-12-4-2" {
		t.Error(y.Numero)
	}
	doit(t, d.SupprimePaiement(id))
}

func TestEtats(t *testing.T) {
	d := Exemple()
	for _, c := range []struct {
		id   int
		mois string
		j    string
		e    Etat
	}{{1, "2026-12", jour, Paye}, {2, "2026-12", jour, Partiel}, {4, "2026-12", jour, Retard}, {4, "2026-12", "2026-12-05", Avenir}, {4, "2026-12", "2026-12-06", Retard}, {4, "2027-01", jour, Avenir}, {4, "2026-03", jour, Vide}} {
		l, _ := d.Trouve(c.id)
		if e := d.EtatDe(l, c.mois, c.j); e != c.e {
			t.Errorf("%+v : %s", c, e)
		}
	}
}

func TestTaxeHabitation(t *testing.T) {
	d := Exemple()
	// Même saisis, la taxe foncière et les frais ne sont jamais demandés en habitation
	s := Saisie{Fonciere: 94000, Ordures: 14800, Frais: 3900, Part: 10000, Mois: 12, Verse: 4800, Clause: true, ClauseFrais: true, Avant: "2027-01-31"}
	for _, id := range []int{1, 2} {
		x, err := d.Taxe(id, 2026, s, jour)
		doit(t, err)
		if x.Montant != 10000 {
			t.Error(x.Montant)
		}
		s := texte(x.Contenu)
		contient(t, s, "Taxe d'enlèvement des ordures ménagères 2026 : reste à votre charge", "décret n° 87-713", "100,00 €", "31 janvier 2027")
		if strings.Contains(s, "940,00") || strings.Contains(s, "39,00") || strings.Contains(s, "Frais de gestion |") {
			t.Errorf("taxe foncière demandée en habitation :\n%s", s)
		}
	}
}

func TestTaxeCommerciale(t *testing.T) {
	d := Exemple()
	s := Saisie{Fonciere: 142400, Ordures: 21900, Frais: 4900, Part: 10000, Mois: 12, Verse: 120000, Avant: "2027-01-31"}
	if _, err := d.Taxe(3, 2026, s, jour); err != ErrRien {
		t.Error("sans clause du bail, rien à demander")
	}
	s.Clause = true
	x, err := d.Taxe(3, 2026, s, jour)
	doit(t, err)
	if x.Montant != 44300 {
		t.Error(x.Montant)
	}
	s.ClauseFrais, s.Part, s.Mois = true, 5000, 6
	x, _ = d.Taxe(3, 2026, s, jour)
	if x.Montant != 42300-120000 {
		t.Error(x.Montant)
	}
	contient(t, texte(x.Contenu), "trop-versé en votre faveur", "Votre part : 50 %, 6 mois sur 12 | 423,00 €", "À vous rembourser | 777,00 €", "prochain loyer")
	// Refaire un courrier remplace le précédent
	doit(t, d.Fige(x))
	x, _ = d.Taxe(3, 2026, s, jour)
	doit(t, d.Fige(x))
	if y, _ := d.DocumentDe("T-2026-3"); y.Annule == "" || d.CourrierDe(3, 2026).Numero != "T-2026-3-2" {
		t.Error("le premier courrier doit être remplacé")
	}
	for _, f := range []func(*Saisie){func(s *Saisie) { s.Part = 0 }, func(s *Saisie) { s.Mois = 13 }, func(s *Saisie) { s.Fonciere = -1 }, func(s *Saisie) { s.Avant = "" }} {
		z := s
		f(&z)
		if _, err := d.Taxe(3, 2026, z, jour); err == nil || err == ErrRien {
			t.Errorf("accepté : %+v", z)
		}
	}
	if pourcent(3333) != "33,33"+insecable+"%" || pourcent(10000) != "100"+insecable+"%" || pourcent(1250) != "12,5"+insecable+"%" {
		t.Error(pourcent(3333), pourcent(10000), pourcent(1250))
	}
}

func TestLigne(t *testing.T) {
	d := Donnees{Version: 1}
	l := Ligne{Locataire: "  Mme  Léa Morel ", Bien: "Garage", Adresse: "14 rue des Tilleuls, 38999 Saint-Aubry", Bail: BailVide, Echeance: 5, Depuis: "2026-12"}
	for _, f := range []func(*Ligne){func(l *Ligne) { l.Locataire = " " }, func(l *Ligne) { l.Bien = "" }, func(l *Ligne) { l.Adresse = "" }, func(l *Ligne) { l.Bail = "x" }, func(l *Ligne) { l.Mail = "a@b" }, func(l *Ligne) { l.Mail = "Nom <a@exemple.fr>" }, func(l *Ligne) { l.Echeance = 31 }, func(l *Ligne) { l.Depuis = "" }} {
		x := l
		f(&x)
		if _, err := d.AjouteLigne(x, 8500, 0); err == nil {
			t.Errorf("acceptée : %+v", x)
		}
	}
	n, err := d.AjouteLigne(l, 8500, 0)
	doit(t, err)
	if n.Locataire != "Mme Léa Morel" {
		t.Error(n.Locataire)
	}
	d.SCI = Exemple().SCI
	doit(t, d.AjoutePaiement(Paiement{Ligne: n.ID, Mois: "2026-12", Date: jour, Montant: 100, Moyen: "chèque"}, jour))
	x := *n
	x.Fin = "2026-11"
	refuse(t, d.ModifieLigne(x), "précéder")
	id := n.ID
	doit(t, d.SupprimeLigne(id))
	m, _ := d.AjouteLigne(l, 8500, 0)
	if m.ID == id {
		t.Error("un numéro ne ressert jamais")
	}
	e := Exemple()
	y, _ := e.Trouve(4)
	z := *y
	z.Fin = "2026-10"
	refuse(t, e.ModifieLigne(z), "novembre 2026")
	z.Fin = "2026-11"
	doit(t, e.ModifieLigne(z))
	if e.EtatDe(y, "2026-12", jour) != Vide {
		t.Error("parti")
	}
}

func TestSCIIncomplete(t *testing.T) {
	d := Exemple()
	d.SCI.RCS = " "
	x, _, _ := d.Case(1, "2026-12", jour)
	refuse(t, d.Fige(x), "numéro RCS")
}

func TestVue(t *testing.T) {
	d := Exemple()
	v := d.Vue(jour)
	if v.AnMin != 2025 || v.AnMax != 2027 || len(v.Lignes) != 4 {
		t.Fatalf("%d %d %d", v.AnMin, v.AnMax, len(v.Lignes))
	}
	var r []string
	for _, a := range v.Affaires {
		r = append(r, a.Etat)
	}
	if strings.Join(r, " ") != "retard partiel paye taxe" || v.Affaires[3].Nombre != 4 {
		t.Error(r, v.Affaires)
	}
	l := v.Lignes[0]
	if !l.Cases["2026-07"].Nouveau || l.Cases["2026-08"].Nouveau || l.Loyers[0].Quittances != 18 || l.Loyers[1].Quittances != 5 || l.Libre != "2026-12" {
		t.Errorf("%+v", l.Loyers)
	}
	if !v.Lignes[2].Avis[2025].Fait || v.Lignes[2].Avis[2025].Reste != 39200 {
		t.Errorf("%+v", v.Lignes[2].Avis)
	}
	vide := (&Donnees{Version: 1}).Vue(jour)
	if len(vide.Manque) != 6 || len(vide.Affaires) != 0 {
		t.Error(vide.Manque, vide.Affaires)
	}
}

func magasin(t *testing.T) *Magasin {
	m, err := Ouvre(filepath.Join(t.TempDir(), "Données Bailio"), func() string { return jour })
	doit(t, err)
	doit(t, m.Commence(Exemple()))
	return m
}

func TestMagasin(t *testing.T) {
	m := magasin(t)
	doit(t, m.Change(true, func(d *Donnees) error { return d.SupprimeLigne(1) }))
	n, err := Ouvre(m.Dossier, m.Jour)
	doit(t, err)
	if len(n.Regarde().Lignes) != 3 {
		t.Error("la suppression n'est pas écrite")
	}
	doit(t, m.Annule())
	n, _ = Ouvre(m.Dossier, m.Jour)
	if !reflect.DeepEqual(n.Regarde(), Exemple()) && len(n.Regarde().Lignes) != 4 {
		t.Error("« Annuler » doit tout remettre")
	}
	refuse(t, m.Annule(), "plus rien")
	if m.Change(true, func(d *Donnees) error { d.Lignes = nil; return ErrRien }) == nil || len(m.Regarde().Lignes) != 4 {
		t.Error("un refus ne change rien")
	}
	doit(t, m.Change(true, func(d *Donnees) error { return d.SupprimeLigne(1) }))
	doit(t, m.Change(false, func(d *Donnees) error { return d.SupprimeLigne(2) }))
	refuse(t, m.Annule(), "plus rien")
	refuse(t, m.Commence(Exemple()), "déjà des données")
}

func TestDonneesAbimeesJamaisEcrasees(t *testing.T) {
	m := magasin(t)
	f := filepath.Join(m.Dossier, fichierDonnees)
	for _, s := range []string{"{abîmé", `{"version":99}`, `{"version":1,"lignes":[{"locataire":"x"}]}`} {
		doit(t, os.WriteFile(f, []byte(s), 0o600))
		if _, err := Ouvre(m.Dossier, m.Jour); err == nil {
			t.Errorf("accepté : %s", s)
		}
		if b, _ := os.ReadFile(f); string(b) != s {
			t.Error("fichier modifié")
		}
	}
}

func TestCopiesDuJour(t *testing.T) {
	m := magasin(t)
	j := "2027-01-01"
	m.Jour = func() string { return j }
	for i := 0; i < 40; i++ {
		j = DansJours("2027-01-01", i)
		doit(t, m.Change(false, func(d *Donnees) error { d.SCI.Ville = j; return nil }))
	}
	l, _ := os.ReadDir(filepath.Join(m.Dossier, dossierCopies))
	if len(l) != copiesGardees || l[len(l)-1].Name() != "bailio-"+j+".json" {
		t.Error(len(l), l[len(l)-1].Name())
	}
}

func TestSauvegardeEtRestauration(t *testing.T) {
	m := magasin(t)
	pdf := filepath.Join(m.Dossier, DossierDocuments, "2026", "Q-2026-11-1.pdf")
	doit(t, os.MkdirAll(filepath.Dir(pdf), 0o700))
	doit(t, os.WriteFile(pdf, []byte("%PDF essai"), 0o600))
	zip := filepath.Join(t.TempDir(), "clé.zip")
	doit(t, m.Archive(zip))

	n, err := Ouvre(filepath.Join(t.TempDir(), "autre"), m.Jour)
	doit(t, err)
	doit(t, n.Change(false, func(d *Donnees) error { d.SCI.Nom = "SCI d'avant"; return nil }))
	garde, err := n.Restaure(zip, "2026-12-28-120000")
	doit(t, err)
	if !reflect.DeepEqual(n.Regarde(), m.Regarde()) {
		t.Error("données différentes après restauration")
	}
	if b, _ := os.ReadFile(filepath.Join(n.Dossier, DossierDocuments, "2026", "Q-2026-11-1.pdf")); string(b) != "%PDF essai" {
		t.Error("PDF absent")
	}
	// Ce qu'il y avait avant se retrouve
	_, err = n.Restaure(garde, "2026-12-28-120001")
	doit(t, err)
	if n.Regarde().SCI.Nom != "SCI d'avant" {
		t.Error("retour en arrière impossible")
	}
}

// L'écran lit des listes : jamais « null », même vides.
func TestVueSansNull(t *testing.T) {
	vide := Donnees{}
	plein := Exemple()
	for nom, d := range map[string]*Donnees{"vide": &vide, "exemple": &plein} {
		b, err := json.Marshal(d.Vue("2026-12-28"))
		if err != nil || strings.Contains(string(b), "null") {
			t.Error(nom, err)
		}
	}
}
