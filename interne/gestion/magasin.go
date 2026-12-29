package gestion

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

const (
	fichierDonnees = "bailio.json"
	dossierCopies  = "Sauvegardes"
	copiesGardees  = 30
)

// Magasin garde les données dans un dossier : un fichier lisible, écrit en entier ou pas du tout.
type Magasin struct {
	mu      sync.Mutex
	Dossier string
	d       Donnees
	avant   *Donnees // pour « Annuler », jusqu'au geste suivant
	Jour    func() string
}

// Ouvre lit les données du dossier, ou en commence de nouvelles s'il n'y en a pas.
func Ouvre(dossier string, jour func() string) (*Magasin, error) {
	m := &Magasin{Dossier: dossier, Jour: jour}
	if err := os.MkdirAll(dossier, 0o700); err != nil {
		return nil, fmt.Errorf("Bailio ne peut pas écrire ici : %w", err)
	}
	b, err := os.ReadFile(filepath.Join(dossier, fichierDonnees))
	if errors.Is(err, fs.ErrNotExist) {
		m.d = Donnees{Version: 1, Envoi: Envoi{Copie: true}}
		return m, m.ecrit(m.d)
	}
	if err != nil {
		return nil, err
	}
	m.d, err = Lit(b)
	return m, err
}

// Lit et contrôle un fichier de données.
func Lit(b []byte) (Donnees, error) {
	var d Donnees
	if err := json.Unmarshal(b, &d); err != nil {
		return d, fmt.Errorf("le fichier des données est abîmé (%w)", err)
	}
	if d.Version < 1 || d.Version > Version {
		return d, fmt.Errorf("ces données viennent d'une version plus récente de Bailio")
	}
	for i := range d.Lignes {
		if len(d.Lignes[i].Loyers) == 0 {
			return d, fmt.Errorf("la ligne « %s » n'a pas de loyer", d.Lignes[i].Locataire)
		}
	}
	return d, nil
}

func copie(d Donnees) Donnees {
	b, err := json.Marshal(d)
	if err != nil {
		panic(err)
	}
	var n Donnees
	if err := json.Unmarshal(b, &n); err != nil {
		panic(err)
	}
	return n
}

// Regarde donne une copie des données, que l'appelant peut lire sans verrou.
func (m *Magasin) Regarde() Donnees {
	m.mu.Lock()
	defer m.mu.Unlock()
	return copie(m.d)
}

// Change applique un geste : tout est écrit, ou rien ne change. annulable : « Annuler » peut le défaire.
func (m *Magasin) Change(annulable bool, f func(*Donnees) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := copie(m.d)
	if err := f(&n); err != nil {
		return err
	}
	if err := m.ecrit(n); err != nil {
		return err
	}
	m.avant = nil
	if annulable {
		a := m.d
		m.avant = &a
	}
	m.d = n
	return nil
}

// Annule défait le dernier geste annulable.
func (m *Magasin) Annule() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.avant == nil {
		return errors.New("Il n'y a plus rien à annuler.")
	}
	n := *m.avant
	if err := m.ecrit(n); err != nil {
		return err
	}
	m.d, m.avant = n, nil
	return nil
}

func (m *Magasin) ecrit(d Donnees) error {
	b, err := json.MarshalIndent(d, "", " ")
	if err != nil {
		return err
	}
	but := filepath.Join(m.Dossier, fichierDonnees)
	if err := m.copieDuJour(but); err != nil {
		return fmt.Errorf("Rien n'est enregistré, la copie du jour a échoué : %w", err)
	}
	if err := EcrisEntier(but, b); err != nil {
		return fmt.Errorf("Rien n'est enregistré : %w", err)
	}
	return nil
}

// EcrisEntier remplace un fichier d'un seul coup : une coupure ne laisse jamais une moitié de fichier.
func EcrisEntier(but string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(but), ".bailio-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), but)
}

// copieDuJour garde l'état du matin, avant la première modification du jour, et les 30 derniers jours utilisés.
func (m *Magasin) copieDuJour(source string) error {
	b, err := os.ReadFile(source)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	dir := filepath.Join(m.Dossier, dossierCopies)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	but := filepath.Join(dir, "bailio-"+m.Jour()+".json")
	if _, err := os.Stat(but); err == nil {
		return nil
	}
	if err := EcrisEntier(but, b); err != nil {
		return err
	}
	l, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var noms []string
	for _, x := range l {
		if strings.HasPrefix(x.Name(), "bailio-") && strings.HasSuffix(x.Name(), ".json") {
			noms = append(noms, x.Name())
		}
	}
	sort.Strings(noms)
	for len(noms) > copiesGardees {
		if err := os.Remove(filepath.Join(dir, noms[0])); err != nil {
			return err
		}
		noms = noms[1:]
	}
	return nil
}
