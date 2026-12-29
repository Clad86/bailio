package serveur

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/cookiejar"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bailio/interne/courriel"
	"bailio/interne/gestion"
)

type essai struct {
	t       *testing.T
	s       *Serveur
	m       *gestion.Magasin
	c       *http.Client
	envois  []courriel.Message
	boites  []courriel.Boite
	panne   error
	deposes []string
}

func nouveau(t *testing.T) *essai {
	m, err := gestion.Ouvre(filepath.Join(t.TempDir(), "d"), func() string { return "2026-12-28" })
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Commence(gestion.Exemple()); err != nil {
		t.Fatal(err)
	}
	x := &essai{t: t, m: m}
	x.s = Nouveau(m, Poste{
		Depose:   func(n string, b []byte) (string, error) { x.deposes = append(x.deposes, n); return "/t/" + n, nil },
		Ouvre:    func(string) error { return nil },
		Montre:   func(string) error { return nil },
		Scelle:   func(s string) (string, error) { return "scelle:" + s, nil },
		Descelle: func(s string) (string, error) { return strings.TrimPrefix(s, "scelle:"), nil },
		Envoie: func(_ context.Context, b courriel.Boite, m courriel.Message) error {
			if x.panne != nil {
				return x.panne
			}
			x.boites, x.envois = append(x.boites, b), append(x.envois, m)
			return nil
		},
	}, "essai")
	u, err := x.s.Ecoute()
	if err != nil {
		t.Fatal(err)
	}
	j, _ := cookiejar.New(nil)
	x.c = &http.Client{Jar: j}
	r, err := x.c.Get(u)
	if err != nil || r.StatusCode != 200 {
		t.Fatal(err, r)
	}
	r.Body.Close()
	return x
}

func (x *essai) post(nom, corps string) (int, map[string]any) {
	x.t.Helper()
	r, err := x.c.Post("http://"+x.s.hote+"/api/"+nom, "application/json", strings.NewReader(corps))
	if err != nil {
		x.t.Fatal(err)
	}
	defer r.Body.Close()
	var v map[string]any
	if err := json.NewDecoder(r.Body).Decode(&v); err != nil {
		x.t.Fatal(nom, err)
	}
	return r.StatusCode, v
}

func (x *essai) ok(nom, corps string) map[string]any {
	x.t.Helper()
	c, v := x.post(nom, corps)
	if c != 200 {
		x.t.Fatalf("%s : %d %v", nom, c, v["erreur"])
	}
	return v
}

func (x *essai) non(nom, corps, mot string) {
	x.t.Helper()
	c, v := x.post(nom, corps)
	if s, _ := v["erreur"].(string); c == 200 || !strings.Contains(s, mot) {
		x.t.Errorf("%s : refus « %s » attendu, reçu %d %v", nom, mot, c, v["erreur"])
	}
}

const boite = `{"adresse":"sci@exemple.fr","serveur":"smtp.exemple.fr","port":465,"identifiant":"","copie":true,"motDePasse":"%"}`

func regle(mot string) string { return strings.Replace(boite, "%", mot, 1) }

