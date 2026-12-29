package gestion

import "fmt"

// Exemple : une SCI inventée, pour essayer Bailio et pour ses tests. Le jour attendu est le 28 décembre 2026.
func Exemple() Donnees {
	d := Donnees{Version: 1, Envoi: Envoi{Copie: true}, SCI: SCI{Nom: "SCI Les Tilleuls", Capital: "1" + insecable + "000" + insecable + "€", Siege: "14 rue des Tilleuls, 38999 Saint-Aubry", RCS: "900 000 000 RCS Saint-Aubry", Ville: "Saint-Aubry", Gerant: "Camille Aubert"}}
	ajoute := func(l Ligne, loyer, charges int64) *Ligne {
		l.Echeance = 5
		n, err := d.AjouteLigne(l, loyer, charges)
		if err != nil {
			panic(err)
		}
		return n
	}
	ajoute(Ligne{Locataire: "M. Karim Lefort", Bien: "Appartement T3", Adresse: "14 rue des Tilleuls, 2e étage, 38999 Saint-Aubry", Bail: BailVide, Mail: "k.lefort@exemple.fr", Accord: true, Depuis: "2025-01"}, 70000, 6000)
	ajoute(Ligne{Locataire: "Mme Inès Garnier", Bien: "Studio meublé", Adresse: "14 rue des Tilleuls, rez-de-chaussée, 38999 Saint-Aubry", Bail: BailMeuble, Depuis: "2025-01"}, 46500, 3500)
	ajoute(Ligne{Locataire: "Le Fournil d'Anna", Bien: "Local commercial", Adresse: "2 place du Marché, 38999 Saint-Aubry", Bail: BailCommercial, Mail: "contact@fournil.exemple.fr", Accord: true, Depuis: "2025-01"}, 115000, 9000)
	ajoute(Ligne{Locataire: "M. et Mme Petit", Bien: "Maison", Adresse: "8 chemin du Lavoir, 38999 Saint-Aubry", Bail: BailVide, Mail: "famille.petit@exemple.fr", Accord: true, Depuis: "2026-04"}, 98000, 4500)
	doit := func(err error) {
		if err != nil {
			panic(err)
		}
	}
	doit(d.ChangeLoyer(1, Loyer{"2026-07", 71200, 6000}))
	d.Lignes[2].Taxes = map[int]Saisie{2026: {Fonciere: 142400, Ordures: 21900, Frais: 4900, Part: 10000, Mois: 12, Verse: 120000, Clause: true, Avant: "2027-01-31"}}
	d.Lignes[0].Taxes = map[int]Saisie{2026: {Ordures: 14800, Part: 10000, Mois: 12, Avant: "2027-01-31"}}
	paye := func(id int, mois, date string, m int64, moyen string) {
		doit(d.AjoutePaiement(Paiement{Ligne: id, Mois: mois, Date: date, Montant: m, Moyen: moyen}, "2026-12-28"))
	}
	fige := func(id int, mois, date, mode string) {
		x, _, err := d.Case(id, mois, date)
		doit(err)
		x.Mode = mode
		if mode == ParMail {
			l, _ := d.Trouve(id)
			x.Envois = []Trace{{date, l.Mail}}
		}
		doit(d.Fige(x))
	}
	for _, a := range []int{2025, 2026} {
		for m := 1; m <= 12; m++ {
			for id := 1; id <= 4; id++ {
				mois := fmt.Sprintf("%d-%02d", a, m)
				l, _ := d.Trouve(id)
				if mois == "2026-12" || !l.Occupe(mois) {
					continue
				}
				mode := ParMail
				if l.Mail == "" {
					mode = ParPDF
				}
				paye(id, mois, fmt.Sprintf("%s-%02d", mois, 2+(id*3+m)%5), l.LoyerDe(mois).Total(), "virement")
				fige(id, mois, fmt.Sprintf("%s-%02d", mois, 10+id), mode)
			}
		}
	}
	paye(1, "2026-12", "2026-12-03", 77200, "virement")
	paye(2, "2026-12", "2026-12-08", 30000, "chèque")
	paye(3, "2026-12", "2026-12-05", 124000, "virement")
	fige(3, "2026-12", "2026-12-07", ParMail)
	x, err := d.Taxe(3, 2025, Saisie{Fonciere: 138000, Ordures: 21200, Frais: 4700, Part: 10000, Mois: 12, Verse: 120000, Clause: true, Avant: "2025-11-30"}, "2025-10-20")
	doit(err)
	x.Mode, x.Envois = ParMail, []Trace{{"2025-10-20", "contact@fournil.exemple.fr"}}
	doit(d.Fige(x))
	return d
}

// Commence remplit un magasin vide avec des données toutes faites ; refusé s'il contient déjà quelque chose.
func (m *Magasin) Commence(n Donnees) error {
	return m.Change(false, func(d *Donnees) error {
		if len(d.Lignes) > 0 || d.SCI.Nom != "" {
			return fmt.Errorf("Ce dossier contient déjà des données : l'exemple n'est pas ajouté.")
		}
		*d = n
		return nil
	})
}
