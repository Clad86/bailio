package serveur

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"bailio/interne/courriel"
	"bailio/interne/gestion"
	"bailio/interne/pdf"

	"golang.org/x/text/unicode/norm"
)

type rien struct{}

// source désigne un document : par son numéro, par la case du tableau, ou par l'année de taxe foncière.
type source struct {
	Numero string          `json:"numero"`
	Ligne  int             `json:"ligne"`
	Mois   string          `json:"mois"`
	Annee  int             `json:"annee"`
	Saisie *gestion.Saisie `json:"saisie"`
}

const petit = 64 << 10

func (s *Serveur) gestes() {
	type ligne struct {
		gestion.Ligne
		Loyer   int64 `json:"loyer"`
		Charges int64 `json:"charges"`
	}
	geste(s, "ligne", petit, func(_ context.Context, l ligne) (reponse, error) {
		id := l.ID
		return reponse{"id": &id}, s.m.Change(false, func(d *gestion.Donnees) error {
			if l.ID != 0 {
				return d.ModifieLigne(l.Ligne)
			}
			n, err := d.AjouteLigne(l.Ligne, l.Loyer, l.Charges)
			if err == nil {
				id = n.ID
			}
			return err
		})
	})
	type un struct {
		ID int `json:"id"`
	}
	geste(s, "ligne/supprimer", petit, func(_ context.Context, x un) (reponse, error) {
		return nil, s.m.Change(true, func(d *gestion.Donnees) error { return d.SupprimeLigne(x.ID) })
	})
	type loyer struct {
		gestion.Loyer
		Ligne int `json:"ligne"`
	}
	geste(s, "loyer", petit, func(_ context.Context, x loyer) (reponse, error) {
		return nil, s.m.Change(false, func(d *gestion.Donnees) error { return d.ChangeLoyer(x.Ligne, x.Loyer) })
	})
	type tva struct {
		gestion.TauxTVA
		Numero string `json:"numero"`
	}
	geste(s, "tva", petit, func(_ context.Context, x tva) (reponse, error) {
		return nil, s.m.Change(false, func(d *gestion.Donnees) error { return d.RegleTVA(x.Numero, x.TauxTVA) })
	})
	geste(s, "tva/retirer", petit, func(_ context.Context, x tva) (reponse, error) {
		return nil, s.m.Change(true, func(d *gestion.Donnees) error { return d.RetireTVA(x.Mois) })
	})
	geste(s, "loyer/retirer", petit, func(_ context.Context, x loyer) (reponse, error) {
		return nil, s.m.Change(true, func(d *gestion.Donnees) error { return d.RetireLoyer(x.Ligne, x.Mois) })
	})
	geste(s, "paiement", petit, func(_ context.Context, p gestion.Paiement) (reponse, error) {
		return nil, s.m.Change(false, func(d *gestion.Donnees) error { return d.AjoutePaiement(p, s.m.Jour()) })
	})
	geste(s, "paiement/supprimer", petit, func(_ context.Context, x un) (reponse, error) {
		return nil, s.m.Change(true, func(d *gestion.Donnees) error { return d.SupprimePaiement(x.ID) })
	})
	geste(s, "annuler", petit, func(context.Context, rien) (reponse, error) { return nil, s.m.Annule() })

	geste(s, "document", petit, func(_ context.Context, x source) (reponse, error) {
		d := s.m.Regarde()
		doc, fait, err := s.trouve(&d, x)
		if errors.Is(err, gestion.ErrRien) {
			return reponse{"document": doc, "rien": true}, nil
		}
		return reponse{"document": doc, "fait": fait}, err
	})
	geste(s, "taxe", petit, func(_ context.Context, x source) (reponse, error) {
		if x.Saisie == nil {
			return nil, errors.New("Demande incomplète.")
		}
		return nil, s.m.Change(false, func(d *gestion.Donnees) error { return d.GardeSaisie(x.Ligne, x.Annee, *x.Saisie) })
	})
	geste(s, "document/annuler", petit, func(_ context.Context, x source) (reponse, error) {
		return nil, s.m.Change(true, func(d *gestion.Donnees) error { return d.AnnuleDocument(x.Numero, s.m.Jour()) })
	})
	geste(s, "document/pdf", petit, func(_ context.Context, x source) (reponse, error) {
		doc, b, err := s.fige(x, gestion.ParPDF, "")
		if err != nil {
			return nil, err
		}
		but, err := s.p.Depose(nomFichier(doc), b)
		if err != nil {
			return nil, fmt.Errorf("Le PDF n'a pas pu être enregistré dans Téléchargements : %w", err)
		}
		s.depose.Store(but)
		return reponse{"numero": doc.Numero, "fichier": filepath.Base(but)}, nil
	})
	type envoi struct {
		source
		Objet string `json:"objet"`
		Texte string `json:"texte"`
	}
	geste(s, "document/mail", petit, func(ctx context.Context, x envoi) (reponse, error) {
		return s.envoie(ctx, x.source, x.Objet, x.Texte)
	})
	type ouvrir struct {
		Quoi string `json:"quoi"`
	}
	geste(s, "ouvrir", petit, func(_ context.Context, x ouvrir) (reponse, error) {
		f := s.depose.Load().(string)
		switch {
		case x.Quoi == "donnees":
			return nil, s.p.Ouvre(s.m.Dossier)
		case x.Quoi == "fichier" && f != "":
			return nil, s.p.Ouvre(f)
		case x.Quoi == "place" && f != "":
			return nil, s.p.Montre(f)
		}
		return nil, errors.New("Rien à ouvrir.")
	})

	geste(s, "sci", petit, func(_ context.Context, x gestion.SCI) (reponse, error) {
		return nil, s.m.Change(false, func(d *gestion.Donnees) error {
			x.Signature = d.SCI.Signature
			for _, c := range []*string{&x.Nom, &x.Capital, &x.Siege, &x.RCS, &x.Ville, &x.Gerant} {
				*c = strings.Join(strings.Fields(*c), " ")
			}
			d.SCI = x
			return nil
		})
	})
	type image struct {
		Image []byte `json:"image"`
	}
	geste(s, "signature", 6<<20, func(_ context.Context, x image) (reponse, error) { return nil, s.signe(x.Image) })
	type boite struct {
		gestion.Envoi
		MotDePasse string `json:"motDePasse"`
	}
	geste(s, "boite", petit, func(ctx context.Context, x boite) (reponse, error) {
		return nil, s.regleBoite(ctx, x.Envoi, x.MotDePasse)
	})
	geste(s, "boite/oublier", petit, func(context.Context, rien) (reponse, error) {
		return nil, s.m.Change(false, func(d *gestion.Donnees) error { d.Envoi = gestion.Envoi{Copie: true}; return nil })
	})

	geste(s, "sauvegarde", petit, func(context.Context, rien) (reponse, error) {
		but, err := s.p.ChoisitOuEnregistrer("Copier les données de Bailio", "Bailio-sauvegarde-"+s.m.Jour()+".zip")
		if err != nil || but == "" {
			return reponse{"fichier": ""}, err
		}
		if err := s.m.Archive(but); err != nil {
			return nil, fmt.Errorf("La copie a échoué : %w", err)
		}
		s.depose.Store(but)
		return reponse{"fichier": filepath.Base(but)}, nil
	})
	geste(s, "restauration", petit, func(context.Context, rien) (reponse, error) {
		de, err := s.p.ChoisitFichier("Reprendre une sauvegarde de Bailio")
		if err != nil || de == "" {
			return reponse{"fichier": ""}, err
		}
		garde, err := s.m.Restaure(de, time.Now().Format("2006-01-02-150405"))
		if err != nil {
			return nil, err
		}
		return reponse{"fichier": filepath.Base(de), "garde": filepath.Base(garde)}, nil
	})
}

