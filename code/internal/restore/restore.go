// Package restore est le portage Go de `code/forgejo_restore.py` (MCA-389, lot 3) : restauration de Forgejo par remplacement complet.
//
// Mêmes quatre actions (inspecter, préparer, annuler, finaliser), mêmes messages d'échec, mêmes dossiers de travail et mêmes droits Unix
// conservés. L'export SQL est rejoué avec la fonction `unistr` de Python (et non celle de SQLite, plus stricte sur les échappements
// inconnus), pour que le résultat soit identique quelle que soit la version de SQLite embarquée.
package restore

import (
	"archive/zip"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"unicode/utf8"

	"modernc.org/sqlite"
)

// Dossiers spéciaux posés dans le volume de données.
const (
	Previous = ".mca-restauration-precedente"
	Work     = ".mca-restauration-en-cours"
)

// Error est un échec attendu de la restauration (affiché « ÉCHEC : … », code de sortie 1).
type Error struct{ Msg string }

func (e *Error) Error() string { return e.Msg }

func fail(format string, a ...any) error { return &Error{fmt.Sprintf(format, a...)} }

var (
	unistrRe = regexp.MustCompile(`\\(\\|u[0-9A-Fa-f]{4}|\+[0-9A-Fa-f]{6}|U[0-9A-Fa-f]{8}|[0-9A-Fa-f]{4})`)
	insertRe = regexp.MustCompile("(?m)^INSERT INTO `([^`]+)`")
	dbNameRe = regexp.MustCompile(`^data/[^/]+\.db$`)
)

func init() {
	sqlite.MustRegisterDeterministicScalarFunction("unistr", 1, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		switch v := args[0].(type) {
		case nil:
			return nil, nil
		case string:
			return Unistr(v)
		case []byte:
			return Unistr(string(v))
		default:
			return fmt.Sprint(v), nil
		}
	})
}

// sqliteErrStr donne le préfixe que le pilote Go ajoute devant le message brut de SQLite (`sqlite3_errstr` du code primaire).
var sqliteErrStr = map[int]string{1: "SQL logic error", 2: "internal error", 3: "access permission denied", 4: "query aborted",
	5: "database is locked", 6: "database table is locked", 7: "out of memory", 8: "attempt to write a readonly database",
	9: "interrupted", 10: "disk I/O error", 11: "database disk image is malformed", 12: "unknown operation",
	13: "database or disk is full", 14: "unable to open database file", 15: "locking protocol", 17: "database schema has changed",
	18: "string or blob too big", 19: "constraint failed", 20: "datatype mismatch", 21: "bad parameter or other API misuse",
	23: "authorization denied", 25: "column index out of range", 26: "file is not a database"}

// sqliteMessage rend le message brut de SQLite, celui que `sqlite3.Error` donne en Python (sans le préfixe ni le code du pilote Go).
func sqliteMessage(err error) string {
	msg := err.Error()
	var se *sqlite.Error
	if errors.As(err, &se) {
		msg = strings.TrimSuffix(msg, fmt.Sprintf(" (%d)", se.Code()))
		msg = strings.TrimPrefix(msg, sqliteErrStr[se.Code()&0xff]+": ")
	}
	if strings.Contains(msg, "chr() arg not in range") {
		return "user-defined function raised exception"
	}
	return msg
}

