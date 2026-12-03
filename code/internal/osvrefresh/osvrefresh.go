// Package osvrefresh est le portage Go de `internal/osvrefresh` (MCA-389, lot 3, contrats C-062 et C-063) :
// tient à jour une base OSV hors ligne vérifiée, prépare une copie de travail propre pour Renovate, écrit le journal (dont la ligne
// machine MCA-OSV-DB), et si une commande est fournie, la lance à la place de ce processus (`exec`).
package osvrefresh

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/brainztorm/mca/code/internal/store"

	"golang.org/x/sys/unix"
)

// Constantes de la version Python.
const (
	Prefix                = "MCA-OSV-DB "
	LatestURL             = "https://github.com/renovatebot/osv-offline/releases/latest/download/osv-offline.zip"
	meta                  = "mca-osv.json"
	lastCheck             = "derniere-question.json"
	lockName              = ".verrou"
	minFreeBeforeDownload = 150 * 1000 * 1000
)

var (
	versionRe = regexp.MustCompile(`^https://github\.com/renovatebot/osv-offline/releases/download/([A-Za-z0-9][A-Za-z0-9._-]{0,63})/osv-offline\.zip$`)
	entryRe   = regexp.MustCompile(`^[a-z0-9][a-z0-9.\-]{0,63}\.(nedb|idx\.json)$`)
	pubRe     = regexp.MustCompile(`^\d+-(\d{10}(?:\d{4})?)$`)
)

// Out reçoit les lignes du journal (la sortie standard en production).
var Out io.Writer = os.Stdout

func say(format string, a ...any) {
	_, _ = fmt.Fprintf(Out, "MCA (base de failles OSV) : %s\n", fmt.Sprintf(format, a...))
}

// Config reprend les réglages de la version Python.
type Config struct {
	Root, Work                                                      string
	CheckMinutes, AlertHours, MinNpmBytes, DownloadSeconds, LockSec int
}

type baseMeta struct {
	Version   string `json:"version"`
	Published *int64 `json:"published"`
	Installed *int64 `json:"installed"`
	NpmBytes  *int64 `json:"npm_bytes"`
	ZipBytes  int64  `json:"zip_bytes"`
	Source    string `json:"source"`
}

type lastCheckMeta struct {
	Checked *int64  `json:"checked"`
	Latest  *string `json:"latest"`
	Error   *string `json:"error"`
}

type npmEntry struct {
	ID       json.RawMessage `json:"id"`
	Affected json.RawMessage `json:"affected"`
}

// LogRecord est la ligne machine JSON émise sur Out après le préfixe Prefix (champs triés alphabétiquement).
type LogRecord struct {
	AlertHours       int     `json:"alert_hours"`
	CheckMinutes     int     `json:"check_minutes"`
	Checked          *int64  `json:"checked"`
	Installed        *int64  `json:"installed"`
	Latest           *string `json:"latest"`
	Previous         *string `json:"previous"`
	Published        *int64  `json:"published"`
	Reason           string  `json:"reason"`
	RenovateDownload bool    `json:"renovate_download"`
	Status           string  `json:"status"`
	Version          *string `json:"version"`
}

func quoteDisplay(s string) string {
	quote := '\''
	if strings.ContainsRune(s, '\'') && !strings.ContainsRune(s, '"') {
		quote = '"'
	}
	var b strings.Builder
	b.WriteRune(quote)
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r == quote {
				b.WriteRune('\\')
			}
			b.WriteRune(r)
		}
	}
	b.WriteRune(quote)
	return b.String()
}

// parsePythonInt analyse un entier décimal selon `int(s)` en Python (signe optionnel, `_` entre chiffres).
func parsePythonInt(s string) (int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, strconv.ErrSyntax
	}
	orig := s
	sign := ""
	if s[0] == '+' || s[0] == '-' {
		sign = s[:1]
		s = s[1:]
	}
	if s == "" || s[0] == '_' || s[len(s)-1] == '_' {
		return 0, &strconv.NumError{Func: "parsePythonInt", Num: orig, Err: strconv.ErrSyntax}
	}
	var b strings.Builder
	b.WriteString(sign)
	prevUnderscore := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '_' {
			if prevUnderscore {
				return 0, &strconv.NumError{Func: "parsePythonInt", Num: orig, Err: strconv.ErrSyntax}
			}
			prevUnderscore = true
			continue
		}
		if c < '0' || c > '9' {
			return 0, &strconv.NumError{Func: "parsePythonInt", Num: orig, Err: strconv.ErrSyntax}
		}
		prevUnderscore = false
		b.WriteByte(c)
	}
	return strconv.Atoi(b.String())
}

