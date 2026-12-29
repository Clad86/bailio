package gestion

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func fabrique(t *testing.T, f map[string]string) string {
	but := filepath.Join(t.TempDir(), "s.zip")
	o, err := os.Create(but)
	doit(t, err)
	z := zip.NewWriter(o)
	for n, c := range f {
		w, err := z.Create(n)
		doit(t, err)
		w.Write([]byte(c))
	}
	doit(t, z.Close())
	doit(t, o.Close())
	return but
}

// Une sauvegarde piégée n'écrit rien hors du dossier des données.
func TestSauvegardePiegee(t *testing.T) {
	m := magasin(t)
	bon := `{"version":1}`
	for _, n := range []string{"../dehors.txt", "Documents/../../dehors.txt", "/dehors.txt", `Documents\..\..\dehors.txt`, "C:/dehors.txt", "autre.exe"} {
		if _, err := m.Restaure(fabrique(t, map[string]string{"bailio.json": bon, n: "x"}), "x"); err == nil {
			t.Errorf("acceptée : %s", n)
		}
	}
	for _, f := range []map[string]string{{"Documents/a.pdf": "x"}, {"bailio.json": "{"}, {"bailio.json": `{"version":9}`}} {
		if _, err := m.Restaure(fabrique(t, f), "x"); err == nil {
			t.Errorf("acceptée : %v", f)
		}
	}
	if len(m.Regarde().Lignes) != 4 {
		t.Error("données changées par une sauvegarde refusée")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(m.Dossier), "dehors.txt")); err == nil {
		t.Error("fichier écrit hors du dossier")
	}
}
