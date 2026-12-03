package check

import (
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// RouteKey identifie une route HTTP normalisée (méthode en majuscules, paramètres remplacés par `{}`).
type RouteKey struct {
	Method string `json:"method"`
	Path   string `json:"path"`
}

func (r RouteKey) String() string {
	return r.Method + " " + r.Path
}

// DocCheckReport résume la confrontation entre sources Go et docs/architecture/controller.md (C-138).
type DocCheckReport struct {
	OK                 bool       `json:"ok"`
	CodeRoutes         []RouteKey `json:"code_routes"`
	DocRoutes          []RouteKey `json:"doc_routes"`
	CodeRouteDups      []RouteKey `json:"code_route_duplicates,omitempty"`
	DocRouteDups       []RouteKey `json:"doc_route_duplicates,omitempty"`
	MissingDocRoutes   []RouteKey `json:"missing_in_doc_routes,omitempty"`
	ExtraDocRoutes     []RouteKey `json:"extra_in_doc_routes,omitempty"`
	AnnouncedCount     int        `json:"announced_route_count"`
	HasAnnouncedCount  bool       `json:"has_announced_route_count"`
	CodeStates         []string   `json:"code_states"`
	DocStates          []string   `json:"doc_states"`
	DocStateDups       []string   `json:"doc_state_duplicates,omitempty"`
	MissingDocStates   []string   `json:"missing_in_doc_states,omitempty"`
	ExtraDocStates     []string   `json:"extra_in_doc_states,omitempty"`
}

var (
	rePathParam    = regexp.MustCompile(`\{[^}]*\}`)
	reDocRouteLine = regexp.MustCompile(`(?m)^\| *\d+ *\| *\x60(GET|POST|PUT|PATCH|DELETE) +([^\x60]+)\x60`)
	reAnnounced    = regexp.MustCompile(`(?m)^(\d+) routes HTTP`)
	reDocStateLine = regexp.MustCompile(`(?m)^\s*state "([a-z-]+)" as `)
	reStateIdent   = regexp.MustCompile(`^[a-z][a-z-]*$`)
	validHTTPMeth  = map[string]bool{"GET": true, "POST": true, "PUT": true, "PATCH": true, "DELETE": true}
)

// NormalizeRoutePath normalise `/api/preview/{pid}/status` et `/api/preview/{id}/status?digest=` en `/api/preview/{}/status`.
func NormalizeRoutePath(p string) string {
	p = strings.TrimSpace(p)
	if idx := strings.IndexByte(p, '?'); idx >= 0 {
		p = p[:idx]
	}
	return rePathParam.ReplaceAllString(p, "{}")
}

// ExtractGoRoutes parcourt l'AST de tous les fichiers *.go (hors *_test.go) dans srcDir
// pour relever toutes les routes HTTP enregistrées (add/addRoute/route/Route et &Route{Method, Pattern}).
func ExtractGoRoutes(srcDir string) (unique []RouteKey, duplicates []RouteKey, err error) {
	files, err := listGoSourceFiles(srcDir)
	if err != nil {
		return nil, nil, err
	}
	fset := token.NewFileSet()
	seen := map[RouteKey]int{}

	record := func(method, pattern string) {
		m := strings.ToUpper(strings.TrimSpace(method))
		if !validHTTPMeth[m] || !strings.HasPrefix(strings.TrimSpace(pattern), "/") {
			return
		}
		rk := RouteKey{Method: m, Path: NormalizeRoutePath(pattern)}
		seen[rk]++
	}

	for _, path := range files {
		f, perr := parser.ParseFile(fset, path, nil, 0)
		if perr != nil {
			return nil, nil, fmt.Errorf("analyse AST %s : %w", path, perr)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.CallExpr:
				if name := routeCallName(node.Fun); name != "" && len(node.Args) >= 2 {
					if m, ok1 := stringLit(node.Args[0]); ok1 {
						if p, ok2 := stringLit(node.Args[1]); ok2 {
							record(m, p)
						}
					}
				}
			case *ast.CompositeLit:
				if isRouteStructType(node.Type) {
					var m, p string
					for _, elt := range node.Elts {
						kv, ok := elt.(*ast.KeyValueExpr)
						if !ok {
							continue
						}
						key, ok := kv.Key.(*ast.Ident)
						if !ok {
							continue
						}
						if s, ok := stringLit(kv.Value); ok {
							switch key.Name {
							case "Method":
								m = s
							case "Pattern", "Path":
								p = s
							}
						}
					}
					if m != "" && p != "" {
						record(m, p)
					}
				}
			}
			return true
		})
	}

	for rk, count := range seen {
		unique = append(unique, rk)
		if count > 1 {
			duplicates = append(duplicates, rk)
		}
	}
	sortRoutes(unique)
	sortRoutes(duplicates)
	return unique, duplicates, nil
}