func envInt(env map[string]string, name string, def, min int) int {
	raw := strings.TrimSpace(env[name])
	if raw == "" {
		return def
	}
	v, err := parsePythonInt(raw)
	if err != nil || v < min {
		say("réglage %s=%s invalide : valeur par défaut %d utilisée", name, quoteDisplay(env[name]), def)
		return def
	}
	return v
}

// Settings lit les réglages dans l'environnement.
func Settings(env map[string]string) Config {
	c := Config{Root: env["OSV_DB_ROOT"], Work: env["OSV_OFFLINE_ROOT_DIR"]}
	if c.Root == "" {
		c.Root = "/tmp/renovate-cache/mca-osv"
	}
	if c.Work == "" {
		c.Work = "/tmp/osv-offline"
	}
	c.CheckMinutes = envInt(env, "OSV_DB_CHECK_MINUTES", 0, 0)
	c.AlertHours = envInt(env, "OSV_DB_ALERT_HOURS", 12, 1)
	c.MinNpmBytes = envInt(env, "OSV_DB_MIN_NPM_BYTES", 50*1000*1000, 1)
	c.DownloadSeconds = envInt(env, "OSV_DB_DOWNLOAD_SECONDS", 300, 10)
	c.LockSec = envInt(env, "OSV_DB_LOCK_SECONDS", 300, 0)
	return c
}

// PublishedAt est la date UTC portée par la version (heure historique ou seconde) ; ok=false si inconnue.
func PublishedAt(version string) (int64, bool) {
	m := pubRe.FindStringSubmatch(version)
	if m == nil {
		return 0, false
	}
	layout := "2006010215"
	if len(m[1]) == 14 {
		layout = "20060102150405"
	}
	t, err := time.ParseInLocation(layout, m[1], time.UTC)
	if err != nil {
		return 0, false
	}
	return t.Unix(), true
}

func ageText(seconds float64) string {
	hours := int(math.Floor(seconds / 3600))
	if hours <= 0 {
		return "moins d'1 h"
	}
	return fmt.Sprintf("%d h", hours)
}

func readJSONFile[T any](path string) (*T, bool) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	defer func() { _ = f.Close() }()
	var v T
	if err := json.NewDecoder(f).Decode(&v); err != nil {
		return nil, false
	}
	return &v, true
}

func encodeSpacedJSON(v any) (string, error) {
	var raw bytes.Buffer
	enc := json.NewEncoder(&raw)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return "", err
	}
	compact := bytes.TrimSuffix(raw.Bytes(), []byte("\n"))
	var out bytes.Buffer
	out.Grow(len(compact) + 32)
	inStr := false
	escaped := false
	for _, b := range compact {
		out.WriteByte(b)
		if inStr {
			if escaped {
				escaped = false
			} else if b == '\\' {
				escaped = true
			} else if b == '"' {
				inStr = false
			}
			continue
		}
		switch b {
		case '"':
			inStr = true
		case ',', ':':
			out.WriteByte(' ')
		}
	}
	return out.String(), nil
}

func writeJSONFile(path string, data any) error {
	encoded, err := store.MarshalPythonDefaultJSON(data)
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o666)
	if err != nil {
		return err
	}
	if _, err := f.Write(encoded); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// curl rend (code, sortie, première ligne d'erreur) sans jamais échouer (curl absent, délai dépassé…).
func curl(args []string, timeout int) (int, string, string) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout+15)*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "curl", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		var ee *exec.ExitError
		switch {
		case errors.As(err, &ee):
			code = ee.ExitCode()
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			return -1, "", fmt.Sprintf("Command '%s' timed out after %d seconds", formatArgList(append([]string{"curl"}, args...)), timeout+15)
		case errors.Is(err, exec.ErrNotFound) || errors.Is(err, os.ErrNotExist):
			return -1, "", "[Errno 2] No such file or directory: 'curl'"
		default:
			return -1, "", err.Error()
		}
	}
	first := ""
	for _, line := range strings.Split(stderr.String(), "\n") {
		if t := strings.TrimSpace(line); t != "" {
			first = t
			break
		}
	}
	if first == "" {
		first = fmt.Sprintf("curl code %d", code)
	}
	return code, stdout.String(), first
}

