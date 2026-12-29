// Package courriel envoie un document par la boîte mail de la SCI. Rien ne part sans chiffrement.
package courriel

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	mail "github.com/wneessen/go-mail"
)

// Boite d'envoi.
type Boite struct {
	Nom, Adresse, Serveur, Identifiant, MotDePasse string
	Port                                           int
	Copie                                          bool // une copie cachée à l'expéditeur

	autorites *x509.CertPool // essais seulement
}

// Message à envoyer, avec son PDF.
type Message struct {
	A, Objet, Texte, Fichier string
	PDF                      []byte
}

// Envoie un message, ou dit en français pourquoi il n'est pas parti.
func Envoie(ctx context.Context, b Boite, m Message) error {
	x := mail.NewMsg()
	if err := x.FromFormat(b.Nom, b.Adresse); err != nil {
		return errors.New("L'adresse d'envoi n'est pas valable.")
	}
	if err := x.To(m.A); err != nil {
		return errors.New("L'adresse du locataire n'est pas valable.")
	}
	if b.Copie {
		if err := x.Bcc(b.Adresse); err != nil {
			return errors.New("L'adresse d'envoi n'est pas valable.")
		}
	}
	x.Subject(strings.Join(strings.Fields(m.Objet), " "))
	x.SetDate()
	x.SetMessageID()
	x.SetUserAgent("Bailio")
	x.SetBodyString(mail.TypeTextPlain, m.Texte)
	if len(m.PDF) > 0 {
		if err := x.AttachReader(m.Fichier, bytes.NewReader(m.PDF), mail.WithFileContentType("application/pdf")); err != nil {
			return err
		}
	}
	o := []mail.Option{mail.WithPort(b.Port), mail.WithTimeout(25 * time.Second), mail.WithHELO("localhost"), mail.WithSMTPAuth(mail.SMTPAuthAutoDiscover),
		mail.WithUsername(b.Identifiant), mail.WithPassword(b.MotDePasse), mail.WithTLSPolicy(mail.TLSMandatory),
		mail.WithTLSConfig(&tls.Config{ServerName: b.Serveur, MinVersion: tls.VersionTLS12, RootCAs: b.autorites})}
	if b.Port == 465 {
		o = append(o, mail.WithSSL())
	}
	c, err := mail.NewClient(b.Serveur, o...)
	if err != nil {
		return fmt.Errorf("Le réglage de la boîte mail n'est pas valable : %w", err)
	}
	ctx, fin := context.WithTimeout(ctx, 60*time.Second)
	defer fin()
	if err := c.DialAndSendWithContext(ctx, x); err != nil {
		return explique(b, m, err)
	}
	return nil
}

func explique(b Boite, m Message, err error) error {
	s := strings.ToLower(err.Error())
	a := func(l ...string) bool {
		for _, x := range l {
			if strings.Contains(s, x) {
				return true
			}
		}
		return false
	}
	var dns *net.DNSError
	var cert *tls.CertificateVerificationError
	switch {
	case errors.As(err, &dns):
		return fmt.Errorf("Le serveur « %s » est introuvable : vérifier son nom et la connexion à Internet.", b.Serveur)
	case errors.As(err, &cert) || a("certificate", "x509"):
		return fmt.Errorf("Le serveur « %s » ne prouve pas son identité : rien n'a été envoyé.", b.Serveur)
	case a("535", "534", "authentication", "username and password", "credentials"):
		t := "La boîte mail refuse l'identifiant ou le mot de passe."
		if strings.Contains(b.Serveur, "gmail") || strings.Contains(b.Serveur, "yahoo") || strings.Contains(b.Serveur, "mail.me.com") {
			t += " Ce fournisseur demande un « mot de passe d'application », à créer dans les réglages de sécurité du compte."
		}
		return errors.New(t)
	case a("starttls"):
		return fmt.Errorf("Le serveur « %s » ne chiffre pas l'envoi sur ce port : essayer 465 ou 587.", b.Serveur)
	case a("550", "551", "553", "554", "recipient"):
		return fmt.Errorf("Le serveur refuse l'adresse « %s » ou ce message (%v).", m.A, err)
	case a("timeout", "deadline", "refused", "unreachable", "dial"):
		return fmt.Errorf("Pas de réponse de « %s » sur le port %d : vérifier la connexion à Internet et le port.", b.Serveur, b.Port)
	}
	return fmt.Errorf("Le message n'est pas parti : %w", err)
}
