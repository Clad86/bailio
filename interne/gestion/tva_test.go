package gestion

import (
	"strings"
	"testing"
)

func TestTVA(t *testing.T) {
	d := Exemple()
	fig, _ := d.DocumentDe("Q-2026-12-3")
	avant, commerce := fig.Montant, d.Lignes[2]
	for _, x := range []struct {
		numero string
		t      TauxTVA
	}{{"", TauxTVA{"2027-01", 2000}}, {"FR12", TauxTVA{"2027-01", 2000}}, {"FR40900000000", TauxTVA{"2027-01", 5000}}, {"FR40900000000", TauxTVA{"x", 2000}}} {
		if err := d.RegleTVA(x.numero, x.t); err == nil {
			t.Errorf("accepté : %+v", x)
		}
	}
	doit(t, d.RegleTVA("fr 40 900 000 000", TauxTVA{"2026-11", 2000}))
	if d.Version != 2 || d.TVA.Numero != "FR40900000000" {
		t.Fatal(d.Version, d.TVA.Numero)
	}
	// Une quittance faite ne change pas, l'habitation n'a jamais de TVA
	if du, tva := d.Du(&commerce, "2026-12"); du != avant || tva != 0 {
		t.Error("quittance faite :", du, tva)
	}
	if du, tva := d.Du(&d.Lignes[0], "2027-01"); du != 77200 || tva != 0 {
		t.Error("habitation :", du, tva)
	}
	du, tva := d.Du(&commerce, "2027-01")
	if du != 148800 || tva != 24800 {
		t.Fatal("commercial :", du, tva)
	}
	// Reçu partiel, puis solde et quittance
	doit(t, d.AjoutePaiement(Paiement{Ligne: 3, Mois: "2027-01", Date: "2027-01-04", Montant: 124000, Moyen: "virement"}, "2027-01-04"))
	if d.EtatDe(&commerce, "2027-01", "2027-01-04") != Partiel {
		t.Error("le hors taxes seul ne solde pas le mois")
	}
	x, _, err := d.Case(3, "2027-01", "2027-01-04")
	doit(t, err)
	texte := ""
	for _, r := range x.Contenu.Tableau {
		texte += r.Libelle + "=" + r.Valeur + "\n"
	}
	for _, v := range []string{"Total hors taxes=" + Euros(124000), pourTVA(2000) + "=" + Euros(24800), "Total TTC dû pour janvier 2027=" + Euros(148800), "TVA comprise dans la somme reçue=" + Euros(20667), "Reste à payer=" + Euros(24800)} {
		if !strings.Contains(texte, v) {
			t.Error("manque", v, "\n", texte)
		}
	}
	if x.TVA != 20667 || !strings.Contains(strings.Join(x.Contenu.Expediteur, " "), "FR40900000000") {
		t.Error(x.TVA, x.Contenu.Expediteur)
	}
	doit(t, d.AjoutePaiement(Paiement{Ligne: 3, Mois: "2027-01", Date: "2027-01-05", Montant: 24800, Moyen: "virement"}, "2027-01-05"))
	x, _, err = d.Case(3, "2027-01", "2027-01-05")
	doit(t, err)
	if x.Genre != Quittance || x.Montant != 148800 || x.TVA != 24800 {
		t.Error(x.Genre, x.Montant, x.TVA)
	}
	// Retirer la TVA rendrait le dû plus petit que le reçu, changer de bail aussi
	if d.RetireTVA("2026-11") == nil {
		t.Error("TVA retirée sous un paiement")
	}
	n := d.Lignes[2]
	n.Bail = BailVide
	if d.ModifieLigne(n) == nil {
		t.Error("bail changé sous un paiement")
	}
	doit(t, d.Fige(x))
	doit(t, d.RetireTVA("2026-11"))
	if du, tva := d.Du(&d.Lignes[2], "2027-01"); du != 148800 || tva != 24800 {
		t.Error("la quittance fige la TVA :", du, tva)
	}
}

func TestTVATaxeFonciere(t *testing.T) {
	d, jour := Exemple(), "2026-12-28"
	doit(t, d.RegleTVA("FR40900000000", TauxTVA{"2026-12", 2000}))
	s := d.Lignes[2].Taxes[2026]
	k := Calcule(BailCommercial, s, 2000)
	x, err := d.Taxe(3, 2026, s, jour)
	doit(t, err)
	if k.Part != 164300 || k.TVA != 32860 || k.Reste != 77160 || x.Montant != k.Reste || x.TVA != 12860 {
		t.Error(k.Part, k.TVA, k.Reste, x.Montant, x.TVA)
	}
	if h := Calcule(BailVide, s, 2000); h.TVA != 0 {
		t.Error("habitation :", h.TVA)
	}
}

func TestTVAVue(t *testing.T) {
	d := Exemple()
	doit(t, d.RegleTVA("FR40900000000", TauxTVA{"2027-01", 2000}))
	v := d.Vue("2026-12-28")
	c := v.Lignes[2].Cases["2027-01"]
	if c.Du != 148800 || c.TVA != 24800 || v.Lignes[2].Cases["2026-12"].TVA != 0 || len(v.Lignes[0].Taux) != 0 || len(v.Lignes[2].Taux) != 1 {
		t.Error(c, v.Lignes[2].Taux)
	}
}
