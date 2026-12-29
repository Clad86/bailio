package poste

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDeposeSansEcraser(t *testing.T) {
	d := t.TempDir()
	for _, c := range []struct{ contenu, nom string }{{"a", "Q.pdf"}, {"a", "Q.pdf"}, {"b", "Q (2).pdf"}, {"b", "Q (2).pdf"}, {"c", "Q (3).pdf"}} {
		f, err := deposeDans(d, "Q.pdf", []byte(c.contenu))
		if err != nil || f != filepath.Join(d, c.nom) {
			t.Errorf("%s : %s %v", c.nom, f, err)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(d, "Q.pdf")); string(b) != "a" {
		t.Error("premier fichier écrasé")
	}
}

func TestAPart(t *testing.T) {
	rate := errors.New("raté")
	if err := aPart(time.Minute, func() error { return rate }); err != rate {
		t.Error(err)
	}
	if err := aPart(0, func() error { time.Sleep(20 * time.Millisecond); return rate }); err != rate {
		t.Error("sans limite, aPart attend la fin :", err)
	}
	bloque := make(chan struct{})
	defer close(bloque)
	debut := time.Now()
	if err := aPart(20*time.Millisecond, func() error { <-bloque; return rate }); err != nil || time.Since(debut) > 5*time.Second {
		t.Error("une ouverture qui ne finit pas retient Bailio :", err, time.Since(debut))
	}
}

func TestVerrou(t *testing.T) {
	d := t.TempDir()
	rends, err := Verrouille(d)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Verrouille(d); !errors.Is(err, ErrDejaOuvert) {
		t.Error(err)
	}
	rends()
	rends, err = Verrouille(d)
	if err != nil {
		t.Fatal(err)
	}
	rends()
}

func TestScelle(t *testing.T) {
	s, err := Scelle("mot de passe é")
	if err != nil || s == "mot de passe é" {
		t.Fatal(s, err)
	}
	if r, err := Descelle(s); r != "mot de passe é" || err != nil {
		t.Error(r, err)
	}
}
