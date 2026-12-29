package pdf

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"bailio/interne/gestion"
)

const jour = "2026-12-28"

func signature() []byte {
	m := image.NewNRGBA(image.Rect(0, 0, 300, 90))
	for x := 20; x < 280; x++ {
		for e := 0; e < 5; e++ {
			m.Set(x, 45+e+(x%40)/2, color.NRGBA{20, 20, 90, 255})
		}
	}
	var b bytes.Buffer
	png.Encode(&b, m)
	return b.Bytes()
}

// Chaque mot du document se retrouve dans le PDF, sur une seule page. BAILIO_PDF : dossier où les garder pour les regarder.
func TestPDF(t *testing.T) {
	d := gestion.Exemple()
	quittance, _, _ := d.Case(1, "2026-12", jour)
	recu, _, _ := d.Case(2, "2026-12", jour)
	l, _ := d.Trouve(3)
	courrier, err := d.Taxe(3, 2026, l.Taxes[2026], jour)
	if err != nil {
		t.Fatal(err)
	}
	long := quittance
	long.Contenu.Destinataire = []string{"Mme Marie-Antoinette de La Rochefoucauld-Montbazon et M. Łukasz Çelik", "Résidence des Grands Cèdres Bleus, bâtiment C, escalier 4, appartement 1204", "38999 Saint-Aubry"}
	dir := os.Getenv("BAILIO_PDF")
	if dir == "" {
		dir = t.TempDir()
	}
	for nom, c := range map[string]struct {
		d gestion.Document
		i []byte
	}{"quittance": {quittance, nil}, "recu": {recu, nil}, "courrier": {courrier, nil}, "signee": {quittance, signature()}, "longue": {long, nil}} {
		b, err := Fait(c.d, c.i)
		if err != nil {
			t.Fatal(nom, err)
		}
		f := filepath.Join(dir, nom+".pdf")
		if err := os.WriteFile(f, b, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := exec.LookPath("pdftotext"); err != nil {
			t.Log("pdftotext absent : contenu non relu")
			continue
		}
		o, err := exec.Command("pdftotext", "-layout", f, "-").Output()
		if err != nil {
			t.Fatal(err)
		}
		if n := bytes.Count(o, []byte("\f")); n != 1 {
			t.Errorf("%s : %d pages", nom, n)
		}
		lu := " " + aplat(string(o)) + " "
		k := c.d.Contenu
		var s []string
		s = append(s, k.Expediteur...)
		s = append(s, k.Destinataire...)
		s = append(s, k.Titre, k.Reference, k.Lieu, k.Signataire, k.Pied)
		for _, p := range append(append([]gestion.Texte{}, k.Avant...), k.Apres...) {
			for _, m := range p {
				s = append(s, m.T)
			}
		}
		for _, r := range k.Tableau {
			s = append(s, r.Libelle, r.Valeur)
		}
		for _, x := range s {
			for _, mot := range strings.Fields(aplat(x)) {
				if !strings.Contains(lu, mot) {
					t.Errorf("%s : « %s » absent du PDF", nom, mot)
				}
			}
		}
	}
}

func aplat(s string) string { return regexp.MustCompile(`[\s\x{a0}]+`).ReplaceAllString(s, " ") }

func TestRefus(t *testing.T) {
	d := gestion.Exemple()
	b, _, _ := d.Case(4, "2026-12", jour)
	if _, err := Fait(b, nil); err == nil {
		t.Error("un brouillon ne donne pas de PDF")
	}
	q, _, _ := d.Case(1, "2026-12", jour)
	if _, err := Fait(q, []byte("<svg>")); err == nil {
		t.Error("image refusée attendue")
	}
}

// Le même document donne toujours les mêmes octets : le PDF envoyé est exactement celui qui est gardé.
func TestToujoursLeMemePDF(t *testing.T) {
	d := gestion.Exemple()
	q, _, _ := d.Case(1, "2026-12", jour)
	a, err := Fait(q, signature())
	if err != nil {
		t.Fatal(err)
	}
	for range 15 {
		if b, _ := Fait(q, signature()); !bytes.Equal(a, b) {
			t.Fatal("PDF différent")
		}
	}
}
