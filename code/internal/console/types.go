package console

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Constantes partagées du fil d'évènements et de fermeture des relevés.
const (
	DelaiFermetureS = 0.5

	VerdictOK    = "OK"
	VerdictKO    = "KO"
	GraviteInfo  = "info"
	GraviteGrave = "grave"
)

var (
	ErrRelevesFermes = errors.New("lectures fermées")
	ErrTimeout       = errors.New("délai dépassé")
)

// Lien représente un lien cliquable attaché à un évènement.
type Lien struct {
	Libelle  string
	URL      string
	Platform string
	Context  string
	Commande string
	Ouvrir   bool
}

// Evenement est un évènement du flux partagé entre le fil et le tableau de chapitres.
type Evenement struct {
	Heure    float64
	Type     string
	Etape    string
	HasEtape bool
	Gravite  string
	Texte    string
	Liens    []Lien
	Donnees  map[string]any
}

// Action décrit une action exécutable et ses paramètres de confirmation.
type Action struct {
	ID          string
	Commande    string
	Quand       string
	Explication string
	Etape       *string
	Parametres  map[string]any
	Reussite    string
	SiArretee   bool
}

// ResultatProcessus représente la sortie capturée d'un sous-processus de lecture.
type ResultatProcessus struct {
	Args       []string
	ReturnCode int
	Stdout     string
	Stderr     string
}

// LanceurScript est la signature d'un lanceur injectable pour les relevés.
type LanceurScript func(argv []string, racine string, delaiS float64) (ResultatProcessus, error)

// GroupeReleves supervise les sous-processus de lecture avec un budget de fermeture partagé (0,5 s).
type GroupeReleves struct {
	Arret     chan struct{}
	mu        sync.Mutex
	arrete    bool
	fin       time.Time
	hasFin    bool
	processus map[int]chan struct{}
	creations map[chan struct{}]bool
	erreurs   []string
}

// NewGroupeReleves crée un groupe de relevés vide.
func NewGroupeReleves() *GroupeReleves {
	return &GroupeReleves{
		Arret:     make(chan struct{}),
		processus: make(map[int]chan struct{}),
		creations: make(map[chan struct{}]bool),
	}
}

// EstArrete indique si la fermeture du groupe a été déclenchée.
func (g *GroupeReleves) EstArrete() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.arrete
}

func (g *GroupeReleves) tuerGroupe(pid int) {
	if pid <= 0 {
		return
	}
	err := syscall.Kill(-pid, syscall.SIGKILL)
	if err != nil && !errors.Is(err, syscall.ESRCH) {
		g.mu.Lock()
		g.erreurs = append(g.erreurs, err.Error())
		g.mu.Unlock()
	}
}

// Fermer interrompt tous les relevés en cours avec un budget global de 0,5 s.
func (g *GroupeReleves) Fermer() error {
	g.mu.Lock()
	if !g.hasFin {
		g.fin = time.Now().Add(time.Duration(DelaiFermetureS * float64(time.Second)))
		g.hasFin = true
	}
	if !g.arrete {
		g.arrete = true
		close(g.Arret)
	}
	pids := make([]int, 0, len(g.processus))
	attentes := make([]chan struct{}, 0, len(g.processus)+len(g.creations))
	for pid, ch := range g.processus {
		pids = append(pids, pid)
		attentes = append(attentes, ch)
	}
	for ch := range g.creations {
		attentes = append(attentes, ch)
	}
	fin := g.fin
	g.mu.Unlock()

	for _, pid := range pids {
		g.tuerGroupe(pid)
	}
	depasse := false
	for _, ch := range attentes {
		reste := time.Until(fin)
		if reste <= 0 {
			select {
			case <-ch:
			default:
				depasse = true
			}
			continue
		}
		select {
		case <-ch:
		case <-time.After(reste):
			depasse = true
		}
	}
	g.mu.Lock()
	erreurs := append([]string(nil), g.erreurs...)
	g.mu.Unlock()
	if depasse {
		erreurs = append(erreurs, "budget de fermeture des relevés épuisé")
	}
	if len(erreurs) > 0 {
		return errors.New(strings.Join(erreurs, " ; "))
	}
	return nil
}

// Lancer exécute une commande de lecture avec délai maximal et capture UTF-8 tolérante.
func (g *GroupeReleves) Lancer(argv []string, racine string, delaiS float64) (ResultatProcessus, error) {
	return g.lancerInterne(argv, racine, delaiS, nil)
}