func routeCallName(fun ast.Expr) string {
	switch f := fun.(type) {
	case *ast.Ident:
		switch f.Name {
		case "add", "addRoute", "route":
			return f.Name
		}
	case *ast.SelectorExpr:
		switch f.Sel.Name {
		case "route", "Route", "addRoute", "AddRoute":
			return f.Sel.Name
		}
	}
	return ""
}

func isRouteStructType(t ast.Expr) bool {
	switch x := t.(type) {
	case *ast.Ident:
		return x.Name == "Route"
	case *ast.SelectorExpr:
		return x.Sel.Name == "Route"
	}
	return false
}

// ExtractGoStates parcourt l'AST des fichiers *.go (hors *_test.go) dans srcDir
// pour extraire tous les états de tâches posés sur une fiche de tâche (task/t/known/item.t).
// Les états de promotion (PromotionState) et de préproduction (PreviewState) sont exclus.
func ExtractGoStates(srcDir string) ([]string, error) {
	files, err := listGoSourceFiles(srcDir)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	parsed := make([]*ast.File, 0, len(files))
	importsStore := false
	for _, path := range files {
		f, perr := parser.ParseFile(fset, path, nil, 0)
		if perr != nil {
			return nil, fmt.Errorf("analyse AST %s : %w", path, perr)
		}
		parsed = append(parsed, f)
		for _, imp := range f.Imports {
			if raw, uerr := strconv.Unquote(imp.Path.Value); uerr == nil && strings.HasSuffix(raw, "/internal/store") {
				importsStore = true
			}
		}
	}

	constMap := map[string]string{}
	for _, f := range parsed {
		collectTaskStateConsts(f, constMap)
	}

	var storeParsed []*ast.File
	if importsStore {
		if storeDir := resolveStoreDir(srcDir); storeDir != "" {
			if sfiles, serr := listGoSourceFiles(storeDir); serr == nil {
				for _, sp := range sfiles {
					if sf, perr := parser.ParseFile(fset, sp, nil, 0); perr == nil {
						collectTaskStateConsts(sf, constMap)
						storeParsed = append(storeParsed, sf)
					}
				}
			}
		}
	}

	states := map[string]bool{}
	scanFile := func(f *ast.File, includeAssigns bool) {
		ast.Inspect(f, func(n ast.Node) bool {
			switch node := n.(type) {
			case *ast.AssignStmt:
				if !includeAssigns || node.Tok != token.ASSIGN {
					return true
				}
				for i := 0; i < len(node.Lhs) && i < len(node.Rhs); i++ {
					sel, ok := node.Lhs[i].(*ast.SelectorExpr)
					if !ok || sel.Sel.Name != "State" || !isTaskReceiver(sel.X) {
						continue
					}
					if v, ok := resolveStateExpr(node.Rhs[i], constMap); ok && reStateIdent.MatchString(v) {
						states[v] = true
					}
				}
			case *ast.CallExpr:
				if !includeAssigns {
					return true
				}
				sel, ok := node.Fun.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "Set" || len(node.Args) != 2 {
					return true
				}
				k, ok1 := stringLit(node.Args[0])
				v, ok2 := stringLit(node.Args[1])
				if !ok1 || !ok2 || k != "state" || !reStateIdent.MatchString(v) {
					return true
				}
				if isTaskReceiver(rootSetReceiver(sel.X)) {
					states[v] = true
				}
			case *ast.CompositeLit:
				if st, ok := extractTypedTaskLiteralState(node, constMap); ok {
					states[st] = true
				}
				if st, ok := extractTaskLiteralState(node); ok {
					states[st] = true
				}
			}
			return true
		})
	}

	for _, f := range parsed {
		scanFile(f, true)
	}
	for _, sf := range storeParsed {
		scanFile(sf, false)
	}

	out := make([]string, 0, len(states))
	for s := range states {
		out = append(out, s)
	}
	sort.Strings(out)
	return out, nil
}

func resolveStoreDir(srcDir string) string {
	sibling := filepath.Join(filepath.Dir(srcDir), "store")
	if info, err := os.Stat(sibling); err == nil && info.IsDir() {
		return sibling
	}
	if root, err := RepoRoot(""); err == nil {
		cand := filepath.Join(root, "code", "internal", "store")
		if info, err := os.Stat(cand); err == nil && info.IsDir() {
			return cand
		}
	}
	return ""
}

