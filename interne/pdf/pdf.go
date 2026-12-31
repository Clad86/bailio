// Package pdf met un document en page, au format A4.
package pdf

import (
	"bytes"
	"errors"
	"net/http"
	"strings"
	"time"

	"bailio/interne/gestion"
	"bailio/interne/polices"

	"codeberg.org/go-pdf/fpdf"
)

const (
	marge   = 24.0
	largeur = 210 - 2*marge
	ligne   = 5.4
)

// Fait le PDF d'un document. image : la signature scannée (PNG ou JPEG), ou rien.
func Fait(doc gestion.Document, image []byte) ([]byte, error) {
	c := doc.Contenu
	if c.Brouillon {
		return nil, errors.New("Un brouillon ne donne pas de PDF.")
	}
	p := fpdf.New("P", "mm", "A4", "")
	p.AddUTF8FontFromBytes("texte", "", bytes.Clone(polices.Texte))
	p.AddUTF8FontFromBytes("texte", "B", bytes.Clone(polices.Gras))
	p.AddUTF8FontFromBytes("main", "", bytes.Clone(polices.Signature))
	p.SetMargins(marge, 22, marge)
	p.SetAutoPageBreak(true, 18)
	p.SetTitle(c.Titre+", "+doc.Locataire, true)
	p.SetAuthor(c.Expediteur[0], true)
	p.SetCreator("Bailio", true)
	p.SetLang("fr-FR")
	p.SetCatalogSort(true) // même document, mêmes octets
	if t, err := time.Parse("2006-01-02", doc.Date); err == nil {
		p.SetCreationDate(t)
		p.SetModificationDate(t)
	}
	p.AddPage()
	encre := func() { p.SetTextColor(27, 26, 48) }
	bleu := func() { p.SetTextColor(39, 52, 139) }
	encre()

	for i, s := range c.Expediteur {
		police(p, i == 0, 10)
		p.MultiCell(largeur, 4.8, s, "", "L", false)
	}
	p.SetY(p.GetY() + 9)
	for i, s := range c.Destinataire {
		police(p, i == 0, 11)
		p.SetX(112)
		p.MultiCell(210-marge-112, ligne, s, "", "L", false)
	}
	p.SetY(p.GetY() + 13)
	police(p, true, 18)
	bleu()
	p.MultiCell(largeur, 8, c.Titre, "", "L", false)
	encre()
	police(p, false, 10.5)
	p.SetY(p.GetY() + 2)
	p.MultiCell(largeur, ligne, c.Reference, "", "L", false)

	paragraphes(p, c.Avant)
	p.SetY(p.GetY() + 5)
	p.SetDrawColor(207, 203, 224)
	for _, r := range c.Tableau {
		if p.GetY() > 262 {
			p.AddPage()
		}
		y := p.GetY()
		if r.Total {
			p.SetDrawColor(39, 52, 139)
			p.SetLineWidth(0.5)
		} else {
			p.SetDrawColor(207, 203, 224)
			p.SetLineWidth(0.2)
		}
		p.Line(marge, y, 210-marge, y)
		police(p, r.Total, 10.5)
		p.SetXY(marge, y+1.6)
		p.CellFormat(largeur-42, ligne, r.Libelle, "", 0, "L", false, 0, "")
		p.CellFormat(42, ligne, r.Valeur, "", 0, "R", false, 0, "")
		p.SetXY(marge, y+ligne+3.2)
	}
	paragraphes(p, c.Apres)

	// La signature et son tampon ne se séparent pas de « Fait à… »
	if p.GetY() > 225 {
		p.AddPage()
	}
	p.SetY(p.GetY() + 7)
	police(p, false, 10.5)
	haut := p.GetY()
	p.MultiCell(largeur, ligne, c.Lieu, "", "L", false)
	p.MultiCell(largeur, ligne, c.Signataire, "", "L", false)
	y := p.GetY() + 1
	if len(image) > 0 {
		genre, err := GenreImage(image)
		if err != nil {
			return nil, err
		}
		o := fpdf.ImageOptions{ImageType: genre}
		if i := p.RegisterImageOptionsReader("signature", o, bytes.NewReader(image)); i != nil && p.Ok() {
			w, h := i.Extent()
			k := min(62/w, 24/h)
			p.ImageOptions("signature", marge, y+1, w*k, h*k, false, o, 0, "")
		}
	} else {
		p.SetFont("main", "", 27)
		bleu()
		p.SetXY(marge, y)
		p.CellFormat(100, 14, c.Gerant, "", 0, "L", false, 0, "")
		encre()
	}
	p.SetY(y + 27)
	if c.Pied != "" {
		p.SetDrawColor(207, 203, 224)
		p.SetLineWidth(0.2)
		p.Line(marge, p.GetY(), 210-marge, p.GetY())
		p.SetY(p.GetY() + 2.5)
		police(p, false, 9)
		p.SetTextColor(85, 83, 107)
		p.MultiCell(largeur, 4.4, c.Pied, "", "L", false)
	}
	// En dernier : le tampon tourne la page, rien ne doit s'écrire après lui
	if c.Tampon != nil {
		tampon(p, *c.Tampon, 210-marge-41, haut+11)
	}
	var b bytes.Buffer
	if err := p.Output(&b); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func police(p *fpdf.Fpdf, gras bool, taille float64) {
	s := ""
	if gras {
		s = "B"
	}
	p.SetFont("texte", s, taille)
}

func paragraphes(p *fpdf.Fpdf, l []gestion.Texte) {
	for _, t := range l {
		p.SetXY(marge, p.GetY()+3.5)
		for _, m := range t {
			police(p, m.Gras, 10.5)
			p.Write(ligne, m.T)
		}
		p.Ln(ligne)
	}
}

func tampon(p *fpdf.Fpdf, t gestion.Tampon, x, y float64) {
	r, v, b, taille := 29, 122, 67, 16.0
	if t.Partiel {
		r, v, b, taille = 138, 101, 0, 12.5
	}
	p.TransformBegin()
	p.TransformRotate(9, x+20, y+8)
	p.SetAlpha(0.85, "Normal")
	p.SetDrawColor(r, v, b)
	p.SetTextColor(r, v, b)
	p.SetLineWidth(0.8)
	p.RoundedRect(x, y, 40, 16, 2, "1234", "D")
	police(p, true, taille)
	p.SetXY(x, y+2)
	p.CellFormat(40, 7, t.Texte, "", 0, "C", false, 0, "")
	police(p, true, 9.5)
	p.SetXY(x, y+8.8)
	p.CellFormat(40, 5, t.Date, "", 0, "C", false, 0, "")
	p.SetAlpha(1, "Normal")
	p.TransformEnd()
	p.SetTextColor(27, 26, 48)
}

// GenreImage reconnaît une image de signature à son contenu, pas à son nom.
func GenreImage(b []byte) (string, error) {
	switch t := http.DetectContentType(b); {
	case strings.HasPrefix(t, "image/png"):
		return "PNG", nil
	case strings.HasPrefix(t, "image/jpeg"):
		return "JPG", nil
	}
	return "", errors.New("La signature doit être une image PNG ou JPEG.")
}

// Essaie met l'image dans un document : une image abîmée se refuse au choix, pas le jour de l'envoi.
func Essaie(image []byte) error {
	_, err := Fait(gestion.Document{Contenu: gestion.Contenu{Expediteur: []string{""}}}, image)
	if err != nil {
		return errors.New("Cette image de signature ne se lit pas. Essayer un PNG ou un JPEG simple.")
	}
	return nil
}
