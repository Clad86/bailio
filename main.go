// Bailio : les loyers d'une SCI, en un seul fichier et sans installation.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"time"

	"bailio/interne/courriel"
	"bailio/interne/gestion"
	"bailio/interne/poste"
	"bailio/interne/serveur"
)

// version : posée à la construction.
var version = "essai"

func main() {
	if err := lance(); err != nil {
		poste.Annonce(err.Error())
		os.Exit(1)
	}
}

func lance() error {
	dossier := flag.String("donnees", "", "dossier des données (par défaut : « Données Bailio », à côté du programme)")
	exemple := flag.Bool("exemple", false, "commencer avec une SCI inventée, si le dossier est vide")
	adresse := flag.String("adresse", "", "sans fenêtre : écrire l'adresse de l'application dans ce fichier")
	jour := flag.String("jour", "", "faire comme si on était ce jour-là (essais)")
	flag.Parse()

	if *dossier == "" {
		d, err := poste.DossierDonnees()
		if err != nil {
			return err
		}
		*dossier = d
	}
	d, err := filepath.Abs(*dossier)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(d, 0o700); err != nil {
		return fmt.Errorf("Bailio ne peut pas écrire dans ce dossier :\n%s\n\nDéplacer Bailio dans un dossier à soi, par exemple « Documents », puis l'ouvrir à nouveau.", filepath.Dir(d))
	}
	rends, err := poste.Verrouille(d)
	if errors.Is(err, poste.ErrDejaOuvert) && poste.Rappelle() {
		return nil
	}
	if err != nil {
		return err
	}
	defer rends()

	aujourdhui := func() string { return time.Now().Format("2006-01-02") }
	if *jour != "" {
		aujourdhui = func() string { return *jour }
	}
	m, err := gestion.Ouvre(d, aujourdhui)
	if err != nil {
		return fmt.Errorf("Les données de Bailio ne s'ouvrent pas : %w.\n\nRien n'a été modifié. Les copies des jours précédents sont dans :\n%s", err, filepath.Join(d, "Sauvegardes"))
	}
	if *exemple {
		if err := m.Commence(gestion.Exemple()); err != nil {
			return err
		}
	}
	s := serveur.Nouveau(m, serveur.Poste{Depose: poste.Depose, Ouvre: poste.Ouvre, Montre: poste.Montre, ChoisitOuEnregistrer: poste.ChoisitOuEnregistrer,
		ChoisitFichier: poste.ChoisitFichier, Scelle: poste.Scelle, Descelle: poste.Descelle, Envoie: courriel.Envoie}, version)
	url, err := s.Ecoute()
	if err != nil {
		return fmt.Errorf("Bailio n'a pas pu démarrer : %w", err)
	}
	if *adresse != "" {
		if err := gestion.EcrisEntier(*adresse, []byte(url)); err != nil {
			return err
		}
		fin := make(chan os.Signal, 1)
		signal.Notify(fin, os.Interrupt)
		<-fin
		return nil
	}
	// WebView2 présent mais en panne : la fenêtre resterait vide
	sansFenetre := make(chan struct{})
	go func() {
		select {
		case <-s.Vu:
		case <-sansFenetre:
		case <-time.After(20 * time.Second):
			if poste.Ouvre(url) == nil {
				poste.Cache()
				<-s.Parti
				rends()
				os.Exit(0)
			}
		}
	}()
	if poste.Fenetre(url) {
		return nil
	}
	close(sansFenetre)
	// Sans WebView2 : la même application dans le navigateur, jusqu'à la fermeture de l'onglet
	if err := poste.Ouvre(url); err != nil {
		return fmt.Errorf("Aucun navigateur n'a pu afficher Bailio : %w", err)
	}
	<-s.Parti
	return nil
}
