package gestion

import (
	"fmt"
	"sort"
	"strconv"
)

// Vue : ce que l'écran montre, déjà calculé. L'écran n'applique aucune règle lui-même.
type Vue struct {
	Jour      string     `json:"jour"`
	Mois      string     `json:"mois"`
	AnMin     int        `json:"anMin"`
	AnMax     int        `json:"anMax"`
	SCI       SCI        `json:"sci"`
	TVA       TVA        `json:"tva"`
	Manque    []string   `json:"manque"`
	Envoi     VueEnvoi   `json:"envoi"`
	Moyens    []string   `json:"moyens"`
	Lignes    []VueLigne `json:"lignes"`
	Documents []VueDoc   `json:"documents"`
	Affaires  []Affaire  `json:"affaires"`
}

// VueEnvoi : la boîte d'envoi, sans son mot de passe.
type VueEnvoi struct {
	Adresse     string `json:"adresse"`
	Serveur     string `json:"serveur"`
	Port        int    `json:"port"`
	Identifiant string `json:"identifiant"`
	Copie       bool   `json:"copie"`
	Pret        bool   `json:"pret"`
}

// VueLigne : une ligne du tableau, avec chacun de ses mois.
type VueLigne struct {
	Ligne
	Libre  string             `json:"libre"`
	Loyers []VueLoyer         `json:"loyers"`
	Cases  map[string]VueCase `json:"cases"`
	Avis   map[int]VueAvis    `json:"avis"`
	Taxes  map[int]Saisie     `json:"taxes,omitempty"`
	Taux   []TauxTVA          `json:"taux"` // vide : la ligne ne porte pas la TVA
}

// VueLoyer : une période de loyer et le nombre de quittances qui la figent.
type VueLoyer struct {
	Loyer
	Quittances int  `json:"quittances"`
	Retirable  bool `json:"retirable"`
}

// VueCase : un mois d'une ligne.
type VueCase struct {
	Etat      Etat       `json:"etat"`
	Du        int64      `json:"du"`
	Recu      int64      `json:"recu"`
	TVA       int64      `json:"tva"`     // comprise dans le dû
	RecuTVA   int64      `json:"recuTva"` // comprise dans le reçu
	Quittance bool       `json:"quittance"`
	Nouveau   bool       `json:"nouveau"`
	Paiements []Paiement `json:"paiements"`
}

// VueAvis : la taxe foncière d'une année.
type VueAvis struct {
	Fait  bool  `json:"fait"`
	Reste int64 `json:"reste"`
}

// VueDoc : un document de la liste, sans son contenu.
type VueDoc struct {
	Numero    string `json:"numero"`
	Genre     Genre  `json:"genre"`
	Ligne     int    `json:"ligne"`
	Mois      string `json:"mois"`
	Annee     int    `json:"annee"`
	Date      string `json:"date"`
	Locataire string `json:"locataire"`
	Montant   int64  `json:"montant"`
	TVA       int64  `json:"tva"`
	Mode      string `json:"mode"`
	Annule    string `json:"annule"`
}

// Affaire : une chose à faire, la plus pressée d'abord.
type Affaire struct {
	Etat      string `json:"etat"` // retard, partiel, paye (quittance à envoyer), taxe
	Ligne     int    `json:"ligne"`
	Mois      string `json:"mois,omitempty"`
	Annee     int    `json:"annee,omitempty"`
	Locataire string `json:"locataire"`
	Du        int64  `json:"du"`
	Recu      int64  `json:"recu"`
	TVA       int64  `json:"tva"`
	Nombre    int    `json:"nombre,omitempty"`
}

