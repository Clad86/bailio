// Package gestion porte les données de Bailio et toutes ses règles : loyers datés, paiements,
// documents figés, taxe foncière. Il ne connaît ni l'écran, ni Windows, ni le réseau.
package gestion

// Version du format des données. Un fichier plus récent que le programme est refusé, jamais réécrit.
// La 2 ajoute la TVA : elle n'est écrite que si la TVA est réglée, pour qu'un Bailio plus ancien ne l'efface pas.
const Version = 2

// Bail : ce que la loi permet de demander au locataire en dépend.
type Bail string

const (
	BailVide       Bail = "vide"
	BailMeuble     Bail = "meuble"
	BailCommercial Bail = "commercial"
)

// Genre d'un document.
type Genre string

const (
	Quittance Genre = "quittance"
	Recu      Genre = "recu"
	Courrier  Genre = "courrier"
)

// Façon dont un document est parti.
const (
	ParMail = "Mail"
	ParPDF  = "PDF"
)

// Donnees : tout ce que Bailio garde. Montants en centimes, jours « 2026-12-28 », mois « 2026-12 » :
// sous cette forme, l'ordre des textes est celui du calendrier.
type Donnees struct {
	Version   int        `json:"version"`
	SCI       SCI        `json:"sci"`
	TVA       TVA        `json:"tva,omitzero"`
	Envoi     Envoi      `json:"envoi"`
	Lignes    []Ligne    `json:"lignes"`
	Paiements []Paiement `json:"paiements"`
	Documents []Document `json:"documents"`
	Prochain  int        `json:"prochain"` // prochain numéro de ligne ou de paiement, jamais réutilisé
}

// SCI : ce qui paraît en tête de chaque document.
type SCI struct {
	Nom       string `json:"nom"`
	Capital   string `json:"capital"`
	Siege     string `json:"siege"`
	RCS       string `json:"rcs"`
	Ville     string `json:"ville"`
	Gerant    string `json:"gerant"`
	Signature string `json:"signature"` // nom du fichier image, vide : le nom est écrit à la main
}

// TVA de la SCI, pour ses baux commerciaux. Sans période, rien n'en porte.
type TVA struct {
	Numero   string    `json:"numero,omitempty"`   // numéro de TVA intracommunautaire
	Periodes []TauxTVA `json:"periodes,omitempty"` // de la plus ancienne à la plus récente
}

// TauxTVA en vigueur à partir d'un mois, jusqu'au suivant. En centièmes de pour cent, 0 : plus de TVA.
type TauxTVA struct {
	Mois string `json:"mois"`
	Taux int64  `json:"taux"`
}

// Envoi : la boîte mail d'où partent les documents. Le mot de passe est chiffré par Windows.
type Envoi struct {
	Adresse     string `json:"adresse"`
	Serveur     string `json:"serveur"`
	Port        int    `json:"port"`
	Identifiant string `json:"identifiant"`
	Scelle      string `json:"scelle"`
	Copie       bool   `json:"copie"`
}

// Ligne du tableau : un locataire dans un bien.
type Ligne struct {
	ID        int            `json:"id"`
	Locataire string         `json:"locataire"`
	Bien      string         `json:"bien"`
	Adresse   string         `json:"adresse"`
	Bail      Bail           `json:"bail"`
	Mail      string         `json:"mail"`
	Accord    bool           `json:"accord"` // le locataire accepte de recevoir ses documents par mail
	Echeance  int            `json:"echeance"`
	Depuis    string         `json:"depuis"`
	Fin       string         `json:"fin"`
	Loyers    []Loyer        `json:"loyers"` // du plus ancien au plus récent
	Taxes     map[int]Saisie `json:"taxes,omitempty"`
}

// Loyer en vigueur à partir d'un mois, jusqu'au suivant. Hors taxes quand le loyer porte la TVA.
type Loyer struct {
	Mois    string `json:"mois"`
	Loyer   int64  `json:"loyer"`
	Charges int64  `json:"charges"`
}

// Total dû pour un mois.
func (l Loyer) Total() int64 { return l.Loyer + l.Charges }

// Paiement reçu pour un mois de loyer.
type Paiement struct {
	ID      int    `json:"id"`
	Ligne   int    `json:"ligne"`
	Mois    string `json:"mois"`
	Date    string `json:"date"`
	Montant int64  `json:"montant"`
	Moyen   string `json:"moyen"`
}

// Saisie des montants lus sur l'avis de taxe foncière. Part en centièmes de pour cent (10000 = 100 %).
type Saisie struct {
	Fonciere    int64  `json:"fonciere"`
	Ordures     int64  `json:"ordures"`
	Frais       int64  `json:"frais"`
	Part        int64  `json:"part"`
	Mois        int64  `json:"mois"`
	Verse       int64  `json:"verse"`
	Clause      bool   `json:"clause"`
	ClauseFrais bool   `json:"clauseFrais"`
	Avant       string `json:"avant"`
}

// Document fait : son contenu est une copie, plus rien ne le modifie ensuite.
type Document struct {
	Numero    string  `json:"numero"`
	Genre     Genre   `json:"genre"`
	Ligne     int     `json:"ligne"`
	Mois      string  `json:"mois,omitempty"`
	Annee     int     `json:"annee"`
	Date      string  `json:"date"`
	Locataire string  `json:"locataire"`
	Montant   int64   `json:"montant"`
	TVA       int64   `json:"tva,omitempty"` // TVA comprise dans le montant
	Mode      string  `json:"mode"`
	Envois    []Trace `json:"envois,omitempty"`
	Annule    string  `json:"annule,omitempty"` // jour de l'annulation
	Contenu   Contenu `json:"contenu"`
}

// Trace d'un envoi par mail.
type Trace struct {
	Date string `json:"date"`
	A    string `json:"a"`
}

// Contenu d'un document, le même à l'écran et dans le PDF.
type Contenu struct {
	Expediteur   []string `json:"expediteur"`
	Destinataire []string `json:"destinataire"`
	Titre        string   `json:"titre"`
	Reference    string   `json:"reference"`
	Avant        []Texte  `json:"avant"`
	Tableau      []Rang   `json:"tableau"`
	Apres        []Texte  `json:"apres"`
	Lieu         string   `json:"lieu"`
	Signataire   string   `json:"signataire"`
	Gerant       string   `json:"gerant"`
	Signature    string   `json:"signature,omitempty"`
	Tampon       *Tampon  `json:"tampon,omitempty"`
	Pied         string   `json:"pied,omitempty"`
	Brouillon    bool     `json:"brouillon,omitempty"`
	Mentions     []string `json:"mentions"`
}

// Texte : un paragraphe, en morceaux dont certains sont en gras.
type Texte []Morceau

// Morceau de paragraphe.
type Morceau struct {
	T    string `json:"t"`
	Gras bool   `json:"gras,omitempty"`
}

// Rang du tableau d'un document.
type Rang struct {
	Libelle string `json:"libelle"`
	Valeur  string `json:"valeur"`
	Total   bool   `json:"total,omitempty"`
}

// Tampon posé sur une quittance ou un reçu.
type Tampon struct {
	Texte   string `json:"texte"`
	Date    string `json:"date"`
	Partiel bool   `json:"partiel,omitempty"`
}
