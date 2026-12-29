package poste

import (
	"encoding/base64"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
)

var (
	comdlg32        = windows.NewLazySystemDLL("comdlg32.dll")
	user32          = windows.NewLazySystemDLL("user32.dll")
	enregistreSous  = comdlg32.NewProc("GetSaveFileNameW")
	ouvreUn         = comdlg32.NewProc("GetOpenFileNameW")
	erreurDialogue  = comdlg32.NewProc("CommDlgExtendedError")
	trouveFenetre   = user32.NewProc("FindWindowW")
	metDevant       = user32.NewProc("SetForegroundWindow")
	montreFenetre   = user32.NewProc("ShowWindow")
	fenetreDuDevant = user32.NewProc("GetForegroundWindow")
)

const titre = "Bailio"

func telechargements() (string, error) { return windows.KnownFolderPath(windows.FOLDERID_Downloads, 0) }

// Ouvre un fichier ou un dossier avec le programme habituel de Windows. Un programme lent à s'ouvrir ne retient
// pas Bailio.
func Ouvre(chemin string) error {
	p, err := windows.UTF16PtrFromString(chemin)
	if err != nil {
		return err
	}
	return aPart(4*time.Second, func() error {
		// ShellExecute peut passer par des extensions de l'explorateur, qui demandent COM sur ce fil
		if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED|windows.COINIT_DISABLE_OLE1DDE); err == nil || errors.Is(err, syscall.Errno(windows.S_FALSE)) {
			defer windows.CoUninitialize()
		}
		return windows.ShellExecute(0, windows.StringToUTF16Ptr("open"), p, nil, nil, windows.SW_SHOWNORMAL)
	})
}