func formatArgList(items []string) string {
	q := make([]string, len(items))
	for i, s := range items {
		q[i] = quoteDisplay(s)
	}
	return "[" + strings.Join(q, ", ") + "]"
}

func latestVersion() (version, url, errText string) {
	code, out, err := curl([]string{"-sS", "-o", "/dev/null", "-w", "%{http_code} %{redirect_url}", "--connect-timeout", "10", "-m", "30", LatestURL}, 30)
	if code != 0 {
		return "", "", fmt.Sprintf("github.com injoignable (%s)", err)
	}
	status, rest, _ := strings.Cut(strings.TrimSpace(out), " ")
	u := strings.TrimSpace(rest)
	m := versionRe.FindStringSubmatch(u)
	switch status {
	case "301", "302", "303", "307", "308":
	default:
		m = nil
	}
	if m == nil {
		st := status
		if st == "" {
			st = "?"
		}
		if len([]rune(u)) > 120 {
			u = string([]rune(u)[:120])
		}
		return "", "", fmt.Sprintf("réponse inattendue de github.com (HTTP %s %s)", st, u)
	}
	return m[1], u, ""
}

// Base est une base gardée et intacte.
type Base struct {
	Dir       string
	Version   string
	Published *int64
	Installed *int64
	NpmBytes  int64
}

func currentBase(cfg Config) *Base {
	link := filepath.Join(cfg.Root, "current")
	if st, err := os.Lstat(link); err != nil || st.Mode()&os.ModeSymlink == 0 {
		return nil
	}
	target, err := filepath.EvalSymlinks(link)
	if err != nil {
		target, _ = filepath.Abs(link)
	}
	m, ok := readJSONFile[baseMeta](filepath.Join(target, meta))
	if !ok || m.Version == "" || m.NpmBytes == nil {
		return nil
	}
	st, err := os.Stat(filepath.Join(target, "npm.nedb"))
	if err != nil {
		return nil
	}
	npm := *m.NpmBytes
	if st.Size() < int64(cfg.MinNpmBytes) || st.Size() != npm {
		return nil
	}
	b := &Base{Dir: target, Version: m.Version, Installed: m.Installed, NpmBytes: npm}
	if m.Published != nil {
		p := *m.Published
		b.Published = &p
	} else if p, ok := PublishedAt(m.Version); ok {
		b.Published = &p
	}
	return b
}

func removeTree(path string) {
	if st, err := os.Lstat(path); err == nil {
		if st.IsDir() {
			_ = os.RemoveAll(path)
		} else {
			_ = os.Remove(path)
		}
	}
}

func freeBytes(path string) int64 {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return math.MaxInt64
	}
	return int64(st.Bavail) * int64(st.Bsize)
}