// Unistr est l'équivalent de la fonction SQL `unistr` : \XXXX, \uXXXX, \+XXXXXX, \UXXXXXXXX et \\ (les autres barres obliques restent).
func Unistr(s string) (string, error) {
	var firstErr error
	out := unistrRe.ReplaceAllStringFunc(s, func(m string) string {
		g := m[1:]
		if g == `\` {
			return `\`
		}
		n, _ := strconv.ParseUint(strings.TrimLeft(g, "u+U"), 16, 32)
		if n > 0x10FFFF {
			firstErr = errors.New("chr() arg not in range(0x110000)")
			return ""
		}
		return string(rune(n))
	})
	return out, firstErr
}

// ExpectedRows compte les lignes attendues par table d'après les `INSERT` de l'export (une ligne par instruction).
func ExpectedRows(sqlText string) map[string]int {
	counts := map[string]int{}
	for _, m := range insertRe.FindAllStringSubmatch(sqlText, -1) {
		counts[m[1]]++
	}
	return counts
}

// Summary est le bilan de reconstruction SQLite.
type Summary struct {
	Tables, Rows, Users, Repositories int
}

// RestoreSummary est le bilan JSON retourné par `Prepare`, dans l'ordre d'affichage attendu.
type RestoreSummary struct {
	Tables             int    `json:"tables"`
	Rows               int    `json:"rows"`
	Users              int    `json:"users"`
	Repositories       int    `json:"repositories"`
	DBName             string `json:"db_name"`
	RepositoriesOnDisk int    `json:"repositories_on_disk"`
}

// BuildDB crée une base neuve depuis l'export SQL et la contrôle (intégrité, lignes par table).
func BuildDB(sqlText, dbPath string) (Summary, error) {
	if _, err := os.Lstat(dbPath); err == nil {
		return Summary{}, fail("%s existe déjà : la base doit être construite à neuf", dbPath)
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return Summary{}, fail("%v", err)
	}
	defer func() { _ = db.Close() }()
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(sqlText); err != nil {
		return Summary{}, fail("export SQL non rejouable : %s", sqliteMessage(err))
	}
	var integrity string
	if err := db.QueryRow("PRAGMA integrity_check").Scan(&integrity); err != nil || integrity != "ok" {
		return Summary{}, fail("base reconstruite corrompue (PRAGMA integrity_check)")
	}
	rows, err := db.Query("SELECT name FROM sqlite_master WHERE type='table'")
	if err != nil {
		return Summary{}, fail("%v", err)
	}
	tables := map[string]bool{}
	for rows.Next() {
		var n string
		_ = rows.Scan(&n)
		tables[n] = true
	}
	_ = rows.Close()
	expected := ExpectedRows(sqlText)
	names := make([]string, 0, len(expected))
	for t := range expected {
		names = append(names, t)
	}
	sort.Strings(names)
	var wrong []string
	total := 0
	for _, t := range names {
		total += expected[t]
		got := "None"
		if tables[t] {
			var n int
			if err := db.QueryRow("SELECT COUNT(*) FROM `" + t + "`").Scan(&n); err == nil {
				got = strconv.Itoa(n)
			}
		}
		if got != strconv.Itoa(expected[t]) {
			wrong = append(wrong, fmt.Sprintf("%s: %s au lieu de %d", t, got, expected[t]))
		}
	}
	if len(wrong) > 0 {
		if len(wrong) > 5 {
			wrong = wrong[:5]
		}
		return Summary{}, fail("lignes manquantes après reconstruction : %s", strings.Join(wrong, ", "))
	}
	count := func(query, table string) int {
		n := 0
		if tables[table] {
			_ = db.QueryRow(query).Scan(&n)
		}
		return n
	}
	return Summary{Tables: len(tables), Rows: total, Users: count("SELECT COUNT(*) FROM `user` WHERE type = 0", "user"),
		Repositories: count("SELECT COUNT(*) FROM `repository`", "repository")}, nil
}

// Meta est le contenu utile d'une sauvegarde (`sql`, `db_name`, `repositories`).
type Meta struct {
	SQL          string   `json:"sql"`
	DBName       string   `json:"db_name"`
	Repositories []string `json:"repositories"`
}

func errnoText(err error, path string) string {
	var errno syscall.Errno
	if errors.As(err, &errno) {
		table := map[syscall.Errno]string{syscall.ENOENT: "No such file or directory", syscall.EACCES: "Permission denied",
			syscall.EEXIST: "File exists", syscall.ENOTDIR: "Not a directory", syscall.EISDIR: "Is a directory",
			syscall.ENOTEMPTY: "Directory not empty"}
		text, ok := table[errno]
		if !ok {
			text = errno.Error()
		}
		return fmt.Sprintf("[Errno %d] %s: '%s'", int(errno), text, path)
	}
	return err.Error()
}

func openZip(zipPath string) (*zip.ReadCloser, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		if errors.Is(err, zip.ErrFormat) || errors.Is(err, io.ErrUnexpectedEOF) {
			return nil, fail("File is not a zip file")
		}
		return nil, fail("%s", errnoText(err, zipPath))
	}
	return zr, nil
}

// members refuse toute entrée dont le chemin sort du dossier de destination.
func members(zr *zip.ReadCloser) ([]*zip.File, error) {
	for _, f := range zr.File {
		if strings.HasPrefix(f.Name, "/") {
			return nil, fail("chemin refusé dans la sauvegarde : %s", f.Name)
		}
		for _, part := range strings.Split(f.Name, "/") {
			if part == ".." {
				return nil, fail("chemin refusé dans la sauvegarde : %s", f.Name)
			}
		}
	}
	return zr.File, nil
}

// Inspect annonce le contenu utile de la sauvegarde sans rien écrire.
func Inspect(zipPath string) (Meta, error) {
	zr, err := openZip(zipPath)
	if err != nil {
		return Meta{}, err
	}
	defer func() { _ = zr.Close() }()
	files, err := members(zr)
	if err != nil {
		return Meta{}, err
	}
	var sqlName string
	dbs := []string{}
	set := map[string]bool{}
	for _, f := range files {
		n := f.Name
		if sqlName == "" && !strings.Contains(n, "/") && strings.HasSuffix(n, "-db.sql") {
			sqlName = n
		}
		if dbNameRe.MatchString(n) {
			dbs = append(dbs, strings.TrimPrefix(n, "data/"))
		}
		if parts := strings.Split(n, "/"); parts[0] == "repos" && len(parts) > 3 {
			set[parts[1]+"/"+parts[2]] = true
		}
	}
	if sqlName == "" {
		return Meta{}, fail("aucun export SQL (*-db.sql) dans la sauvegarde : ce n'est pas une sauvegarde de `forgejo dump`")
	}
	repos := make([]string, 0, len(set))
	for r := range set {
		repos = append(repos, r)
	}
	sort.Strings(repos)
	meta := Meta{SQL: sqlName, DBName: "forgejo.db", Repositories: repos}
	if len(dbs) > 0 {
		meta.DBName = dbs[0]
	}
	return meta, nil
}

func extract(f *zip.File, dest string) error {
	var parts []string
	for _, p := range strings.Split(f.Name, "/") {
		if p != "" && p != "." && p != ".." {
			parts = append(parts, p)
		}
	}
	target := filepath.Join(append([]string{dest}, parts...)...)
	if err := os.MkdirAll(filepath.Dir(target), 0o777); err != nil {
		return fail("%s", errnoText(err, filepath.Dir(target)))
	}
	if f.FileInfo().IsDir() {
		if st, err := os.Stat(target); err != nil || !st.IsDir() {
			if err := os.Mkdir(target, 0o777); err != nil {
				return fail("%s", errnoText(err, target))
			}
		}
		return nil
	}
	rc, err := f.Open()
	if err != nil {
		return fail("%v", err)
	}
	defer func() { _ = rc.Close() }()
	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o666)
	if err != nil {
		return fail("%s", errnoText(err, target))
	}
	if _, err := io.Copy(out, rc); err != nil {
		_ = out.Close()
		return fail("%v", err)
	}
	if err := out.Close(); err != nil {
		return fail("%v", err)
	}
	if mode := (f.ExternalAttrs >> 16) & 0o777; mode != 0 {
		if err := os.Chmod(target, fs.FileMode(mode)); err != nil {
			return fail("%s", errnoText(err, target))
		}
	}
	return nil
}

func isDirNoLink(p string) bool {
	st, err := os.Lstat(p)
	return err == nil && st.IsDir()
}

// Prepare construit et extrait dans un dossier de travail, puis échange avec les données en place (retour arrière si erreur).
func Prepare(zipPath, data, repos string) (RestoreSummary, error) {
	data, _ = filepath.Abs(data)
	repos, _ = filepath.Abs(repos)
	if !strings.HasPrefix(repos, data+string(os.PathSeparator)) {
		return RestoreSummary{}, fail("le dossier des dépôts %s doit être sous %s", repos, data)
	}
	if _, err := os.Lstat(filepath.Join(data, Previous)); err == nil {
		return RestoreSummary{}, fail("une restauration précédente n'est pas terminée (%s) : `annuler` ou `finaliser` d'abord", Previous)
	}
	meta, err := Inspect(zipPath)
	if err != nil {
		return RestoreSummary{}, err
	}
	work := filepath.Join(data, Work)
	_ = os.RemoveAll(work)
	if err := os.MkdirAll(work, 0o777); err != nil {
		return RestoreSummary{}, fail("%s", errnoText(err, work))
	}
	summary, err := stage(zipPath, meta, work, data, repos)
	if err != nil {
		_ = os.RemoveAll(work)
		return RestoreSummary{}, err
	}
	if err := swap(data, filepath.Join(work, "data")); err != nil {
		return RestoreSummary{}, err // le dossier de travail reste en place, comme dans la version Python
	}
	_ = os.RemoveAll(work)
	return RestoreSummary{
		Tables:             summary.Tables,
		Rows:               summary.Rows,
		Users:              summary.Users,
		Repositories:       summary.Repositories,
		DBName:             meta.DBName,
		RepositoriesOnDisk: len(meta.Repositories),
	}, nil
}

func stage(zipPath string, meta Meta, work, data, repos string) (Summary, error) {
	zr, err := openZip(zipPath)
	if err != nil {
		return Summary{}, err
	}
	defer func() { _ = zr.Close() }()
	files, err := members(zr)
	if err != nil {
		return Summary{}, err
	}
	var sqlBytes []byte
	for _, f := range files {
		if f.Name == meta.SQL {
			rc, err := f.Open()
			if err != nil {
				return Summary{}, fail("%v", err)
			}
			sqlBytes, err = io.ReadAll(rc)
			_ = rc.Close()
			if err != nil {
				return Summary{}, fail("%v", err)
			}
			break
		}
	}
	if !utf8.Valid(sqlBytes) {
		return Summary{}, fail("'utf-8' codec can't decode the SQL export")
	}
	summary, err := BuildDB(string(sqlBytes), filepath.Join(work, "base.db"))
	if err != nil {
		return Summary{}, err
	}
	for _, f := range files {
		if strings.HasPrefix(f.Name, "data/") || strings.HasPrefix(f.Name, "repos/") {
			if err := extract(f, work); err != nil {
				return Summary{}, err
			}
		}
	}
	if err := os.MkdirAll(filepath.Join(work, "data"), 0o777); err != nil {
		return Summary{}, fail("%s", errnoText(err, filepath.Join(work, "data")))
	}
	for _, suffix := range []string{"", "-wal", "-shm", "-journal"} { // base brute de la sauvegarde : remplacée par la base reconstruite
		_ = os.Remove(filepath.Join(work, "data", meta.DBName+suffix))
	}
	if err := os.Rename(filepath.Join(work, "base.db"), filepath.Join(work, "data", meta.DBName)); err != nil {
		return Summary{}, fail("%s", errnoText(err, filepath.Join(work, "base.db")))
	}
	rel, _ := filepath.Rel(data, repos)
	targetRepos := filepath.Join(work, "data", rel)
	_ = os.RemoveAll(targetRepos)
	if err := os.MkdirAll(filepath.Dir(targetRepos), 0o777); err != nil {
		return Summary{}, fail("%s", errnoText(err, filepath.Dir(targetRepos)))
	}
	if st, err := os.Stat(filepath.Join(work, "repos")); err == nil && st.IsDir() {
		if err := os.Rename(filepath.Join(work, "repos"), targetRepos); err != nil {
			return Summary{}, fail("%s", errnoText(err, filepath.Join(work, "repos")))
		}
	} else if err := os.MkdirAll(targetRepos, 0o777); err != nil {
		return Summary{}, fail("%s", errnoText(err, targetRepos))
	}
	return summary, nil
}

func entries(data string) ([]string, error) {
	list, err := os.ReadDir(data)
	if err != nil {
		return nil, fail("%s", errnoText(err, data))
	}
	var out []string
	for _, e := range list {
		if n := e.Name(); n != Previous && n != Work {
			out = append(out, n)
		}
	}
	sort.Strings(out)
	return out, nil
}

func rename(src, dst string) error {
	if err := os.Rename(src, dst); err != nil {
		var errno syscall.Errno
		if errors.As(err, &errno) {
			text := errnoText(err, src)
			return fail("%s -> '%s'", text, dst)
		}
		return fail("%v", err)
	}
	return nil
}

func remove(p string) error {
	var err error
	if isDirNoLink(p) {
		err = os.RemoveAll(p)
	} else {
		err = os.Remove(p)
	}
	if err != nil {
		return fail("%s", errnoText(err, p))
	}
	return nil
}

// swap met les données actuelles dans Previous puis place les nouvelles ; en cas d'erreur, tout revient comme avant.
func swap(data, newDir string) (err error) {
	prev := filepath.Join(data, Previous)
	if e := os.Mkdir(prev, 0o777); e != nil {
		return fail("%s", errnoText(e, prev))
	}
	var moved, placed []string
	defer func() {
		if err == nil {
			return
		}
		for _, e := range placed {
			_ = remove(filepath.Join(data, e))
		}
		for _, e := range moved {
			_ = os.Rename(filepath.Join(prev, e), filepath.Join(data, e))
		}
		_ = os.Remove(prev)
	}()
	current, err := entries(data)
	if err != nil {
		return err
	}
	for _, e := range current {
		if err = rename(filepath.Join(data, e), filepath.Join(prev, e)); err != nil {
			return err
		}
		moved = append(moved, e)
	}
	fresh, e := os.ReadDir(newDir)
	if e != nil {
		return fail("%s", errnoText(e, newDir))
	}
	names := make([]string, 0, len(fresh))
	for _, f := range fresh {
		names = append(names, f.Name())
	}
	sort.Strings(names)
	for _, n := range names {
		if err = rename(filepath.Join(newDir, n), filepath.Join(data, n)); err != nil {
			return err
		}
		placed = append(placed, n)
	}
	return nil
}

// Cancel remet les données d'avant la restauration (celles de la sauvegarde sont supprimées).
func Cancel(data string) error {
	data, _ = filepath.Abs(data)
	prev := filepath.Join(data, Previous)
	if !isDirNoLink(prev) {
		if st, err := os.Stat(prev); err != nil || !st.IsDir() {
			return fail("aucune donnée d'avant restauration à remettre")
		}
	}
	current, err := entries(data)
	if err != nil {
		return err
	}
	for _, e := range current {
		if err := remove(filepath.Join(data, e)); err != nil {
			return err
		}
	}
	old, e := os.ReadDir(prev)
	if e != nil {
		return fail("%s", errnoText(e, prev))
	}
	names := make([]string, 0, len(old))
	for _, f := range old {
		names = append(names, f.Name())
	}
	sort.Strings(names)
	for _, n := range names {
		if err := rename(filepath.Join(prev, n), filepath.Join(data, n)); err != nil {
			return err
		}
	}
	if e := os.Remove(prev); e != nil {
		return fail("%s", errnoText(e, prev))
	}
	return nil
}

// Finalize supprime les données d'avant la restauration (Forgejo a redémarré sur la sauvegarde) ; sans effet s'il n'y en a pas.
func Finalize(data string) {
	data, _ = filepath.Abs(data)
	_ = os.RemoveAll(filepath.Join(data, Previous))
}