func collectTaskStateConsts(f *ast.File, out map[string]string) {
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.CONST {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok || !isTaskStateType(vs.Type) {
				continue
			}
			for i, name := range vs.Names {
				if i < len(vs.Values) {
					if val, ok := stringLit(vs.Values[i]); ok && reStateIdent.MatchString(val) {
						out[name.Name] = val
					}
				}
			}
		}
	}
}

func isTaskStateType(expr ast.Expr) bool {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name == "TaskState"
	case *ast.SelectorExpr:
		return t.Sel.Name == "TaskState"
	}
	return false
}

func isTaskStructType(expr ast.Expr) bool {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name == "Task"
	case *ast.SelectorExpr:
		return t.Sel.Name == "Task"
	}
	return false
}

func resolveStateExpr(expr ast.Expr, constMap map[string]string) (string, bool) {
	if s, ok := stringLit(expr); ok {
		return s, true
	}
	switch e := expr.(type) {
	case *ast.Ident:
		v, ok := constMap[e.Name]
		return v, ok
	case *ast.SelectorExpr:
		v, ok := constMap[e.Sel.Name]
		return v, ok
	}
	return "", false
}

func extractTypedTaskLiteralState(lit *ast.CompositeLit, constMap map[string]string) (string, bool) {
	if !isTaskStructType(lit.Type) {
		return "", false
	}
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok || key.Name != "State" {
			continue
		}
		if v, ok := resolveStateExpr(kv.Value, constMap); ok && reStateIdent.MatchString(v) {
			return v, true
		}
	}
	return "", false
}

// rootSetReceiver remonte une chaîne `x.Set(...).Set(...)` jusqu'au récepteur racine `x`.
func rootSetReceiver(expr ast.Expr) ast.Expr {
	for {
		call, ok := expr.(*ast.CallExpr)
		if !ok {
			return expr
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Set" {
			return expr
		}
		expr = sel.X
	}
}

func isTaskReceiver(expr ast.Expr) bool {
	switch x := expr.(type) {
	case *ast.Ident:
		return x.Name == "task" || x.Name == "t" || x.Name == "known"
	case *ast.SelectorExpr:
		return x.Sel.Name == "task" || x.Sel.Name == "t" || x.Sel.Name == "Task"
	}
	return false
}

func extractTaskLiteralState(lit *ast.CompositeLit) (string, bool) {
	var stateVal string
	hasCreated := false
	for _, elt := range lit.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			if k, ok := stringLit(kv.Key); ok {
				if k == "created" {
					hasCreated = true
				}
				if k == "state" {
					if v, ok := stringLit(kv.Value); ok && reStateIdent.MatchString(v) {
						stateVal = v
					}
				}
			}
		}
		if sub, ok := elt.(*ast.CompositeLit); ok {
			var kStr, vStr string
			for _, se := range sub.Elts {
				kv, ok := se.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				id, ok := kv.Key.(*ast.Ident)
				if !ok {
					continue
				}
				if id.Name == "K" {
					kStr, _ = stringLit(kv.Value)
				}
				if id.Name == "V" {
					vStr, _ = stringLit(kv.Value)
				}
			}
			if kStr == "created" {
				hasCreated = true
			}
			if kStr == "state" && reStateIdent.MatchString(vStr) {
				stateVal = vStr
			}
		}
	}
	if hasCreated && stateVal != "" {
		return stateVal, true
	}
	return "", false
}

func stringLit(expr ast.Expr) (string, bool) {
	bl, ok := expr.(*ast.BasicLit)
	if !ok || bl.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(bl.Value)
	if err != nil {
		return "", false
	}
	return s, true
}

func listGoSourceFiles(srcDir string) ([]string, error) {
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return nil, fmt.Errorf("dossier sources Go illisible (%s) : %w", srcDir, err)
	}
	var files []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
			files = append(files, filepath.Join(srcDir, name))
		}
	}
	sort.Strings(files)
	if len(files) == 0 {
		return nil, fmt.Errorf("aucun fichier .go trouvé dans %s", srcDir)
	}
	return files, nil
}

func extractMarkdownSection(text, heading string) (string, error) {
	start := strings.Index(text, heading)
	if start < 0 {
		return "", fmt.Errorf("section %q absente du document", heading)
	}
	rest := text[start+len(heading):]
	if end := strings.Index(rest, "\n## "); end >= 0 {
		return text[start : start+len(heading)+end], nil
	}
	return text[start:], nil
}

