//go:build !windows

package poste

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

func telechargements() (string, error) {
	if d := os.Getenv("BAILIO_TELECHARGEMENTS"); d != "" {
		return d, nil
	}
	h, err := os.UserHomeDir()
	return filepath.Join(h, "Téléchargements"), err
}

// Ouvre et Montre ne font rien hors de Windows.
func Ouvre(string) error { return nil }

// Montre un fichier dans son dossier.
func Montre(string) error { return nil }

// ChoisitOuEnregistrer : hors de Windows, le dossier des essais.
func ChoisitOuEnregistrer(_, nom string) (string, error) {
	d, err := telechargements()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, nom), os.MkdirAll(d, 0o755)
}

// ChoisitFichier : hors de Windows, le fichier donné par les essais.
func ChoisitFichier(string) (string, error) { return os.Getenv("BAILIO_FICHIER"), nil }

// Scelle : hors de Windows, le texte est seulement codé. Bailio n'est livré que pour Windows.
func Scelle(s string) (string, error) { return base64.StdEncoding.EncodeToString([]byte(s)), nil }

// Descelle relit un texte codé par Scelle.
func Descelle(s string) (string, error) {
	b, err := base64.StdEncoding.DecodeString(s)
	return string(b), err
}

// Verrouille empêche deux programmes d'écrire dans le même dossier.
func Verrouille(dossier string) (func(), error) {
	f, err := os.OpenFile(filepath.Join(dossier, "ouvert"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, ErrDejaOuvert
		}
		return nil, err
	}
	return func() { f.Close() }, nil
}

// Rappelle : pas de fenêtre à rappeler hors de Windows.
func Rappelle() bool { return false }

// Annonce écrit le message dans le terminal.
func Annonce(texte string) { fmt.Fprintln(os.Stderr, texte) }

// Fenetre : pas de fenêtre hors de Windows.
func Fenetre(string) bool { return false }

// Cache : hors de Windows, il n'y a pas de fenêtre.
func Cache() {}