func (s *Serveur) trouve(d *gestion.Donnees, x source) (gestion.Document, bool, error) {
	switch {
	case x.Numero != "":
		doc, err := d.DocumentDe(x.Numero)
		if err != nil {
			return gestion.Document{}, false, err
		}
		return *doc, true, nil
	case x.Mois != "":
		return d.Case(x.Ligne, x.Mois, s.m.Jour())
	case x.Saisie != nil:
		doc, err := d.Taxe(x.Ligne, x.Annee, *x.Saisie, s.m.Jour())
		return doc, false, err
	}
	if doc := d.CourrierDe(x.Ligne, x.Annee); doc != nil {
		return *doc, true, nil
	}
	return gestion.Document{}, false, errors.New("Ce document n'existe pas.")
}

func (s *Serveur) cheminPDF(doc gestion.Document) string {
	return filepath.Join(s.m.Dossier, gestion.DossierDocuments, fmt.Sprint(doc.Annee), doc.Numero+".pdf")
}

func (s *Serveur) image(nom string) ([]byte, error) {
	if nom == "" {
		return nil, nil
	}
	if filepath.Base(nom) != nom {
		return nil, errors.New("Image de signature introuvable.")
	}
	b, err := os.ReadFile(filepath.Join(s.m.Dossier, gestion.DossierImages, nom))
	if err != nil {
		return nil, errors.New("L'image de la signature est introuvable : la choisir à nouveau dans « La SCI ».")
	}
	return b, nil
}

