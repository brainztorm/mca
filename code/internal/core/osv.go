package core

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

func resolveToday(today string) string {
	if today != "" {
		return today
	}
	return time.Now().Format("2006-01-02")
}

// OSVFixedVersions extrait les versions corrigées d'une faille OSV pour un paquet npm donné (triées, sans doublon).
func OSVFixedVersions(vuln *OSVVulnerability, pkgName string) []string {
	if vuln == nil {
		return []string{}
	}
	fixedSet := map[string]bool{}
	for _, aff := range vuln.Affected {
		if aff.Package == nil {
			continue
		}
		if aff.Package.Name != pkgName {
			continue
		}
		eco := aff.Package.Ecosystem
		if eco == "" {
			eco = "npm"
		}
		if eco != "npm" {
			continue
		}
		for _, rng := range aff.Ranges {
			for _, ev := range rng.Events {
				if ev.Fixed != "" {
					fixedSet[ev.Fixed] = true
				}
			}
		}
	}
	out := make([]string, 0, len(fixedSet))
	for v := range fixedSet {
		out = append(out, v)
	}
	sort.Strings(out)
	return out
}

func allowedMap(allowedIDs []AllowedVulnerability, today string) (map[string]string, map[string]AllowedVulnerability) {
	allowed := map[string]string{}
	meta := map[string]AllowedVulnerability{}
	for _, a := range allowedIDs {
		if a.Expires != nil && *a.Expires != "" && *a.Expires < today {
			continue
		}
		allowed[a.ID] = a.Reason
		meta[a.ID] = a
	}
	return allowed, meta
}

func vulnIDs(v *OSVVulnerability) []string {
	if v == nil {
		return []string{}
	}
	set := map[string]bool{}
	if v.ID != "" {
		set[v.ID] = true
	}
	for _, a := range v.Aliases {
		if a != "" {
			set[a] = true
		}
	}
	ids := make([]string, 0, len(set))
	for id := range set {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

type findingKey struct {
	id   string
	name string
	ver  string
}

func sortFindings(items []OSVFinding) []OSVFinding {
	sort.Slice(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if a.ID != b.ID {
			return a.ID < b.ID
		}
		if a.Package != b.Package {
			return a.Package < b.Package
		}
		return a.Version < b.Version
	})
	return items
}

func sortExceptedFindings(items []OSVExceptedFinding) []OSVExceptedFinding {
	sort.Slice(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if a.ID != b.ID {
			return a.ID < b.ID
		}
		if a.Package != b.Package {
			return a.Package < b.Package
		}
		return a.Version < b.Version
	})
	return items
}

// OSVFindings retourne les failles d'un rapport OSV hors exceptions autorisées (liste triée, sans doublon).
func OSVFindings(report *OSVReport, allowedIDs []AllowedVulnerability, today string) []OSVFinding {
	today = resolveToday(today)
	allowed, _ := allowedMap(allowedIDs, today)
	if report == nil {
		return []OSVFinding{}
	}
	outMap := map[findingKey]OSVFinding{}
	for _, res := range report.Results {
		for _, pkg := range res.Packages {
			var name, version string
			if pkg.Package != nil {
				name = pkg.Package.Name
				version = pkg.Package.Version
			}
			for i := range pkg.Vulnerabilities {
				v := &pkg.Vulnerabilities[i]
				ids := vulnIDs(v)
				excepted := false
				for _, id := range ids {
					if _, ok := allowed[id]; ok {
						excepted = true
						break
					}
				}
				if excepted {
					continue
				}
				f := OSVFinding{
					ID:      v.ID,
					IDs:     ids,
					Package: name,
					Version: version,
				}
				if v.HasAffected {
					fixed := OSVFixedVersions(v, name)
					f.Fixed = &fixed
				}
				outMap[findingKey{id: v.ID, name: name, ver: version}] = f
			}
		}
	}
	out := make([]OSVFinding, 0, len(outMap))
	for _, f := range outMap {
		out = append(out, f)
	}
	return sortFindings(out)
}