// Un envoi raté ne laisse aucune trace : le document n'est ni figé, ni marqué envoyé.
func TestEnvoiRate(t *testing.T) {
	x := nouveau(t)
	const q = `{"ligne":1,"mois":"2026-12","objet":"Quittance","texte":"Bonjour"}`
	x.non("document/mail", q, "pas réglée")
	x.ok("boite", regle("bon"))
	avant := x.m.Regarde()
	x.panne = errors.New("Pas de réponse")
	x.non("document/mail", q, "Pas de réponse")
	if n := x.m.Regarde(); len(n.Documents) != len(avant.Documents) {
		t.Error("document figé sans être parti")
	}
	x.panne = nil
	if v := x.ok("document/mail", q); v["numero"] != "Q-2026-12-1" || v["a"] != "k.lefort@exemple.fr" {
		t.Error(v["numero"], v["a"])
	}
	m := x.envois[len(x.envois)-1]
	if m.Fichier != "Quittance-2026-12-Karim-Lefort.pdf" || !bytes.HasPrefix(m.PDF, []byte("%PDF")) || !x.boites[len(x.boites)-1].Copie {
		t.Errorf("%+v", m.Fichier)
	}
	// Renvoyer : le même PDF, un envoi de plus, aucun nouveau document
	n := len(x.m.Regarde().Documents)
	x.ok("document/mail", `{"numero":"Q-2026-12-1","objet":"Rappel","texte":"Bonjour"}`)
	d := x.m.Regarde()
	if y, _ := d.DocumentDe("Q-2026-12-1"); len(d.Documents) != n || len(y.Envois) != 2 || !bytes.Equal(m.PDF, x.envois[len(x.envois)-1].PDF) {
		t.Error("renvoi différent")
	}
	x.non("document/mail", `{"ligne":2,"mois":"2026-12","objet":"a","texte":"b"}`, "accord")
	x.non("document/mail", `{"ligne":4,"mois":"2026-12","objet":"a","texte":"b"}`, "Aucun paiement")
	x.non("document/mail", `{"ligne":1,"mois":"2026-12","objet":" ","texte":"b"}`, "vide")
	x.ok("document/annuler", `{"numero":"Q-2026-12-1"}`)
	x.non("document/mail", `{"numero":"Q-2026-12-1","objet":"a","texte":"b"}`, "annulé")
}

func TestBoiteMail(t *testing.T) {
	x := nouveau(t)
	x.non("boite", regle(""), "mot de passe")
	x.panne = errors.New("refusé")
	x.non("boite", regle("faux"), "refusé")
	if x.m.Regarde().Envoi.Scelle != "" {
		t.Error("réglage gardé sans essai réussi")
	}
	x.panne = nil
	v := x.ok("boite", regle("bon"))
	b, _ := json.Marshal(v)
	if bytes.Contains(b, []byte("scelle")) || bytes.Contains(b, []byte("bon\"")) {
		t.Error("le mot de passe sort vers l'écran")
	}
	x.ok("boite", regle("")) // inchangé
	// Le mot de passe gardé ne part pas vers un autre serveur
	x.non("boite", strings.Replace(regle(""), "smtp.exemple.fr", "pirate.exemple.com", 1), "mot de passe")
	x.ok("boite/oublier", `{}`)
	if x.m.Regarde().Envoi.Scelle != "" {
		t.Error("mot de passe encore là")
	}
}

func TestPDFGardeTelQuel(t *testing.T) {
	x := nouveau(t)
	x.ok("document/pdf", `{"ligne":1,"mois":"2026-12"}`)
	f := filepath.Join(x.m.Dossier, "Documents", "2026", "Q-2026-12-1.pdf")
	a, err := os.ReadFile(f)
	if err != nil {
		t.Fatal(err)
	}
	x.ok("sci", `{"nom":"SCI Autre","capital":"1 €","siege":"x","rcs":"x","ville":"x","gerant":"x","signature":"../../secret"}`)
	if x.m.Regarde().SCI.Signature != "" {
		t.Error("le nom de l'image ne vient jamais de l'écran")
	}
	x.ok("document/pdf", `{"numero":"Q-2026-12-1"}`)
	if b, _ := os.ReadFile(f); !bytes.Equal(a, b) {
		t.Error("le PDF fait a changé")
	}
	// Un PDF effacé se refait à partir du contenu figé
	if err := os.Remove(f); err != nil {
		t.Fatal(err)
	}
	x.ok("document/pdf", `{"numero":"Q-2026-12-1"}`)
	if b, _ := os.ReadFile(f); !bytes.Equal(a, b) {
		t.Error("le PDF refait est différent")
	}
	x.non("document/pdf", `{"ligne":4,"mois":"2026-12"}`, "Aucun paiement")
}