// pdf rend le PDF gardé d'un document fait, ou le fabrique à partir de son contenu figé.
func (s *Serveur) pdf(doc gestion.Document, fait bool) ([]byte, error) {
	if fait {
		if b, err := os.ReadFile(s.cheminPDF(doc)); err == nil && len(b) > 0 {
			return b, nil
		} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}
	i, err := s.image(doc.Contenu.Signature)
	if err != nil {
		return nil, err
	}
	return pdf.Fait(doc, i)
}

// fige garde le document et son PDF. Un document déjà fait est rendu tel quel ; a : l'adresse d'un envoi réussi.
func (s *Serveur) fige(x source, mode, a string) (doc gestion.Document, b []byte, err error) {
	d := s.m.Regarde()
	doc, fait, err := s.trouve(&d, x)
	if err != nil {
		return doc, nil, err
	}
	if !fait {
		if err := d.Fige(doc); err != nil { // sur la copie : seulement pour connaître un refus avant d'écrire
			return doc, nil, err
		}
	}
	if b, err = s.pdf(doc, fait); err != nil {
		return doc, nil, err
	}
	f := s.cheminPDF(doc)
	if _, e := os.Stat(f); e != nil {
		if err := os.MkdirAll(filepath.Dir(f), 0o700); err != nil {
			return doc, nil, err
		}
		if err := gestion.EcrisEntier(f, b); err != nil {
			return doc, nil, fmt.Errorf("Le document n'a pas pu être gardé : %w", err)
		}
	}
	if fait && a == "" {
		return doc, b, nil
	}
	err = s.m.Change(false, func(d *gestion.Donnees) error {
		if !fait {
			doc.Mode = mode
			if err := d.Fige(doc); err != nil {
				return err
			}
			if x.Saisie != nil {
				if err := d.GardeSaisie(x.Ligne, x.Annee, *x.Saisie); err != nil {
					return err
				}
			}
		}
		n, err := d.DocumentDe(doc.Numero)
		if err != nil {
			return err
		}
		if a != "" {
			n.Mode = gestion.ParMail
			n.Envois = append(n.Envois, gestion.Trace{Date: s.m.Jour(), A: a})
		}
		doc = *n
		return nil
	})
	return doc, b, err
}

func (s *Serveur) envoie(ctx context.Context, x source, objet, texte string) (reponse, error) {
	d := s.m.Regarde()
	doc, fait, err := s.trouve(&d, x)
	if err != nil {
		return nil, err
	}
	if doc.Annule != "" {
		return nil, errors.New("Ce document est annulé : il ne s'envoie plus.")
	}
	l, err := d.Trouve(doc.Ligne)
	if err != nil {
		return nil, errors.New("La ligne de ce document est supprimée : récupérer le PDF pour l'envoyer soi-même.")
	}
	if l.Mail == "" || !l.Accord {
		return nil, errors.New("Il faut le mail du locataire et son accord pour l'envoi par mail.")
	}
	if strings.TrimSpace(objet) == "" || strings.TrimSpace(texte) == "" {
		return nil, errors.New("Le message ou son objet est vide.")
	}
	if d.Envoi.Scelle == "" {
		return nil, errors.New("La boîte mail de la SCI n'est pas réglée.")
	}
	mot, err := s.p.Descelle(d.Envoi.Scelle)
	if err != nil {
		return nil, err
	}
	if !fait {
		if err := d.Fige(doc); err != nil {
			return nil, err
		}
	}
	b, err := s.pdf(doc, fait)
	if err != nil {
		return nil, err
	}
	if err := s.p.Envoie(ctx, boiteDe(d, d.Envoi, mot), courriel.Message{A: l.Mail, Objet: objet, Texte: texte, Fichier: nomFichier(doc), PDF: b}); err != nil {
		return nil, err
	}
	if doc, _, err = s.fige(x, gestion.ParMail, l.Mail); err != nil {
		return nil, fmt.Errorf("Le mail est bien parti, mais Bailio n'a pas pu le noter : %w", err)
	}
	return reponse{"numero": doc.Numero, "a": l.Mail}, nil
}