func checkArchive(cfg Config, zipPath, dest string) string {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		if errors.Is(err, zip.ErrFormat) || errors.Is(err, io.ErrUnexpectedEOF) {
			return "archive illisible (File is not a zip file)"
		}
		return fmt.Sprintf("archive illisible (%s)", err)
	}
	defer func() { _ = zr.Close() }()
	infos := zr.File
	var bad []string
	for _, i := range infos {
		if !entryRe.MatchString(i.Name) {
			bad = append(bad, i.Name)
		}
	}
	if len(infos) == 0 || len(bad) > 0 {
		if len(bad) > 0 {
			return fmt.Sprintf("archive inattendue (entrée %s)", quoteDisplay(bad[0]))
		}
		return "archive vide"
	}
	var npm *zip.File
	for _, i := range infos {
		if i.Name == "npm.nedb" {
			npm = i
			break
		}
	}
	if npm == nil {
		return "base npm absente de l'archive"
	}
	if int64(npm.UncompressedSize64) < int64(cfg.MinNpmBytes) {
		return fmt.Sprintf("base npm trop petite (%d octets ; minimum %d)", npm.UncompressedSize64, cfg.MinNpmBytes)
	}
	need := int64(50 * 1000 * 1000)
	for _, i := range infos {
		need += int64(i.UncompressedSize64)
	}
	if free := freeBytes(cfg.Root); free < need {
		return fmt.Sprintf("place insuffisante sur le disque de Renovate (%d Mo libres, %d Mo nécessaires)", free/1000000, need/1000000)
	}
	if err := os.MkdirAll(dest, 0o777); err != nil {
		return fmt.Sprintf("archive illisible (%s)", err)
	}
	for _, info := range infos { // lecture complète : la somme CRC de chaque fichier est contrôlée
		if why := extractOne(info, dest); why != "" {
			return why
		}
	}
	st, err := os.Stat(filepath.Join(dest, "npm.nedb"))
	if err != nil || st.Size() != int64(npm.UncompressedSize64) {
		return "base npm incomplète après extraction"
	}
	f, err := os.Open(filepath.Join(dest, "npm.nedb"))
	var first npmEntry
	validFirst := false
	if err == nil {
		line := readLine(f, 1<<24)
		_ = f.Close()
		if json.Unmarshal(line, &first) == nil {
			validFirst = len(first.ID) > 0 && len(first.Affected) > 0
		}
	}
	if !validFirst {
		return "contenu de la base npm illisible (première fiche non conforme)"
	}
	if data, err := os.ReadFile(filepath.Join(dest, "npm.idx.json")); err == nil {
		if !json.Valid(data) {
			return "index de la base npm illisible (npm.idx.json n'est pas du JSON valide)"
		}
	}
	return ""
}

func readLine(f *os.File, max int) []byte {
	buf := make([]byte, 0, 4096)
	one := make([]byte, 1)
	for len(buf) < max {
		n, err := f.Read(one)
		if n == 1 {
			buf = append(buf, one[0])
			if one[0] == '\n' {
				break
			}
		}
		if err != nil {
			break
		}
	}
	return buf
}

func extractOne(info *zip.File, dest string) string {
	rc, err := info.Open()
	if err != nil {
		return fmt.Sprintf("archive illisible (%s)", err)
	}
	defer func() { _ = rc.Close() }()
	out, err := os.Create(filepath.Join(dest, info.Name))
	if err != nil {
		return fmt.Sprintf("archive illisible (%s)", err)
	}
	if _, err := io.Copy(out, rc); err != nil {
		_ = out.Close()
		if errors.Is(err, zip.ErrChecksum) {
			return fmt.Sprintf("archive illisible (Bad CRC-32 for file %s)", quoteDisplay(info.Name))
		}
		return fmt.Sprintf("archive illisible (%s)", err)
	}
	if err := out.Close(); err != nil {
		return fmt.Sprintf("archive illisible (%s)", err)
	}
	return ""
}

// install télécharge et vérifie la version À CÔTÉ, puis la met en place atomiquement : (base, "") ou (nil, raison).
func install(cfg Config, version, url string, now float64) (*Base, string) {
	root := cfg.Root
	incoming := filepath.Join(root, "incoming")
	removeTree(incoming)
	if err := os.MkdirAll(incoming, 0o777); err != nil {
		return nil, err.Error()
	}
	defer removeTree(incoming)
	if free := freeBytes(root); free < minFreeBeforeDownload {
		return nil, fmt.Sprintf("place insuffisante sur le disque de Renovate (%d Mo libres)", free/1000000)
	}
	zipPath := filepath.Join(incoming, "osv-offline.zip")
	code, _, errText := curl([]string{"-fsSL", "--connect-timeout", "10", "-m", strconv.Itoa(cfg.DownloadSeconds), "-o", zipPath, url}, cfg.DownloadSeconds)
	if code != 0 {
		return nil, fmt.Sprintf("téléchargement impossible (%s)", errText)
	}
	zst, err := os.Stat(zipPath)
	if err != nil {
		return nil, fmt.Sprintf("téléchargement impossible (%s)", err)
	}
	dest := filepath.Join(incoming, "base")
	if why := checkArchive(cfg, zipPath, dest); why != "" {
		return nil, why
	}
	_ = os.Remove(zipPath)
	npmSt, _ := os.Stat(filepath.Join(dest, "npm.nedb"))
	var published *int64
	if p, ok := PublishedAt(version); ok {
		published = &p
	}
	installed := int64(now)
	npmSize := npmSt.Size()
	m := baseMeta{
		Version:   version,
		Published: published,
		Installed: &installed,
		NpmBytes:  &npmSize,
		ZipBytes:  zst.Size(),
		Source:    url,
	}
	if err := writeJSONFile(filepath.Join(dest, meta), m); err != nil {
		return nil, err.Error()
	}
	final := filepath.Join(root, fmt.Sprintf("v-%s-%d", version, installed))
	removeTree(final)
	if err := os.Rename(dest, final); err != nil {
		return nil, err.Error()
	}
	tmpLink := filepath.Join(root, "current.new")
	removeTree(tmpLink)
	if err := os.Symlink(filepath.Base(final), tmpLink); err != nil {
		return nil, err.Error()
	}
	if err := os.Rename(tmpLink, filepath.Join(root, "current")); err != nil { // bascule atomique : l'ancienne base servait jusqu'ici
		return nil, err.Error()
	}
	if fd, err := os.Open(root); err == nil {
		_ = fd.Sync()
		_ = fd.Close()
	}
	entries, _ := os.ReadDir(root) // l'ancienne base n'est retirée qu'une fois la nouvelle en place
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "v-") && filepath.Join(root, e.Name()) != final {
			removeTree(filepath.Join(root, e.Name()))
		}
	}
	return &Base{
		Dir:       final,
		Version:   version,
		Published: published,
		Installed: &installed,
		NpmBytes:  npmSize,
	}, ""
}

