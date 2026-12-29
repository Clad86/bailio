// Package poste regroupe ce qui dépend de l'ordinateur : dossiers, fenêtres de choix, chiffrement du mot de
// passe, fenêtre de l'application. Windows est la cible ; ailleurs, le minimum pour développer et tester.
package poste

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// ErrDejaOuvert : une autre fenêtre de Bailio tient déjà ces données.
var ErrDejaOuvert = errors.New("Bailio est déjà ouvert.")

// aPart lance f sur un fil du système à elle seule, détruit ensuite : les fenêtres cachées que Windows y crée
// ne restent pas sans personne pour leur répondre. Elle attend f au plus d (0 : sans limite) ; au-delà, f continue
// seule et aPart ne rend pas d'erreur.
func aPart(d time.Duration, f func() error) error {
	fin := make(chan error, 1)
	go func() {
		runtime.LockOSThread() // jamais rendu : le fil disparaît avec la fonction
		fin <- f()
	}()
	var limite <-chan time.Time
	if d > 0 {
		limite = time.After(d)
	}
	select {
	case err := <-fin:
		return err
	case <-limite:
		return nil
	}
}

// DossierDonnees : à côté du programme, pour que tout se copie ensemble.
func DossierDonnees() (string, error) {
	p, err := os.Executable()
	if err != nil {
		return "", err
	}
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	return filepath.Join(filepath.Dir(p), "Données Bailio"), nil
}

// Depose écrit un fichier dans Téléchargements, sans jamais en écraser un autre. Le même fichier n'est pas doublé.
func Depose(nom string, b []byte) (string, error) {
	dir, err := telechargements()
	if err != nil {
		return "", err
	}
	return deposeDans(dir, nom, b)
}

func deposeDans(dir, nom string, b []byte) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	ext := filepath.Ext(nom)
	for i := 1; i < 1000; i++ {
		but := filepath.Join(dir, nom)
		if i > 1 {
			but = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(nom, ext), i, ext))
		}
		f, err := os.OpenFile(but, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, os.ErrExist) {
			if a, err := os.ReadFile(but); err == nil && bytes.Equal(a, b) {
				return but, nil
			}
			continue
		}
		if err != nil {
			return "", err
		}
		_, err = f.Write(b)
		if e := f.Close(); err == nil {
			err = e
		}
		return but, err
	}
	return "", errors.New("Trop de fichiers du même nom dans Téléchargements.")
}