func boiteDe(d gestion.Donnees, e gestion.Envoi, mot string) courriel.Boite {
	return courriel.Boite{Nom: d.SCI.Nom, Adresse: e.Adresse, Serveur: e.Serveur, Port: e.Port, Identifiant: e.Identifiant, MotDePasse: mot, Copie: e.Copie}
}

// regleBoite n'enregistre un réglage qu'après avoir vraiment envoyé un message d'essai à la SCI elle-même.
func (s *Serveur) regleBoite(ctx context.Context, e gestion.Envoi, mot string) error {
	d := s.m.Regarde()
	e.Adresse, e.Serveur, e.Identifiant = strings.TrimSpace(e.Adresse), strings.ToLower(strings.TrimSpace(e.Serveur)), strings.TrimSpace(e.Identifiant)
	if e.Identifiant == "" {
		e.Identifiant = e.Adresse
	}
	if e.Adresse == "" || e.Serveur == "" || e.Port < 1 || e.Port > 65535 {
		return errors.New("Il manque l'adresse, le serveur ou le port.")
	}
	if mot == "" {
		// Le mot de passe déjà gardé ne repart jamais vers un autre serveur
		if d.Envoi.Scelle == "" || d.Envoi.Serveur != e.Serveur || d.Envoi.Identifiant != e.Identifiant {
			return errors.New("Il manque le mot de passe de la boîte mail.")
		}
		var err error
		if mot, err = s.p.Descelle(d.Envoi.Scelle); err != nil {
			return err
		}
	}
	b := boiteDe(d, e, mot)
	b.Copie = false
	if err := s.p.Envoie(ctx, b, courriel.Message{A: e.Adresse, Objet: "Bailio est prêt à envoyer", Texte: "Bonjour,\n\nCe message confirme que Bailio peut envoyer les quittances depuis cette boîte mail.\n"}); err != nil {
		return err
	}
	x, err := s.p.Scelle(mot)
	if err != nil {
		return fmt.Errorf("Le mot de passe n'a pas pu être protégé : %w", err)
	}
	e.Scelle = x
	return s.m.Change(false, func(d *gestion.Donnees) error { d.Envoi = e; return nil })
}

// signe garde l'image de la signature (ou la retire). Les documents déjà faits gardent la leur.
func (s *Serveur) signe(b []byte) error {
	nom := ""
	if len(b) > 0 {
		g, err := pdf.GenreImage(b)
		if err != nil {
			return err
		}
		h := sha256.Sum256(b)
		nom = "signature-" + hex.EncodeToString(h[:6]) + "." + strings.ToLower(g)
		if err := pdf.Essaie(b); err != nil {
			return err
		}
		dir := filepath.Join(s.m.Dossier, gestion.DossierImages)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
		if err := gestion.EcrisEntier(filepath.Join(dir, nom), b); err != nil {
			return err
		}
	}
	return s.m.Change(false, func(d *gestion.Donnees) error { d.SCI.Signature = nom; return nil })
}

func (s *Serveur) voitSignature(w http.ResponseWriter, r *http.Request) {
	nom := r.URL.Query().Get("nom")
	b, err := s.image(nom)
	if err != nil || len(b) == 0 {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", http.DetectContentType(b))
	w.Write(b)
}

// nomFichier : « Quittance-2026-12-Karim-Lefort.pdf », sans accent ni signe gênant pour une messagerie.
func nomFichier(d gestion.Document) string {
	g := map[gestion.Genre]string{gestion.Quittance: "Quittance", gestion.Recu: "Recu", gestion.Courrier: "Taxe-fonciere"}[d.Genre]
	p := d.Mois
	if p == "" {
		p = fmt.Sprint(d.Annee)
	}
	var mots []string
	for _, m := range strings.FieldsFunc(norm.NFD.String(d.Locataire), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.Is(unicode.Mn, r) }) {
		m = strings.Map(func(r rune) rune {
			if r > unicode.MaxASCII {
				return -1
			}
			return r
		}, m)
		switch strings.ToLower(m) {
		case "", "m", "mme", "mlle", "et":
		default:
			mots = append(mots, m)
		}
	}
	n := strings.Join(append([]string{g, p}, mots...), "-")
	if len(n) > 80 {
		n = strings.TrimRight(n[:80], "-")
	}
	return n + ".pdf"
}