// ExtractDocRoutes extrait les routes du tableau §2.4 et le nombre annoncé (`N routes HTTP`).
func ExtractDocRoutes(docText string) (unique []RouteKey, duplicates []RouteKey, announced int, hasAnnounced bool, err error) {
	sec, err := extractMarkdownSection(docText, "## 2.4 Catalogue des routes")
	if err != nil {
		return nil, nil, 0, false, err
	}
	seen := map[RouteKey]int{}
	for _, m := range reDocRouteLine.FindAllStringSubmatch(sec, -1) {
		rk := RouteKey{Method: m[1], Path: NormalizeRoutePath(m[2])}
		seen[rk]++
	}
	for rk, count := range seen {
		unique = append(unique, rk)
		if count > 1 {
			duplicates = append(duplicates, rk)
		}
	}
	sortRoutes(unique)
	sortRoutes(duplicates)
	if am := reAnnounced.FindStringSubmatch(sec); am != nil {
		if n, convErr := strconv.Atoi(am[1]); convErr == nil {
			announced = n
			hasAnnounced = true
		}
	}
	return unique, duplicates, announced, hasAnnounced, nil
}

// ExtractDocStates extrait les états du diagramme §2.6 (`state "<nom>" as ...`).
func ExtractDocStates(docText string) (unique []string, duplicates []string, err error) {
	sec, err := extractMarkdownSection(docText, "## 2.6 États d'une tâche")
	if err != nil {
		return nil, nil, err
	}
	seen := map[string]int{}
	for _, m := range reDocStateLine.FindAllStringSubmatch(sec, -1) {
		seen[m[1]]++
	}
	for st, count := range seen {
		unique = append(unique, st)
		if count > 1 {
			duplicates = append(duplicates, st)
		}
	}
	sort.Strings(unique)
	sort.Strings(duplicates)
	return unique, duplicates, nil
}

// CheckControllerDoc confronte les sources Go (srcDir) et le document d'architecture (docPath).
func CheckControllerDoc(docPath, srcDir string) (*DocCheckReport, error) {
	docBytes, err := os.ReadFile(docPath)
	if err != nil {
		return nil, fmt.Errorf("document illisible (%s) : %w", docPath, err)
	}
	docText := string(docBytes)

	codeRoutes, codeRouteDups, err := ExtractGoRoutes(srcDir)
	if err != nil {
		return nil, err
	}
	docRoutes, docRouteDups, announced, hasAnnounced, err := ExtractDocRoutes(docText)
	if err != nil {
		return nil, err
	}
	codeStates, err := ExtractGoStates(srcDir)
	if err != nil {
		return nil, err
	}
	docStates, docStateDups, err := ExtractDocStates(docText)
	if err != nil {
		return nil, err
	}

	rep := &DocCheckReport{
		CodeRoutes:        codeRoutes,
		DocRoutes:         docRoutes,
		CodeRouteDups:     codeRouteDups,
		DocRouteDups:      docRouteDups,
		MissingDocRoutes:  diffRoutes(codeRoutes, docRoutes),
		ExtraDocRoutes:    diffRoutes(docRoutes, codeRoutes),
		AnnouncedCount:    announced,
		HasAnnouncedCount: hasAnnounced,
		CodeStates:        codeStates,
		DocStates:         docStates,
		DocStateDups:      docStateDups,
		MissingDocStates:  diffStrings(codeStates, docStates),
		ExtraDocStates:    diffStrings(docStates, codeStates),
	}
	rep.OK = len(rep.CodeRouteDups) == 0 &&
		len(rep.DocRouteDups) == 0 &&
		len(rep.MissingDocRoutes) == 0 &&
		len(rep.ExtraDocRoutes) == 0 &&
		rep.HasAnnouncedCount &&
		rep.AnnouncedCount == len(rep.CodeRoutes) &&
		len(rep.DocStateDups) == 0 &&
		len(rep.MissingDocStates) == 0 &&
		len(rep.ExtraDocStates) == 0 &&
		len(rep.CodeRoutes) > 0 &&
		len(rep.CodeStates) > 0
	return rep, nil
}

