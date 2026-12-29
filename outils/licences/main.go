// Rassemble les licences des bibliothèques et des polices de Bailio, montrées dans « La SCI ».
// Lancé à chaque construction : la liste suit toujours les bibliothèques réellement utilisées.
package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

const sortie = "interne/web/public/licences.txt"

func main() {
	c := exec.Command("go", "list", "-deps", "-f", "{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}|{{.Dir}}{{end}}{{end}}", ".")
	c.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0")
	c.Stderr = os.Stderr
	b, err := c.Output()
	if err != nil {
		log.Fatal(err)
	}
	dossiers := map[string]string{}
	for _, l := range strings.Fields(strings.ReplaceAll(string(b), " ", "\x00")) {
		nom, d, _ := strings.Cut(l, "|")
		dossiers[strings.ReplaceAll(nom, "\x00", " ")] = strings.ReplaceAll(d, "\x00", " ")
	}
	racine, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		log.Fatal(err)
	}
	dossiers["Go"] = strings.TrimSpace(string(racine))
	noms := []string{}
	for n := range dossiers {
		noms = append(noms, n)
	}
	sort.Strings(noms)

	var t strings.Builder
	ajoute := func(nom, fichier string) {
		b, err := os.ReadFile(fichier)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Fprintf(&t, "%s\n%s\n\n%s\n\n\n", nom, strings.Repeat("-", len([]rune(nom))), strings.TrimSpace(strings.ReplaceAll(string(b), "\r", "")))
	}
	ajoute("Bailio", "LICENSE")
	ajoute("Police PT Sans", "interne/polices/PTSans-OFL.txt")
	ajoute("Police Allura", "interne/polices/Allura-OFL.txt")
	for _, n := range noms {
		f, _ := filepath.Glob(filepath.Join(dossiers[n], "LICENSE*"))
		if len(f) == 0 {
			log.Fatalf("%s : aucune licence dans %s", n, dossiers[n])
		}
		for _, x := range f {
			if i, err := os.Stat(x); err == nil && i.Mode().IsRegular() {
				ajoute(n, x)
			}
		}
	}
	if err := os.WriteFile(sortie, []byte(t.String()), 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Println(sortie, len(noms)+3, "licences")
}