func copyToWork(cfg Config, base *Base) string {
	work := cfg.Work
	if err := os.MkdirAll(work, 0o777); err != nil {
		return fmt.Sprintf("copie de travail impossible (%s)", osErrText(err, work))
	}
	entries, err := os.ReadDir(work)
	if err != nil {
		return fmt.Sprintf("copie de travail impossible (%s)", osErrText(err, work))
	}
	for _, e := range entries {
		removeTree(filepath.Join(work, e.Name()))
	}
	list, err := os.ReadDir(base.Dir)
	if err != nil {
		return fmt.Sprintf("copie de travail impossible (%s)", osErrText(err, base.Dir))
	}
	names := make([]string, 0, len(list))
	for _, e := range list {
		names = append(names, e.Name())
	}
	sort.Strings(names)
	for _, n := range names {
		if strings.HasSuffix(n, ".nedb") || strings.HasSuffix(n, ".idx.json") {
			data, err := os.ReadFile(filepath.Join(base.Dir, n))
			if err == nil {
				err = os.WriteFile(filepath.Join(work, n), data, 0o666)
			}
			if err != nil {
				return fmt.Sprintf("copie de travail impossible (%s)", osErrText(err, filepath.Join(base.Dir, n)))
			}
		}
	}
	st, err := os.Stat(filepath.Join(work, "npm.nedb"))
	if err != nil {
		return fmt.Sprintf("copie de travail impossible (%s)", osErrText(err, filepath.Join(work, "npm.nedb")))
	}
	if st.Size() != base.NpmBytes {
		return "copie de la base npm incomplète"
	}
	return ""
}

func osErrText(err error, path string) string {
	var errno syscall.Errno
	if errors.As(err, &errno) {
		names := map[syscall.Errno]string{syscall.ENOENT: "No such file or directory", syscall.EACCES: "Permission denied",
			syscall.ENOTDIR: "Not a directory", syscall.EEXIST: "File exists"}
		text, ok := names[errno]
		if !ok {
			text = errno.Error()
		}
		return fmt.Sprintf("[Errno %d] %s: %s", int(errno), text, quoteDisplay(path))
	}
	return err.Error()
}

func emptyWork(cfg Config) {
	if err := os.MkdirAll(cfg.Work, 0o777); err != nil {
		return
	}
	entries, _ := os.ReadDir(cfg.Work)
	for _, e := range entries {
		removeTree(filepath.Join(cfg.Work, e.Name()))
	}
}

// acquireLock : un seul passage à la fois touche la base gardée ; -1 si occupé après le délai.
func acquireLock(cfg Config) int {
	fd, err := unix.Open(filepath.Join(cfg.Root, lockName), unix.O_RDWR|unix.O_CREAT, 0o644)
	if err != nil {
		panic(err)
	}
	deadline := time.Now().Add(time.Duration(cfg.LockSec) * time.Second)
	for {
		if unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB) == nil {
			return fd
		}
		if !time.Now().Before(deadline) {
			_ = unix.Close(fd)
			return -1
		}
		time.Sleep(time.Second)
	}
}