func (g *GroupeReleves) lancerInterne(argv []string, cwd string, delaiS float64, env []string) (ResultatProcessus, error) {
	fini := make(chan struct{})
	g.mu.Lock()
	if g.arrete {
		g.mu.Unlock()
		return ResultatProcessus{}, ErrRelevesFermes
	}
	g.creations[fini] = true
	g.mu.Unlock()

	defer func() {
		g.mu.Lock()
		delete(g.creations, fini)
		g.mu.Unlock()
		close(fini)
	}()

	if len(argv) == 0 {
		return ResultatProcessus{}, errors.New("commande vide")
	}
	cmd := exec.Command(argv[0], argv[1:]...)
	if cwd != "" {
		cmd.Dir = cwd
	}
	if env != nil {
		cmd.Env = env
	}
	cmd.Stdin = nil
	var stdoutBuf, stderrBuf bytes.Buffer
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}

	if err := cmd.Start(); err != nil {
		return ResultatProcessus{}, err
	}
	pid := cmd.Process.Pid
	g.mu.Lock()
	delete(g.creations, fini)
	g.processus[pid] = fini
	dejaArrete := g.arrete
	g.mu.Unlock()

	if dejaArrete {
		g.tuerGroupe(pid)
	}

	waitCh := make(chan error, 1)
	go func() {
		waitCh <- cmd.Wait()
	}()

	var waitErr error
	var timerCh <-chan time.Time
	if delaiS > 0 {
		timer := time.NewTimer(time.Duration(delaiS * float64(time.Second)))
		defer timer.Stop()
		timerCh = timer.C
	}

	depasse := false
	ferme := false
	select {
	case waitErr = <-waitCh:
	case <-timerCh:
		depasse = true
		g.tuerGroupe(pid)
		select {
		case waitErr = <-waitCh:
		case <-time.After(time.Duration(DelaiFermetureS * float64(time.Second))):
			g.mu.Lock()
			delete(g.processus, pid)
			if g.arrete {
				g.erreurs = append(g.erreurs, "budget de nettoyage des relevés épuisé")
			}
			g.mu.Unlock()
			return ResultatProcessus{}, errors.New("budget de nettoyage des relevés épuisé")
		}
	case <-g.Arret:
		ferme = true
		g.tuerGroupe(pid)
		g.mu.Lock()
		fin := g.fin
		hasFin := g.hasFin
		g.mu.Unlock()
		reste := time.Duration(DelaiFermetureS * float64(time.Second))
		if hasFin {
			reste = time.Until(fin)
		}
		if reste < 0 {
			reste = 0
		}
		select {
		case waitErr = <-waitCh:
		case <-time.After(reste):
			g.mu.Lock()
			delete(g.processus, pid)
			g.erreurs = append(g.erreurs, "budget de récolte des relevés épuisé")
			g.mu.Unlock()
			return ResultatProcessus{}, errors.New("budget de récolte des relevés épuisé")
		}
	}

	g.mu.Lock()
	delete(g.processus, pid)
	g.mu.Unlock()

	if ferme || g.EstArrete() {
		return ResultatProcessus{}, ErrRelevesFermes
	}
	if depasse {
		return ResultatProcessus{
			Args:   argv,
			Stdout: string(bytes.ToValidUTF8(stdoutBuf.Bytes(), []byte("\uFFFD"))),
			Stderr: string(bytes.ToValidUTF8(stderrBuf.Bytes(), []byte("\uFFFD"))),
		}, ErrTimeout
	}
	stdoutStr := strings.ReplaceAll(strings.ReplaceAll(string(bytes.ToValidUTF8(stdoutBuf.Bytes(), []byte("\uFFFD"))), "\r\n", "\n"), "\r", "\n")
	stderrStr := strings.ReplaceAll(strings.ReplaceAll(string(bytes.ToValidUTF8(stderrBuf.Bytes(), []byte("\uFFFD"))), "\r\n", "\n"), "\r", "\n")
	return ResultatProcessus{
		Args:       argv,
		ReturnCode: exitCodeFromErr(waitErr),
		Stdout:     stdoutStr,
		Stderr:     stderrStr,
	}, nil
}

// RacineParDefaut retourne MCA_CONSOLE_ROOT si défini, sinon cherche la racine du dépôt depuis cwd ou l'exécutable.
func RacineParDefaut() string {
	if remplacee := os.Getenv("MCA_CONSOLE_ROOT"); remplacee != "" {
		return remplacee
	}
	if wd, err := os.Getwd(); err == nil {
		cur := wd
		for {
			if _, err := os.Stat(filepath.Join(cur, "code", "internal", "console", "commands.toml")); err == nil {
				return cur
			}
			parent := filepath.Dir(cur)
			if parent == cur {
				break
			}
			cur = parent
		}
	}
	if exe, err := os.Executable(); err == nil {
		cur := filepath.Dir(exe)
		for {
			if _, err := os.Stat(filepath.Join(cur, "code", "internal", "console", "commands.toml")); err == nil {
				return cur
			}
			parent := filepath.Dir(cur)
			if parent == cur {
				break
			}
			cur = parent
		}
	}
	return "."
}
