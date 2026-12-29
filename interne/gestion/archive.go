package gestion

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const (
	// DossierDocuments : les PDF des documents faits.
	DossierDocuments = "Documents"
	// DossierImages : les signatures.
	DossierImages = "Images"

	tailleMax = 2 << 30 // une sauvegarde plus grosse n'est pas une sauvegarde de Bailio
)

// Archive écrit toutes les données, documents compris, dans un seul fichier zip.
func (m *Magasin) Archive(but string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	f, err := os.CreateTemp(filepath.Dir(but), ".bailio-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	z := zip.NewWriter(f)
	err = m.parcours(func(nom string) error {
		s, err := os.Open(filepath.Join(m.Dossier, filepath.FromSlash(nom)))
		if err != nil {
			return err
		}
		defer s.Close()
		w, err := z.Create(nom)
		if err != nil {
			return err
		}
		_, err = io.Copy(w, s)
		return err
	})
	if e := z.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	// Une sauvegarde qui ne se relit pas n'en est pas une
	if _, _, err := ouvreArchive(f.Name()); err != nil {
		return err
	}
	return os.Rename(f.Name(), but)
}

func (m *Magasin) parcours(f func(string) error) error {
	if err := f(fichierDonnees); err != nil {
		return err
	}
	for _, s := range []string{DossierDocuments, DossierImages} {
		err := filepath.WalkDir(filepath.Join(m.Dossier, s), func(p string, e fs.DirEntry, err error) error {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			if err != nil || !e.Type().IsRegular() || strings.HasPrefix(e.Name(), ".") {
				return err
			}
			r, err := filepath.Rel(m.Dossier, p)
			if err != nil {
				return err
			}
			return f(filepath.ToSlash(r))
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func ouvreArchive(source string) (map[string][]byte, Donnees, error) {
	var d Donnees
	z, err := zip.OpenReader(source)
	if err != nil {
		return nil, d, errors.New("Ce fichier n'est pas une sauvegarde de Bailio.")
	}
	defer z.Close()
	r, total := map[string][]byte{}, int64(0)
	for _, f := range z.File {
		n := f.Name
		if strings.HasSuffix(n, "/") {
			continue
		}
		dir, _, _ := strings.Cut(n, "/")
		if !fs.ValidPath(n) || strings.ContainsAny(n, `\:`) || path.Clean(n) != n || n != fichierDonnees && dir != DossierDocuments && dir != DossierImages {
			return nil, d, fmt.Errorf("Cette sauvegarde contient un fichier inattendu : %s.", n)
		}
		s, err := f.Open()
		if err != nil {
			return nil, d, err
		}
		b, err := io.ReadAll(io.LimitReader(s, tailleMax-total+1))
		s.Close()
		if err != nil {
			return nil, d, fmt.Errorf("Cette sauvegarde est abîmée : %w", err)
		}
		if total += int64(len(b)); total > tailleMax {
			return nil, d, errors.New("Cette sauvegarde est trop grosse.")
		}
		r[n] = b
	}
	b, ok := r[fichierDonnees]
	if !ok {
		return nil, d, errors.New("Ce fichier n'est pas une sauvegarde de Bailio.")
	}
	d, err = Lit(bytes.TrimSpace(b))
	return r, d, err
}

// Restaure remplace les données par celles d'une sauvegarde. Les données d'avant sont d'abord archivées dans
// « Sauvegardes » ; le chemin de cette archive est rendu.
func (m *Magasin) Restaure(source, instant string) (string, error) {
	fichiers, d, err := ouvreArchive(source)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(m.Dossier, dossierCopies)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	garde := filepath.Join(dir, "avant-restauration-"+instant+".zip")
	if err := m.Archive(garde); err != nil {
		return "", fmt.Errorf("Rien n'est changé, la copie des données actuelles a échoué : %w", err)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for n, b := range fichiers {
		if n == fichierDonnees {
			continue
		}
		but := filepath.Join(m.Dossier, filepath.FromSlash(n))
		if err := os.MkdirAll(filepath.Dir(but), 0o700); err != nil {
			return "", err
		}
		if err := EcrisEntier(but, b); err != nil {
			return "", err
		}
	}
	// Le fichier des données en dernier : avant lui, rien n'a changé pour Bailio
	if err := m.ecrit(d); err != nil {
		return "", err
	}
	m.d, m.avant = d, nil
	return garde, nil
}
