// Package serveur relie l'écran aux données. Il n'écoute que sur cet ordinateur, et ne répond qu'à la fenêtre
// qui connaît la clé tirée au lancement.
package serveur

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"bailio/interne/courriel"
	"bailio/interne/gestion"
	"bailio/interne/web"
)

// Poste : ce que le serveur demande à l'ordinateur. Remplaçable dans les essais.
type Poste struct {
	Depose               func(nom string, b []byte) (string, error)
	Ouvre, Montre        func(chemin string) error
	ChoisitOuEnregistrer func(titre, nom string) (string, error)
	ChoisitFichier       func(titre string) (string, error)
	Scelle, Descelle     func(string) (string, error)
	Envoie               func(context.Context, courriel.Boite, courriel.Message) error
}

// Serveur de l'application.
type Serveur struct {
	m         *gestion.Magasin
	p         Poste
	cle, hote string
	mux       *http.ServeMux
	depose    atomic.Value // dernier fichier déposé, le seul que l'écran peut faire ouvrir
	presents  atomic.Int64
	Parti     chan struct{} // reçoit quand la dernière page est fermée, et n'est pas revenue
	Vu        chan struct{} // fermé dès qu'une page s'affiche
	premiere  sync.Once
	Version   string
}

const temoin = "bailio"

// attenteRetour laisse à une page rechargée le temps de revenir.
var attenteRetour = 10 * time.Second

// Nouveau serveur sur les données m.
func Nouveau(m *gestion.Magasin, p Poste, version string) *Serveur {
	b := make([]byte, 24)
	rand.Read(b) // ne peut pas échouer (documentation de crypto/rand)
	s := &Serveur{m: m, p: p, cle: hex.EncodeToString(b), mux: http.NewServeMux(), Parti: make(chan struct{}, 1), Vu: make(chan struct{}), Version: version}
	s.depose.Store("")
	s.routes()
	return s
}

// Ecoute ouvre un port libre, visible de cet ordinateur seulement, et rend l'adresse à afficher.
func (s *Serveur) Ecoute() (string, error) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	s.hote = l.Addr().String()
	h := &http.Server{Handler: s, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := h.Serve(l); err != nil {
			log.Print(err)
		}
	}()
	return "http://" + s.hote + "/?cle=" + s.cle, nil
}

func (s *Serveur) connait(c string) bool {
	return subtle.ConstantTimeCompare([]byte(c), []byte(s.cle)) == 1
}

// ServeHTTP refuse tout ce qui ne vient pas de la fenêtre de Bailio : autre nom d'hôte (un site qui se ferait
// passer pour cet ordinateur), autre origine, clé absente.
func (s *Serveur) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cache-Control", "no-store")
	if o := r.Header.Get("Origin"); r.Host != s.hote || o != "" && o != "http://"+s.hote {
		http.Error(w, "refusé", http.StatusForbidden)
		return
	}
	if c := r.URL.Query().Get("cle"); r.URL.Path == "/" && c != "" {
		if !s.connait(c) {
			http.Error(w, "refusé", http.StatusForbidden)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: temoin, Value: s.cle, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if c, err := r.Cookie(temoin); err != nil || !s.connait(c.Value) {
		http.Error(w, "refusé", http.StatusForbidden)
		return
	}
	s.mux.ServeHTTP(w, r)
}

func (s *Serveur) routes() {
	var pages embed.FS = web.Pages
	sous, err := fs.Sub(pages, "public")
	if err != nil {
		panic(err)
	}
	s.mux.Handle("GET /", http.FileServerFS(sous))
	s.mux.HandleFunc("GET /api/vue", func(w http.ResponseWriter, r *http.Request) { s.repond(w, nil) })
	s.mux.HandleFunc("GET /api/presence", s.presence)
	s.mux.HandleFunc("GET /api/signature", s.voitSignature)
	s.gestes()
}

// presence reste ouverte tant que la page l'est : hors de la fenêtre de Bailio, c'est ainsi que le programme
// sait que son onglet est fermé.
func (s *Serveur) presence(w http.ResponseWriter, r *http.Request) {
	s.presents.Add(1)
	s.premiere.Do(func() { close(s.Vu) })
	w.Header().Set("Content-Type", "text/event-stream")
	io.WriteString(w, ": présent\n\n")
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	<-r.Context().Done()
	if s.presents.Add(-1) == 0 {
		time.AfterFunc(attenteRetour, func() {
			if s.presents.Load() == 0 {
				select {
				case s.Parti <- struct{}{}:
				default:
				}
			}
		})
	}
}

type reponse map[string]any

// repond envoie la vue à jour, avec ce que le geste ajoute.
func (s *Serveur) repond(w http.ResponseWriter, plus reponse) {
	d := s.m.Regarde()
	v := d.Vue(s.m.Jour())
	r := reponse{"vue": v, "dossier": s.m.Dossier, "version": s.Version}
	for k, x := range plus {
		r[k] = x
	}
	ecris(w, http.StatusOK, r)
}

func ecris(w http.ResponseWriter, statut int, r any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statut)
	if err := json.NewEncoder(w).Encode(r); err != nil {
		log.Print(err)
	}
}

// geste branche une action : lire la demande, agir, répondre la vue à jour ou la raison du refus.
func geste[T any](s *Serveur, nom string, taille int64, f func(context.Context, T) (reponse, error)) {
	s.mux.HandleFunc("POST /api/"+nom, func(w http.ResponseWriter, r *http.Request) {
		var t T
		if r.Header.Get("Content-Type") != "application/json" {
			http.Error(w, "refusé", http.StatusUnsupportedMediaType)
			return
		}
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, taille))
		d.DisallowUnknownFields()
		if err := d.Decode(&t); err != nil {
			var trop *http.MaxBytesError
			if errors.As(err, &trop) {
				ecris(w, http.StatusRequestEntityTooLarge, reponse{"erreur": "Ce fichier est trop gros."})
				return
			}
			ecris(w, http.StatusBadRequest, reponse{"erreur": "Demande incomplète."})
			return
		}
		plus, err := f(r.Context(), t)
		if err != nil {
			ecris(w, http.StatusUnprocessableEntity, reponse{"erreur": err.Error()})
			return
		}
		s.repond(w, plus)
	})
}
