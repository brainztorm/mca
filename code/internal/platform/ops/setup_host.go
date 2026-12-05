package ops

import (
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"time"
)

func (s operation) setupFreeGB(path string) int64 {
	res := s.captureCommand(10*time.Second, nil, nil, "df", "-k", path)
	lines := strings.Split(strings.TrimSpace(res.Stdout), "\n")
	if res.Err != nil || len(lines) < 2 {
		return 0
	}
	fields := strings.Fields(lines[1])
	if len(fields) < 4 {
		return 0
	}
	kb, _ := strconv.ParseInt(fields[3], 10, 64)
	return kb * 1024 / 1000000000
}

func (s operation) setupMacBlockers(cfg *FolderConfig, installed bool, stdout io.Writer) []string {
	var blockers []string
	if machine := s.captureCommand(5*time.Second, nil, nil, "uname", "-m"); strings.TrimSpace(machine.Stdout) != "arm64" {
		blockers = append(blockers, "puce Intel : MCA exige une puce Apple")
	}
	if !installed {
		if gb := s.setupFreeGB(s.envValue(cfg.PlatformDir, "MCA_SETUP_DISQUE", "/System/Volumes/Data")); gb < 100 {
			blockers = append(blockers, fmt.Sprintf("%d Go libres, 100 exigés : libérez de la place ou lancez le trim sur l’ancien cluster", gb))
		}
	}
	groups := s.captureCommand(5*time.Second, nil, nil, "id", "-Gn")
	if !slices.Contains(strings.Fields(groups.Stdout), "admin") {
		blockers = append(blockers, "l'utilisateur n'est pas administrateur du Mac")
	}
	var unreachable []string
	for _, site := range strings.Fields("github.com raw.githubusercontent.com huggingface.co pypi.org files.pythonhosted.org docker.io ghcr.io quay.io public.ecr.aws mcr.microsoft.com") {
		if res := s.captureCommand(16*time.Second, nil, nil, "curl", "-sS", "-m", "15", "-o", "/dev/null", "-I", "https://"+site); res.Err != nil {
			unreachable = append(unreachable, site)
		}
	}
	if len(unreachable) > 0 {
		blockers = append(blockers, "pas d'accès à : "+strings.Join(unreachable, " "))
	}
	if res := s.captureCommand(5*time.Second, nil, nil, "xcode-select", "-p"); res.Err != nil {
		blockers = append(blockers, "outils de développement d'Apple absents : xcode-select --install")
	}
	res := s.captureCommand(5*time.Second, nil, nil, "sw_vers", "-productVersion")
	version := strings.TrimSpace(res.Stdout)
	if major, _, _ := strings.Cut(version, "."); res.Err == nil && version != "" && major != "26" {
		_, _ = fmt.Fprintf(stdout, "  ⚠ macOS %s : non vérifié (MCA est vérifié sous macOS 26) ; l'installation continue\n", version)
	}
	for _, msg := range blockers {
		_, _ = fmt.Fprintln(stdout, "  ✖ bloquant :", msg)
	}
	if len(blockers) == 0 {
		_, _ = fmt.Fprintln(stdout, "  ✔ puce Apple, place libre, droits, Internet, outils d'Apple : rien ne bloque")
	}
	return blockers
}