func TestDemandesRefusees(t *testing.T) {
	x := nouveau(t)
	x.non("paiement", `{`, "incomplète")
	x.non("paiement", `{"inconnu":1}`, "incomplète")
	x.non("ouvrir", `{"quoi":"C:\\Windows\\System32\\cmd.exe"}`, "Rien à ouvrir")
	x.non("ouvrir", `{"quoi":"fichier"}`, "Rien à ouvrir")
	x.non("signature", `{"image":"`+strings.Repeat("A", 7<<20)+`"}`, "trop gros")
	u := "http://" + x.s.hote
	demande := func(f func(*http.Request)) int {
		r, _ := http.NewRequest("POST", u+"/api/ligne/supprimer", strings.NewReader(`{"id":1}`))
		r.Header.Set("Content-Type", "application/json")
		f(r)
		p, err := x.c.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		io.Copy(io.Discard, p.Body)
		p.Body.Close()
		return p.StatusCode
	}
	for nom, f := range map[string]func(*http.Request){
		"autre origine": func(r *http.Request) { r.Header.Set("Origin", "https://exemple.com") },
		"origine nulle": func(r *http.Request) { r.Header.Set("Origin", "null") },
		"autre nom":     func(r *http.Request) { r.Host = "exemple.com" },
		"formulaire":    func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") },
		"image hors zone": func(r *http.Request) {
			r.Method = "GET"
			r.URL.Path = "/api/signature"
			r.URL.RawQuery = "nom=..%2Fbailio.json"
		},
	} {
		if c := demande(f); c < 400 {
			t.Errorf("%s : %d", nom, c)
		}
	}
	r, err := http.Get(u + "/api/vue")
	if err != nil || r.StatusCode != 403 {
		t.Error("sans clé", err, r.StatusCode)
	}
	if len(x.m.Regarde().Lignes) != 4 {
		t.Error("ligne supprimée par une demande refusée")
	}
}

func TestNomFichier(t *testing.T) {
	for nom, attendu := range map[string]string{
		"M. et Mme Petit": "Quittance-2026-12-Petit.pdf", "Le Fournil d'Anna": "Quittance-2026-12-Le-Fournil-d-Anna.pdf", "Mme Zoé Hélène-Çelik": "Quittance-2026-12-Zoe-Helene-Celik.pdf",
		`..\..\CON <x>`: "Quittance-2026-12-CON-x.pdf", "李": "Quittance-2026-12.pdf",
	} {
		if n := nomFichier(gestion.Document{Genre: gestion.Quittance, Mois: "2026-12", Locataire: nom}); n != attendu {
			t.Errorf("%s : %s", nom, n)
		}
	}
	if n := nomFichier(gestion.Document{Genre: gestion.Courrier, Annee: 2026, Locataire: strings.Repeat("Long ", 40)}); len(n) > 84 {
		t.Error(n)
	}
}

// Dans un navigateur, Bailio s'arrête quand la page est fermée, pas quand elle est rechargée.
func TestArretAvecLaPage(t *testing.T) {
	attenteRetour = 150 * time.Millisecond
	defer func() { attenteRetour = 10 * time.Second }()
	x := nouveau(t)
	page := func() func() {
		c, fin := context.WithCancel(context.Background())
		r, _ := http.NewRequestWithContext(c, "GET", "http://"+x.s.hote+"/api/presence", nil)
		if _, err := x.c.Do(r); err != nil {
			t.Fatal(err)
		}
		return fin
	}
	ferme := page()
	ferme()
	ferme = page()
	select {
	case <-x.s.Parti:
		t.Fatal("arrêté pendant un rechargement")
	case <-time.After(400 * time.Millisecond):
	}
	ferme()
	select {
	case <-x.s.Parti:
	case <-time.After(3 * time.Second):
		t.Fatal("toujours là, page fermée")
	}
}
