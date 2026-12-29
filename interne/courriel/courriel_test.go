package courriel

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"io"
	"math/big"
	"mime"
	"mime/multipart"
	"net"
	"net/mail"
	"strings"
	"sync"
	"testing"
	"time"
)

// Un petit serveur d'envoi, chiffré, qui garde ce qu'il reçoit.
type serveur struct {
	mu      sync.Mutex
	a       []string
	donnees string
	tls     bool
}

func lance(t *testing.T, avecTLS bool) (*serveur, Boite) {
	cle, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	m := &x509.Certificate{SerialNumber: big.NewInt(1), DNSNames: []string{"localhost"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, m, m, &cle.PublicKey, cle)
	if err != nil {
		t.Fatal(err)
	}
	c, _ := x509.ParseCertificate(der)
	p := x509.NewCertPool()
	p.AddCert(c)
	l, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	s := &serveur{tls: avecTLS}
	conf := &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: cle}}}
	go func() {
		for {
			x, err := l.Accept()
			if err != nil {
				return
			}
			go s.parle(x, conf)
		}
	}()
	return s, Boite{Nom: "SCI Les Tilleuls", Adresse: "sci@exemple.fr", Serveur: "localhost", Port: l.Addr().(*net.TCPAddr).Port, Identifiant: "sci", MotDePasse: "bon", autorites: p}
}

func (s *serveur) parle(c net.Conn, conf *tls.Config) {
	defer func() { c.Close() }()
	r, chiffre := bufio.NewReader(c), false
	dit := func(x string) { io.WriteString(c, x+"\r\n") }
	dit("220 essai")
	for {
		l, err := r.ReadString('\n')
		if err != nil {
			return
		}
		l = strings.TrimSpace(l)
		switch v := strings.ToUpper(l); {
		case strings.HasPrefix(v, "EHLO"):
			if s.tls && !chiffre {
				dit("250-essai\r\n250 STARTTLS")
			} else {
				dit("250-essai\r\n250 AUTH PLAIN LOGIN")
			}
		case v == "STARTTLS":
			dit("220 ok")
			t := tls.Server(c, conf)
			if t.Handshake() != nil {
				return
			}
			c, chiffre = t, true
			r = bufio.NewReader(c)
		case strings.HasPrefix(v, "AUTH PLAIN"):
			b, _ := base64.StdEncoding.DecodeString(l[len("AUTH PLAIN "):])
			if string(b) == "\x00sci\x00bon" {
				dit("235 ok")
			} else {
				dit("535 5.7.8 Username and Password not accepted")
			}
		case strings.HasPrefix(v, "RCPT TO:"):
			if strings.Contains(v, "INCONNU") {
				dit("550 no such user")
				continue
			}
			s.mu.Lock()
			s.a = append(s.a, strings.Trim(strings.Fields(l[8:])[0], "<>"))
			s.mu.Unlock()
			dit("250 ok")
		case v == "DATA":
			dit("354 ok")
			var b strings.Builder
			for {
				x, err := r.ReadString('\n')
				if err != nil {
					return
				}
				if x == ".\r\n" {
					break
				}
				b.WriteString(strings.TrimPrefix(x, "."))
			}
			s.mu.Lock()
			s.donnees = b.String()
			s.mu.Unlock()
			dit("250 ok")
		case v == "QUIT":
			dit("221 ok")
			return
		default:
			dit("250 ok")
		}
	}
}

var message = Message{A: "locataire@exemple.fr", Objet: "Quittance de décembre 2026", Texte: "Bonjour,\n\nVoici la quittance de 772,00 €.\n.\nMerci", Fichier: "Quittance-2026-12-Karim-Lefort.pdf", PDF: []byte("%PDF-1.4 \x00\xff essai")}

func TestEnvoi(t *testing.T) {
	s, b := lance(t, true)
	b.Copie = true
	if err := Envoie(context.Background(), b, message); err != nil {
		t.Fatal(err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.Join(s.a, " ") != "locataire@exemple.fr sci@exemple.fr" {
		t.Error(s.a)
	}
	m, err := mail.ReadMessage(strings.NewReader(s.donnees))
	if err != nil {
		t.Fatal(err)
	}
	d := new(mime.WordDecoder)
	if o, _ := d.DecodeHeader(m.Header.Get("Subject")); o != message.Objet {
		t.Error(o)
	}
	if f, _ := m.Header.AddressList("From"); f[0].Name != b.Nom || f[0].Address != b.Adresse {
		t.Error(f)
	}
	if m.Header.Get("Bcc") != "" {
		t.Error("la copie cachée se voit")
	}
	_, p, _ := mime.ParseMediaType(m.Header.Get("Content-Type"))
	r := multipart.NewReader(m.Body, p["boundary"])
	x, err := r.NextPart()
	if err != nil {
		t.Fatal(err)
	}
	if t1, _ := io.ReadAll(x); strings.TrimSpace(strings.ReplaceAll(string(t1), "\r\n", "\n")) != message.Texte {
		t.Errorf("%q", t1)
	}
	x, err = r.NextPart()
	if err != nil {
		t.Fatal(err)
	}
	pdf, _ := io.ReadAll(base64.NewDecoder(base64.StdEncoding, x))
	if x.FileName() != message.Fichier || string(pdf) != string(message.PDF) {
		t.Errorf("%s %q", x.FileName(), pdf)
	}
}

func TestRefusExpliques(t *testing.T) {
	_, b := lance(t, true)
	essai := func(mot string, b Boite, m Message) {
		t.Helper()
		if err := Envoie(context.Background(), b, m); err == nil || !strings.Contains(err.Error(), mot) {
			t.Errorf("« %s » attendu, reçu : %v", mot, err)
		}
	}
	x := b
	x.MotDePasse = "faux"
	essai("refuse l'identifiant", x, message)
	x = b
	x.autorites = nil
	essai("ne prouve pas son identité", x, message)
	m := message
	m.A = "inconnu@exemple.fr"
	essai("refuse l'adresse", b, m)
	m.A = "a@exemple.fr\r\nBcc: autre@exemple.fr"
	essai("n'est pas valable", b, m)
	x = b
	x.Port = 1
	essai("Pas de réponse", x, message)
	s, nu := lance(t, false)
	essai("ne chiffre pas", nu, message)
	if s.donnees != "" {
		t.Error("envoyé en clair")
	}
}