// OSVExcepted retourne les failles présentes dans le rapport et couvertes par une exception valide.
func OSVExcepted(report *OSVReport, allowedIDs []AllowedVulnerability, today string) []OSVExceptedFinding {
	today = resolveToday(today)
	allowed, meta := allowedMap(allowedIDs, today)
	if report == nil {
		return []OSVExceptedFinding{}
	}
	outMap := map[findingKey]OSVExceptedFinding{}
	for _, res := range report.Results {
		for _, pkg := range res.Packages {
			var name, version string
			if pkg.Package != nil {
				name = pkg.Package.Name
				version = pkg.Package.Version
			}
			for i := range pkg.Vulnerabilities {
				v := &pkg.Vulnerabilities[i]
				ids := vulnIDs(v)
				var hits []string
				for _, id := range ids {
					if _, ok := allowed[id]; ok {
						hits = append(hits, id)
					}
				}
				if len(hits) == 0 {
					continue
				}
				sort.Strings(hits)
				first := hits[0]
				var expires *string
				if m, ok := meta[first]; ok && m.Expires != nil && *m.Expires != "" {
					exp := *m.Expires
					expires = &exp
				}
				f := OSVExceptedFinding{
					ID:      v.ID,
					IDs:     ids,
					Package: name,
					Version: version,
					Reason:  allowed[first],
					Expires: expires,
				}
				outMap[findingKey{id: v.ID, name: name, ver: version}] = f
			}
		}
	}
	out := make([]OSVExceptedFinding, 0, len(outMap))
	for _, f := range outMap {
		out = append(out, f)
	}
	return sortExceptedFindings(out)
}

func findingIDSet(f OSVFinding) map[string]bool {
	set := map[string]bool{}
	if len(f.IDs) > 0 {
		for _, id := range f.IDs {
			if id != "" {
				set[id] = true
			}
		}
		return set
	}
	if f.ID != "" {
		set[f.ID] = true
	}
	return set
}

func sameFinding(a, b OSVFinding) bool {
	if a.Package != b.Package {
		return false
	}
	sa := findingIDSet(a)
	sb := findingIDSet(b)
	for id := range sa {
		if sb[id] {
			return true
		}
	}
	return false
}

// EvaluateOSV évalue un rapport OSV en mode absolu : verdict ∈ pass | fail | unknown.
func EvaluateOSV(osvRC int, report *OSVReport, allowedIDs []AllowedVulnerability, today string) (OSVVerdict, OSVEvalDetail) {
	today = resolveToday(today)
	allowed, _ := allowedMap(allowedIDs, today)
	if osvRC != 0 && osvRC != 1 {
		return OSVVerdictUnknown, OSVEvalDetail{Reason: fmt.Sprintf("osv-scanner a retourné %d", osvRC)}
	}
	if report == nil || !report.HasResults {
		return OSVVerdictUnknown, OSVEvalDetail{Reason: "rapport OSV absent ou invalide"}
	}
	found := map[string][]string{}
	anyPackages := false
	for _, res := range report.Results {
		if len(res.Packages) > 0 {
			anyPackages = true
		}
		for _, pkg := range res.Packages {
			var name, version string
			if pkg.Package != nil {
				name = pkg.Package.Name
				version = pkg.Package.Version
			}
			for i := range pkg.Vulnerabilities {
				v := &pkg.Vulnerabilities[i]
				ids := vulnIDs(v)
				excepted := false
				for _, id := range ids {
					if _, ok := allowed[id]; ok {
						excepted = true
						break
					}
				}
				if excepted {
					continue
				}
				found[v.ID] = append(found[v.ID], fmt.Sprintf("%s@%s", name, version))
			}
		}
	}
	if osvRC == 1 && len(found) == 0 && !anyPackages {
		return OSVVerdictUnknown, OSVEvalDetail{Reason: "code 1 sans vulnérabilité exploitable dans le rapport"}
	}
	if len(found) > 0 {
		return OSVVerdictFail, OSVEvalDetail{Vulnerabilities: found}
	}
	allowedKeys := make([]string, 0, len(allowed))
	for k := range allowed {
		allowedKeys = append(allowedKeys, k)
	}
	sort.Strings(allowedKeys)
	return OSVVerdictPass, OSVEvalDetail{ExceptionsUsed: &allowedKeys}
}