// FormatDiff produit un diagnostic lisible listant chaque écart précis.
func (r *DocCheckReport) FormatDiff() string {
	var b strings.Builder
	if len(r.CodeRouteDups) > 0 {
		b.WriteString("Routes en double dans le code Go :\n")
		for _, rk := range r.CodeRouteDups {
			_, _ = fmt.Fprintf(&b, "  ! %s\n", rk)
		}
	}
	if len(r.DocRouteDups) > 0 {
		b.WriteString("Routes en double au catalogue (§2.4) :\n")
		for _, rk := range r.DocRouteDups {
			_, _ = fmt.Fprintf(&b, "  ! %s\n", rk)
		}
	}
	if len(r.MissingDocRoutes) > 0 {
		b.WriteString("Routes présentes dans le code Go mais absentes du catalogue (§2.4) :\n")
		for _, rk := range r.MissingDocRoutes {
			_, _ = fmt.Fprintf(&b, "  + %s\n", rk)
		}
	}
	if len(r.ExtraDocRoutes) > 0 {
		b.WriteString("Routes présentes au catalogue (§2.4) mais absentes du code Go :\n")
		for _, rk := range r.ExtraDocRoutes {
			_, _ = fmt.Fprintf(&b, "  - %s\n", rk)
		}
	}
	if !r.HasAnnouncedCount {
		b.WriteString("Nombre annoncé « N routes HTTP » absent du §2.4\n")
	} else if r.AnnouncedCount != len(r.CodeRoutes) {
		_, _ = fmt.Fprintf(&b, "Nombre annoncé au §2.4 : %d routes HTTP (code Go : %d)\n", r.AnnouncedCount, len(r.CodeRoutes))
	}
	if len(r.DocStateDups) > 0 {
		b.WriteString("États en double au diagramme (§2.6) :\n")
		for _, s := range r.DocStateDups {
			_, _ = fmt.Fprintf(&b, "  ! %s\n", s)
		}
	}
	if len(r.MissingDocStates) > 0 {
		b.WriteString("États posés par le code Go mais absents du diagramme (§2.6) :\n")
		for _, s := range r.MissingDocStates {
			_, _ = fmt.Fprintf(&b, "  + %s\n", s)
		}
	}
	if len(r.ExtraDocStates) > 0 {
		b.WriteString("États présents au diagramme (§2.6) mais jamais posés par le code Go :\n")
		for _, s := range r.ExtraDocStates {
			_, _ = fmt.Fprintf(&b, "  - %s\n", s)
		}
	}
	return b.String()
}

func sortRoutes(s []RouteKey) {
	sort.Slice(s, func(i, j int) bool {
		if s[i].Method != s[j].Method {
			return s[i].Method < s[j].Method
		}
		return s[i].Path < s[j].Path
	})
}

func diffRoutes(a, b []RouteKey) []RouteKey {
	inB := make(map[RouteKey]bool, len(b))
	for _, x := range b {
		inB[x] = true
	}
	var out []RouteKey
	for _, x := range a {
		if !inB[x] {
			out = append(out, x)
		}
	}
	sortRoutes(out)
	return out
}

func diffStrings(a, b []string) []string {
	inB := make(map[string]bool, len(b))
	for _, x := range b {
		inB[x] = true
	}
	var out []string
	for _, x := range a {
		if !inB[x] {
			out = append(out, x)
		}
	}
	sort.Strings(out)
	return out
}

// RunControllerDoc exécute le contrôle de cohérence entre le code Go du contrôleur et controller.md.
func RunControllerDoc(docPath, srcDir string) (string, error) {
	rep, err := CheckControllerDoc(docPath, srcDir)
	if err != nil {
		return "", err
	}
	if !rep.OK {
		return rep.FormatDiff(), errors.New("écarts détectés entre le code Go du contrôleur et controller.md")
	}
	return fmt.Sprintf("controller-doc OK : %d routes HTTP, %d états de tâche conformes", len(rep.CodeRoutes), len(rep.CodeStates)), nil
}

func runControllerDocCLI(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("controller-doc", flag.ContinueOnError)
	fs.SetOutput(stderr)
	docPath := fs.String("doc", "", "chemin vers docs/architecture/controller.md")
	srcDir := fs.String("src-dir", "", "dossier des sources Go du contrôleur (défaut : code/internal/controller)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		_, _ = fmt.Fprintf(stderr, "controller-doc : arguments inattendus : %v\n", fs.Args())
		return 2
	}
	doc := *docPath
	src := *srcDir
	if doc == "" || src == "" {
		root, err := RepoRoot("")
		if err != nil {
			_, _ = fmt.Fprintln(stderr, err)
			return 1
		}
		if doc == "" {
			doc = filepath.Join(root, "docs", "architecture", "controller.md")
		}
		if src == "" {
			src = filepath.Join(root, "code", "internal", "controller")
		}
	}
	rep, err := CheckControllerDoc(doc, src)
	if err != nil {
		_, _ = fmt.Fprintln(stderr, "controller-doc :", err)
		return 1
	}
	if !rep.OK {
		_, _ = fmt.Fprint(stderr, rep.FormatDiff())
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "controller-doc OK : %d routes HTTP, %d états de tâche conformes\n", len(rep.CodeRoutes), len(rep.CodeStates))
	return 0
}