// Vue calcule tout ce que l'écran montre, pour le jour donné.
func (d *Donnees) Vue(jour string) Vue {
	v := Vue{Jour: jour, Mois: jour[:7], SCI: d.SCI, TVA: d.TVA, Manque: d.SCI.Manque(), Moyens: Moyens,
		Envoi:  VueEnvoi{d.Envoi.Adresse, d.Envoi.Serveur, d.Envoi.Port, d.Envoi.Identifiant, d.Envoi.Copie, d.Envoi.Scelle != ""},
		Lignes: []VueLigne{}, Documents: []VueDoc{}, Affaires: []Affaire{}}
	an, _ := strconv.Atoi(jour[:4])
	v.AnMin, v.AnMax = an, an+1
	for _, l := range d.Lignes {
		if a, _ := strconv.Atoi(l.Depuis[:4]); a < v.AnMin {
			v.AnMin = a
		} else if a > v.AnMax {
			v.AnMax = a
		}
	}
	taxes := map[int][]*Ligne{}
	for i := range d.Lignes {
		l := &d.Lignes[i]
		x := VueLigne{Ligne: *l, Libre: d.Libre(l), Cases: map[string]VueCase{}, Avis: map[int]VueAvis{}, Taxes: map[int]Saisie{}, Loyers: []VueLoyer{}, Taux: []TauxTVA{}}
		if l.Bail == BailCommercial {
			x.Taux = append(x.Taux, d.TVA.Periodes...)
		}
		for j, y := range l.Loyers {
			w := VueLoyer{Loyer: y, Retirable: j > 0 && y.Mois >= x.Libre}
			for _, doc := range d.Documents {
				if doc.Ligne == l.ID && doc.Genre == Quittance && doc.Annule == "" && l.LoyerDe(doc.Mois).Mois == y.Mois {
					w.Quittances++
				}
			}
			x.Loyers = append(x.Loyers, w)
		}
		for a := v.AnMin; a <= v.AnMax; a++ {
			for m := 1; m <= 12; m++ {
				mois := fmt.Sprintf("%d-%02d", a, m)
				e := d.EtatDe(l, mois, jour)
				if e == Vide {
					continue
				}
				du, tva := d.Du(l, mois)
				c := VueCase{Etat: e, Du: du, TVA: tva, Recu: d.RecuDe(l.ID, mois), Quittance: d.QuittanceDe(l.ID, mois) != nil, Paiements: d.PaiementsDe(l.ID, mois)}
				c.Nouveau = mois != l.Depuis && l.LoyerDe(mois).Mois == mois
				c.RecuTVA = part(c.Recu, c.TVA, c.Du)
				x.Cases[mois] = c
				if e == Retard || e == Partiel || e == Paye && !c.Quittance {
					v.Affaires = append(v.Affaires, Affaire{Etat: string(e), Ligne: l.ID, Mois: mois, Locataire: l.Locataire, Du: c.Du, Recu: c.Recu, TVA: c.TVA})
				}
			}
			if l.occupeAnnee(a) {
				s := VueAvis{}
				if doc := d.CourrierDe(l.ID, a); doc != nil {
					s = VueAvis{true, doc.Montant}
				} else if a == an && jour[5:7] >= "09" {
					// Les avis arrivent fin août : pas de rappel avant
					taxes[a] = append(taxes[a], l)
				}
				x.Avis[a], x.Taxes[a] = s, l.SaisieDe(a, jour)
			}
		}
		v.Lignes = append(v.Lignes, x)
	}
	if t := taxes[an]; len(t) > 0 {
		v.Affaires = append(v.Affaires, Affaire{Etat: "taxe", Ligne: t[0].ID, Annee: an, Nombre: len(t)})
	}
	rang := map[string]int{"retard": 0, "partiel": 1, "paye": 2, "taxe": 3}
	sort.SliceStable(v.Affaires, func(i, j int) bool {
		a, b := v.Affaires[i], v.Affaires[j]
		if rang[a.Etat] != rang[b.Etat] {
			return rang[a.Etat] < rang[b.Etat]
		}
		return a.Mois < b.Mois
	})
	for i := len(d.Documents) - 1; i >= 0; i-- {
		x := d.Documents[i]
		v.Documents = append(v.Documents, VueDoc{x.Numero, x.Genre, x.Ligne, x.Mois, x.Annee, x.Date, x.Locataire, x.Montant, x.TVA, x.Mode, x.Annule})
	}
	sort.SliceStable(v.Documents, func(i, j int) bool { return v.Documents[i].Date > v.Documents[j].Date })
	return v
}
