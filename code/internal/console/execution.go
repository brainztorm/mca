package console

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/creack/pty"
	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

const (
	DernieresLignes      = 20
	DelaiTermS           = 10.0
	DelaiKillS           = 10.0
	PrefixeConfirmation  = "CONFIRM_"
	VariablePasAPas      = "MCA_PAS_A_PAS_DIR"
	VariableRemiseCiblee = "MCA_REMISE_CIBLEE"
)

var (
	reSeparateurs    = regexp.MustCompile(`[\r\n]`)
	reParametreExec  = regexp.MustCompile(`\{([A-Za-z_][A-Za-z0-9_]*)\}`)
	reParametreExact = regexp.MustCompile(`^\{([A-Za-z_][A-Za-z0-9_]*)\}$`)
	reANSITerminal   = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)|\x1b[()][A-Za-z0-9]|\x1b[=>78MDEHc]`)
	reControlesTerm  = regexp.MustCompile(`[\x00-\x08\x0b-\x1f\x7f]`)

	VariablesConfirmation = strSet(
		"CONFIRM_DESTROY", "CONFIRM_RESET", "CONFIRM_MCA",
		"CONFIRM_SETUP", "CONFIRM_PLATEFORME",
		"CONFIRM_RECREATE", "RECREATE_CLUSTER",
	)

	EnvJalons = map[string]string{"MCA_JALONS": "1"}

	binairesGoMCA = strSet(
		"mca-build",
		"mca-check",
		"mca-ci-step",
		"mca-console",
		"mca-controller",
		"mca-llm-preflight",
		"mca-netpol-gate",
		"mca-osv-refresh",
		"mca-platform",
		"mca-restore",
		"mca-sonar-gate",
		"mca-tools",
		"mca-ui-test",
		"mca-worker-repair",
		"mca-worker-ui",
	)

	executableCourantFn = os.Executable
)

// ErreurExecution signale un lancement refusé par les garde-fous de la console.
type ErreurExecution struct {
	Message string
}

func (e *ErreurExecution) Error() string { return e.Message }

// ResultatExecution résume l'exécution d'une commande dans un PTY ou le terminal.
type ResultatExecution struct {
	Code            int
	DureeS          float64
	Interrompu      bool
	DernieresLignes []string
}

func contientConfirmationAuto(argv []string) bool {
	return slices.Contains(argv, "--oui") || slices.Contains(argv, "--yes")
}

// -----------------------------------------------------------------------------
// Résolution directe des binaires Go MCA (zéro script shell ni Python)
// -----------------------------------------------------------------------------

func estFichierExecutable(chemin string) bool {
	st, err := os.Stat(chemin)
	return err == nil && !st.IsDir() && st.Mode()&0o111 != 0
}

// TrouverBinaireGo recherche un binaire Go MCA dans l'ordre :
// 1) même dossier que l'exécutable courant,
// 2) <racine>/.local/bin/mca/<os>-<arch>/<nom> puis <racine>/.local/bin/mca/<nom>,
// 3) PATH via exec.LookPath.
func TrouverBinaireGo(racine, nom string) (string, error) {
	if exe, err := executableCourantFn(); err == nil && exe != "" {
		frere := filepath.Join(filepath.Dir(exe), nom)
		if estFichierExecutable(frere) {
			return frere, nil
		}
	}
	if racine != "" {
		candidats := []string{
			filepath.Join(racine, ".local", "bin", "mca", runtime.GOOS+"-"+runtime.GOARCH, nom),
			filepath.Join(racine, ".local", "bin", "mca", nom),
		}
		for _, c := range candidats {
			if estFichierExecutable(c) {
				return c, nil
			}
		}
	}
	if chemin, err := exec.LookPath(nom); err == nil && chemin != "" {
		return chemin, nil
	}
	return "", &ErreurExecution{
		Message: fmt.Sprintf("binaire Go « %s » introuvable (cherché à côté de l'exécutable, dans .local/bin/mca et dans PATH)", nom),
	}
}

func normaliserCheminRelatifMCA(racine, arg string) string {
	s := filepath.ToSlash(arg)
	if racine != "" {
		pref := strings.TrimRight(filepath.ToSlash(racine), "/") + "/"
		s = strings.TrimPrefix(s, pref)
	}
	s = strings.TrimPrefix(s, "./")
	return s
}

// ResoudreCommandeGo résout directement les binaires Go MCA (`mca-*`) dans
// `.local/bin/mca/<os>-<arch>/` ou `PATH` et refuse tout script local `.sh`/`.py`.
func ResoudreCommandeGo(racine string, argv []string) ([]string, error) {
	if len(argv) == 0 {
		return nil, &ErreurExecution{Message: "commande vide"}
	}
	prog := normaliserCheminRelatifMCA(racine, argv[0])
	rest := argv[1:]

	if prog == "source" {
		return nil, &ErreurExecution{Message: "la commande interne « source » n'est pas exécutable directement"}
	}

	if prog == "bash" || prog == "sh" || prog == "/bin/bash" || prog == "/bin/sh" {
		if len(rest) > 0 {
			cible := normaliserCheminRelatifMCA(racine, rest[0])
			if strings.HasPrefix(cible, "bin/") || strings.HasPrefix(cible, "code/") || strings.HasSuffix(cible, ".sh") {
				return nil, &ErreurExecution{Message: fmt.Sprintf("script shell refusé : %s (MCA n'exécute que les binaires Go)", cible)}
			}
		}
	}

	baseProg := filepath.Base(prog)
	if strings.HasPrefix(baseProg, "python") {
		if len(rest) > 0 {
			cible := normaliserCheminRelatifMCA(racine, rest[0])
			if strings.HasPrefix(cible, "code/") || strings.HasSuffix(cible, ".py") {
				return nil, &ErreurExecution{Message: fmt.Sprintf("script Python refusé : %s (MCA n'exécute que les binaires Go)", cible)}
			}
		}
		return nil, &ErreurExecution{Message: fmt.Sprintf("interpréteur Python refusé : %s (MCA n'exécute que les binaires Go)", prog)}
	}

	if strings.HasPrefix(prog, "bin/") && strings.HasSuffix(prog, ".sh") {
		return nil, &ErreurExecution{Message: fmt.Sprintf("script shell refusé : %s (MCA n'exécute que les binaires Go)", prog)}
	}
	if strings.HasPrefix(prog, "code/") && (strings.HasSuffix(prog, ".sh") || strings.HasSuffix(prog, ".py")) {
		return nil, &ErreurExecution{Message: fmt.Sprintf("script local refusé : %s (MCA n'exécute que les binaires Go)", prog)}
	}

	// Binaire Go MCA nommé directement : résolution dans le répertoire frère, .local/bin/mca ou PATH.
	if binairesGoMCA[prog] {
		bin, err := TrouverBinaireGo(racine, prog)
		if err != nil {
			return nil, err
		}
		return append([]string{bin}, rest...), nil
	}

	// Binaire déjà résolu en chemin absolu ou outil système externe (ex. kubectl, git).
	return append([]string(nil), argv...), nil
}

// LancerCommandeGo résout argv vers le binaire Go correspondant et l'exécute avec un délai borné.
func LancerCommandeGo(argv []string, racine string, delaiS float64) (ResultatProcessus, error) {
	resolved, err := ResoudreCommandeGo(racine, argv)
	if err != nil {
		return ResultatProcessus{}, err
	}
	ctx := context.Background()
	var cancel context.CancelFunc
	if delaiS > 0 {
		ctx, cancel = context.WithTimeout(ctx, time.Duration(delaiS*float64(time.Second)))
		defer cancel()
	}
	cmd := exec.CommandContext(ctx, resolved[0], resolved[1:]...)
	cmd.Dir = racine
	cmd.Env = EnvironnementHerite(nil, nil)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	runErr := cmd.Run()
	if ctx.Err() != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return ResultatProcessus{}, ErrTimeout
	}
	if runErr != nil {
		var exitErr *exec.ExitError
		if !errors.As(runErr, &exitErr) {
			return ResultatProcessus{}, runErr
		}
	}
	return ResultatProcessus{
		ReturnCode: exitCodeFromErr(runErr),
		Stdout:     stdout.String(),
		Stderr:     stderr.String(),
	}, nil
}

// -----------------------------------------------------------------------------
// Construction de l'argv et garde-fous d'environnement
// -----------------------------------------------------------------------------

// ConstruireArgv substitue les paramètres `{NOM}` dans le gabarit d'une commande du catalogue.
func ConstruireArgv(cmd Commande, valeursParametres map[string]string) ([]string, error) {
	declares := make(map[string]Parametre, len(cmd.Parametres))
	for _, p := range cmd.Parametres {
		declares[p.Nom] = p
	}
	var inconnus []string
	for k := range valeursParametres {
		if _, ok := declares[k]; !ok {
			inconnus = append(inconnus, k)
		}
	}
	sort.Strings(inconnus)
	if len(inconnus) > 0 {
		return nil, &ErreurExecution{Message: fmt.Sprintf("paramètre(s) inconnu(s) pour %s : %s", cmd.ID, formatPyList(inconnus))}
	}

	valeur := func(nom string) (string, error) {
		v := valeursParametres[nom]
		p := declares[nom]
		oblig := true
		if p.HasObligatoire {
			oblig = p.Obligatoire
		}
		if v == "" && oblig {
			return "", &ErreurExecution{Message: fmt.Sprintf("%s : le paramètre %s est obligatoire", cmd.ID, nom)}
		}
		return v, nil
	}

	var argv []string
	for _, arg := range cmd.Commande {
		matches := reParametreExec.FindAllStringSubmatch(arg, -1)
		for _, m := range matches {
			if _, ok := declares[m[1]]; !ok {
				return nil, &ErreurExecution{Message: fmt.Sprintf("%s : paramètre {%s} du gabarit non déclaré", cmd.ID, m[1])}
			}
		}
		if len(matches) == 0 {
			argv = append(argv, arg)
			continue
		}
		if m := reParametreExact.FindStringSubmatch(arg); m != nil {
			v, err := valeur(m[1])
			if err != nil {
				return nil, err
			}
			if v == "" {
				continue
			}
			argv = append(argv, v)
			continue
		}
		var subErr error
		remplace := reParametreExec.ReplaceAllStringFunc(arg, func(tok string) string {
			if subErr != nil {
				return tok
			}
			nom := tok[1 : len(tok)-1]
			v, err := valeur(nom)
			if err != nil {
				subErr = err
				return tok
			}
			return v
		})
		if subErr != nil {
			return nil, subErr
		}
		argv = append(argv, remplace)
	}
	if contientConfirmationAuto(argv) {
		return nil, &ErreurExecution{Message: "« --oui » / « --yes » refusé : la console ne répond jamais à la place de l'utilisateur"}
	}
	return argv, nil
}

// EnvironnementAction vérifie qu'aucune variable d'environnement arbitraire n'est ajoutée à une action.
func EnvironnementAction(action *Action, commandeID string, ajouts map[string]string) (map[string]string, error) {
	_ = action
	_ = commandeID
	if len(ajouts) > 0 {
		cles := make([]string, 0, len(ajouts))
		for k := range ajouts {
			cles = append(cles, k)
		}
		sort.Strings(cles)
		return nil, &ErreurExecution{Message: fmt.Sprintf("ajout d'environnement refusé : %s", formatPyList(cles))}
	}
	return map[string]string{}, nil
}

// EnvironnementHeriteMap nettoie les variables de confirmation héritées puis ajoute envSup.
func EnvironnementHeriteMap(envSup map[string]string, base map[string]string) map[string]string {
	out := make(map[string]string)
	if base == nil {
		for _, kv := range os.Environ() {
			k, v, ok := strings.Cut(kv, "=")
			if !ok {
				continue
			}
			if !estVarNettoyee(k) {
				out[k] = v
			}
		}
	} else {
		for k, v := range base {
			if !estVarNettoyee(k) {
				out[k] = v
			}
		}
	}
	for k, v := range envSup {
		out[k] = v
	}
	return out
}

func estVarNettoyee(k string) bool {
	return VariablesConfirmation[k] || k == VariablePasAPas || k == VariableRemiseCiblee || strings.HasPrefix(k, PrefixeConfirmation)
}

// EnvironnementHerite retourne l'environnement formaté pour exec.Cmd.Env.
func EnvironnementHerite(envSup map[string]string, base map[string]string) []string {
	m := EnvironnementHeriteMap(envSup, base)
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]string, len(keys))
	for i, k := range keys {
		out[i] = k + "=" + m[k]
	}
	return out
}

// SessionDuJournal retourne le dossier parent de sorties/ (`<session>/sorties/<action>.log`).
func SessionDuJournal(journalChemin string) string {
	if journalChemin == "" {
		return ""
	}
	abs, err := filepath.Abs(journalChemin)
	if err != nil {
		return ""
	}
	return filepath.Dir(filepath.Dir(abs))
}

// realpathLike résout les liens symboliques même si le dernier segment n'existe pas encore.
func realpathLike(p string) string {
	abs, err := filepath.Abs(p)
	if err != nil {
		return filepath.Clean(p)
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return resolved
	}
	var suffix []string
	cur := abs
	for {
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		suffix = append([]string{filepath.Base(cur)}, suffix...)
		cur = parent
		if resolved, err := filepath.EvalSymlinks(cur); err == nil {
			parts := append([]string{resolved}, suffix...)
			return filepath.Join(parts...)
		}
	}
	return filepath.Clean(abs)
}

// DossierSousSession vérifie que valeur est un chemin absolu strictement sous session (sans symlink/.. sortant).
func DossierSousSession(valeur, session string) bool {
	if session == "" || !filepath.IsAbs(valeur) {
		return false
	}
	base := realpathLike(session)
	chemin := realpathLike(valeur)
	if chemin == base {
		return false
	}
	rel, err := filepath.Rel(base, chemin)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	return true
}

// VerifierEnvSup est le dernier rempart avant lancement de tout sous-processus.
func VerifierEnvSup(envSup map[string]string, argv []string, session string) error {
	_ = session
	for nom, valeur := range envSup {
		if nom == "MCA_JALONS" && valeur == "1" {
			continue
		}
		if nom == "CONFIRM_PLATEFORME" && valeur == "1" &&
			len(argv) >= 3 && filepath.Base(argv[0]) == "mca-platform" && argv[1] == "platform" &&
			(argv[2] == "stop" || argv[2] == "stop-and-reset") {
			continue
		}
		return &ErreurExecution{Message: fmt.Sprintf("variable d'environnement refusée : %s (seul CONFIRM_PLATEFORME=1 pour mca-platform platform stop / stop-and-reset est permis)", nom)}
	}
	return nil
}

// -----------------------------------------------------------------------------
// Découpage en lignes et décodage UTF-8 incrémental
// -----------------------------------------------------------------------------

// Decoupeur découpe un flux texte sur `\r` et `\n` en ignorant les segments vides.
type Decoupeur struct {
	reste string
}

func (d *Decoupeur) Ajouter(texte string) []string {
	parts := reSeparateurs.Split(d.reste+texte, -1)
	d.reste = parts[len(parts)-1]
	var out []string
	for _, l := range parts[:len(parts)-1] {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

func (d *Decoupeur) Finir() []string {
	if d.reste == "" {
		return nil
	}
	r := d.reste
	d.reste = ""
	return []string{r}
}

// Lignes découpe une suite de fragments sans perdre la dernière ligne.
func Lignes(fragments []string) []string {
	var d Decoupeur
	var sortie []string
	for _, f := range fragments {
		sortie = append(sortie, d.Ajouter(f)...)
	}
	sortie = append(sortie, d.Finir()...)
	return sortie
}

type decodeurUTF8Incremental struct {
	buf []byte
}

func (d *decodeurUTF8Incremental) decode(chunk []byte, final bool) string {
	d.buf = append(d.buf, chunk...)
	var out strings.Builder
	for len(d.buf) > 0 {
		if !final && !utf8.FullRune(d.buf) {
			break
		}
		r, size := utf8.DecodeRune(d.buf)
		out.WriteRune(r)
		d.buf = d.buf[size:]
	}
	return out.String()
}

// -----------------------------------------------------------------------------
// Signaux et interruption
// -----------------------------------------------------------------------------

func signalerGroupe(pid int, sig syscall.Signal) bool {
	if pid <= 0 {
		return false
	}
	return syscall.Kill(-pid, sig) == nil
}

// Execution suit le processus en cours pour permettre son interruption depuis une autre goroutine.
type Execution struct {
	DelaiTermS  float64
	mu          sync.Mutex
	pid         int
	termine     bool
	interrompue bool
	minuteur    *time.Timer
}

func NewExecution(delaiTermS float64) *Execution {
	if delaiTermS <= 0 {
		delaiTermS = DelaiTermS
	}
	return &Execution{DelaiTermS: delaiTermS}
}

func (e *Execution) attacher(pid int) {
	e.mu.Lock()
	e.pid = pid
	e.termine = false
	demandee := e.interrompue
	delai := e.DelaiTermS
	e.mu.Unlock()
	if demandee {
		e.signaler(pid, delai)
	}
}

func (e *Execution) detacher() {
	e.mu.Lock()
	e.termine = true
	e.pid = 0
	if e.minuteur != nil {
		e.minuteur.Stop()
		e.minuteur = nil
	}
	e.mu.Unlock()
}

func (e *Execution) signaler(pid int, delai float64) bool {
	if !signalerGroupe(pid, syscall.SIGINT) {
		return false
	}
	e.mu.Lock()
	if !e.termine && e.pid == pid {
		e.minuteur = time.AfterFunc(time.Duration(delai*float64(time.Second)), func() {
			e.mu.Lock()
			vivant := !e.termine && e.pid == pid
			e.mu.Unlock()
			if vivant {
				signalerGroupe(pid, syscall.SIGTERM)
			}
		})
	}
	e.mu.Unlock()
	return true
}

func (e *Execution) EnCours() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.pid > 0 && !e.termine
}

func (e *Execution) Interrompue() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.interrompue
}

// Interrompre demande SIGINT au groupe du processus puis SIGTERM après DelaiTermS.
func (e *Execution) Interrompre() bool {
	e.mu.Lock()
	pid := e.pid
	termine := e.termine
	delai := e.DelaiTermS
	if pid == 0 && !termine {
		e.interrompue = true
		e.mu.Unlock()
		return true
	}
	if termine || pid == 0 {
		e.mu.Unlock()
		return false
	}
	e.interrompue = true
	e.mu.Unlock()

	if !e.signaler(pid, delai) {
		e.mu.Lock()
		e.interrompue = false
		e.mu.Unlock()
		return false
	}
	return true
}

// ArreterProprement envoie SIGINT, attend delaiTerm, SIGTERM, attend delaiKill, puis SIGKILL.
func ArreterProprement(pid int, done <-chan error, delaiTerm, delaiKill float64) {
	if pid <= 0 {
		return
	}
	if delaiTerm <= 0 {
		delaiTerm = DelaiTermS
	}
	if delaiKill <= 0 {
		delaiKill = DelaiKillS
	}
	select {
	case err := <-done:
		_ = err
		return
	default:
	}
	for _, step := range []struct {
		sig   syscall.Signal
		delai float64
	}{
		{syscall.SIGINT, delaiTerm},
		{syscall.SIGTERM, delaiKill},
	} {
		signalerGroupe(pid, step.sig)
		select {
		case err := <-done:
			_ = err
			return
		case <-time.After(time.Duration(step.delai * float64(time.Second))):
		}
	}
	signalerGroupe(pid, syscall.SIGKILL)
	err := <-done
	_ = err
}

func exitCodeFromErr(err error) int {
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		if ws, ok := exitErr.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
			return -int(ws.Signal())
		}
		return exitErr.ExitCode()
	}
	return 1
}

// -----------------------------------------------------------------------------
// Exécution sous pseudo-terminal (PTY pur Go via github.com/creack/pty)
// -----------------------------------------------------------------------------

// Executer lance argv (résolu en binaire Go) dans racine sous un pseudo-terminal ; chaque ligne va à sortieLigne et journalChemin.
func Executer(argv []string, racine string, envSup map[string]string, sortieLigne func(string), journalChemin string, arret *Execution) (ResultatExecution, error) {
	if contientConfirmationAuto(argv) {
		return ResultatExecution{}, &ErreurExecution{Message: "« --oui » / « --yes » refusé : la console ne répond jamais à la place de l'utilisateur"}
	}
	if err := VerifierEnvSup(envSup, argv, SessionDuJournal(journalChemin)); err != nil {
		return ResultatExecution{}, err
	}
	debut := time.Now()
	derniere := make([]string, 0, DernieresLignes)
	var blocEchecs []string
	estVerify := slices.Contains(argv, "--verify")
	var journal *os.File
	if journalChemin != "" {
		if err := os.MkdirAll(filepath.Dir(realpathLike(journalChemin)), 0o755); err != nil {
			return ResultatExecution{}, err
		}
		f, err := os.OpenFile(journalChemin, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return ResultatExecution{}, err
		}
		journal = f
		defer func() { _ = journal.Close() }()
	}
	emettre := func(ligne string) {
		if len(derniere) == DernieresLignes {
			copy(derniere, derniere[1:])
			derniere[DernieresLignes-1] = ligne
		} else {
			derniere = append(derniere, ligne)
		}
		if estVerify {
			if strings.TrimSpace(ligne) == "ÉCHECS ET ACTIONS :" {
				blocEchecs = []string{ligne}
			} else if len(blocEchecs) > 0 && !strings.HasPrefix(blocEchecs[len(blocEchecs)-1], "===") {
				blocEchecs = append(blocEchecs, ligne)
			}
		}
		if journal != nil {
			_, _ = io.WriteString(journal, ligne+"\n")
		}
		if sortieLigne != nil {
			sortieLigne(ligne)
		}
	}

	if len(argv) == 0 {
		emettre("impossible de lancer ? : commande vide")
		return ResultatExecution{Code: 127, DureeS: time.Since(debut).Seconds(), DernieresLignes: derniere}, nil
	}

	resolved, err := ResoudreCommandeGo(racine, argv)
	if err != nil {
		return ResultatExecution{}, err
	}

	maitre, slave, err := pty.Open()
	if err != nil {
		return ResultatExecution{}, err
	}
	defer func() { _ = maitre.Close() }()

	cmd := exec.Command(resolved[0], resolved[1:]...)
	cmd.Dir = racine
	cmd.Env = EnvironnementHerite(envSup, nil)
	cmd.Stdin = nil
	cmd.Stdout = slave
	cmd.Stderr = slave
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}

	if err := cmd.Start(); err != nil {
		_ = slave.Close()
		emettre(fmt.Sprintf("impossible de lancer %s : %v", resolved[0], err))
		return ResultatExecution{Code: 127, DureeS: time.Since(debut).Seconds(), DernieresLignes: derniere}, nil
	}
	_ = slave.Close()

	pid := cmd.Process.Pid
	if arret != nil {
		arret.attacher(pid)
		defer arret.detacher()
	}

	waitDone := make(chan error, 1)
	go func() {
		waitDone <- cmd.Wait()
	}()

	var dec decodeurUTF8Incremental
	var decoupeur Decoupeur
	buf := make([]byte, 4096)
	fd := int(maitre.Fd())

	var waitErr error
	waited := false

	for {
		pfd := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		nReady, pollErr := unix.Poll(pfd, 200)
		if pollErr == unix.EINTR {
			continue
		}
		if nReady == 0 {
			if !waited {
				select {
				case waitErr = <-waitDone:
					waited = true
				default:
				}
			}
			if waited {
				break
			}
			continue
		}
		n, readErr := maitre.Read(buf)
		if n > 0 {
			for _, ligne := range decoupeur.Ajouter(dec.decode(buf[:n], false)) {
				emettre(ligne)
			}
		}
		if readErr != nil {
			break
		}
	}
	for _, ligne := range append(decoupeur.Ajouter(dec.decode(nil, true)), decoupeur.Finir()...) {
		emettre(ligne)
	}

	if !waited {
		waitErr = <-waitDone
	}
	code := exitCodeFromErr(waitErr)
	interrompu := arret != nil && arret.Interrompue()
	if interrompu {
		signalerGroupe(pid, syscall.SIGTERM)
	}
	lignesFinales := derniere
	if len(blocEchecs) > 0 {
		lignesFinales = blocEchecs
	}
	return ResultatExecution{
		Code:            code,
		DureeS:          time.Since(debut).Seconds(),
		Interrompu:      interrompu,
		DernieresLignes: lignesFinales,
	}, nil
}

// -----------------------------------------------------------------------------
// Terminal rendu au processus (PTY pur Go via creack/pty, macOS & Linux)
// -----------------------------------------------------------------------------

type syncWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (s *syncWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w.Write(p)
}

// LignesDuTerminal extrait les maximum dernières lignes lisibles d'un enregistrement de terminal.
func LignesDuTerminal(texte string, maximum int) []string {
	if maximum <= 0 {
		maximum = DernieresLignes
	}
	texte = reANSITerminal.ReplaceAllString(strings.ReplaceAll(texte, "\r\n", "\n"), "")
	var out []string
	for _, brut := range strings.Split(texte, "\n") {
		var segments []string
		for _, seg := range strings.Split(brut, "\r") {
			if seg != "" {
				segments = append(segments, seg)
			}
		}
		ligne := ""
		if len(segments) > 0 {
			ligne = segments[len(segments)-1]
		}
		var propre []rune
		for _, r := range ligne {
			if r == '\b' {
				if len(propre) > 0 {
					propre = propre[:len(propre)-1]
				}
			} else {
				propre = append(propre, r)
			}
		}
		s := strings.ReplaceAll(string(propre), "\t", " ")
		s = strings.TrimRight(reControlesTerm.ReplaceAllString(s, ""), " \t\r\n")
		if s != "" {
			out = append(out, s)
		}
	}
	if len(out) > maximum {
		out = out[len(out)-maximum:]
	}
	return out
}

// ExecuterTerminal lance argv (résolu en binaire Go) en lui rendant le terminal de l'utilisateur via creack/pty
// quand stdin/stdout sont des TTY, ou en mode non interactif avec io.MultiWriter sinon (macOS & Linux).
func ExecuterTerminal(argv []string, racine string, envSup map[string]string, journalChemin string, sortie io.Writer) (ResultatExecution, error) {
	if contientConfirmationAuto(argv) {
		return ResultatExecution{}, &ErreurExecution{Message: "« --oui » / « --yes » refusé : la console ne répond jamais à la place de l'utilisateur"}
	}
	if err := VerifierEnvSup(envSup, argv, ""); err != nil {
		return ResultatExecution{}, err
	}
	if sortie == nil {
		sortie = os.Stdout
	}
	debut := time.Now()
	if len(argv) == 0 {
		msg := "impossible de lancer ? : commande vide"
		_, _ = io.WriteString(sortie, msg+"\n")
		return ResultatExecution{Code: 127, DureeS: time.Since(debut).Seconds(), DernieresLignes: []string{msg}}, nil
	}

	resolved, err := ResoudreCommandeGo(racine, argv)
	if err != nil {
		return ResultatExecution{}, err
	}

	var journal *os.File
	if journalChemin != "" {
		if err := os.MkdirAll(filepath.Dir(realpathLike(journalChemin)), 0o755); err != nil {
			return ResultatExecution{}, err
		}
		f, err := os.OpenFile(journalChemin, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return ResultatExecution{}, err
		}
		journal = f
		defer func() { _ = journal.Close() }()
	}

	var capture bytes.Buffer
	writers := []io.Writer{sortie, &capture}
	if journal != nil {
		writers = append(writers, journal)
	}
	dest := io.MultiWriter(writers...)

	cmd := exec.Command(resolved[0], resolved[1:]...)
	cmd.Dir = racine
	cmd.Env = EnvironnementHerite(envSup, nil)

	sortieFile, sortieEstOS := sortie.(*os.File)
	interactif := sortieEstOS &&
		term.IsTerminal(int(os.Stdin.Fd())) &&
		term.IsTerminal(int(sortieFile.Fd()))

	var runErr error
	if interactif {
		runErr = executerDansPTY(cmd, dest)
	} else {
		sw := &syncWriter{w: dest}
		cmd.Stdin = os.Stdin
		cmd.Stdout = sw
		cmd.Stderr = sw
		runErr = cmd.Run()
	}

	if runErr != nil {
		var exitErr *exec.ExitError
		if !errors.As(runErr, &exitErr) {
			msg := fmt.Sprintf("impossible de lancer %s : %v", resolved[0], runErr)
			_, _ = io.WriteString(dest, msg+"\n")
			return ResultatExecution{Code: 127, DureeS: time.Since(debut).Seconds(), DernieresLignes: []string{msg}}, nil
		}
	}

	duree := time.Since(debut).Seconds()
	code := exitCodeFromErr(runErr)
	interrompu := false
	if code < 0 {
		interrompu = code == -int(syscall.SIGINT)
		code = 128 - code
	}
	texte := string(bytes.ToValidUTF8(capture.Bytes(), []byte("\uFFFD")))
	lignes := LignesDuTerminal(texte, DernieresLignes)
	if code != 0 && strings.Contains(texte, "^C") {
		interrompu = true
	}
	return ResultatExecution{
		Code:            code,
		DureeS:          duree,
		Interrompu:      interrompu,
		DernieresLignes: lignes,
	}, nil
}

func executerDansPTY(cmd *exec.Cmd, dest io.Writer) error {
	ptmx, err := pty.Start(cmd)
	if err != nil {
		return err
	}
	defer func() { _ = ptmx.Close() }()

	chWinch := make(chan os.Signal, 1)
	signal.Notify(chWinch, syscall.SIGWINCH)
	doneWinch := make(chan struct{})
	go func() {
		for {
			select {
			case <-doneWinch:
				return
			case <-chWinch:
				_ = pty.InheritSize(os.Stdin, ptmx)
			}
		}
	}()
	chWinch <- syscall.SIGWINCH
	defer func() {
		signal.Stop(chWinch)
		close(doneWinch)
	}()

	oldState, rawErr := term.MakeRaw(int(os.Stdin.Fd()))
	if rawErr == nil {
		defer func() { _ = term.Restore(int(os.Stdin.Fd()), oldState) }()
	}

	go func() {
		_, _ = io.Copy(ptmx, os.Stdin)
	}()

	_, _ = io.Copy(dest, ptmx)
	return cmd.Wait()
}

// LancerDetache lance argv (résolu en binaire Go) à part sans l'attendre (nouvelle session, stdin fermé) et rend son PID.
func LancerDetache(argv []string, racine, journalChemin string, envSup map[string]string) (int, error) {
	if contientConfirmationAuto(argv) {
		return 0, &ErreurExecution{Message: "« --oui » / « --yes » refusé : la console ne répond jamais à la place de l'utilisateur"}
	}
	for nom := range envSup {
		if strings.HasPrefix(nom, PrefixeConfirmation) {
			return 0, &ErreurExecution{Message: fmt.Sprintf("variable d'environnement refusée : %s (une commande détachée ne confirme rien)", nom)}
		}
	}
	if err := VerifierEnvSup(envSup, argv, ""); err != nil {
		return 0, err
	}
	if len(argv) == 0 {
		return 0, &ErreurExecution{Message: "impossible de lancer à part ? : commande vide"}
	}
	resolved, err := ResoudreCommandeGo(racine, argv)
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(filepath.Dir(realpathLike(journalChemin)), 0o755); err != nil {
		return 0, &ErreurExecution{Message: fmt.Sprintf("impossible de lancer à part %s : %v", resolved[0], err)}
	}
	journal, err := os.OpenFile(journalChemin, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return 0, &ErreurExecution{Message: fmt.Sprintf("impossible de lancer à part %s : %v", resolved[0], err)}
	}
	cmd := exec.Command(resolved[0], resolved[1:]...)
	cmd.Dir = racine
	cmd.Env = EnvironnementHerite(envSup, nil)
	cmd.Stdin = nil
	cmd.Stdout = journal
	cmd.Stderr = journal
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}

	if err := cmd.Start(); err != nil {
		_ = journal.Close()
		return 0, &ErreurExecution{Message: fmt.Sprintf("impossible de lancer à part %s : %v", resolved[0], err)}
	}
	_ = journal.Close()
	go func() { _ = cmd.Wait() }()
	return cmd.Process.Pid, nil
}