// Record est l'enregistrement interne d'une tentative de rafraîchissement ; Status vaut none, current, kept ou updated.
type Record struct {
	Status   string
	Reason   string
	Checked  *int64
	Latest   *string
	Previous *string
}

func refresh(cfg Config, now float64) (*Base, Record) {
	rec := Record{Status: "none"}
	base := currentBase(cfg)
	last, _ := readJSONFile[lastCheckMeta](filepath.Join(cfg.Root, lastCheck))
	var lastChecked int64
	if last != nil && last.Checked != nil {
		lastChecked = *last.Checked
	}
	since := now - float64(lastChecked)
	if base != nil && cfg.CheckMinutes > 0 && 0 <= since && since < float64(cfg.CheckMinutes*60) {
		rec.Status = "current"
		if last != nil {
			rec.Checked = last.Checked
			rec.Latest = last.Latest
		}
		rec.Reason = fmt.Sprintf("pas de nouvelle question à github.com : la dernière date de %d min (OSV_DB_CHECK_MINUTES=%d)", int(since/60), cfg.CheckMinutes)
		return base, rec
	}
	version, url, errText := latestVersion()
	checked := int64(now)
	rec.Checked = &checked
	var latestPtr, errPtr *string
	if version != "" {
		v := version
		latestPtr = &v
		rec.Latest = &v
	}
	if errText != "" {
		e := errText
		errPtr = &e
	}
	_ = writeJSONFile(filepath.Join(cfg.Root, lastCheck), lastCheckMeta{
		Checked: &checked,
		Latest:  latestPtr,
		Error:   errPtr,
	})
	if errText != "" {
		rec.Reason = errText
		if base != nil {
			rec.Status = "kept"
		}
		return base, rec
	}
	if base != nil && base.Version == version {
		rec.Status, rec.Reason = "current", "github.com consulté : aucune nouvelle version"
		return base, rec
	}
	nb, why := install(cfg, version, url, now)
	if nb != nil {
		rec.Status = "updated"
		if base != nil {
			prev := base.Version
			rec.Previous = &prev
		}
		return nb, rec
	}
	if base != nil {
		rec.Status = "kept"
	}
	rec.Reason = fmt.Sprintf("nouvelle version %s rejetée : %s", version, why)
	return base, rec
}

// Prepare met la base à jour et prépare la copie ; rend les variables à poser, à retirer et l'enregistrement. Ne panique jamais.
func Prepare(cfg Config, now float64) (set map[string]string, unset []string, record LogRecord, base *Base) {
	rec := Record{Status: "none"}
	func() {
		defer func() {
			if r := recover(); r != nil {
				rec = Record{Status: "none", Reason: fmt.Sprintf("erreur inattendue de l'étape préalable (%v)", r)}
				base = nil
			}
		}()
		if err := os.MkdirAll(cfg.Root, 0o777); err != nil {
			panic(err)
		}
		lock := acquireLock(cfg)
		if lock < 0 {
			base = currentBase(cfg)
			why := ""
			if base != nil {
				why = copyToWork(cfg, base)
			}
			if why != "" {
				base = nil
			}
			rec.Status = "none"
			if base != nil {
				rec.Status = "kept"
			}
			rec.Reason = fmt.Sprintf("base gardée occupée par un autre passage de Renovate depuis plus de %d s, pas de mise à jour", cfg.LockSec)
			if why != "" {
				rec.Reason += " ; " + why
			}
			return
		}
		defer func() { _ = unix.Close(lock) }()
		base, rec = refresh(cfg, now)
		if base != nil {
			if why := copyToWork(cfg, base); why != "" {
				if rec.Reason != "" {
					rec.Reason += " ; "
				}
				rec.Reason += why
				rec.Status, base = "none", nil
			}
		}
	}()
	record = LogRecord{
		AlertHours:       cfg.AlertHours,
		CheckMinutes:     cfg.CheckMinutes,
		Checked:          rec.Checked,
		Latest:           rec.Latest,
		Previous:         rec.Previous,
		Reason:           rec.Reason,
		RenovateDownload: base == nil,
		Status:           rec.Status,
	}
	if base != nil {
		v := base.Version
		record.Version = &v
		record.Published = base.Published
		record.Installed = base.Installed
		return map[string]string{"OSV_OFFLINE_ROOT_DIR": cfg.Work, "OSV_OFFLINE_DISABLE_DOWNLOAD": "true"}, nil, record, base
	}
	emptyWork(cfg)
	return map[string]string{"OSV_OFFLINE_ROOT_DIR": cfg.Work}, []string{"OSV_OFFLINE_DISABLE_DOWNLOAD"}, record, nil
}

