package core

import (
	"encoding/json"
	"fmt"
	"math/big"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

var (
	verTupleRe       = regexp.MustCompile(`(\d+)(?:\.(\d+))?(?:\.(\d+))?(?:-([0-9A-Za-z][0-9A-Za-z.\-]*))?`)
	fullVersionRe    = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)$`)
	partialVersionRe = regexp.MustCompile(`^v?(\d+|[xX*])(?:\.(\d+|[xX*]))?(?:\.(\d+|[xX*]))?$`)
	rangeOpRe        = regexp.MustCompile(`^(\^|~>?|>=|<=|>|<|=)?(.*)$`)
	opSpaceRe        = regexp.MustCompile(`(\^|~>?|>=|<=|>|<|=)\s+`)
	hyphenRangeRe    = regexp.MustCompile(`^(\S+)\s+-\s+(\S+)$`)
)

type preIdent struct {
	isStr bool
	num   *big.Int
	str   string
}

type verTuple struct {
	major   *big.Int
	minor   *big.Int
	patch   *big.Int
	isFinal int // 0 si pré-version, 1 si finale
	pre     []preIdent
}

func isAllDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func parseBigIntOrZero(s string) *big.Int {
	if s == "" {
		return big.NewInt(0)
	}
	v, ok := new(big.Int).SetString(s, 10)
	if !ok {
		return big.NewInt(0)
	}
	return v
}

func parseVerTuple(v string) *verTuple {
	m := verTupleRe.FindStringSubmatch(v)
	if m == nil {
		return nil
	}
	vt := &verTuple{
		major:   parseBigIntOrZero(m[1]),
		minor:   parseBigIntOrZero(m[2]),
		patch:   parseBigIntOrZero(m[3]),
		isFinal: 1,
	}
	if m[4] != "" {
		vt.isFinal = 0
		parts := strings.Split(m[4], ".")
		vt.pre = make([]preIdent, len(parts))
		for i, p := range parts {
			if isAllDigits(p) {
				vt.pre[i] = preIdent{isStr: false, num: parseBigIntOrZero(p)}
			} else {
				vt.pre[i] = preIdent{isStr: true, str: p}
			}
		}
	}
	return vt
}

func verLess(a, b *verTuple) bool {
	if c := a.major.Cmp(b.major); c != 0 {
		return c < 0
	}
	if c := a.minor.Cmp(b.minor); c != 0 {
		return c < 0
	}
	if c := a.patch.Cmp(b.patch); c != 0 {
		return c < 0
	}
	if a.isFinal != b.isFinal {
		return a.isFinal < b.isFinal
	}
	n := len(a.pre)
	if len(b.pre) < n {
		n = len(b.pre)
	}
	for i := 0; i < n; i++ {
		pa, pb := a.pre[i], b.pre[i]
		if pa.isStr != pb.isStr {
			return !pa.isStr && pb.isStr
		}
		if !pa.isStr {
			if c := pa.num.Cmp(pb.num); c != 0 {
				return c < 0
			}
		} else if pa.str != pb.str {
			return pa.str < pb.str
		}
	}
	return len(a.pre) < len(b.pre)
}

func extractPkgDeps(pkg *NPMPackageJSON) map[string]string {
	deps := map[string]string{}
	if pkg == nil {
		return deps
	}
	for _, src := range []map[string]string{pkg.Dependencies, pkg.DevDependencies, pkg.OptionalDependencies} {
		for k, v := range src {
			deps[k] = v
		}
	}
	return deps
}

func extractLockPkgDeps(pkg *NPMLockPackage) map[string]string {
	deps := map[string]string{}
	if pkg == nil {
		return deps
	}
	for _, src := range []map[string]string{pkg.Dependencies, pkg.DevDependencies, pkg.OptionalDependencies} {
		for k, v := range src {
			deps[k] = v
		}
	}
	return deps
}

func sortedMapKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// DetectDowngrades compare package.json (et package-lock.json) avant/après : toute baisse ou suppression de dépendance est une violation.
func DetectDowngrades(beforePkg, afterPkg *NPMPackageJSON, beforeLock, afterLock *NPMLockfile) []string {
	problems := []string{}
	b, a := extractPkgDeps(beforePkg), extractPkgDeps(afterPkg)
	for _, name := range sortedMapKeys(b) {
		oldV := b[name]
		newV, has := a[name]
		if !has {
			problems = append(problems, fmt.Sprintf("%s: dépendance supprimée", name))
			continue
		}
		ov, nv := parseVerTuple(oldV), parseVerTuple(newV)
		if ov != nil && nv != nil && verLess(nv, ov) {
			problems = append(problems, fmt.Sprintf("%s: %s -> %s (rétrogradation)", name, oldV, newV))
		}
	}
	if beforeLock != nil && len(beforeLock.Packages) > 0 && afterLock != nil && len(afterLock.Packages) > 0 {
		for _, key := range sortedMapKeys(beforeLock.Packages) {
			if !strings.HasPrefix(key, "node_modules/") {
				continue
			}
			aMeta, ok := afterLock.Packages[key]
			if !ok {
				continue
			}
			bMeta := beforeLock.Packages[key]
			ov, nv := parseVerTuple(bMeta.Version), parseVerTuple(aMeta.Version)
			if ov != nil && nv != nil && verLess(nv, ov) {
				problems = append(problems, fmt.Sprintf("%s: %s -> %s (lockfile)", key, bMeta.Version, aMeta.Version))
			}
		}
	}
	return problems
}

func dedupStrings(items []string) []string {
	seen := make(map[string]bool, len(items))
	out := make([]string, 0, len(items))
	for _, x := range items {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

// DetectDowngradesAll applique DetectDowngrades sur chaque paire de fichiers de verrouillage, sans doublon.
func DetectDowngradesAll(beforePkg, afterPkg *NPMPackageJSON, lockPairs []LockPair) []string {
	if len(lockPairs) == 0 {
		lockPairs = []LockPair{{}}
	}
	var problems []string
	for _, lp := range lockPairs {
		problems = append(problems, DetectDowngrades(beforePkg, afterPkg, lp.Before, lp.After)...)
	}
	return dedupStrings(problems)
}

// DetectAddedDependencies signale toute dépendance nouvelle (directe ou dans le lockfile) ajoutée par un agent.
func DetectAddedDependencies(beforePkg, afterPkg *NPMPackageJSON, beforeLock, afterLock *NPMLockfile) []string {
	problems := []string{}
	b, a := extractPkgDeps(beforePkg), extractPkgDeps(afterPkg)
	addedDirectSet := map[string]bool{}
	var addedDirect []string
	for k := range a {
		if _, has := b[k]; !has {
			addedDirectSet[k] = true
			addedDirect = append(addedDirect, k)
		}
	}
	sort.Strings(addedDirect)
	for _, name := range addedDirect {
		problems = append(problems, fmt.Sprintf("%s: nouvelle dépendance ajoutée par l'agent", name))
	}
	if afterLock != nil && len(afterLock.Packages) > 0 {
		var bp map[string]NPMLockPackage
		if beforeLock != nil {
			bp = beforeLock.Packages
		}
		ap := afterLock.Packages
		var rootBDict, rootADict *NPMLockPackage
		if bp != nil {
			if rb, ok := bp[""]; ok {
				rootBDict = &rb
			}
		}
		if ra, ok := ap[""]; ok {
			rootADict = &ra
		}
		rootB, rootA := extractLockPkgDeps(rootBDict), extractLockPkgDeps(rootADict)
		var addedRoot []string
		for k := range rootA {
			if _, has := rootB[k]; !has && !addedDirectSet[k] {
				addedRoot = append(addedRoot, k)
			}
		}
		sort.Strings(addedRoot)
		for _, name := range addedRoot {
			problems = append(problems, fmt.Sprintf("%s: nouvelle dépendance ajoutée par l'agent (lockfile)", name))
		}
		var addedLock []string
		for k := range ap {
			if strings.HasPrefix(k, "node_modules/") {
				if _, has := bp[k]; !has {
					addedLock = append(addedLock, k)
				}
			}
		}
		sort.Strings(addedLock)
		for _, key := range addedLock {
			problems = append(problems, fmt.Sprintf("%s: nouveau paquet dans le lockfile", key))
		}
	}
	return problems
}

// DetectAddedDependenciesAll applique DetectAddedDependencies sur chaque paire de verrous, sans doublon.
func DetectAddedDependenciesAll(beforePkg, afterPkg *NPMPackageJSON, lockPairs []LockPair) []string {
	if len(lockPairs) == 0 {
		lockPairs = []LockPair{{}}
	}
	var problems []string
	for _, lp := range lockPairs {
		problems = append(problems, DetectAddedDependencies(beforePkg, afterPkg, lp.Before, lp.After)...)
	}
	return dedupStrings(problems)
}

// ScriptsChanged retourne vrai si le bloc `scripts` de package.json a changé.
func ScriptsChanged(beforePkg, afterPkg *NPMPackageJSON) bool {
	bs := map[string]string{}
	if beforePkg != nil && beforePkg.Scripts != nil {
		bs = beforePkg.Scripts
	}
	as := map[string]string{}
	if afterPkg != nil && afterPkg.Scripts != nil {
		as = afterPkg.Scripts
	}
	return !reflect.DeepEqual(bs, as)
}

// LockfilePackages extrait les couples (nom, version) triés et dédoublonnés d'un package-lock.json (v2/v3).
func LockfilePackages(lock *NPMLockfile) []LockPackage {
	if lock == nil || len(lock.Packages) == 0 {
		return []LockPackage{}
	}
	seen := map[LockPackage]bool{}
	for key, meta := range lock.Packages {
		idx := strings.LastIndex(key, "node_modules/")
		if idx < 0 {
			continue
		}
		if meta.Link || meta.Version == "" {
			continue
		}
		lp := LockPackage{
			Name:    key[idx+len("node_modules/"):],
			Version: meta.Version,
		}
		seen[lp] = true
	}
	out := make([]LockPackage, 0, len(seen))
	for lp := range seen {
		out = append(out, lp)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].Version < out[j].Version
	})
	return out
}

type semverTriplet [3]int

func semverCmp(a, b semverTriplet) int {
	for i := 0; i < 3; i++ {
		if a[i] < b[i] {
			return -1
		}
		if a[i] > b[i] {
			return 1
		}
	}
	return 0
}

type semverComp struct {
	op  string
	ref semverTriplet
}

func partialParts(text string) ([]int, bool) {
	if text == "" {
		return []int{}, true
	}
	m := partialVersionRe.FindStringSubmatch(text)
	if m == nil {
		return nil, false
	}
	var parts []int
	for _, g := range m[1:4] {
		if g == "" || g == "x" || g == "X" || g == "*" {
			break
		}
		n, err := strconv.Atoi(g)
		if err != nil {
			return nil, false
		}
		parts = append(parts, n)
	}
	return parts, true
}

func pad3(parts []int) semverTriplet {
	var t semverTriplet
	for i := 0; i < len(parts) && i < 3; i++ {
		t[i] = parts[i]
	}
	return t
}

func nextAfter(parts []int) semverTriplet {
	if len(parts) == 1 {
		return semverTriplet{parts[0] + 1, 0, 0}
	}
	return semverTriplet{parts[0], parts[1] + 1, 0}
}

func rangeComparators(token string) ([]semverComp, bool) {
	m := rangeOpRe.FindStringSubmatch(token)
	op, rest := m[1], m[2]
	parts, ok := partialParts(rest)
	if !ok {
		return nil, false
	}
	full := pad3(parts)
	if op == "" {
		op = "="
	}
	if len(parts) == 0 {
		if op == ">" || op == "<" {
			return nil, false
		}
		return []semverComp{}, true
	}
	switch op {
	case "^":
		var upper semverTriplet
		if parts[0] > 0 || len(parts) == 1 {
			upper = semverTriplet{parts[0] + 1, 0, 0}
		} else if len(parts) == 2 || parts[1] > 0 {
			upper = semverTriplet{0, parts[1] + 1, 0}
		} else {
			upper = semverTriplet{0, 0, parts[2] + 1}
		}
		return []semverComp{{">=", full}, {"<", upper}}, true
	case "~", "~>":
		sub := parts
		if len(sub) > 2 {
			sub = sub[:2]
		}
		return []semverComp{{">=", full}, {"<", nextAfter(sub)}}, true
	case ">=":
		return []semverComp{{">=", full}}, true
	case ">":
		if len(parts) == 3 {
			return []semverComp{{">", full}}, true
		}
		return []semverComp{{">=", nextAfter(parts)}}, true
	case "<":
		return []semverComp{{"<", full}}, true
	case "<=":
		if len(parts) == 3 {
			return []semverComp{{"<=", full}}, true
		}
		return []semverComp{{"<", nextAfter(parts)}}, true
	default:
		if len(parts) == 3 {
			return []semverComp{{"=", full}}, true
		}
		return []semverComp{{">=", full}, {"<", nextAfter(parts)}}, true
	}
}

func evalSemverComp(v semverTriplet, c semverComp) bool {
	cmp := semverCmp(v, c.ref)
	switch c.op {
	case ">=":
		return cmp >= 0
	case ">":
		return cmp > 0
	case "<":
		return cmp < 0
	case "<=":
		return cmp <= 0
	case "=":
		return cmp == 0
	}
	return false
}

// SemverSatisfies vérifie si `version` (`x.y.z`) est permise par la fourchette npm `rng`.
// Retourne nil si la version ou la fourchette n'est pas reconnue (pré-version, `latest`, `npm:`, URL, nil…).
func SemverSatisfies(version string, rng *string) *bool {
	m := fullVersionRe.FindStringSubmatch(StripSpace(version))
	if m == nil || rng == nil {
		return nil
	}
	v0, _ := strconv.Atoi(m[1])
	v1, _ := strconv.Atoi(m[2])
	v2, _ := strconv.Atoi(m[3])
	v := semverTriplet{v0, v1, v2}
	for _, rawAlt := range strings.Split(*rng, "||") {
		alt := opSpaceRe.ReplaceAllString(StripSpace(rawAlt), "$1")
		var comps []semverComp
		if hm := hyphenRangeRe.FindStringSubmatch(alt); hm != nil {
			low, okL := partialParts(hm[1])
			high, okH := partialParts(hm[2])
			if !okL || !okH {
				return nil
			}
			comps = append(comps, semverComp{">=", pad3(low)})
			if len(high) > 0 {
				if len(high) == 3 {
					comps = append(comps, semverComp{"<=", pad3(high)})
				} else {
					comps = append(comps, semverComp{"<", nextAfter(high)})
				}
			}
		} else {
			for _, token := range strings.Fields(alt) {
				c, ok := rangeComparators(token)
				if !ok {
					return nil
				}
				comps = append(comps, c...)
			}
		}
		allOK := true
		for _, c := range comps {
			if !evalSemverComp(v, c) {
				allOK = false
				break
			}
		}
		if allOK {
			res := true
			return &res
		}
	}
	res := false
	return &res
}

func resolveInLock(packages map[string]NPMLockPackage, fromPath, name string) string {
	base := fromPath
	for {
		cand := "node_modules/" + name
		if base != "" {
			cand = base + "/" + cand
		}
		if _, ok := packages[cand]; ok {
			return cand
		}
		if base == "" {
			return ""
		}
		i := strings.LastIndex(base, "node_modules/")
		if i > 0 {
			base = strings.TrimRight(base[:i], "/")
		} else {
			base = ""
		}
	}
}

// stripOverrideVersion reproduit `re.sub(r"(?<=.)@.*$", "", k)` en Go pur (sans lookbehind).
func stripOverrideVersion(k string) string {
	if k == "" {
		return ""
	}
	_, size := utf8.DecodeRuneInString(k)
	if idx := strings.IndexByte(k[size:], '@'); idx >= 0 {
		return k[:size+idx]
	}
	return k
}

func collectOverrideKeyNames(raw json.RawMessage, out map[string]bool) {
	kvs, ok := parseJSONObject(raw)
	if !ok {
		return
	}
	for _, kv := range kvs {
		out[stripOverrideVersion(kv.Key)] = true
		collectOverrideKeyNames(kv.Raw, out)
	}
}

func versionKey(v string) (semverTriplet, bool) {
	m := fullVersionRe.FindStringSubmatch(v)
	if m == nil {
		return semverTriplet{}, false
	}
	a, _ := strconv.Atoi(m[1])
	b, _ := strconv.Atoi(m[2])
	c, _ := strconv.Atoi(m[3])
	return semverTriplet{a, b, c}, true
}

func findingToRefreshItem(f OSVFinding, target, why string) LockRefreshItem {
	return LockRefreshItem{
		ID:      f.ID,
		IDs:     f.IDs,
		Package: f.Package,
		Version: f.Version,
		Fixed:   f.Fixed,
		Target:  target,
		Why:     why,
	}
}

// LockRefreshPlan classe les failles de `main` disposant d'un correctif publié en {direct, reachable, manual}.
func LockRefreshPlan(lock *NPMLockfile, manifest *NPMPackageJSON, findings []OSVFinding) LockRefreshResult {
	packages := map[string]NPMLockPackage{}
	if lock != nil && lock.Packages != nil {
		packages = lock.Packages
	}
	root := packages[""]

	direct := map[string]bool{}
	for _, m := range []map[string]string{
		root.Dependencies, root.DevDependencies, root.OptionalDependencies, root.PeerDependencies,
	} {
		for k := range m {
			direct[k] = true
		}
	}
	if manifest != nil {
		for _, m := range []map[string]string{
			manifest.Dependencies, manifest.DevDependencies, manifest.OptionalDependencies, manifest.PeerDependencies,
		} {
			for k := range m {
				direct[k] = true
			}
		}
	}
	forced := map[string]bool{}
	if manifest != nil && len(manifest.Overrides) > 0 {
		collectOverrideKeyNames(manifest.Overrides, forced)
	}

	result := LockRefreshResult{
		Direct:    []OSVFinding{},
		Reachable: []LockRefreshItem{},
		Manual:    []LockRefreshItem{},
	}

	pkgKeys := sortedMapKeys(packages)

	for _, f := range findings {
		fixedList := f.FixedVersions()
		if f.Package == "" || len(fixedList) == 0 {
			continue
		}
		name := f.Package

		hereSet := map[string]bool{}
		var here []string
		for _, k := range pkgKeys {
			meta := packages[k]
			if meta.Link || meta.Version != f.Version {
				continue
			}
			idx := strings.LastIndex(k, "node_modules/")
			if idx < 0 {
				continue
			}
			if k[idx+len("node_modules/"):] == name {
				hereSet[k] = true
				here = append(here, k)
			}
		}
		if direct[name] && hereSet["node_modules/"+name] {
			result.Direct = append(result.Direct, f)
			continue
		}
		cur, curOK := versionKey(f.Version)
		var above []semverTriplet
		if curOK {
			for _, x := range fixedList {
				if k, ok := versionKey(x); ok && semverCmp(k, cur) > 0 {
					above = append(above, k)
				}
			}
			sort.Slice(above, func(i, j int) bool { return semverCmp(above[i], above[j]) < 0 })
		}
		if len(here) == 0 {
			result.Manual = append(result.Manual, findingToRefreshItem(f, "", "bibliothèque introuvable dans le fichier de verrouillage"))
			continue
		}
		if len(above) == 0 {
			result.Manual = append(result.Manual, findingToRefreshItem(f, "", "version corrigée illisible"))
			continue
		}
		target := fmt.Sprintf("%d.%d.%d", above[0][0], above[0][1], above[0][2])
		if forced[name] {
			result.Manual = append(result.Manual, findingToRefreshItem(f, target, "version forcée par « overrides » dans package.json"))
			continue
		}

		type parentInfo struct {
			name string
			ver  string
			rng  string
		}
		var parents []parentInfo
		for _, path := range pkgKeys {
			if path == "" {
				continue
			}
			meta := packages[path]
			for _, depMap := range []map[string]string{meta.Dependencies, meta.OptionalDependencies, meta.PeerDependencies} {
				rng, has := depMap[name]
				if !has {
					continue
				}
				if resolved := resolveInLock(packages, path, name); resolved != "" && hereSet[resolved] {
					pName := path
					if idx := strings.LastIndex(path, "node_modules/"); idx >= 0 {
						tail := path[idx+len("node_modules/"):]
						if tail != "" {
							pName = tail
						}
					}
					parents = append(parents, parentInfo{name: pName, ver: meta.Version, rng: rng})
				}
			}
		}
		if len(parents) == 0 {
			result.Manual = append(result.Manual, findingToRefreshItem(f, target, "aucune bibliothèque qui l'embarque n'a été trouvée"))
			continue
		}
		var blocking []parentInfo
		for _, p := range parents {
			rng := p.rng
			sat := SemverSatisfies(target, &rng)
			if sat == nil || !*sat {
				blocking = append(blocking, p)
			}
		}
		if len(blocking) > 0 {
			b := blocking[0]
			why := strings.ReplaceAll(fmt.Sprintf("%s %s n'accepte que « %s »", b.name, b.ver, b.rng), "  ", " ")
			result.Manual = append(result.Manual, findingToRefreshItem(f, target, why))
		} else {
			result.Reachable = append(result.Reachable, findingToRefreshItem(f, target, ""))
		}
	}

	return result
}