// EvaluateOSVProgressive évalue un rapport OSV en mode progressif : verdict ∈ pass | degraded | fail | unknown.
// `baseline == nil` signifie que la référence de `main` est inconnue (repli vers la porte absolue).
// Un slice non-nil vide (`[]OSVFinding{}`) signifie une référence connue sans faille.
func EvaluateOSVProgressive(osvRC int, report *OSVReport, allowedIDs []AllowedVulnerability, baseline []OSVFinding, today string) (OSVVerdict, OSVEvalDetail) {
	today = resolveToday(today)
	verdict, details := EvaluateOSV(osvRC, report, allowedIDs, today)
	switch verdict {
	case OSVVerdictPass:
		emptyAdded := []OSVFinding{}
		removed := make([]OSVFinding, len(baseline))
		copy(removed, baseline)
		emptyRemaining := []OSVFinding{}
		details.Mode = OSVModeProgressive
		details.Added = &emptyAdded
		details.Removed = FindingsToRemoved(removed)
		details.Remaining = &emptyRemaining
		return OSVVerdictPass, details
	case OSVVerdictUnknown:
		return verdict, details
	case OSVVerdictFail, OSVVerdictDegraded:
	}
	if baseline == nil {
		details.Mode = OSVModeAbsolute
		details.Note = "référence de main inconnue : porte absolue"
		return OSVVerdictFail, details
	}
	found := OSVFindings(report, allowedIDs, today)
	added := []OSVFinding{}
	remaining := []OSVFinding{}
	for _, f := range found {
		inBase := false
		for _, b := range baseline {
			if sameFinding(f, b) {
				inBase = true
				break
			}
		}
		if inBase {
			remaining = append(remaining, f)
		} else {
			added = append(added, f)
		}
	}
	removed := []OSVFinding{}
	for _, b := range baseline {
		inFound := false
		for _, f := range found {
			if sameFinding(b, f) {
				inFound = true
				break
			}
		}
		if !inFound {
			removed = append(removed, b)
		}
	}
	details.Mode = OSVModeProgressive
	details.Added = &added
	details.Removed = FindingsToRemoved(removed)
	details.Remaining = &remaining
	if len(added) > 0 {
		return OSVVerdictFail, details
	}
	if len(removed) > 0 {
		return OSVVerdictDegraded, details
	}
	details.Note = "aucune faille retirée"
	return OSVVerdictFail, details
}

// OSVRemoved retourne les failles de `baseline` absentes du rapport OSV de la PR.
func OSVRemoved(report *OSVReport, allowedIDs []AllowedVulnerability, baseline []OSVFinding, today string) []OSVFinding {
	found := OSVFindings(report, allowedIDs, today)
	removed := []OSVFinding{}
	for _, b := range baseline {
		inFound := false
		for _, f := range found {
			if sameFinding(b, f) {
				inFound = true
				break
			}
		}
		if !inFound {
			removed = append(removed, b)
		}
	}
	return removed
}

// SecurityFailureDetail construit le texte d'escalade pour une porte OSV en échec ("" si rien à dire).
func SecurityFailureDetail(details *OSVEvalDetail) string {
	if details == nil {
		return ""
	}
	var lines []string
	if details.Added != nil && len(*details.Added) > 0 {
		for _, f := range *details.Added {
			pkg := f.Package
			if pkg == "" {
				pkg = "?"
			}
			if f.Version != "" {
				pkg += "@" + f.Version
			}
			lines = append(lines, fmt.Sprintf("- `%s` (ajoutée : %s)", f.ID, pkg))
		}
	} else if len(details.Vulnerabilities) > 0 {
		keys := make([]string, 0, len(details.Vulnerabilities))
		for vid := range details.Vulnerabilities {
			keys = append(keys, vid)
		}
		sort.Strings(keys)
		for _, vid := range keys {
			seen := map[string]bool{}
			var uniq []string
			for _, pv := range details.Vulnerabilities[vid] {
				if !seen[pv] {
					seen[pv] = true
					uniq = append(uniq, pv)
				}
			}
			sort.Strings(uniq)
			lines = append(lines, fmt.Sprintf("- `%s` (%s)", vid, strings.Join(uniq, ", ")))
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return "Failles en cause :\n" + strings.Join(lines, "\n") + "\n\n" +
		"Que faire : choisir une version saine de la dépendance (branche, `npm install <paquet>@<version corrigée>`, nouveau commit), " +
		"ou, si le risque est accepté, demander à l'administrateur de déclarer l'identifiant dans `allowed_vulnerabilities` du projet " +
		"(`docs/manuals/administrator/vulnerability-exceptions.md`) ; puis retirer l'étiquette `mca-escalated` et relancer le pipeline."
}

// HasNonStringAllowedExpires signale une exception OSV dont `expires` provient d'une date YAML nue
// (non chaîne, provoquant un `TypeError` en Python lors de la comparaison `expires < today`, C-011).
func HasNonStringAllowedExpires(allowed []AllowedVulnerability) bool {
	for _, a := range allowed {
		if a.ExpiresNonString {
			return true
		}
	}
	return false
}