// Montre un fichier dans son dossier.
func Montre(chemin string) error {
	c := exec.Command("explorer.exe")
	// L'explorateur lit sa ligne à sa façon : le chemin seul est entre guillemets
	c.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe /select,"` + chemin + `"`}
	return c.Start()
}

// ouvrefichier : la structure OPENFILENAMEW de Windows.
type ouvrefichier struct {
	taille       uint32
	proprietaire uintptr
	instance     uintptr
	filtre       *uint16
	filtreMaison *uint16
	tailleMaison uint32
	rangFiltre   uint32
	fichier      *uint16
	tailleNom    uint32
	nomSeul      *uint16
	tailleSeul   uint32
	dossier      *uint16
	titre        *uint16
	options      uint32
	decalage     uint16
	decalageExt  uint16
	extension    *uint16
	donnee       uintptr
	crochet      uintptr
	modele       *uint16
	reserve      uintptr
	reserve2     uint32
	optionsEx    uint32
}

func dialogue(f *windows.LazyProc, titre, nom string, options uint32) (choix string, err error) {
	err = aPart(0, func() (err error) {
		choix, err = demandeFichier(f, titre, nom, options)
		return err
	})
	return choix, err
}

func demandeFichier(f *windows.LazyProc, titre, nom string, options uint32) (string, error) {
	b := make([]uint16, 4096)
	n, err := windows.UTF16FromString(nom)
	if err != nil {
		return "", err
	}
	copy(b, n)
	// « nom \0 motif \0\0 »
	filtre := append(append(windows.StringToUTF16("Sauvegarde de Bailio (*.zip)"), windows.StringToUTF16("*.zip")...), 0)
	devant, _, _ := fenetreDuDevant.Call()
	o := ouvrefichier{proprietaire: devant, filtre: &filtre[0], rangFiltre: 1, fichier: &b[0], tailleNom: uint32(len(b)), titre: windows.StringToUTF16Ptr(titre), extension: windows.StringToUTF16Ptr("zip"), options: options}
	o.taille = uint32(unsafe.Sizeof(o))
	r, _, _ := f.Call(uintptr(unsafe.Pointer(&o)))
	if r == 0 {
		if c, _, _ := erreurDialogue.Call(); c != 0 {
			return "", errors.New("Windows n'a pas pu ouvrir la fenêtre de choix du fichier.")
		}
		return "", nil // refermée sans choisir
	}
	return windows.UTF16ToString(b), nil
}

const (
	ofnConfirmeEcrasement = 0x2
	ofnGardeDossier       = 0x8
	ofnCheminExiste       = 0x800
	ofnFichierExiste      = 0x1000
	ofnExplorateur        = 0x80000
)

// ChoisitOuEnregistrer demande où écrire un fichier ; vide si la fenêtre est refermée.
func ChoisitOuEnregistrer(titre, nom string) (string, error) {
	return dialogue(enregistreSous, titre, nom, ofnExplorateur|ofnGardeDossier|ofnCheminExiste|ofnConfirmeEcrasement)
}

// ChoisitFichier demande un fichier existant ; vide si la fenêtre est refermée.
func ChoisitFichier(titre string) (string, error) {
	return dialogue(ouvreUn, titre, "", ofnExplorateur|ofnGardeDossier|ofnCheminExiste|ofnFichierExiste)
}

func bloc(b []byte) *windows.DataBlob {
	if len(b) == 0 {
		return &windows.DataBlob{}
	}
	return &windows.DataBlob{Size: uint32(len(b)), Data: &b[0]}
}

func lisBloc(b windows.DataBlob) []byte {
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(b.Data)))
	return append([]byte(nil), unsafe.Slice(b.Data, b.Size)...)
}

// Scelle chiffre un texte pour cette session Windows : copié ailleurs, il ne se lit plus.
func Scelle(s string) (string, error) {
	var r windows.DataBlob
	if err := windows.CryptProtectData(bloc([]byte(s)), nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &r); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(lisBloc(r)), nil
}

// Descelle relit un texte chiffré par Scelle, sur le même ordinateur et la même session.
func Descelle(s string) (string, error) {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return "", err
	}
	var r windows.DataBlob
	if err := windows.CryptUnprotectData(bloc(b), nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &r); err != nil {
		return "", errors.New("Le mot de passe de la boîte mail a été enregistré sur un autre ordinateur : le saisir à nouveau dans « La SCI ».")
	}
	return string(lisBloc(r)), nil
}

// Verrouille empêche deux fenêtres d'écrire dans le même dossier. Windows rend le verrou à la fermeture.
func Verrouille(dossier string) (func(), error) {
	p, err := windows.UTF16PtrFromString(filepath.Join(dossier, "ouvert"))
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(p, windows.GENERIC_WRITE, 0, nil, windows.OPEN_ALWAYS, windows.FILE_ATTRIBUTE_HIDDEN|windows.FILE_FLAG_DELETE_ON_CLOSE, 0)
	if errors.Is(err, windows.ERROR_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_ACCESS_DENIED) && existe(dossier) {
		return nil, ErrDejaOuvert
	}
	if err != nil {
		return nil, err
	}
	return func() { windows.CloseHandle(h) }, nil
}

func existe(dossier string) bool {
	_, err := os.Stat(filepath.Join(dossier, "ouvert"))
	return err == nil
}

// Rappelle met devant la fenêtre déjà ouverte.
func Rappelle() bool {
	h, _, _ := trouveFenetre.Call(0, uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(titre))))
	if h == 0 {
		return false
	}
	montreFenetre.Call(h, windows.SW_RESTORE)
	metDevant.Call(h)
	return true
}

// Annonce affiche un message quand la fenêtre de Bailio ne peut pas s'ouvrir.
func Annonce(texte string) {
	windows.MessageBox(0, windows.StringToUTF16Ptr(texte), windows.StringToUTF16Ptr(titre), windows.MB_OK|windows.MB_ICONINFORMATION|windows.MB_SETFOREGROUND)
}

// Cache la fenêtre de Bailio, restée vide.
func Cache() {
	if h, _, _ := trouveFenetre.Call(0, uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(titre)))); h != 0 {
		montreFenetre.Call(h, windows.SW_HIDE)
	}
}

// Fenetre ouvre l'application et rend la main à sa fermeture. Elle rend false si Windows n'a pas de quoi
// l'afficher (WebView2 absent) : l'appelant passe alors par le navigateur.
func Fenetre(url string) bool {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if v, err := webviewloader.GetInstalledVersion(); err != nil || v == "" {
		return false
	}
	local, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if err != nil {
		return false
	}
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		AutoFocus:     true,
		DataPath:      filepath.Join(local, "Bailio"),
		WindowOptions: webview2.WindowOptions{Title: titre, Width: 1320, Height: 900, IconId: 1, Center: true},
	})
	if w == nil {
		return false
	}
	defer w.Destroy()
	w.SetSize(760, 560, webview2.HintMin)
	w.Navigate(url)
	w.Run()
	return true
}