// Report écrit les lignes du journal : une phrase pour l'exploitant, une ligne JSON pour le contrôleur.
func Report(record LogRecord, now float64) {
	v := ""
	if record.Version != nil {
		v = *record.Version
	}
	st := record.Status
	why := record.Reason
	alert := record.AlertHours

	var ref float64
	hasRef := false
	if record.Published != nil && *record.Published != 0 {
		ref, hasRef = float64(*record.Published), true
	} else if record.Installed != nil && *record.Installed != 0 {
		ref, hasRef = float64(*record.Installed), true
	}
	age := "inconnu"
	if hasRef {
		age = ageText(now - ref)
	}
	switch st {
	case "updated":
		prev := "aucune"
		if record.Previous != nil && *record.Previous != "" {
			prev = *record.Previous
		}
		say("base de failles mise à jour : version %s → %s (âge %s), vérifiée puis mise en place ; Renovate lit cette base et ne télécharge rien lui-même.", prev, v, age)
	case "current":
		say("base de failles à jour : version %s, âge %s ; %s.", v, age, why)
	case "kept":
		say("base de failles gardée : version %s, âge %s ; %s. Renovate travaille avec elle (les PR de sécurité ouvertes sont conservées).", v, age, why)
	default:
		if why == "" {
			why = "première mise en place"
		}
		say("aucune base de failles gardée utilisable (%s) : Renovate tente lui-même le téléchargement, comme avant MCA-162 ; s'il échoue, il écrira « Unable to read vulnerability information » (signalé par le témoin du contrôleur).", why)
	}
	if hasRef && now-ref > float64(alert*3600) {
		say("ATTENTION : la base de failles a %s, plus que le seuil d'alerte de %d h (OSV_DB_ALERT_HOURS) : les failles publiées depuis ne sont pas connues de Renovate.", age, alert)
	}
	encoded, err := encodeSpacedJSON(record)
	if err != nil {
		return
	}
	_, _ = fmt.Fprintln(Out, Prefix+encoded)
}

// Main est le point d'entrée : prépare, journalise puis, si une commande est donnée, la lance à la place de ce processus.
func Main(args []string) int {
	now := float64(time.Now().UnixNano()) / 1e9
	cfg := Settings(environMap())
	set, unset, record, _ := Prepare(cfg, now)
	Report(record, now)
	if len(args) < 2 {
		return 0
	}
	env := environMap()
	for k, v := range set {
		env[k] = v
	}
	for _, k := range unset {
		delete(env, k)
	}
	path, err := lookPath(args[1], env)
	if err == nil {
		err = syscall.Exec(path, args[1:], flat(env)) // Renovate remplace ce processus (même PID, signaux et code de sortie inchangés)
	}
	_, _ = fmt.Fprintf(os.Stderr, "mca-osv-refresh: exec %s : %v\n", args[1], err)
	return 1
}

func environMap() map[string]string {
	m := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			m[k] = v
		}
	}
	return m
}

func flat(env map[string]string) []string {
	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]string, 0, len(env))
	for _, k := range keys {
		out = append(out, k+"="+env[k])
	}
	return out
}

// lookPath cherche la commande dans le PATH de l'environnement transmis (comme `os.execvpe`), pas dans celui de ce processus.
func lookPath(file string, env map[string]string) (string, error) {
	if strings.Contains(file, "/") {
		return file, nil
	}
	path, ok := env["PATH"]
	if !ok {
		path = "/bin:/usr/bin"
	}
	for _, dir := range strings.Split(path, ":") {
		if dir == "" {
			dir = "."
		}
		p := filepath.Join(dir, file)
		if st, err := os.Stat(p); err == nil && !st.IsDir() && st.Mode()&0o111 != 0 {
			return p, nil
		}
	}
	return "", fmt.Errorf("[Errno 2] No such file or directory: %s", quoteDisplay(file))
}
